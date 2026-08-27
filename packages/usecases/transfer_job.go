package usecases

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync"
	"time"

	"gigtape/domain"
)

// TransferJobStore stores short-lived in-memory transfer jobs.
type TransferJobStore struct {
	mu   sync.Mutex
	jobs map[string]domain.TransferJob
	now  func() time.Time
}

// NewTransferJobStore creates an empty transfer job store.
func NewTransferJobStore() *TransferJobStore {
	return &TransferJobStore{
		jobs: map[string]domain.TransferJob{},
		now:  time.Now,
	}
}

// Create creates a queued transfer job with one item per source playlist.
func (s *TransferJobStore) Create(source, destination domain.MusicService, playlistIDs []string) domain.TransferJob {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC().Format(time.RFC3339)
	items := make([]domain.TransferJobItemResult, 0, len(playlistIDs))
	for _, id := range playlistIDs {
		items = append(items, domain.TransferJobItemResult{
			SourcePlaylistID: id,
			Status:           domain.TransferJobItemStatusQueued,
			Progress:         0,
		})
	}
	job := domain.TransferJob{
		ID:                 newJobID(),
		SourceService:      source,
		DestinationService: destination,
		Status:             domain.TransferJobStatusQueued,
		Progress:           0,
		Items:              items,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	s.jobs[job.ID] = job
	return job
}

// Get retrieves a transfer job.
func (s *TransferJobStore) Get(id string) (domain.TransferJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	return job, ok
}

func (s *TransferJobStore) update(id string, fn func(*domain.TransferJob)) (domain.TransferJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return domain.TransferJob{}, false
	}
	fn(&job)
	job.UpdatedAt = s.now().UTC().Format(time.RFC3339)
	job.Progress = jobProgress(job.Items)
	job.Status = jobStatus(job.Items)
	s.jobs[id] = job
	return job, true
}

// TransferJobRunner executes one queued transfer job.
type TransferJobRunner struct {
	Store       *TransferJobStore
	Source      domain.PlaylistSource
	Destination domain.PlaylistDestination
	Reporter    ErrorReporter
}

// ExecuteJob copies every queued playlist item and records per-item results.
func (r *TransferJobRunner) ExecuteJob(ctx context.Context, jobID string) (domain.TransferJob, error) {
	store := r.Store
	if store == nil {
		return domain.TransferJob{}, fmt.Errorf("transfer job runner: missing store")
	}
	job, ok := store.Get(jobID)
	if !ok {
		return domain.TransferJob{}, fmt.Errorf("transfer job %s not found", jobID)
	}
	for i := range job.Items {
		index := i
		store.update(jobID, func(j *domain.TransferJob) {
			j.Items[index].Status = domain.TransferJobItemStatusRunning
			j.Items[index].Progress = 50
		})

		playlist, err := r.Source.GetPlaylist(ctx, job.Items[index].SourcePlaylistID)
		if err != nil {
			defaultReporter(r.Reporter).Capture(err)
			store.update(jobID, func(j *domain.TransferJob) {
				j.Items[index].Status = domain.TransferJobItemStatusFailed
				j.Items[index].Progress = 100
				j.Items[index].Error = err.Error()
			})
			continue
		}
		result, err := r.Destination.CreatePlaylist(ctx, playlist)
		normalize(&result)
		if err != nil {
			defaultReporter(r.Reporter).Capture(err)
		}
		store.update(jobID, func(j *domain.TransferJob) {
			j.Items[index].SourcePlaylistName = playlist.Name
			j.Items[index].Progress = 100
			j.Items[index].Result = result
			if err != nil {
				j.Items[index].Status = domain.TransferJobItemStatusFailed
				j.Items[index].Error = err.Error()
			} else {
				j.Items[index].Status = domain.TransferJobItemStatusCompleted
			}
		})
	}
	final, _ := store.Get(jobID)
	return final, nil
}

func jobProgress(items []domain.TransferJobItemResult) int {
	if len(items) == 0 {
		return 100
	}
	total := 0
	for _, item := range items {
		total += item.Progress
	}
	return total / len(items)
}

func jobStatus(items []domain.TransferJobItemResult) domain.TransferJobStatus {
	if len(items) == 0 {
		return domain.TransferJobStatusCompleted
	}
	running := false
	failed := 0
	done := 0
	for _, item := range items {
		switch item.Status {
		case domain.TransferJobItemStatusRunning:
			running = true
		case domain.TransferJobItemStatusFailed:
			failed++
			done++
		case domain.TransferJobItemStatusCompleted:
			done++
		}
	}
	if done == len(items) {
		if failed == len(items) {
			return domain.TransferJobStatusFailed
		}
		return domain.TransferJobStatusCompleted
	}
	if running || done > 0 {
		return domain.TransferJobStatusRunning
	}
	return domain.TransferJobStatusQueued
}

func newJobID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("job-%x", b)
}

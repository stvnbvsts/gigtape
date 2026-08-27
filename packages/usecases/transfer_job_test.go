package usecases_test

import (
	"context"
	"errors"
	"testing"

	"gigtape/domain"
	"gigtape/usecases"
	"gigtape/usecases/fakes"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTransferJobStoreCreatesQueuedJob(t *testing.T) {
	store := usecases.NewTransferJobStore()

	job := store.Create(domain.MusicServiceSpotify, domain.MusicServiceAppleMusic, []string{"one", "two"})

	assert.NotEmpty(t, job.ID)
	assert.Equal(t, domain.TransferJobStatusQueued, job.Status)
	assert.Equal(t, 0, job.Progress)
	require.Len(t, job.Items, 2)
	assert.Equal(t, domain.TransferJobItemStatusQueued, job.Items[0].Status)
}

func TestTransferJobRunnerCompletesItems(t *testing.T) {
	store := usecases.NewTransferJobStore()
	job := store.Create(domain.MusicServiceSpotify, domain.MusicServiceAppleMusic, []string{"one"})
	source := &fakes.FakePlaylistSource{Playlist: domain.Playlist{
		Name:   "Source",
		Tracks: []domain.Track{{Title: "Song", ArtistName: "Artist"}},
	}}
	dest := &fakes.FakePlaylistDestination{Result: domain.PlaylistResult{
		Service:       domain.MusicServiceAppleMusic,
		PlaylistID:    "dest",
		PlaylistURL:   "https://music.apple.com/playlist/dest",
		MatchedTracks: []domain.Track{{Title: "Song", ArtistName: "Artist"}},
	}}
	runner := &usecases.TransferJobRunner{Store: store, Source: source, Destination: dest}

	got, err := runner.ExecuteJob(context.Background(), job.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.TransferJobStatusCompleted, got.Status)
	assert.Equal(t, 100, got.Progress)
	require.Len(t, got.Items, 1)
	assert.Equal(t, domain.TransferJobItemStatusCompleted, got.Items[0].Status)
	assert.Equal(t, "Source", got.Items[0].SourcePlaylistName)
	assert.Equal(t, "dest", got.Items[0].Result.PlaylistID)
}

func TestTransferJobRunnerContinuesAfterItemFailure(t *testing.T) {
	store := usecases.NewTransferJobStore()
	job := store.Create(domain.MusicServiceSpotify, domain.MusicServiceAppleMusic, []string{"bad", "good"})
	source := &sequenceSource{
		playlists: []domain.Playlist{{Name: "Good"}},
		errs:      []error{errors.New("read failed"), nil},
	}
	dest := &fakes.FakePlaylistDestination{Result: domain.PlaylistResult{PlaylistURL: "https://x"}}
	runner := &usecases.TransferJobRunner{Store: store, Source: source, Destination: dest}

	got, err := runner.ExecuteJob(context.Background(), job.ID)

	require.NoError(t, err)
	assert.Equal(t, domain.TransferJobStatusCompleted, got.Status)
	require.Len(t, got.Items, 2)
	assert.Equal(t, domain.TransferJobItemStatusFailed, got.Items[0].Status)
	assert.Equal(t, domain.TransferJobItemStatusCompleted, got.Items[1].Status)
	assert.Contains(t, got.Items[0].Error, "read failed")
}

func TestTransferJobRunnerMissingJob(t *testing.T) {
	runner := &usecases.TransferJobRunner{Store: usecases.NewTransferJobStore()}

	_, err := runner.ExecuteJob(context.Background(), "missing")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

type sequenceSource struct {
	playlists []domain.Playlist
	errs      []error
	i         int
}

func (s *sequenceSource) ListPlaylists(context.Context) ([]domain.PlaylistSummary, error) {
	return nil, nil
}

func (s *sequenceSource) GetPlaylist(context.Context, string) (domain.Playlist, error) {
	err := s.errs[s.i]
	playlist := domain.Playlist{}
	if s.i < len(s.playlists) {
		playlist = s.playlists[s.i]
	}
	s.i++
	return playlist, err
}

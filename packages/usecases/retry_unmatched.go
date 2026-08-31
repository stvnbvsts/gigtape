package usecases

import (
	"context"
	"fmt"

	"gigtape/domain"
)

// MatcherFactory returns a provider matcher for retry preview.
type MatcherFactory func(domain.MusicService) (domain.TrackMatcher, error)

// AppenderFactory returns a provider appender for retry confirmation.
type AppenderFactory func(domain.MusicService) (domain.PlaylistAppender, error)

// RetryUnmatched resolves unmatched tracks and appends confirmed recoveries.
type RetryUnmatched struct {
	MatcherFor  MatcherFactory
	AppenderFor AppenderFactory
}

// PreviewResults retries unmatched tracks from completed playlist results.
func (u *RetryUnmatched) PreviewResults(ctx context.Context, results []domain.PlaylistResult) (domain.RetryPreview, error) {
	preview := domain.RetryPreview{Recovered: []domain.RecoveredTrack{}, Unresolved: []string{}}
	for _, result := range results {
		matcher, err := u.MatcherFor(result.Service)
		if err != nil {
			return preview, fmt.Errorf("retry unmatched: matcher for %s: %w", result.Service, err)
		}
		for _, title := range result.UnmatchedTracks {
			match, found, err := matcher.MatchTrack(ctx, domain.Track{Title: title}, domain.MatchModeRelaxed)
			if err != nil {
				return preview, fmt.Errorf("retry unmatched: match %q: %w", title, err)
			}
			if !found {
				preview.Unresolved = append(preview.Unresolved, title)
				continue
			}
			preview.Recovered = append(preview.Recovered, domain.RecoveredTrack{
				OriginalTitle: title,
				Track:         match.Track,
				ProviderID:    match.ProviderID,
				ProviderURI:   match.ProviderURI,
				Service:       result.Service,
				PlaylistID:    result.PlaylistID,
			})
		}
	}
	return preview, nil
}

// Confirm appends recovered tracks to their corresponding provider playlists.
func (u *RetryUnmatched) Confirm(ctx context.Context, recovered []domain.RecoveredTrack) (domain.RetryPreview, error) {
	preview := domain.RetryPreview{Recovered: []domain.RecoveredTrack{}, Unresolved: []string{}}
	grouped := map[domain.MusicService]map[string][]domain.RecoveredTrack{}
	for _, track := range recovered {
		if track.PlaylistID == "" {
			preview.Unresolved = append(preview.Unresolved, track.OriginalTitle)
			continue
		}
		if grouped[track.Service] == nil {
			grouped[track.Service] = map[string][]domain.RecoveredTrack{}
		}
		grouped[track.Service][track.PlaylistID] = append(grouped[track.Service][track.PlaylistID], track)
	}
	for service, byPlaylist := range grouped {
		appender, err := u.AppenderFor(service)
		if err != nil {
			return preview, fmt.Errorf("retry unmatched: appender for %s: %w", service, err)
		}
		for playlistID, tracks := range byPlaylist {
			if err := appender.AppendTracks(ctx, playlistID, tracks); err != nil {
				for _, track := range tracks {
					preview.Unresolved = append(preview.Unresolved, track.OriginalTitle)
				}
				continue
			}
			preview.Recovered = append(preview.Recovered, tracks...)
		}
	}
	return preview, nil
}

package usecases_test

import (
	"context"
	"errors"
	"testing"

	"gigtape/domain"
	"gigtape/usecases"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryUnmatchedPreviewResultsRecoversUnambiguousMatches(t *testing.T) {
	matcher := fakeMatcher{matches: map[string]domain.MatchedTrack{
		"Missing": {
			Track:       domain.Track{Title: "Missing", ArtistName: "Artist"},
			ProviderURI: "spotify:track:missing",
		},
	}}
	uc := &usecases.RetryUnmatched{MatcherFor: func(domain.MusicService) (domain.TrackMatcher, error) {
		return matcher, nil
	}}

	got, err := uc.PreviewResults(context.Background(), []domain.PlaylistResult{{
		Service:         domain.MusicServiceSpotify,
		PlaylistID:      "pl-1",
		UnmatchedTracks: []string{"Missing"},
	}})

	require.NoError(t, err)
	require.Len(t, got.Recovered, 1)
	assert.Equal(t, "Missing", got.Recovered[0].OriginalTitle)
	assert.Equal(t, "spotify:track:missing", got.Recovered[0].ProviderURI)
	assert.Equal(t, "pl-1", got.Recovered[0].PlaylistID)
	assert.Empty(t, got.Unresolved)
}

func TestRetryUnmatchedPreviewResultsLeavesUnresolvedWhenNoAutomaticMatch(t *testing.T) {
	uc := &usecases.RetryUnmatched{MatcherFor: func(domain.MusicService) (domain.TrackMatcher, error) {
		return fakeMatcher{}, nil
	}}

	got, err := uc.PreviewResults(context.Background(), []domain.PlaylistResult{{
		Service:         domain.MusicServiceAppleMusic,
		PlaylistID:      "pl-1",
		UnmatchedTracks: []string{"Ambiguous"},
	}})

	require.NoError(t, err)
	assert.Empty(t, got.Recovered)
	assert.Equal(t, []string{"Ambiguous"}, got.Unresolved)
}

func TestRetryUnmatchedConfirmAppendsByProviderPlaylist(t *testing.T) {
	appender := &recordingAppender{}
	uc := &usecases.RetryUnmatched{AppenderFor: func(domain.MusicService) (domain.PlaylistAppender, error) {
		return appender, nil
	}}

	got, err := uc.Confirm(context.Background(), []domain.RecoveredTrack{{
		OriginalTitle: "Recovered",
		Track:         domain.Track{Title: "Recovered", ArtistName: "Artist"},
		ProviderURI:   "spotify:track:1",
		Service:       domain.MusicServiceSpotify,
		PlaylistID:    "pl-1",
	}})

	require.NoError(t, err)
	assert.Equal(t, "pl-1", appender.playlistID)
	require.Len(t, appender.tracks, 1)
	assert.Equal(t, "Recovered", appender.tracks[0].OriginalTitle)
	assert.Len(t, got.Recovered, 1)
}

func TestRetryUnmatchedConfirmIsolatesAppendFailure(t *testing.T) {
	appender := &recordingAppender{err: errors.New("append failed")}
	uc := &usecases.RetryUnmatched{AppenderFor: func(domain.MusicService) (domain.PlaylistAppender, error) {
		return appender, nil
	}}

	got, err := uc.Confirm(context.Background(), []domain.RecoveredTrack{{
		OriginalTitle: "Recovered",
		Service:       domain.MusicServiceSpotify,
		PlaylistID:    "pl-1",
	}})

	require.NoError(t, err)
	assert.Empty(t, got.Recovered)
	assert.Equal(t, []string{"Recovered"}, got.Unresolved)
}

type fakeMatcher struct {
	matches map[string]domain.MatchedTrack
}

func (f fakeMatcher) MatchTrack(_ context.Context, track domain.Track, mode domain.MatchMode) (domain.MatchedTrack, bool, error) {
	if mode != domain.MatchModeRelaxed {
		return domain.MatchedTrack{}, false, nil
	}
	match, ok := f.matches[track.Title]
	return match, ok, nil
}

type recordingAppender struct {
	playlistID string
	tracks     []domain.RecoveredTrack
	err        error
}

func (a *recordingAppender) AppendTracks(_ context.Context, playlistID string, tracks []domain.RecoveredTrack) error {
	a.playlistID = playlistID
	a.tracks = append([]domain.RecoveredTrack(nil), tracks...)
	return a.err
}

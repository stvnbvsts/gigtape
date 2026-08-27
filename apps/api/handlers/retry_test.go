package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gigtape/api/middleware"
	"gigtape/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestRetryPreviewReturnsRecoveredWithoutAppending(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })
	matcher := apiFakeMatcher{matches: map[string]domain.MatchedTrack{
		"Missing": {Track: domain.Track{Title: "Missing", ArtistName: "Artist"}, ProviderURI: "spotify:track:1"},
	}}

	r := gin.New()
	r.POST("/transfer/retry/preview", RetryPreview(func(middleware.Session) (domain.TrackMatcher, error) {
		return matcher, nil
	}))

	req := httptest.NewRequest(http.MethodPost, "/transfer/retry/preview", strings.NewReader(`{
		"results":[{
			"service":"spotify",
			"playlist_id":"pl-1",
			"playlist_url":"https://open.spotify.com/playlist/pl-1",
			"unmatched_tracks":["Missing","Ambiguous"]
		}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Spotify-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var body retryPreviewResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Len(t, body.Recovered, 1)
	assert.Equal(t, "Missing", body.Recovered[0].OriginalTitle)
	assert.Equal(t, "spotify:track:1", body.Recovered[0].ProviderURI)
	assert.Equal(t, []string{"Ambiguous"}, body.Unresolved)
}

func TestConfirmRecoveredAppendsTracks(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })
	appender := &apiRecordingAppender{}

	r := gin.New()
	r.POST("/transfer/retry/confirm", ConfirmRecovered(func(middleware.Session) (domain.PlaylistAppender, error) {
		return appender, nil
	}))

	req := httptest.NewRequest(http.MethodPost, "/transfer/retry/confirm", strings.NewReader(`{
		"recovered":[{
			"original_title":"Missing",
			"track":{"title":"Missing","artist_name":"Artist"},
			"provider_uri":"spotify:track:1",
			"service":"spotify",
			"playlist_id":"pl-1"
		}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Spotify-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "pl-1", appender.playlistID)
	require.Len(t, appender.tracks, 1)
	assert.Equal(t, "Missing", appender.tracks[0].OriginalTitle)
}

type apiFakeMatcher struct {
	matches map[string]domain.MatchedTrack
}

func (f apiFakeMatcher) MatchTrack(_ context.Context, track domain.Track, _ domain.MatchMode) (domain.MatchedTrack, bool, error) {
	match, ok := f.matches[track.Title]
	return match, ok, nil
}

type apiRecordingAppender struct {
	playlistID string
	tracks     []domain.RecoveredTrack
}

func (a *apiRecordingAppender) AppendTracks(_ context.Context, playlistID string, tracks []domain.RecoveredTrack) error {
	a.playlistID = playlistID
	a.tracks = append([]domain.RecoveredTrack(nil), tracks...)
	return nil
}

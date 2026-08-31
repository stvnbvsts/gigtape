package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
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

type fakeDestination struct {
	result domain.PlaylistResult
	err    error
}

func TestCreateArtistPlaylistDestinationUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewAppleMusicSession("mut")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(middleware.Session) (domain.PlaylistDestination, error) {
		return nil, ErrAppleMusicUnavailable
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"tracks":[{"title":"Song","artist_name":"Artist"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "Apple Music is unavailable")
}

func TestCreateArtistPlaylistGenericDestinationUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(middleware.Session) (domain.PlaylistDestination, error) {
		return nil, errors.New("boom")
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"tracks":[{"title":"Song","artist_name":"Artist"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "Playlist destination is unavailable")
}

func (f fakeDestination) CreatePlaylist(context.Context, domain.Playlist) (domain.PlaylistResult, error) {
	return f.result, f.err
}

func TestCreateArtistPlaylistBothProviders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	spotifySess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	appleSess := middleware.NewAppleMusicSession("mut")
	t.Cleanup(func() {
		middleware.DeleteSession(spotifySess.ID)
		middleware.DeleteSession(appleSess.ID)
	})

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(sess middleware.Session) (domain.PlaylistDestination, error) {
		return fakeDestination{result: domain.PlaylistResult{
			Service:         sess.Service,
			PlaylistID:      string(sess.Service) + "-pl",
			PlaylistURL:     "https://example.com/" + string(sess.Service),
			Status:          domain.PlaylistResultStatusCompleted,
			MatchedTracks:   []domain.Track{{Title: "Song", ArtistName: "Artist"}},
			UnmatchedTracks: []string{},
			SkippedArtists:  []string{},
		}}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"target_services":["spotify","apple_music"],
		"tracks":[{"title":"Song","artist_name":"Artist"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", spotifySess.ID)
	req.Header.Set("X-Apple-Music-Session-ID", appleSess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var body multiProviderCreationResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Len(t, body.Results, 2)
	assert.Equal(t, domain.MusicServiceSpotify, body.Results[0].Service)
	assert.Equal(t, domain.MusicServiceAppleMusic, body.Results[1].Service)
	assert.Equal(t, "spotify-pl", body.Results[0].PlaylistID)
	assert.Equal(t, "apple_music-pl", body.Results[1].PlaylistID)
}

func TestCreateArtistPlaylistBothProvidersMissingAppleSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	spotifySess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(spotifySess.ID) })

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(middleware.Session) (domain.PlaylistDestination, error) {
		return fakeDestination{}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"target_services":["spotify","apple_music"]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", spotifySess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.Contains(t, rec.Body.String(), "connect Apple Music")
}

func TestCreateArtistPlaylistBothProvidersPartialProviderFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	spotifySess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	appleSess := middleware.NewAppleMusicSession("mut")
	t.Cleanup(func() {
		middleware.DeleteSession(spotifySess.ID)
		middleware.DeleteSession(appleSess.ID)
	})

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(sess middleware.Session) (domain.PlaylistDestination, error) {
		if sess.Service == domain.MusicServiceAppleMusic {
			return fakeDestination{err: errors.New("apple failed")}, nil
		}
		return fakeDestination{result: domain.PlaylistResult{
			Service:         domain.MusicServiceSpotify,
			PlaylistID:      "spotify-pl",
			PlaylistURL:     "https://open.spotify.com/playlist/spotify-pl",
			MatchedTracks:   []domain.Track{{Title: "Song", ArtistName: "Artist"}},
			UnmatchedTracks: []string{},
			SkippedArtists:  []string{},
		}}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"target_services":["spotify","apple_music"],
		"tracks":[{"title":"Song","artist_name":"Artist"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", spotifySess.ID)
	req.Header.Set("X-Apple-Music-Session-ID", appleSess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusMultiStatus, rec.Code)
	var body multiProviderCreationResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Len(t, body.Results, 2)
	assert.Equal(t, domain.PlaylistResultStatusCompleted, body.Results[0].Status)
	assert.Equal(t, domain.PlaylistResultStatusFailed, body.Results[1].Status)
	assert.NotEmpty(t, body.Results[1].Error)
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestCreateArtistPlaylistDeletesSessionOnSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/artist", CreateArtistPlaylist(func(middleware.Session) (domain.PlaylistDestination, error) {
		return fakeDestination{result: domain.PlaylistResult{
			PlaylistURL:     "https://open.spotify.com/playlist/1",
			MatchedTracks:   []domain.Track{{Title: "Song", ArtistName: "Artist"}},
			UnmatchedTracks: []string{},
			SkippedArtists:  []string{},
		}}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/artist", strings.NewReader(`{
		"artist_name":"Artist",
		"event_date":"2024-01-02",
		"tracks":[{"title":"Song","artist_name":"Artist"}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	_, ok := middleware.GetSession(sess.ID)
	assert.False(t, ok)
}

func TestCreateFestivalPlaylistDeletesSessionOnSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	t.Cleanup(func() { middleware.DeleteSession(sess.ID) })

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/festival", CreateFestivalPlaylist(func(middleware.Session) (domain.PlaylistDestination, error) {
		return fakeDestination{result: domain.PlaylistResult{
			PlaylistURL:     "https://open.spotify.com/playlist/1",
			MatchedTracks:   []domain.Track{{Title: "Song", ArtistName: "Artist"}},
			UnmatchedTracks: []string{},
			SkippedArtists:  []string{},
		}}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/festival", strings.NewReader(`{
		"event_name":"Festival",
		"event_date":"2024-01-02",
		"mode":"merged",
		"artists":[{"artist_name":"Artist","include":true,"tracks":[{"title":"Song","artist_name":"Artist"}]}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", sess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	_, ok := middleware.GetSession(sess.ID)
	assert.False(t, ok)
}

func TestCreateFestivalPlaylistBothProviders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	spotifySess := middleware.NewSession(&oauth2.Token{AccessToken: "token", Expiry: time.Now().Add(time.Hour)}, "user")
	appleSess := middleware.NewAppleMusicSession("mut")
	t.Cleanup(func() {
		middleware.DeleteSession(spotifySess.ID)
		middleware.DeleteSession(appleSess.ID)
	})

	r := gin.New()
	r.Use(middleware.SessionAuth())
	r.POST("/playlists/festival", CreateFestivalPlaylist(func(sess middleware.Session) (domain.PlaylistDestination, error) {
		return fakeDestination{result: domain.PlaylistResult{
			Service:         sess.Service,
			PlaylistID:      string(sess.Service) + "-festival",
			PlaylistURL:     "https://example.com/" + string(sess.Service),
			Status:          domain.PlaylistResultStatusCompleted,
			MatchedTracks:   []domain.Track{{Title: "Song", ArtistName: "Artist"}},
			UnmatchedTracks: []string{},
			SkippedArtists:  []string{"Skipped"},
		}}, nil
	}, nil, testLogger()))

	req := httptest.NewRequest(http.MethodPost, "/playlists/festival", strings.NewReader(`{
		"event_name":"Festival",
		"event_date":"2024-01-02",
		"mode":"merged",
		"target_services":["spotify","apple_music"],
		"artists":[{"artist_name":"Artist","include":true,"tracks":[{"title":"Song","artist_name":"Artist"}]}]
	}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Session-ID", spotifySess.ID)
	req.Header.Set("X-Apple-Music-Session-ID", appleSess.ID)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	var body multiProviderCreationResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&body))
	require.Len(t, body.Results, 2)
	assert.Equal(t, domain.MusicServiceSpotify, body.Results[0].Service)
	assert.Equal(t, domain.MusicServiceAppleMusic, body.Results[1].Service)
	assert.Equal(t, []string{"Skipped"}, body.Results[0].SkippedArtists)
}

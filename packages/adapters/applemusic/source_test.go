package applemusic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gigtape/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlaylistSourceListPlaylistsPaginates(t *testing.T) {
	mux := newMux()
	mux.handle("GET /v1/me/library/playlists", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer developer", r.Header.Get("Authorization"))
		assert.Equal(t, "user-token", r.Header.Get("Music-User-Token"))
		if r.URL.Query().Get("offset") == "2" {
			_, _ = w.Write([]byte(`{"data":[{"id":"a2","attributes":{"name":"Second","description":{"standard":"Two"}},"relationships":{"tracks":{"data":[{"attributes":{"name":"Song","artistName":"Artist"}}]}}}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"next":"/v1/me/library/playlists?offset=2","data":[{"id":"a1","attributes":{"name":"First","description":{"standard":"One"}},"relationships":{"tracks":{"data":[]}}}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	withTestBase(t, srv)

	source := NewPlaylistSource(NewClient(http.DefaultClient, "developer", "user-token", "us"))
	got, err := source.ListPlaylists(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []domain.PlaylistSummary{
		{ID: "a1", Name: "First", Description: "One", TrackCount: 0, OwnerName: "Apple Music"},
		{ID: "a2", Name: "Second", Description: "Two", TrackCount: 1, OwnerName: "Apple Music"},
	}, got)
}

func TestPlaylistSourceListPlaylistsEmpty(t *testing.T) {
	mux := newMux()
	mux.handle("GET /v1/me/library/playlists", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	withTestBase(t, srv)

	source := NewPlaylistSource(NewClient(http.DefaultClient, "developer", "user-token", "us"))
	got, err := source.ListPlaylists(context.Background())

	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestPlaylistSourceGetPlaylistPreservesMetadataAndOrder(t *testing.T) {
	mux := newMux()
	mux.handle("GET /v1/me/library/playlists/pl-1", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "tracks", r.URL.Query().Get("include"))
		_, _ = w.Write([]byte(`{"data":[{"id":"pl-1","attributes":{"name":"Source","description":{"standard":"Desc"}},"relationships":{"tracks":{"data":[{"attributes":{"name":"First","artistName":"Artist A"}},{"attributes":{"name":"","artistName":"Unavailable"}},{"attributes":{"name":"Second","artistName":"Artist B"}}]}}}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	withTestBase(t, srv)

	source := NewPlaylistSource(NewClient(http.DefaultClient, "developer", "user-token", "us"))
	got, err := source.GetPlaylist(context.Background(), "pl-1")

	require.NoError(t, err)
	assert.Equal(t, "Source", got.Name)
	assert.Equal(t, "Desc", got.Description)
	assert.Equal(t, []domain.Track{
		{Title: "First", ArtistName: "Artist A"},
		{Title: "Second", ArtistName: "Artist B"},
	}, got.Tracks)
}

func TestPlaylistSourceGetPlaylistReadFailure(t *testing.T) {
	mux := newMux()
	mux.handle("GET /v1/me/library/playlists/pl-1", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	withTestBase(t, srv)

	source := NewPlaylistSource(NewClient(http.DefaultClient, "developer", "user-token", "us"))
	_, err := source.GetPlaylist(context.Background(), "pl-1")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 401")
}

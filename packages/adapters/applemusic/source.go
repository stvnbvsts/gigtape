package applemusic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"gigtape/domain"
)

// PlaylistSource reads Apple Music library playlists for the authenticated user.
type PlaylistSource struct {
	client *Client
}

// NewPlaylistSource constructs a source reader for an authenticated Apple Music user.
func NewPlaylistSource(client *Client) *PlaylistSource {
	return &PlaylistSource{client: client}
}

// ListPlaylists returns library playlists visible to the authenticated user.
func (s *PlaylistSource) ListPlaylists(ctx context.Context) ([]domain.PlaylistSummary, error) {
	next := appleMusicAPIBase + "/v1/me/library/playlists?limit=100"
	out := []domain.PlaylistSummary{}
	for next != "" {
		page, err := s.getPlaylistPage(ctx, next)
		if err != nil {
			return nil, err
		}
		out = append(out, page.Playlists...)
		next = page.Next
	}
	return out, nil
}

// GetPlaylist returns one Apple Music library playlist with tracks in source order.
func (s *PlaylistSource) GetPlaylist(ctx context.Context, id string) (domain.Playlist, error) {
	u := fmt.Sprintf("%s/v1/me/library/playlists/%s?include=tracks", appleMusicAPIBase, url.PathEscape(id))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return domain.Playlist{}, err
	}
	s.client.setHeaders(req, true)
	resp, err := s.client.httpClient.Do(req)
	if err != nil {
		return domain.Playlist{}, fmt.Errorf("applemusic: get playlist: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return domain.Playlist{}, fmt.Errorf("applemusic: get playlist: status %d", resp.StatusCode)
	}

	var payload appleMusicPlaylistResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return domain.Playlist{}, fmt.Errorf("applemusic: get playlist: decode: %w", err)
	}
	if len(payload.Data) == 0 {
		return domain.Playlist{}, fmt.Errorf("applemusic: get playlist: missing playlist")
	}
	item := payload.Data[0]
	return domain.Playlist{
		Name:        item.Attributes.Name,
		Description: item.Attributes.Description.Standard,
		Tracks:      appleMusicTracksToDomain(item.Relationships.Tracks.Data),
	}, nil
}

type appleMusicPlaylistPage struct {
	Playlists []domain.PlaylistSummary
	Next      string
}

func (s *PlaylistSource) getPlaylistPage(ctx context.Context, pageURL string) (appleMusicPlaylistPage, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return appleMusicPlaylistPage{}, err
	}
	s.client.setHeaders(req, true)
	resp, err := s.client.httpClient.Do(req)
	if err != nil {
		return appleMusicPlaylistPage{}, fmt.Errorf("applemusic: list playlists: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return appleMusicPlaylistPage{}, fmt.Errorf("applemusic: list playlists: status %d", resp.StatusCode)
	}

	var payload appleMusicPlaylistResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return appleMusicPlaylistPage{}, fmt.Errorf("applemusic: list playlists: decode: %w", err)
	}
	playlists := make([]domain.PlaylistSummary, 0, len(payload.Data))
	for _, item := range payload.Data {
		playlists = append(playlists, domain.PlaylistSummary{
			ID:          item.ID,
			Name:        item.Attributes.Name,
			Description: item.Attributes.Description.Standard,
			TrackCount:  len(item.Relationships.Tracks.Data),
			OwnerName:   "Apple Music",
		})
	}
	next := payload.Next
	if next != "" && next[0] == '/' {
		next = appleMusicAPIBase + next
	}
	return appleMusicPlaylistPage{Playlists: playlists, Next: next}, nil
}

type appleMusicPlaylistResponse struct {
	Next string `json:"next"`
	Data []struct {
		ID         string `json:"id"`
		Attributes struct {
			Name        string `json:"name"`
			Description struct {
				Standard string `json:"standard"`
			} `json:"description"`
		} `json:"attributes"`
		Relationships struct {
			Tracks struct {
				Data []appleMusicTrackResource `json:"data"`
			} `json:"tracks"`
		} `json:"relationships"`
	} `json:"data"`
}

type appleMusicTrackResource struct {
	Attributes struct {
		Name       string `json:"name"`
		ArtistName string `json:"artistName"`
	} `json:"attributes"`
}

func appleMusicTracksToDomain(items []appleMusicTrackResource) []domain.Track {
	tracks := make([]domain.Track, 0, len(items))
	for _, item := range items {
		if item.Attributes.Name == "" {
			continue
		}
		tracks = append(tracks, domain.Track{
			Title:      item.Attributes.Name,
			ArtistName: item.Attributes.ArtistName,
		})
	}
	return tracks
}

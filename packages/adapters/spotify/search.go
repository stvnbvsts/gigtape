package spotify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"gigtape/domain"
)

// SearchTrack queries Spotify for the given track and returns the first matching
// Spotify URI. The boolean return is false when no match is found.
func SearchTrack(ctx context.Context, track domain.Track, client *http.Client) (string, bool, error) {
	q := fmt.Sprintf("track:%s artist:%s", track.Title, track.ArtistName)
	return searchTrack(ctx, track, client, q, 1)
}

func stringsTrimSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// MatchTrack finds a Spotify track using strict or relaxed matching.
func (d *PlaylistDestination) MatchTrack(ctx context.Context, track domain.Track, mode domain.MatchMode) (domain.MatchedTrack, bool, error) {
	limit := 1
	q := fmt.Sprintf("track:%s artist:%s", track.Title, track.ArtistName)
	if mode == domain.MatchModeRelaxed {
		q = stringsTrimSpace(track.Title + " " + track.ArtistName)
		limit = 2
	}
	uri, found, err := searchTrack(ctx, track, d.client, q, limit)
	if err != nil || !found {
		return domain.MatchedTrack{}, found, err
	}
	return domain.MatchedTrack{
		Track:       track,
		ProviderURI: uri,
		Service:     domain.MusicServiceSpotify,
	}, true, nil
}

func searchTrack(ctx context.Context, track domain.Track, client *http.Client, q string, limit int) (string, bool, error) {
	params := url.Values{
		"q":     {q},
		"type":  {"track"},
		"limit": {strconv.Itoa(limit)},
	}
	u := spotifyAPIBase + "/search?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", false, err
	}
	resp, err := doSearchWithBackoff(client, req)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("spotify: search track: status %d", resp.StatusCode)
	}

	var payload struct {
		Tracks struct {
			Items []struct {
				URI string `json:"uri"`
			} `json:"items"`
		} `json:"tracks"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", false, fmt.Errorf("spotify: search track: decode: %w", err)
	}
	if len(payload.Tracks.Items) == 0 || len(payload.Tracks.Items) > 1 {
		return "", false, nil
	}
	return payload.Tracks.Items[0].URI, true, nil
}

func doSearchWithBackoff(client *http.Client, req *http.Request) (*http.Response, error) {
	for attempt := 0; attempt <= 3; attempt++ {
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("spotify: search track: %w", err)
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return resp, nil
		}
		retryAfter := 1
		if s := resp.Header.Get("Retry-After"); s != "" {
			if n, err := strconv.Atoi(s); err == nil && n >= 0 {
				retryAfter = n
			}
		}
		resp.Body.Close()
		if attempt == 3 {
			return nil, fmt.Errorf("spotify: search track: rate limited after %d retries", attempt)
		}
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(time.Duration(retryAfter) * time.Second):
		}
	}
	return nil, fmt.Errorf("spotify: search track: exhausted retries")
}

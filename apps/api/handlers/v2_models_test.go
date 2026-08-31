package handlers

import (
	"testing"

	"gigtape/domain"

	"github.com/stretchr/testify/assert"
)

func TestToProviderResultJSONPreservesPartialSuccess(t *testing.T) {
	got := toProviderResultJSON(domain.ProviderPlaylistResult{
		Service: domain.MusicServiceAppleMusic,
		Result: domain.PlaylistResult{
			Service:         domain.MusicServiceAppleMusic,
			PlaylistID:      "apple-pl",
			PlaylistURL:     "https://music.apple.com/library/playlist/apple-pl",
			Status:          domain.PlaylistResultStatusPartial,
			MatchedTracks:   []domain.Track{{Title: "Creep", ArtistName: "Radiohead"}},
			UnmatchedTracks: []string{"Missing"},
			RecoveredTracks: []domain.RecoveredTrack{{
				OriginalTitle: "Recovered",
				Track:         domain.Track{Title: "Recovered", ArtistName: "Radiohead"},
				ProviderID:    "song-1",
				Service:       domain.MusicServiceAppleMusic,
				PlaylistID:    "apple-pl",
			}},
		},
	})

	assert.Equal(t, domain.MusicServiceAppleMusic, got.Service)
	assert.Equal(t, "apple-pl", got.PlaylistID)
	assert.Equal(t, domain.PlaylistResultStatusPartial, got.Status)
	assert.Equal(t, []string{"Missing"}, got.UnmatchedTracks)
	assert.Len(t, got.MatchedTracks, 1)
	assert.Len(t, got.RecoveredTracks, 1)
	assert.Empty(t, got.UnresolvedTracks)
}

func TestToTransferJobJSONPreservesItemFailures(t *testing.T) {
	got := toTransferJobJSON(domain.TransferJob{
		ID:                 "job-1",
		SourceService:      domain.MusicServiceSpotify,
		DestinationService: domain.MusicServiceAppleMusic,
		Status:             domain.TransferJobStatusRunning,
		Progress:           50,
		CreatedAt:          "2026-08-27T13:00:00Z",
		UpdatedAt:          "2026-08-27T13:00:01Z",
		Items: []domain.TransferJobItemResult{{
			SourcePlaylistID:   "src-1",
			SourcePlaylistName: "Road trip",
			Status:             domain.TransferJobItemStatusFailed,
			Progress:           100,
			Error:              "read failed",
		}},
	})

	assert.Equal(t, "job-1", got.ID)
	assert.Equal(t, domain.TransferJobStatusRunning, got.Status)
	assert.Equal(t, 50, got.Progress)
	assert.Len(t, got.Items, 1)
	assert.Equal(t, domain.TransferJobItemStatusFailed, got.Items[0].Status)
	assert.Equal(t, "read failed", got.Items[0].Error)
}

func TestToRetryPreviewJSONSeparatesRecoveredAndUnresolved(t *testing.T) {
	got := toRetryPreviewJSON(domain.RetryPreview{
		Recovered: []domain.RecoveredTrack{{
			OriginalTitle: "Weird Fishes / Arpeggi",
			Track:         domain.Track{Title: "Weird Fishes/ Arpeggi", ArtistName: "Radiohead"},
			ProviderURI:   "spotify:track:1",
			Service:       domain.MusicServiceSpotify,
			PlaylistID:    "spotify-pl",
		}},
		Unresolved: []string{"Ambiguous Song"},
	})

	assert.Len(t, got.Recovered, 1)
	assert.Equal(t, "Weird Fishes / Arpeggi", got.Recovered[0].OriginalTitle)
	assert.Equal(t, "spotify:track:1", got.Recovered[0].ProviderURI)
	assert.Equal(t, []string{"Ambiguous Song"}, got.Unresolved)
}

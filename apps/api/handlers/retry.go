package handlers

import (
	"errors"
	"net/http"

	"gigtape/api/middleware"
	"gigtape/domain"
	"gigtape/usecases"

	"github.com/gin-gonic/gin"
)

var errRequestAlreadyHandled = errors.New("request already handled")

// MatcherFactory builds a TrackMatcher scoped to the authenticated user.
type MatcherFactory func(sess middleware.Session) (domain.TrackMatcher, error)

// RetryPreview previews automatic recovered matches without appending tracks.
func RetryPreview(matcherFactory MatcherFactory) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Results []providerPlaylistResultJSON `json:"results"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || len(req.Results) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "results are required.",
			})
			return
		}
		uc := &usecases.RetryUnmatched{
			MatcherFor: func(service domain.MusicService) (domain.TrackMatcher, error) {
				sess, ok := lookupHeaderSession(c, providerSessionHeader(service), service)
				if !ok {
					return nil, errRequestAlreadyHandled
				}
				return matcherFactory(sess)
			},
		}
		preview, err := uc.PreviewResults(c.Request.Context(), playlistResultsFromJSON(req.Results))
		if err != nil {
			if errContainsHandledRequest(err) {
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "retry_failed",
				"message": "Unmatched tracks could not be retried.",
			})
			return
		}
		c.JSON(http.StatusOK, toRetryPreviewJSON(preview))
	}
}

// ConfirmRecovered appends previewed recovered tracks to their created playlists.
func ConfirmRecovered(appenderFactory AppenderFactory) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req retryConfirmRequest
		if err := c.ShouldBindJSON(&req); err != nil || len(req.Recovered) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "recovered tracks are required.",
			})
			return
		}
		uc := &usecases.RetryUnmatched{
			AppenderFor: func(service domain.MusicService) (domain.PlaylistAppender, error) {
				sess, ok := lookupHeaderSession(c, providerSessionHeader(service), service)
				if !ok {
					return nil, errRequestAlreadyHandled
				}
				return appenderFactory(sess)
			},
		}
		preview, err := uc.Confirm(c.Request.Context(), recoveredTracksFromJSON(req.Recovered))
		if err != nil {
			if errContainsHandledRequest(err) {
				return
			}
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "append_failed",
				"message": "Recovered tracks could not be added.",
			})
			return
		}
		c.JSON(http.StatusOK, toRetryPreviewJSON(preview))
	}
}

func playlistResultsFromJSON(in []providerPlaylistResultJSON) []domain.PlaylistResult {
	out := make([]domain.PlaylistResult, 0, len(in))
	for _, item := range in {
		tracks := make([]domain.Track, 0, len(item.MatchedTracks))
		for _, t := range item.MatchedTracks {
			tracks = append(tracks, domain.Track{Title: t.Title, ArtistName: t.ArtistName})
		}
		out = append(out, domain.PlaylistResult{
			Service:         item.Service,
			PlaylistID:      item.PlaylistID,
			PlaylistURL:     item.PlaylistURL,
			Status:          item.Status,
			MatchedTracks:   tracks,
			UnmatchedTracks: item.UnmatchedTracks,
			SkippedArtists:  item.SkippedArtists,
		})
	}
	return out
}

func recoveredTracksFromJSON(in []recoveredTrackJSON) []domain.RecoveredTrack {
	out := make([]domain.RecoveredTrack, 0, len(in))
	for _, item := range in {
		out = append(out, domain.RecoveredTrack{
			OriginalTitle: item.OriginalTitle,
			Track:         domain.Track{Title: item.Track.Title, ArtistName: item.Track.ArtistName},
			ProviderID:    item.ProviderID,
			ProviderURI:   item.ProviderURI,
			Service:       item.Service,
			PlaylistID:    item.PlaylistID,
		})
	}
	return out
}

func errContainsHandledRequest(err error) bool {
	return errors.Is(err, errRequestAlreadyHandled)
}

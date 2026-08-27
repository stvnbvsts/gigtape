package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"gigtape/api/middleware"
	"gigtape/domain"
	"gigtape/usecases"

	"github.com/gin-gonic/gin"
)

// FestivalDestinationFactory mirrors DestinationFactory for the festival flow.
type FestivalDestinationFactory = DestinationFactory

type festivalArtistRequest struct {
	ArtistRef  string      `json:"artist_ref"`
	ArtistName string      `json:"artist_name"`
	Include    bool        `json:"include"`
	Tracks     []trackJSON `json:"tracks"`
}

type festivalPlaylistRequest struct {
	EventName      string                  `json:"event_name"`
	EventDate      string                  `json:"event_date"`
	Mode           string                  `json:"mode"`
	Artists        []festivalArtistRequest `json:"artists"`
	TargetServices []domain.MusicService   `json:"target_services"`
}

// DestinationFactory builds a PlaylistDestination scoped to the authenticated
// user. Injected from main.go so handlers don't import spotify directly.
type DestinationFactory func(sess middleware.Session) (domain.PlaylistDestination, error)

// AppenderFactory builds a PlaylistAppender scoped to the authenticated user.
type AppenderFactory func(sess middleware.Session) (domain.PlaylistAppender, error)

type artistPlaylistRequest struct {
	ArtistRef      string                `json:"artist_ref"`
	ArtistName     string                `json:"artist_name"`
	SetlistIndex   int                   `json:"setlist_index"`
	EventDate      string                `json:"event_date"`
	Tracks         []trackJSON           `json:"tracks"`
	TargetServices []domain.MusicService `json:"target_services"`
}

type playlistResultJSON struct {
	Service          domain.MusicService         `json:"service,omitempty"`
	PlaylistID       string                      `json:"playlist_id,omitempty"`
	PlaylistURL      string                      `json:"playlist_url"`
	Status           domain.PlaylistResultStatus `json:"status,omitempty"`
	MatchedTracks    []trackJSON                 `json:"matched_tracks"`
	UnmatchedTracks  []string                    `json:"unmatched_tracks"`
	SkippedArtists   []string                    `json:"skipped_artists"`
	RecoveredTracks  []recoveredTrackJSON        `json:"recovered_tracks,omitempty"`
	UnresolvedTracks []string                    `json:"unresolved_tracks,omitempty"`
	AppendError      string                      `json:"append_error,omitempty"`
	Error            string                      `json:"error,omitempty"`
}

// CreateArtistPlaylist returns a Gin handler for POST /playlists/artist.
func CreateArtistPlaylist(factory DestinationFactory, reporter usecases.ErrorReporter, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req artistPlaylistRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "Request body is not valid JSON.",
			})
			return
		}
		if req.ArtistName == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "artist_name is required.",
			})
			return
		}

		sessVal, ok := c.Get("session")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "session_not_found",
				"message": "Session missing from request context.",
			})
			return
		}
		sess := sessVal.(middleware.Session)

		date := time.Now()
		if req.EventDate != "" {
			if parsed, err := time.Parse("2006-01-02", req.EventDate); err == nil {
				date = parsed
			}
		}

		tracks := make([]domain.Track, 0, len(req.Tracks))
		for _, t := range req.Tracks {
			tracks = append(tracks, domain.Track{Title: t.Title, ArtistName: t.ArtistName})
		}

		targetSessions, ok := resolveTargetSessions(c, sess, req.TargetServices)
		if !ok {
			return
		}
		if len(req.TargetServices) == 0 || len(targetSessions) == 1 {
			result, err := createArtistForSession(c, factory, reporter, logger, targetSessions[0], req.ArtistName, date, tracks)
			if err != nil {
				if errors.Is(err, errDestinationFactory) {
					c.JSON(http.StatusBadGateway, gin.H{
						"error":   "destination_unavailable",
						"message": destinationErrorMessage(err),
					})
					return
				}
				c.JSON(http.StatusBadGateway, gin.H{
					"error":   "upstream_error",
					"message": "Playlist creation failed. Please try again.",
				})
				return
			}
			if len(req.TargetServices) == 0 {
				middleware.DeleteSession(sess.ID)
			}
			c.JSON(http.StatusOK, toResultJSON(result))
			return
		}

		results := make([]providerPlaylistResultJSON, 0, len(targetSessions))
		status := http.StatusOK
		for _, targetSess := range targetSessions {
			result, err := createArtistForSession(c, factory, reporter, logger, targetSess, req.ArtistName, date, tracks)
			entry := toProviderResultJSON(domain.ProviderPlaylistResult{
				Service: targetSess.Service,
				Result:  result,
			})
			if err != nil {
				status = http.StatusMultiStatus
				entry.Error = "Playlist creation failed. Please try again."
				entry.Status = domain.PlaylistResultStatusFailed
			}
			results = append(results, entry)
		}
		c.JSON(status, gin.H{"results": results})
	}
}

// CreateFestivalPlaylist returns a Gin handler for POST /playlists/festival.
// Returns 200 for merged mode or all-succeeded per_artist; 207 for per_artist
// when at least one playlist succeeded and at least one failed.
func CreateFestivalPlaylist(factory DestinationFactory, reporter usecases.ErrorReporter, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req festivalPlaylistRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "Request body is not valid JSON.",
			})
			return
		}
		if req.EventName == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "event_name is required.",
			})
			return
		}
		mode := req.Mode
		if mode != usecases.ModeMerged && mode != usecases.ModePerArtist {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "mode must be 'merged' or 'per_artist'.",
			})
			return
		}

		sessVal, ok := c.Get("session")
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "session_not_found",
				"message": "Session missing from request context.",
			})
			return
		}
		sess := sessVal.(middleware.Session)

		eventDate := time.Now()
		if req.EventDate != "" {
			if parsed, err := time.Parse("2006-01-02", req.EventDate); err == nil {
				eventDate = parsed
			}
		}

		entries := make([]usecases.ArtistEntry, 0, len(req.Artists))
		for _, a := range req.Artists {
			tracks := make([]domain.Track, 0, len(a.Tracks))
			for _, t := range a.Tracks {
				tracks = append(tracks, domain.Track{Title: t.Title, ArtistName: t.ArtistName})
			}
			entries = append(entries, usecases.ArtistEntry{
				ArtistRef:  a.ArtistRef,
				ArtistName: a.ArtistName,
				Include:    a.Include,
				Tracks:     tracks,
			})
		}

		festivalReq := usecases.FestivalRequest{
			EventName: req.EventName,
			EventDate: eventDate,
			Mode:      mode,
			Artists:   entries,
		}
		targetSessions, ok := resolveTargetSessions(c, sess, req.TargetServices)
		if !ok {
			return
		}
		if len(req.TargetServices) == 0 || len(targetSessions) == 1 {
			results, err := createFestivalForSession(c, factory, reporter, logger, targetSessions[0], festivalReq)
			if err != nil {
				if errors.Is(err, errDestinationFactory) {
					c.JSON(http.StatusBadGateway, gin.H{
						"error":   "destination_unavailable",
						"message": destinationErrorMessage(err),
					})
					return
				}
				c.JSON(http.StatusBadGateway, gin.H{
					"error":   "upstream_error",
					"message": "Festival playlist creation failed. Please try again.",
				})
				return
			}

			out := make([]playlistResultJSON, 0, len(results))
			succeeded, failed := 0, 0
			for _, r := range results {
				entry := toResultJSON(r)
				if entry.PlaylistURL != "" {
					succeeded++
				} else {
					failed++
					if entry.Error == "" {
						entry.Error = "No tracks available or playlist creation failed."
					}
				}
				out = append(out, entry)
			}

			status := http.StatusOK
			if mode == usecases.ModePerArtist && succeeded > 0 && failed > 0 {
				status = http.StatusMultiStatus
			}
			if len(req.TargetServices) == 0 {
				middleware.DeleteSession(sess.ID)
			}
			c.JSON(status, gin.H{"results": out})
			return
		}

		out := make([]providerPlaylistResultJSON, 0, len(targetSessions))
		status := http.StatusOK
		for _, targetSess := range targetSessions {
			results, err := createFestivalForSession(c, factory, reporter, logger, targetSess, festivalReq)
			for _, result := range results {
				entry := toProviderResultJSON(domain.ProviderPlaylistResult{Service: targetSess.Service, Result: result})
				if err != nil {
					status = http.StatusMultiStatus
					entry.Error = "Festival playlist creation failed. Please try again."
					entry.Status = domain.PlaylistResultStatusFailed
				}
				out = append(out, entry)
			}
		}
		c.JSON(status, gin.H{"results": out})
	}
}

var ErrAppleMusicUnavailable = errors.New("apple music destination unavailable")

var errDestinationFactory = errors.New("destination factory failed")

func destinationErrorMessage(err error) string {
	if errors.Is(err, ErrAppleMusicUnavailable) {
		return "Apple Music is unavailable. Please reconnect Apple Music and try again."
	}
	return "Playlist destination is unavailable. Please reconnect your account."
}

func toResultJSON(r domain.PlaylistResult) playlistResultJSON {
	matched := make([]trackJSON, 0, len(r.MatchedTracks))
	for _, t := range r.MatchedTracks {
		matched = append(matched, trackJSON{Title: t.Title, ArtistName: t.ArtistName})
	}
	unmatched := r.UnmatchedTracks
	if unmatched == nil {
		unmatched = []string{}
	}
	skipped := r.SkippedArtists
	if skipped == nil {
		skipped = []string{}
	}
	return playlistResultJSON{
		Service:          r.Service,
		PlaylistID:       r.PlaylistID,
		PlaylistURL:      r.PlaylistURL,
		Status:           r.Status,
		MatchedTracks:    matched,
		UnmatchedTracks:  unmatched,
		SkippedArtists:   skipped,
		RecoveredTracks:  toRecoveredTracksJSON(r.RecoveredTracks),
		UnresolvedTracks: r.UnresolvedTracks,
		AppendError:      r.AppendError,
	}
}

func createArtistForSession(
	c *gin.Context,
	factory DestinationFactory,
	reporter usecases.ErrorReporter,
	logger *slog.Logger,
	sess middleware.Session,
	artistName string,
	date time.Time,
	tracks []domain.Track,
) (domain.PlaylistResult, error) {
	dest, err := factory(sess)
	if err != nil {
		return domain.PlaylistResult{Service: sess.Service, Status: domain.PlaylistResultStatusFailed}, fmt.Errorf("%w: %w", errDestinationFactory, err)
	}
	uc := &usecases.CreatePlaylistFromArtist{
		Destination: dest,
		Reporter:    reporter,
		Logger:      logger.With(slog.String("session_id", sess.ID), slog.String("service", string(sess.Service))),
	}
	result, err := uc.Execute(c.Request.Context(), artistName, date, tracks)
	if result.Service == "" {
		result.Service = sess.Service
	}
	return result, err
}

func createFestivalForSession(
	c *gin.Context,
	factory DestinationFactory,
	reporter usecases.ErrorReporter,
	logger *slog.Logger,
	sess middleware.Session,
	req usecases.FestivalRequest,
) ([]domain.PlaylistResult, error) {
	dest, err := factory(sess)
	if err != nil {
		return []domain.PlaylistResult{{
			Service: sess.Service,
			Status:  domain.PlaylistResultStatusFailed,
		}}, fmt.Errorf("%w: %w", errDestinationFactory, err)
	}
	uc := &usecases.CreatePlaylistFromFestival{
		Destination: dest,
		Reporter:    reporter,
		Logger:      logger.With(slog.String("session_id", sess.ID), slog.String("service", string(sess.Service))),
	}
	results, err := uc.Execute(c.Request.Context(), req)
	for i := range results {
		if results[i].Service == "" {
			results[i].Service = sess.Service
		}
	}
	return results, err
}

func resolveTargetSessions(c *gin.Context, current middleware.Session, targets []domain.MusicService) ([]middleware.Session, bool) {
	if len(targets) == 0 {
		return []middleware.Session{current}, true
	}
	out := make([]middleware.Session, 0, len(targets))
	seen := map[domain.MusicService]bool{}
	for _, service := range targets {
		if seen[service] {
			continue
		}
		seen[service] = true
		if current.Service == service {
			out = append(out, current)
			continue
		}
		header := providerSessionHeader(service)
		sess, ok := lookupHeaderSession(c, header, service)
		if !ok {
			return nil, false
		}
		out = append(out, sess)
	}
	return out, true
}

func providerSessionHeader(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "X-Apple-Music-Session-ID"
	}
	return "X-Spotify-Session-ID"
}

func toRecoveredTracksJSON(tracks []domain.RecoveredTrack) []recoveredTrackJSON {
	if tracks == nil {
		return []recoveredTrackJSON{}
	}
	out := make([]recoveredTrackJSON, 0, len(tracks))
	for _, t := range tracks {
		out = append(out, toRecoveredTrackJSON(t))
	}
	return out
}

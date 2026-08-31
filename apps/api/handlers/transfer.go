package handlers

import (
	"errors"
	"log/slog"
	"net/http"

	"gigtape/api/middleware"
	"gigtape/domain"
	"gigtape/usecases"

	"github.com/gin-gonic/gin"
)

// SourceFactory builds a PlaylistSource scoped to the authenticated user.
type SourceFactory func(sess middleware.Session) (domain.PlaylistSource, error)

type playlistSummaryJSON struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	TrackCount  int    `json:"track_count"`
	OwnerName   string `json:"owner_name"`
}

type sourcePlaylistJSON struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Tracks      []trackJSON `json:"tracks"`
}

type transferRequest struct {
	PlaylistID string `json:"playlist_id"`
}

var defaultTransferJobs = usecases.NewTransferJobStore()

// ListSpotifyPlaylists returns the authenticated user's Spotify playlists.
func ListSpotifyPlaylists(factory SourceFactory, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sess, ok := currentSession(c)
		if !ok {
			return
		}
		if sess.Service != domain.MusicServiceSpotify {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "spotify_session_required",
				"message": "Please connect Spotify before listing source playlists.",
			})
			return
		}
		source, err := factory(sess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": "Spotify playlists are unavailable. Please reconnect Spotify.",
			})
			return
		}
		playlists, err := source.ListPlaylists(c.Request.Context())
		if err != nil {
			logger.Error("transfer: list spotify playlists failed",
				slog.String("session_id", sess.ID),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "upstream_error",
				"message": "Spotify playlists could not be loaded.",
			})
			return
		}
		out := make([]playlistSummaryJSON, 0, len(playlists))
		for _, p := range playlists {
			out = append(out, playlistSummaryJSON{
				ID:          p.ID,
				Name:        p.Name,
				Description: p.Description,
				TrackCount:  p.TrackCount,
				OwnerName:   p.OwnerName,
			})
		}
		c.JSON(http.StatusOK, gin.H{"playlists": out})
	}
}

// GetSpotifyPlaylist returns metadata and ordered tracks for one Spotify playlist.
func GetSpotifyPlaylist(factory SourceFactory, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		sess, ok := currentSession(c)
		if !ok {
			return
		}
		if sess.Service != domain.MusicServiceSpotify {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "spotify_session_required",
				"message": "Please connect Spotify before previewing a source playlist.",
			})
			return
		}
		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "playlist id is required.",
			})
			return
		}
		source, err := factory(sess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": "Spotify playlist preview is unavailable. Please reconnect Spotify.",
			})
			return
		}
		playlist, err := source.GetPlaylist(c.Request.Context(), id)
		if err != nil {
			logger.Error("transfer: get spotify playlist failed",
				slog.String("session_id", sess.ID),
				slog.String("playlist_id", id),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "upstream_error",
				"message": "Spotify playlist could not be loaded.",
			})
			return
		}
		c.JSON(http.StatusOK, sourcePlaylistJSON{
			Name:        playlist.Name,
			Description: playlist.Description,
			Tracks:      tracksToJSON(playlist.Tracks),
		})
	}
}

// ListProviderPlaylists returns source playlists for the selected provider.
func ListProviderPlaylists(factory SourceFactory, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		service, ok := serviceFromParam(c)
		if !ok {
			return
		}
		sess, ok := currentSession(c)
		if !ok {
			return
		}
		if sess.Service != service {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "wrong_session_service",
				"message": sourceConnectionMessage(service),
			})
			return
		}
		source, err := factory(sess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": sourceUnavailableMessage(service),
			})
			return
		}
		playlists, err := source.ListPlaylists(c.Request.Context())
		if err != nil {
			logger.Error("transfer: list playlists failed",
				slog.String("service", string(service)),
				slog.String("session_id", sess.ID),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "upstream_error",
				"message": sourceLoadMessage(service),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"playlists": playlistSummariesToJSON(playlists)})
	}
}

// GetProviderPlaylist returns metadata and tracks for one source provider playlist.
func GetProviderPlaylist(factory SourceFactory, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		service, ok := serviceFromParam(c)
		if !ok {
			return
		}
		sess, ok := currentSession(c)
		if !ok {
			return
		}
		if sess.Service != service {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "wrong_session_service",
				"message": sourceConnectionMessage(service),
			})
			return
		}
		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "playlist id is required.",
			})
			return
		}
		source, err := factory(sess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": sourceUnavailableMessage(service),
			})
			return
		}
		playlist, err := source.GetPlaylist(c.Request.Context(), id)
		if err != nil {
			logger.Error("transfer: get playlist failed",
				slog.String("service", string(service)),
				slog.String("session_id", sess.ID),
				slog.String("playlist_id", id),
				slog.String("error", err.Error()),
			)
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "upstream_error",
				"message": playlistLoadMessage(service),
			})
			return
		}
		c.JSON(http.StatusOK, sourcePlaylistJSON{
			Name:        playlist.Name,
			Description: playlist.Description,
			Tracks:      tracksToJSON(playlist.Tracks),
		})
	}
}

// StartTransferJob starts a bidirectional transfer job for one or more playlists.
func StartTransferJob(
	sourceFactory SourceFactory,
	destFactory DestinationFactory,
	reporter usecases.ErrorReporter,
	logger *slog.Logger,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req transferJobRequest
		if err := c.ShouldBindJSON(&req); err != nil || len(req.PlaylistIDs) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "source_service, destination_service, and playlist_ids are required.",
			})
			return
		}
		if req.SourceService == req.DestinationService {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "source_service and destination_service must be different.",
			})
			return
		}
		sourceSess, ok := lookupHeaderSession(c, providerSessionHeader(req.SourceService), req.SourceService)
		if !ok {
			return
		}
		destSess, ok := lookupHeaderSession(c, providerSessionHeader(req.DestinationService), req.DestinationService)
		if !ok {
			return
		}
		source, err := sourceFactory(sourceSess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": sourceUnavailableMessage(req.SourceService),
			})
			return
		}
		dest, err := destFactory(destSess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "destination_unavailable",
				"message": destinationErrorMessage(err),
			})
			return
		}
		job := defaultTransferJobs.Create(req.SourceService, req.DestinationService, req.PlaylistIDs)
		runner := &usecases.TransferJobRunner{
			Store:       defaultTransferJobs,
			Source:      source,
			Destination: dest,
			Reporter:    reporter,
		}
		job, err = runner.ExecuteJob(c.Request.Context(), job.ID)
		if err != nil {
			logger.Error("transfer: job failed",
				slog.String("job_id", job.ID),
				slog.String("error", err.Error()),
			)
		}
		c.JSON(http.StatusAccepted, toTransferJobJSON(job))
	}
}

// GetTransferJob returns transfer job progress and per-item results.
func GetTransferJob() gin.HandlerFunc {
	return func(c *gin.Context) {
		job, ok := defaultTransferJobs.Get(c.Param("id"))
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "job_not_found",
				"message": "Transfer job was not found.",
			})
			return
		}
		c.JSON(http.StatusOK, toTransferJobJSON(job))
	}
}

// TransferSpotifyToAppleMusic copies one Spotify playlist into Apple Music.
func TransferSpotifyToAppleMusic(
	sourceFactory SourceFactory,
	destFactory DestinationFactory,
	reporter usecases.ErrorReporter,
	logger *slog.Logger,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req transferRequest
		if err := c.ShouldBindJSON(&req); err != nil || req.PlaylistID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "invalid_request",
				"message": "playlist_id is required.",
			})
			return
		}

		spotifySess, ok := lookupHeaderSession(c, "X-Spotify-Session-ID", domain.MusicServiceSpotify)
		if !ok {
			return
		}
		appleSess, ok := lookupHeaderSession(c, "X-Apple-Music-Session-ID", domain.MusicServiceAppleMusic)
		if !ok {
			return
		}

		source, err := sourceFactory(spotifySess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "source_unavailable",
				"message": "Spotify playlists are unavailable. Please reconnect Spotify.",
			})
			return
		}
		dest, err := destFactory(appleSess)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "destination_unavailable",
				"message": destinationErrorMessage(err),
			})
			return
		}

		uc := &usecases.TransferPlaylist{
			Source:      source,
			Destination: dest,
			Reporter:    reporter,
			Logger: logger.With(
				slog.String("spotify_session_id", spotifySess.ID),
				slog.String("apple_music_session_id", appleSess.ID),
			),
		}
		result, err := uc.Execute(c.Request.Context(), req.PlaylistID)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{
				"error":   "upstream_error",
				"message": transferErrorMessage(err),
			})
			return
		}
		c.JSON(http.StatusOK, toResultJSON(result))
	}
}

func currentSession(c *gin.Context) (middleware.Session, bool) {
	sessVal, ok := c.Get("session")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "session_not_found",
			"message": "Session missing from request context.",
		})
		return middleware.Session{}, false
	}
	return sessVal.(middleware.Session), true
}

func tracksToJSON(tracks []domain.Track) []trackJSON {
	out := make([]trackJSON, 0, len(tracks))
	for _, t := range tracks {
		out = append(out, trackJSON{Title: t.Title, ArtistName: t.ArtistName})
	}
	return out
}

func playlistSummariesToJSON(playlists []domain.PlaylistSummary) []playlistSummaryJSON {
	out := make([]playlistSummaryJSON, 0, len(playlists))
	for _, p := range playlists {
		out = append(out, playlistSummaryJSON{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			TrackCount:  p.TrackCount,
			OwnerName:   p.OwnerName,
		})
	}
	return out
}

func lookupHeaderSession(c *gin.Context, header string, service domain.MusicService) (middleware.Session, bool) {
	id := c.GetHeader(header)
	if id == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "session_not_found",
			"message": missingTransferSessionMessage(service),
		})
		return middleware.Session{}, false
	}
	sess, result := middleware.LookupSession(id)
	switch result {
	case middleware.SessionFound:
		if sess.Service != service {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "wrong_session_service",
				"message": missingTransferSessionMessage(service),
			})
			return middleware.Session{}, false
		}
		return sess, true
	case middleware.SessionExpired:
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "session_expired",
			"message": missingTransferSessionMessage(service),
		})
	default:
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   "session_not_found",
			"message": missingTransferSessionMessage(service),
		})
	}
	return middleware.Session{}, false
}

func missingTransferSessionMessage(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "Please connect Apple Music before starting the copy."
	}
	return "Please connect Spotify before listing source playlists."
}

func serviceFromParam(c *gin.Context) (domain.MusicService, bool) {
	switch c.Param("service") {
	case string(domain.MusicServiceSpotify):
		return domain.MusicServiceSpotify, true
	case string(domain.MusicServiceAppleMusic):
		return domain.MusicServiceAppleMusic, true
	default:
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid_service",
			"message": "service must be spotify or apple_music.",
		})
		return "", false
	}
}

func sourceConnectionMessage(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "Please connect Apple Music before listing source playlists."
	}
	return "Please connect Spotify before listing source playlists."
}

func sourceUnavailableMessage(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "Apple Music playlists are unavailable. Please reconnect Apple Music."
	}
	return "Spotify playlists are unavailable. Please reconnect Spotify."
}

func sourceLoadMessage(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "Apple Music playlists could not be loaded."
	}
	return "Spotify playlists could not be loaded."
}

func playlistLoadMessage(service domain.MusicService) string {
	if service == domain.MusicServiceAppleMusic {
		return "Apple Music playlist could not be loaded."
	}
	return "Spotify playlist could not be loaded."
}

func transferErrorMessage(err error) string {
	if errors.Is(err, ErrAppleMusicUnavailable) {
		return destinationErrorMessage(err)
	}
	return "Playlist transfer failed. Please try again."
}

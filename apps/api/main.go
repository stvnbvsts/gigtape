package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"gigtape/adapters/applemusic"
	"gigtape/adapters/setlistfm"
	"gigtape/adapters/spotify"
	"gigtape/api/handlers"
	"gigtape/api/middleware"
	"gigtape/api/observability"
	"gigtape/domain"
	"gigtape/usecases"

	"github.com/gin-gonic/gin"
)

func main() {
	flush, err := observability.InitSentry(
		os.Getenv("SENTRY_DSN"),
		firstNonEmpty(os.Getenv("SENTRY_ENVIRONMENT"), "development"),
		firstNonEmpty(os.Getenv("SENTRY_RELEASE"), "gigtape@dev"),
	)
	if err != nil {
		log.Printf("sentry init failed: %v (continuing without)", err)
	}
	defer flush()

	reporter := observability.SentryReporter{}
	logger := newLogger()

	router := gin.New()
	router.Use(middleware.Logger())

	sfm := setlistfm.NewClient(os.Getenv("SETLISTFM_API_KEY"))
	setlistProvider := setlistfm.NewSetlistProvider(sfm)
	eventProvider := setlistfm.NewEventProvider(sfm)

	previewUC := &usecases.PreviewSetlist{
		Provider: setlistProvider,
		Reporter: reporter,
		Logger:   logger,
	}

	destFactory := func(sess middleware.Session) (domain.PlaylistDestination, error) {
		switch sess.Service {
		case domain.MusicServiceAppleMusic:
			token, err := applemusic.DeveloperToken(time.Now(), applemusic.TokenConfig{
				TeamID:     os.Getenv("APPLE_MUSIC_TEAM_ID"),
				KeyID:      os.Getenv("APPLE_MUSIC_KEY_ID"),
				PrivateKey: appleMusicPrivateKey(),
				TTL:        appleMusicTokenTTL(),
			})
			if err != nil {
				return nil, fmt.Errorf("%w: %v", handlers.ErrAppleMusicUnavailable, err)
			}
			client := applemusic.NewClient(nil, token, sess.AppleMusicUserToken, appleMusicStorefront())
			return applemusic.NewPlaylistDestination(client), nil
		default:
			clientID := os.Getenv("SPOTIFY_CLIENT_ID")
			httpClient := spotify.NewClient(context.Background(), sess.Token, clientID)
			return spotify.NewPlaylistDestination(httpClient, sess.UserID), nil
		}
	}
	appenderFactory := func(sess middleware.Session) (domain.PlaylistAppender, error) {
		dest, err := destFactory(sess)
		if err != nil {
			return nil, err
		}
		appender, ok := dest.(domain.PlaylistAppender)
		if !ok {
			return nil, fmt.Errorf("playlist append requires provider append support")
		}
		return appender, nil
	}
	matcherFactory := func(sess middleware.Session) (domain.TrackMatcher, error) {
		dest, err := destFactory(sess)
		if err != nil {
			return nil, err
		}
		matcher, ok := dest.(domain.TrackMatcher)
		if !ok {
			return nil, fmt.Errorf("track retry requires provider matcher support")
		}
		return matcher, nil
	}
	sourceFactory := func(sess middleware.Session) (domain.PlaylistSource, error) {
		switch sess.Service {
		case domain.MusicServiceAppleMusic:
			token, err := applemusic.DeveloperToken(time.Now(), applemusic.TokenConfig{
				TeamID:     os.Getenv("APPLE_MUSIC_TEAM_ID"),
				KeyID:      os.Getenv("APPLE_MUSIC_KEY_ID"),
				PrivateKey: appleMusicPrivateKey(),
				TTL:        appleMusicTokenTTL(),
			})
			if err != nil {
				return nil, fmt.Errorf("%w: %v", handlers.ErrAppleMusicUnavailable, err)
			}
			client := applemusic.NewClient(nil, token, sess.AppleMusicUserToken, appleMusicStorefront())
			return applemusic.NewPlaylistSource(client), nil
		case domain.MusicServiceSpotify:
			clientID := os.Getenv("SPOTIFY_CLIENT_ID")
			httpClient := spotify.NewClient(context.Background(), sess.Token, clientID)
			return spotify.NewPlaylistSource(httpClient, sess.UserID), nil
		default:
			return nil, fmt.Errorf("unsupported source provider %q", sess.Service)
		}
	}

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"service": "gigtape-api", "status": "ok"})
	})

	setupAuthRoutes(router)
	setupProtectedRoutes(router, previewUC, eventProvider, destFactory, appenderFactory, matcherFactory, sourceFactory, reporter, logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server: %v", err)
	}
}

func setupAuthRoutes(r *gin.Engine) {
	auth := r.Group("/auth")
	auth.GET("/login", handlers.AuthLogin)
	auth.GET("/callback", handlers.AuthCallback)
	auth.GET("/apple-music/developer-token", handlers.AppleMusicDeveloperToken)
	auth.POST("/apple-music/session", handlers.AppleMusicSession)
}

func setupProtectedRoutes(
	r *gin.Engine,
	preview *usecases.PreviewSetlist,
	eventProvider domain.EventProvider,
	destFactory handlers.DestinationFactory,
	appenderFactory handlers.AppenderFactory,
	matcherFactory handlers.MatcherFactory,
	sourceFactory handlers.SourceFactory,
	reporter usecases.ErrorReporter,
	logger *slog.Logger,
) {
	protected := r.Group("/")
	protected.Use(middleware.SessionAuth())
	protected.Use(middleware.RateLimit())

	protected.GET("/artists/search", handlers.SearchArtists(preview))
	protected.GET("/setlists", handlers.GetSetlists(preview))
	protected.POST("/playlists/artist", handlers.CreateArtistPlaylist(destFactory, reporter, logger))

	protected.GET("/events/search", handlers.SearchEvents(eventProvider))
	protected.POST("/playlists/festival", handlers.CreateFestivalPlaylist(destFactory, reporter, logger))
	protected.GET("/transfer/spotify/playlists", handlers.ListSpotifyPlaylists(sourceFactory, logger))
	protected.GET("/transfer/spotify/playlists/:id", handlers.GetSpotifyPlaylist(sourceFactory, logger))
	protected.GET("/transfer/source/:service/playlists", handlers.ListProviderPlaylists(sourceFactory, logger))
	protected.GET("/transfer/source/:service/playlists/:id", handlers.GetProviderPlaylist(sourceFactory, logger))

	transfer := r.Group("/transfer")
	transfer.Use(middleware.RateLimit())
	transfer.POST("/spotify-to-apple-music", handlers.TransferSpotifyToAppleMusic(sourceFactory, destFactory, reporter, logger))
	transfer.POST("/jobs", handlers.StartTransferJob(sourceFactory, destFactory, reporter, logger))
	transfer.GET("/jobs/:id", handlers.GetTransferJob())
	transfer.POST("/retry/preview", handlers.RetryPreview(matcherFactory))
	transfer.POST("/retry/confirm", handlers.ConfirmRecovered(appenderFactory))
}

func newLogger() *slog.Logger {
	var h slog.Handler
	if os.Getenv("LOG_FORMAT") == "json" {
		h = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		h = slog.NewTextHandler(os.Stdout, nil)
	}
	return slog.New(h)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func normalizePrivateKey(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.Trim(raw, `"'`)
	raw = strings.ReplaceAll(raw, `\r\n`, "\n")
	raw = strings.ReplaceAll(raw, `\n`, "\n")
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	return strings.TrimSpace(raw)
}

func appleMusicPrivateKey() string {
	if path := os.Getenv("APPLE_MUSIC_PRIVATE_KEY_FILE"); path != "" {
		b, err := os.ReadFile(path)
		if err == nil {
			return normalizePrivateKey(string(b))
		}
		log.Printf("apple music config: could not read APPLE_MUSIC_PRIVATE_KEY_FILE: %v", err)
	}
	return normalizePrivateKey(os.Getenv("APPLE_MUSIC_PRIVATE_KEY"))
}

func appleMusicStorefront() string {
	if v := os.Getenv("APPLE_MUSIC_STOREFRONT"); v != "" {
		return v
	}
	return "us"
}

func appleMusicTokenTTL() time.Duration {
	minutes, err := strconv.Atoi(os.Getenv("APPLE_MUSIC_TOKEN_TTL_MINUTES"))
	if err != nil || minutes <= 0 {
		return 30 * time.Minute
	}
	return time.Duration(minutes) * time.Minute
}

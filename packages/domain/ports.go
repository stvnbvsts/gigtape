package domain

import "context"

// SetlistProvider fetches setlist data from a setlist data source (e.g. setlist.fm).
type SetlistProvider interface {
	// SearchArtists returns candidate artists for the disambiguation confirmation step.
	// Returns an empty slice — not an error — when no artists match.
	SearchArtists(ctx context.Context, name string) ([]Artist, error)

	// GetSetlists returns recent setlists for the given artist, most recent first.
	// Returns an empty slice — not an error — when no setlists exist.
	GetSetlists(ctx context.Context, artist Artist) ([]Setlist, error)
}

// EventProvider fetches festival and event lineups.
type EventProvider interface {
	// SearchEvents returns events matching the given name.
	// Returns an empty slice — not an error — when no events match.
	SearchEvents(ctx context.Context, name string) ([]Event, error)
}

// PlaylistDestination creates playlists in a music service (e.g. Spotify).
type PlaylistDestination interface {
	// CreatePlaylist creates the playlist and returns a structured result.
	// Returns a non-nil PlaylistResult even on partial failure.
	// Returns an error only for unrecoverable failures (auth failure, service unavailable).
	CreatePlaylist(ctx context.Context, playlist Playlist) (PlaylistResult, error)
}

// PlaylistAppender adds already-resolved tracks to an existing playlist.
type PlaylistAppender interface {
	AppendTracks(ctx context.Context, playlistID string, tracks []RecoveredTrack) error
}

// TrackMatcher finds provider tracks for retry flows.
type TrackMatcher interface {
	MatchTrack(ctx context.Context, track Track, mode MatchMode) (MatchedTrack, bool, error)
}

// MatchMode controls how strict track matching should be.
type MatchMode string

const (
	MatchModeStrict  MatchMode = "strict"
	MatchModeRelaxed MatchMode = "relaxed"
)

// MatchedTrack is a provider-specific match for a domain track.
type MatchedTrack struct {
	Track       Track
	ProviderID  string
	ProviderURI string
	Service     MusicService
}

// PlaylistSource reads playlists from a music service for copy-only transfer flows.
type PlaylistSource interface {
	// ListPlaylists returns playlists selectable by the authenticated user.
	// Returns an empty slice — not an error — when no playlists are selectable.
	ListPlaylists(ctx context.Context) ([]PlaylistSummary, error)

	// GetPlaylist returns playlist metadata and tracks in source order.
	GetPlaylist(ctx context.Context, id string) (Playlist, error)
}

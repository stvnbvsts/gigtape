package domain

// PlaylistResult is the structured outcome of a playlist creation operation.
// It is always returned non-nil by use cases — never replaced with a plain error.
// A result with a non-empty PlaylistURL and non-empty UnmatchedTracks is a valid
// partial success: the playlist was created, some tracks were not found.
type PlaylistResult struct {
	Service          MusicService         // music service that created the playlist
	PlaylistID       string               // provider-specific playlist identifier
	PlaylistURL      string               // direct link to the created playlist
	Status           PlaylistResultStatus // completed, partial, or failed
	MatchedTracks    []Track              // tracks successfully found and added
	UnmatchedTracks  []string             // track titles not found in the music service
	SkippedArtists   []string             // artists with no setlist and no manual tracks, or deselected
	RecoveredTracks  []RecoveredTrack     // tracks appended after an unmatched retry confirmation
	UnresolvedTracks []string             // tracks still unresolved after a retry
	AppendError      string               // append failure message for recovered tracks
}

// PlaylistResultStatus identifies the outcome of a provider playlist operation.
type PlaylistResultStatus string

const (
	PlaylistResultStatusCompleted PlaylistResultStatus = "completed"
	PlaylistResultStatusPartial   PlaylistResultStatus = "partial"
	PlaylistResultStatusFailed    PlaylistResultStatus = "failed"
)

// RecoveredTrack maps an originally unmatched title to a recovered provider track.
type RecoveredTrack struct {
	OriginalTitle string
	Track         Track
	ProviderID    string
	ProviderURI   string
	Service       MusicService
	PlaylistID    string
}

// ProviderPlaylistResult is one provider's outcome in a multi-destination flow.
type ProviderPlaylistResult struct {
	Service MusicService
	Result  PlaylistResult
	Error   string
}

// MultiProviderPlaylistResult contains every attempted provider result.
type MultiProviderPlaylistResult struct {
	Results []ProviderPlaylistResult
}

// TransferJobStatus identifies the lifecycle state of a transfer job.
type TransferJobStatus string

const (
	TransferJobStatusQueued    TransferJobStatus = "queued"
	TransferJobStatusRunning   TransferJobStatus = "running"
	TransferJobStatusCompleted TransferJobStatus = "completed"
	TransferJobStatusFailed    TransferJobStatus = "failed"
)

// TransferJobItemStatus identifies the lifecycle state of one playlist item.
type TransferJobItemStatus string

const (
	TransferJobItemStatusQueued    TransferJobItemStatus = "queued"
	TransferJobItemStatusRunning   TransferJobItemStatus = "running"
	TransferJobItemStatusCompleted TransferJobItemStatus = "completed"
	TransferJobItemStatusFailed    TransferJobItemStatus = "failed"
)

// TransferJobItemResult is the status/result for one playlist in a transfer job.
type TransferJobItemResult struct {
	SourcePlaylistID   string
	SourcePlaylistName string
	Status             TransferJobItemStatus
	Progress           int
	Result             PlaylistResult
	Error              string
}

// TransferJob describes a short-lived playlist transfer job.
type TransferJob struct {
	ID                 string
	SourceService      MusicService
	DestinationService MusicService
	Status             TransferJobStatus
	Progress           int
	Items              []TransferJobItemResult
	CreatedAt          string
	UpdatedAt          string
}

// RetryPreview contains auto-recovered and still-unresolved unmatched tracks.
type RetryPreview struct {
	Recovered  []RecoveredTrack
	Unresolved []string
}

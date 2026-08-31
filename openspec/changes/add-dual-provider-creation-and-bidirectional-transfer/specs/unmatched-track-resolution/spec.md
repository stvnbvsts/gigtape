## Purpose

Allows users to automatically retry unmatched songs with broader matching rules and confirm recovered matches before Gigtape adds them to already-created playlists.

## ADDED Requirements

### Requirement: Retry unmatched tracks automatically
The system SHALL let users retry unmatched tracks from completed playlist creation or transfer results using wider automatic matching criteria.

#### Scenario: Retry requested for created playlist results
- **WHEN** a completed playlist creation result contains unmatched tracks
- **THEN** the user can request an automatic retry for those unmatched tracks

#### Scenario: Retry requested for transfer job results
- **WHEN** a completed transfer job contains playlist items with unmatched tracks
- **THEN** the user can request an automatic retry for the unmatched tracks in those playlist items

#### Scenario: Wider matching recovers tracks
- **WHEN** the retry finds unambiguous matches using broader matching criteria
- **THEN** the system returns those recovered matches for user review before changing any playlist

#### Scenario: Retry leaves unresolved tracks
- **WHEN** the retry cannot find an unambiguous match for some tracks
- **THEN** the system keeps those tracks unresolved and reports them separately from recovered matches

### Requirement: Preview recovered matches before append
The system SHALL show automatically recovered matches and require user confirmation before adding them to any created playlist.

#### Scenario: Recovered matches previewed
- **WHEN** automatic retry recovers one or more matches
- **THEN** the user sees the original unmatched track, recovered track metadata, target provider, and target playlist before confirming

#### Scenario: User cancels recovered matches
- **WHEN** the user declines or leaves the recovered match preview
- **THEN** the system does not add recovered tracks to the created playlists

#### Scenario: User confirms recovered matches
- **WHEN** the user confirms recovered matches
- **THEN** the system adds the recovered tracks to their corresponding created playlists and updates the result counts

### Requirement: Preserve created playlist context for retry
The system SHALL retain enough result context to append recovered matches to the correct created playlists during the user's active web session.

#### Scenario: Retry targets correct provider playlist
- **WHEN** recovered matches are confirmed for results that include multiple providers
- **THEN** each recovered track is added only to the created playlist for its corresponding provider

#### Scenario: Retry targets correct transfer item
- **WHEN** recovered matches are confirmed for a multi-playlist transfer job
- **THEN** each recovered track is added only to the created destination playlist for its corresponding source playlist item

#### Scenario: Created playlist unavailable
- **WHEN** a recovered match targets a playlist that was not created or can no longer be updated
- **THEN** the system reports the append failure without changing unrelated playlists

### Requirement: Manual match picking is excluded
The system SHALL NOT require or provide manual candidate selection for unmatched tracks in this change.

#### Scenario: Multiple possible matches
- **WHEN** retry finds multiple plausible matches for an unmatched track
- **THEN** the system leaves the track unresolved instead of asking the user to choose manually

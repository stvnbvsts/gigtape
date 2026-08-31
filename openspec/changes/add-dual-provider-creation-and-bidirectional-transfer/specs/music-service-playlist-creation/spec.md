## MODIFIED Requirements

### Requirement: User chooses a playlist service
The system SHALL let web users connect Spotify and Apple Music independently, keep both service sessions available at the same time, and choose the destination service set for each playlist creation flow.

#### Scenario: Start Spotify session
- **WHEN** the user connects Spotify and completes authentication
- **THEN** the system stores a Spotify-backed web session for subsequent protected Spotify actions

#### Scenario: Start Apple Music session
- **WHEN** the user connects Apple Music and completes authorization in the web app
- **THEN** the system stores an Apple Music-backed web session for subsequent protected Apple Music actions

#### Scenario: Both service sessions are available
- **WHEN** the user has connected both Spotify and Apple Music
- **THEN** protected web flows can use either service session without replacing the other session

#### Scenario: Session service is visible to protected flows
- **WHEN** a protected web request is made with a valid provider session
- **THEN** the system can determine which music service the session targets

#### Scenario: Destination service set is visible to protected flows
- **WHEN** a protected playlist creation request is made
- **THEN** the system can determine which one or two music services the request targets

### Requirement: Create artist playlist in selected service
The system SHALL create a private artist setlist playlist in the user's primary music service and, when the user opts in, also create the same playlist in the other connected music service.

#### Scenario: Spotify artist playlist
- **WHEN** an authenticated Spotify web session submits an artist playlist creation request targeting Spotify
- **THEN** the system creates the playlist in Spotify and returns a Spotify playlist URL

#### Scenario: Apple Music artist playlist
- **WHEN** an authenticated Apple Music web session submits an artist playlist creation request targeting Apple Music
- **THEN** the system creates the playlist in Apple Music and returns an Apple Music playlist URL

#### Scenario: Artist playlist created in both services
- **WHEN** the user opts in to also create the artist playlist in the other connected music service
- **THEN** the system attempts playlist creation in both Spotify and Apple Music and returns a separate result for each provider

#### Scenario: Artist playlist unmatched tracks
- **WHEN** one or more requested tracks cannot be matched in a targeted music service
- **THEN** the response lists those unmatched tracks for that service without hiding the successfully created playlist

#### Scenario: Artist playlist unmatched tracks by service
- **WHEN** one or more requested tracks cannot be matched in a targeted music service
- **THEN** the response lists unmatched tracks for that service without hiding successfully created playlists for any targeted service

#### Scenario: Missing opt-in service connection
- **WHEN** the user opts in to create the artist playlist in both services but one service is not connected
- **THEN** the system prompts the user to connect the missing service before starting creation

### Requirement: Create festival playlists in selected service
The system SHALL create festival playlists in the user's primary music service and, when the user opts in, also create the same festival playlist set in the other connected music service while preserving the existing merged and per-artist modes.

#### Scenario: Merged festival playlist
- **WHEN** an authenticated web session submits a merged festival playlist request targeting one or both services
- **THEN** the system creates one playlist in each targeted music service using the included artists' edited tracks

#### Scenario: Per-artist festival playlists
- **WHEN** an authenticated web session submits a per-artist festival playlist request targeting one or both services
- **THEN** the system creates one playlist per included artist in each targeted music service

#### Scenario: Festival skipped and unmatched reporting
- **WHEN** festival artists are skipped or tracks cannot be matched in a targeted music service
- **THEN** the response reports skipped artists and unmatched tracks per service for user review

#### Scenario: Festival playlist created in both services
- **WHEN** the user opts in to also create the festival playlist set in the other connected music service
- **THEN** the system attempts the selected festival creation mode in both Spotify and Apple Music and returns separate provider results

### Requirement: Service-specific authentication errors are clear
The system SHALL present authentication, authorization, and missing-connection errors using the affected music service's name and the action that requires it.

#### Scenario: Apple Music authorization fails
- **WHEN** Apple Music authorization fails or expires during a web session
- **THEN** the user sees an Apple Music-specific reconnection message

#### Scenario: Spotify authorization fails
- **WHEN** Spotify authentication fails or expires during a web session
- **THEN** the user sees a Spotify-specific reconnection message

#### Scenario: Dual-service creation needs reconnection
- **WHEN** a playlist creation request targets both services and one service session is missing or expired
- **THEN** the user sees which service must be reconnected before the request can continue

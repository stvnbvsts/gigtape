## MODIFIED Requirements

### Requirement: Transfer requires both services
The system SHALL require authenticated source and destination service connections before transferring playlists between Spotify and Apple Music in either direction.

#### Scenario: Missing source connection
- **WHEN** the user opens the transfer tool without a valid connection for the selected source service
- **THEN** the system prompts the user to connect the source service before listing source playlists

#### Scenario: Missing Spotify connection
- **WHEN** the selected transfer direction requires Spotify and no valid Spotify connection exists
- **THEN** the system prompts the user to connect Spotify before continuing

#### Scenario: Missing destination connection
- **WHEN** the user attempts to copy selected playlists without a valid connection for the selected destination service
- **THEN** the system prompts the user to connect the destination service before starting the copy

#### Scenario: Missing Apple Music connection
- **WHEN** the selected transfer direction requires Apple Music and no valid Apple Music connection exists
- **THEN** the system prompts the user to connect Apple Music before continuing

#### Scenario: Both connections available
- **WHEN** the user has valid connections for the selected source and destination services
- **THEN** the system allows the user to select source playlists for transfer

#### Scenario: User swaps transfer direction
- **WHEN** the user swaps the transfer direction between Spotify and Apple Music
- **THEN** the system updates the required source and destination connections and clears any source playlist selection from the previous direction

### Requirement: List user's Spotify playlists
The system SHALL list Spotify playlists owned by or available to the authenticated Spotify user when Spotify is the selected transfer source.

#### Scenario: Spotify playlists listed
- **WHEN** the authenticated Spotify user opens the transfer source selector with Spotify selected as the source
- **THEN** the system shows that user's Spotify playlists with enough identifying information to choose one or more playlists

#### Scenario: Playlists listed
- **WHEN** the authenticated Spotify user opens the transfer source selector
- **THEN** the system shows that user's Spotify playlists with enough identifying information to choose one or more playlists

#### Scenario: No Spotify playlists found
- **WHEN** the authenticated Spotify user has no selectable Spotify playlists
- **THEN** the system shows an empty state and does not offer a transfer action for Spotify as the source

#### Scenario: No playlists found
- **WHEN** the authenticated Spotify user has no selectable playlists
- **THEN** the system shows an empty state and does not offer a transfer action

### Requirement: Preview selected Spotify playlist
The system SHALL let the user preview selected Spotify playlists before copying them to Apple Music.

#### Scenario: Spotify playlist preview loaded
- **WHEN** the user selects a Spotify playlist
- **THEN** the system can show the playlist title, description, and tracks in source order

#### Scenario: Playlist preview loaded
- **WHEN** the user selects a Spotify playlist
- **THEN** the system can show the playlist title, description, and tracks in source order

#### Scenario: Spotify playlist read fails
- **WHEN** a selected Spotify playlist cannot be read
- **THEN** the system reports the read failure for that playlist and does not create a destination playlist for that failed source playlist

#### Scenario: Playlist read fails
- **WHEN** the selected Spotify playlist cannot be read
- **THEN** the system reports the read failure and does not create an Apple Music playlist for that source playlist

### Requirement: Copy playlist to Apple Music
The system SHALL create new Apple Music playlists from selected Spotify playlists without modifying the Spotify playlists.

#### Scenario: Successful Spotify to Apple Music copy
- **WHEN** the user confirms transfer of selected Spotify playlists to Apple Music
- **THEN** the system creates a new Apple Music playlist for each readable selected Spotify playlist with the source title, source description, and matched tracks in source order

#### Scenario: Successful copy
- **WHEN** the user confirms transfer of a selected Spotify playlist to Apple Music
- **THEN** the system creates a new Apple Music playlist with the source title, source description, and matched tracks in source order

#### Scenario: Spotify source playlist is not modified
- **WHEN** a Spotify to Apple Music transfer succeeds or partially succeeds
- **THEN** the original Spotify playlist remains unchanged

#### Scenario: Source playlist is not modified
- **WHEN** a Spotify to Apple Music transfer succeeds or partially succeeds
- **THEN** the original Spotify playlist remains unchanged

#### Scenario: Unmatched Apple Music tracks
- **WHEN** one or more Spotify tracks cannot be matched in Apple Music
- **THEN** the transfer result lists the unmatched tracks for the affected destination playlist and reports any playlist that was created

### Requirement: Transfer is copy-only
The system SHALL NOT delete, move, rename, or otherwise mutate source playlists as part of transfer.

#### Scenario: User completes transfer
- **WHEN** a transfer operation finishes
- **THEN** no destructive action is performed against any source playlist

#### Scenario: Batch transfer partially succeeds
- **WHEN** some selected playlists transfer successfully and others fail
- **THEN** the source playlists for both successful and failed transfer items remain unchanged

## ADDED Requirements

### Requirement: List user's Apple Music playlists
The system SHALL list Apple Music library playlists available to the authenticated Apple Music user when Apple Music is the selected transfer source.

#### Scenario: Apple Music playlists listed
- **WHEN** the authenticated Apple Music user opens the transfer source selector with Apple Music selected as the source
- **THEN** the system shows that user's Apple Music playlists with enough identifying information to choose one or more playlists

#### Scenario: No Apple Music playlists found
- **WHEN** the authenticated Apple Music user has no selectable Apple Music playlists
- **THEN** the system shows an empty state and does not offer a transfer action for Apple Music as the source

### Requirement: Preview selected Apple Music playlist
The system SHALL let the user preview selected Apple Music playlists before copying them to Spotify.

#### Scenario: Apple Music playlist preview loaded
- **WHEN** the user selects an Apple Music playlist
- **THEN** the system can show the playlist title, description, and tracks in source order

#### Scenario: Apple Music playlist read fails
- **WHEN** a selected Apple Music playlist cannot be read
- **THEN** the system reports the read failure for that playlist and does not create a destination playlist for that failed source playlist

### Requirement: Copy playlist to Spotify
The system SHALL create new Spotify playlists from selected Apple Music playlists without modifying the Apple Music playlists.

#### Scenario: Successful Apple Music to Spotify copy
- **WHEN** the user confirms transfer of selected Apple Music playlists to Spotify
- **THEN** the system creates a new Spotify playlist for each readable selected Apple Music playlist with the source title, source description, and matched tracks in source order

#### Scenario: Apple Music source playlist is not modified
- **WHEN** an Apple Music to Spotify transfer succeeds or partially succeeds
- **THEN** the original Apple Music playlist remains unchanged

#### Scenario: Unmatched Spotify tracks
- **WHEN** one or more Apple Music tracks cannot be matched in Spotify
- **THEN** the transfer result lists the unmatched tracks for the affected destination playlist and reports any playlist that was created

### Requirement: Transfer multiple playlists as a job
The system SHALL transfer one or more selected source playlists through a job-style flow with progress and per-playlist results.

#### Scenario: Start transfer job
- **WHEN** the user confirms transfer for one or more selected playlists
- **THEN** the system creates a transfer job that records the source service, destination service, and selected playlist IDs

#### Scenario: Report queued and running progress
- **WHEN** the transfer job is queued or running
- **THEN** the system reports progress for the overall job and for each selected playlist item

#### Scenario: Report per-playlist completion
- **WHEN** a playlist item finishes copying
- **THEN** the system reports that item's created destination playlist link, matched count, unmatched tracks, and any non-recoverable error

#### Scenario: Continue after item failure
- **WHEN** one playlist item in a multi-playlist job fails to read or write
- **THEN** the job continues processing remaining playlist items and reports the failed item separately

## Why

Gigtape currently treats Spotify and Apple Music as mutually exclusive playlist destinations for setlist creation, and playlist transfer only supports copying one Spotify playlist into Apple Music. The redesigned Gigtape v2 experience should let users connect both services, create tapes in one or both providers, move playlists in either direction, and recover unmatched songs without forcing a manual rebuild.

## What Changes

- Allow web users to keep Spotify and Apple Music connected at the same time.
- Update artist and festival playlist creation so the user creates in a primary provider and may opt in to also create the same tape in the other connected provider.
- Return and display per-provider creation results, links, and unmatched-track counts.
- Support bidirectional playlist transfer between Spotify and Apple Music.
- Support selecting and transferring multiple source playlists in one job-oriented flow.
- Add job-style transfer progress and per-playlist transfer results.
- Add automatic unmatched-track retry using wider matching criteria after playlists are created.
- Preview automatically recovered matches and require confirmation before adding recovered songs to created playlists.
- Use `gigtape-design/Gigtape v2.dc.html` as the frontend redesign reference while implementing it as Vue 3 Composition API components.
- Keep manual match picking out of scope for this change.

## Capabilities

### New Capabilities
- `unmatched-track-resolution`: Covers automatic retry of unmatched tracks, previewing recovered matches, and confirming recovered songs before appending them to created playlists.

### Modified Capabilities
- `music-service-playlist-creation`: Changes playlist creation from a single selected destination to an opt-in multi-destination web flow with per-provider results.
- `playlist-transfer`: Changes transfer from one-way, single-playlist Spotify-to-Apple copying to bidirectional, multi-playlist job-based transfer.

## Impact

- Web app provider state, routing, API client types, and screens/components for the Gigtape v2 design.
- API session handling for simultaneous Spotify and Apple Music sessions.
- Playlist creation handlers/use cases to coordinate one or two destination services.
- Transfer API to support direction, multiple playlist IDs, job progress, and per-playlist results.
- Apple Music playlist source support and Spotify destination reuse for reverse transfers.
- Domain ports/results for created playlist identity, per-provider outcomes, retry candidates, and post-creation track append.
- Tests for dual-provider creation, bidirectional batch transfer, job progress, retry preview, and confirmed recovered-track append.

## 1. Domain Contracts and Result Models

- [x] 1.1 Extend playlist result/domain models with provider, created playlist ID, created playlist URL, matched tracks, unmatched tracks, and update status; verify domain/usecase tests compile.
- [x] 1.2 Add a destination append capability for adding recovered tracks to an existing playlist; verify fake destinations and existing destination tests cover create and append separately.
- [x] 1.3 Add request/response models for multi-provider creation results, transfer jobs, transfer job items, retry preview, and retry confirmation; verify JSON mapping tests cover partial success and missing fields.
- [x] 1.4 Preserve existing single-provider behavior while adding new fields; verify existing playlist creation and transfer tests still pass.

## 2. Provider Sessions and Factories

- [x] 2.1 Keep Spotify and Apple Music session IDs independently usable from the web client; verify middleware/client tests cover both sessions existing at once.
- [x] 2.2 Add provider-aware source factory support for Apple Music and Spotify; verify wrong-provider sessions are rejected with service-specific messages.
- [x] 2.3 Add provider-aware destination and append factory support for Spotify and Apple Music; verify missing credentials and expired sessions report the affected provider.

## 3. Multi-Destination Playlist Creation

- [x] 3.1 Implement artist playlist creation orchestration for one or two target providers; verify tests cover Spotify-only, Apple-only, both-success, and one-provider failure.
- [x] 3.2 Implement festival playlist creation orchestration for one or two target providers in merged and per-artist modes; verify tests cover per-provider results, skipped artists, and unmatched tracks.
- [x] 3.3 Update API handlers/routes for target-service selection and per-provider creation responses; verify handler tests cover missing opt-in provider session and partial provider failure.
- [x] 3.4 Keep CLI playlist creation Spotify-only; verify CLI tests and docs do not imply Apple Music or dual-provider CLI support.

## 4. Bidirectional Playlist Sources and Transfer Jobs

- [x] 4.1 Implement Apple Music playlist listing and reading as a `PlaylistSource`; verify adapter tests cover pagination, empty lists, metadata preservation, unavailable tracks, and ordered track extraction.
- [x] 4.2 Generalize transfer endpoints to list and preview playlists for the selected source provider; verify handler tests cover Spotify source, Apple Music source, empty states, and source read failures.
- [x] 4.3 Implement a short-lived transfer job store and job runner for one or more selected playlist IDs; verify unit tests cover queued, running, complete, failed, and expired/missing job states.
- [x] 4.4 Implement bidirectional transfer job execution for Spotify to Apple Music and Apple Music to Spotify; verify usecase/API tests cover multi-playlist success, partial item failure, per-item unmatched tracks, and copy-only source preservation.
- [x] 4.5 Add job status polling API responses with overall and item-level progress; verify handler tests cover progress percentages/statuses before and after completion.

## 5. Automatic Unmatched Retry and Confirmed Append

- [x] 5.1 Add widened automatic matching behavior for retry attempts in Spotify and Apple Music destinations; verify adapter/usecase tests cover exact match, recovered unambiguous match, ambiguous match left unresolved, and no match.
- [x] 5.2 Implement retry preview for completed creation results and completed transfer jobs; verify tests show recovered matches are returned without appending tracks.
- [x] 5.3 Implement confirmation to append recovered tracks to the correct provider playlist or transfer job item; verify tests cover multi-provider results, multi-playlist jobs, append failure isolation, and updated counts.
- [x] 5.4 Ensure manual match picking remains unavailable in this change; verify retry tests leave ambiguous matches unresolved rather than returning manual choices.

## 6. Gigtape v2 Web Experience

- [x] 6.1 Refactor provider connection state into a Vue composable that tracks Spotify and Apple Music independently; verify web build succeeds and connection labels update from stored sessions.
- [ ] 6.2 Rebuild the app shell and persistent Make Tape / Move Playlist tabs using `gigtape-design/Gigtape v2.dc.html` as the design reference; verify desktop and mobile layouts do not overlap.
- [x] 6.3 Update artist setlist creation UI with primary-provider creation and explicit "also create" opt-in; verify the UI prompts for missing provider connections before creation.
- [x] 6.4 Update festival creation UI with the same one-or-both provider target behavior; verify merged and per-artist results show per-provider cards.
- [x] 6.5 Rebuild transfer UI with direction swap, multi-playlist selection, job progress, and per-playlist results; verify polling updates queued/running/completed states.
- [x] 6.6 Add unmatched retry preview and confirmation UI for creation results and transfer jobs; verify recovered matches are previewed before confirm and unresolved tracks remain visible.
- [x] 6.7 Update web API client types/functions for multi-provider creation, provider playlist sources, transfer jobs, retry preview, and confirm append; verify TypeScript build passes.

## 7. Documentation and Verification

- [x] 7.1 Update README and environment examples for dual web connections, bidirectional transfer, job-style transfer progress, and retry behavior; verify docs mention copy-only transfer and no persistent user accounts.
- [x] 7.2 Run OpenSpec validation for `add-dual-provider-creation-and-bidirectional-transfer`; verify it passes with `--strict`.
- [x] 7.3 Run Go tests for domain, use cases, Spotify adapter, Apple Music adapter, API, and CLI packages; verify the full `make test` target passes.
- [x] 7.4 Run the web build/type-check workflow; verify `npm run build` passes in `apps/web`.

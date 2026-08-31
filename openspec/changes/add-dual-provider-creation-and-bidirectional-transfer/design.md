## Context

See `proposal.md` for motivation. The current implementation already has domain ports for `PlaylistSource` and `PlaylistDestination`, Spotify source/destination support, Apple Music destination support, in-memory provider sessions, and Vue 3 route-level screens. The current transfer API is one blocking request for one Spotify playlist into Apple Music. The v2 design reference lives at `gigtape-design/Gigtape v2.dc.html` and should guide product behavior and visual direction, not be copied as inline prototype code.

## Goals / Non-Goals

**Goals:**
- Keep Spotify and Apple Music sessions independently available during one web session.
- Let playlist creation target one provider by default and a second provider by explicit opt-in.
- Represent multi-provider creation results with stable created-playlist identifiers so recovered tracks can be appended later.
- Support transfer jobs that process multiple playlists in either direction and expose item-level progress/results.
- Support automatic retry for unmatched tracks, preview the recovered matches, and append only after user confirmation.
- Rework the Vue app around the v2 prototype with focused components and composables.

**Non-Goals:**
- No manual match picker in this change.
- No persistent user accounts or long-term storage beyond the active web session/job lifetime.
- No destructive playlist migration behavior; transfer remains copy-only.
- No CLI Apple Music or dual-provider creation support.

## Decisions

### Provider Sessions

Keep provider sessions separate and address them explicitly by service. The web client should store and send Spotify and Apple Music session IDs independently, and APIs that need both services should accept provider-specific session headers or a provider-session map.

Alternative considered: one composite session ID that owns both provider credentials. That could simplify request headers but creates more backend state migration work and makes partial reconnection awkward. Separate provider sessions match the current code and the v2 connection-strip model.

### Multi-Destination Creation

Add a multi-destination orchestration layer above the existing playlist creation use cases. For artist and festival flows, the request should identify target services, and the response should include one provider result per attempted destination. A failure in one provider should not hide a successful playlist in the other provider.

Alternative considered: call the existing single-provider endpoint once per provider from the browser. Backend orchestration is preferred because it gives one consistent response shape, one place for partial failure policy, and one created-playlist context for unmatched retry.

### Created Playlist References

Extend playlist results to include provider, created playlist URL, and a provider-specific playlist identifier suitable for later append operations. The retry flow must never rely on scraping playlist IDs from URLs.

Alternative considered: keep URL-only results and parse IDs later. That is brittle across providers and makes tests less direct.

### Destination Append Capability

Add a destination capability for appending tracks to an existing created playlist after confirmation. `CreatePlaylist` remains responsible for initial creation; append is a separate operation used by unmatched retry confirmation.

Alternative considered: recreate the playlist with recovered tracks. Appending avoids duplicate playlists, respects the user's already-created result, and matches the preview-confirm flow.

### Source Coverage

Implement Apple Music as a `PlaylistSource` for transfer while reusing Spotify as a destination for Apple Music to Spotify transfer. Provider-specific source adapters should normalize metadata and tracks into the existing domain playlist model.

Alternative considered: introduce transfer-only provider interfaces. The existing source/destination ports already capture the behavior well, so extending adapter coverage keeps the model smaller.

### Transfer Jobs

Represent batch transfer as a short-lived in-memory job resource for this change:
- start job with source service, destination service, and selected playlist IDs
- poll job status for overall and per-item progress
- store created destination playlist context, unmatched tracks, and item errors

The job can process items sequentially at first. A small worker abstraction should leave room for concurrency later without changing the API contract.

Alternative considered: synchronous multi-playlist request. That is simpler but gives poor progress feedback, risks long request timeouts, and does not match the v2 transfer screen.

### Retry Flow

Retry operates on completed creation results or completed transfer jobs. The server widens matching rules automatically, returns only unambiguous recovered matches, and keeps ambiguous/no-match tracks unresolved. Confirmation is a separate request that appends recovered tracks to the correct created provider playlist or transfer item.

Alternative considered: append recovered matches immediately. Preview plus confirmation is safer because widened matching can surprise users, and it keeps the UI honest.

### Frontend Structure

Use the prototype as the product reference and rebuild it as Vue 3 Composition API components. Route/view components should stay thin and compose feature components/composables:
- provider connection composable for independent Spotify and Apple Music state
- make-tape flow components for search, setlist edit, target opt-in, and provider results
- transfer flow components for direction, multi-select playlists, progress, and results
- unmatched retry components for recovered-match preview and confirmation

Avoid copying the prototype's inline styles and custom tags directly. Consolidate the visual system into Vue templates and CSS using the existing app conventions.

## Risks / Trade-offs

- In-memory transfer jobs disappear on API restart → Keep copy-only semantics, show a clear job-unavailable state, and avoid claiming durable history.
- Apple Music source API shape may differ from Spotify playlist reads → Add adapter tests for pagination, missing descriptions, and unavailable tracks before wiring the UI.
- Automatic widened matching can produce wrong matches → Only auto-recover unambiguous matches and require preview confirmation before append.
- Partial provider failures can confuse users → Model all creation/transfer responses as per-provider or per-playlist results with explicit status.
- Long jobs can be rate limited by providers → Process sequentially initially, reuse existing backoff patterns, and expose queued/running item states.
- Frontend redesign plus backend behavior is broad → Implement in slices that preserve buildability after each slice.

## Migration Plan

1. Add new response fields and endpoints in a backward-compatible way where practical.
2. Keep existing single-provider creation and Spotify-to-Apple transfer behavior working while introducing v2 orchestration.
3. Build the v2 frontend against the new API shapes and remove obsolete one-destination assumptions after tests cover the new flows.
4. Validate OpenSpec, run Go package tests, and run the web build/type-check workflow before archive.

Rollback can disable the new v2 frontend entry points while preserving existing single-provider creation and one-way transfer endpoints until the new flow is stable.

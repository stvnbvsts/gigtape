# Gigtape

Gigtape creates private Spotify and Apple Music playlists from setlist.fm data.

Search for an artist or festival, preview the songs from recent setlists,
remove or add tracks, and create private playlists with direct links.
It is useful before a concert, festival, or tour stop when you want a playlist
that sounds like the show you are about to see.

## Features

- Spotify PKCE OAuth for web, API, and CLI flows
- Apple Music web playlist creation through MusicKit authorization
- Independent Spotify and Apple Music web sessions so both providers can stay connected at once
- Artist search with disambiguation
- Recent setlist preview from setlist.fm
- Track editing before playlist creation
- Festival playlist mode with artist deselection and manual artist additions
- Merged festival playlists or one playlist per artist
- Optional creation in both Spotify and Apple Music from the same preview
- Copy-only transfer between Spotify and Apple Music in either direction
- Multi-playlist transfer jobs with item-level progress
- Automatic retry preview for unmatched tracks with confirmed append to created playlists
- Explicit reporting for tracks the selected music service could not match
- Explicit reporting for skipped festival artists
- setlist.fm attribution wherever setlist data is shown
- Per-session API rate limiting
- Optional Sentry reporting for API and CLI errors

## Architecture

Gigtape is a Go workspace monorepo with three user-facing surfaces:

```text
apps/
  api/                 Gin REST API
  cli/                 Cobra CLI
  web/                 Vue 3 + Vite SPA
packages/
  domain/              stdlib-only entities and port interfaces
  usecases/            application use cases
  adapters/
    setlistfm/         setlist.fm client and providers
    applemusic/        Apple Music token signing, search, and playlist creation
    spotify/           Spotify OAuth, search, playlist reading, and playlist creation
```

The code follows a ports-and-adapters shape. `packages/domain` is the center:
it defines entities and interfaces without importing framework, HTTP, Spotify,
or setlist.fm code. Delivery apps wire the use cases to adapters at their
composition roots.

## Requirements

| Requirement | Version | Notes |
|---|---:|---|
| Docker | 24+ with Compose v2 | Recommended for API + web |
| Go | 1.22+ | Required for native API or CLI |
| Node | 20+ | Required for native web development |
| setlist.fm API key | - | Create one in your setlist.fm account settings |
| Spotify Developer app | - | Create one in the Spotify Developer Dashboard |
| Apple Music MusicKit key | - | Required only for Apple Music web support |

In your Spotify Developer Dashboard, add these redirect URIs:

- `http://127.0.0.1:8080/auth/callback` for the web and API flow
- `http://127.0.0.1/callback` for the native CLI flow; Spotify allows loopback IP redirects to add a dynamic port at authorization time

The CLI chooses an available local port when you run `gigtape auth`; add the
exact URI it prints if Spotify rejects the callback.

## Environment

Copy the example file and fill in your credentials:

```bash
cp .env.example .env
```

Required and common values:

```env
SETLISTFM_API_KEY=your_setlistfm_key_here
SPOTIFY_CLIENT_ID=your_spotify_client_id
SPOTIFY_CLIENT_SECRET=your_spotify_client_secret
SPOTIFY_REDIRECT_URI=http://127.0.0.1:8080/auth/callback
APPLE_MUSIC_TEAM_ID=your_apple_developer_team_id
APPLE_MUSIC_KEY_ID=your_musickit_key_id
APPLE_MUSIC_PRIVATE_KEY="-----BEGIN PRIVATE KEY-----\nyour_private_key_here\n-----END PRIVATE KEY-----"
# or point the API at a mounted .p8 file:
# APPLE_MUSIC_PRIVATE_KEY_FILE=/run/secrets/apple_music_private_key.p8
APPLE_MUSIC_STOREFRONT=us
APPLE_MUSIC_TOKEN_TTL_MINUTES=30
SESSION_TTL_MINUTES=60
WEB_REDIRECT_URL=http://localhost:5173/
SENTRY_DSN=
SENTRY_ENVIRONMENT=development
SENTRY_RELEASE=gigtape@dev
LOG_FORMAT=text
```

`SPOTIFY_CLIENT_SECRET` is currently kept for future compatibility; the app
uses PKCE and does not require the secret for the implemented OAuth flow.

Apple Music support is web-only. The API signs short-lived MusicKit developer
tokens from `APPLE_MUSIC_TEAM_ID`, `APPLE_MUSIC_KEY_ID`, and
`APPLE_MUSIC_PRIVATE_KEY`; the web app obtains the Music User Token with
MusicKit JS and exchanges it for a short-lived Gigtape session.
For Docker `.env` files, keep the private key on one line using literal `\n`
separators, or set `APPLE_MUSIC_PRIVATE_KEY_FILE` to a mounted `.p8` file path.

For native commands, load the environment first:

```bash
set -a && source .env && set +a
```

## Run With Docker

Docker runs the API and web UI. The CLI intentionally remains native because
its OAuth flow opens your browser and listens on an ephemeral loopback port.

```bash
docker compose up --build
```

Then open:

- Web UI: `http://localhost:5173`
- API: `http://localhost:8080`

The web container serves the built SPA with nginx and proxies `/api/*` to the
API service on the internal Compose network. Browser redirects still use
`localhost`, so the Spotify dashboard redirect URI remains
`http://127.0.0.1:8080/auth/callback`.

For hosted deployments, set the web service's `API_BASE_URL` to the full API
origin, including the scheme, for example:

```bash
API_BASE_URL=https://your-api-service.up.railway.app
```

This keeps browser calls same-origin through `/api/*` and avoids mobile Safari
following cross-origin HTTP-to-HTTPS redirects.

Useful Docker commands:

```bash
make docker-up
make docker-build
make docker-down
```

## Run Natively

Initialize the Go workspace once after cloning:

```bash
go work sync
```

Start the API:

```bash
go run ./apps/api
# Listening on :8080
```

Start the web UI in another terminal:

```bash
cd apps/web
npm install
npm run dev
# Vite dev server on http://localhost:5173
```

The native Vite dev server proxies `/api/*` to `http://localhost:8080` by
default. To point it somewhere else, create `apps/web/.env.local`:

```env
VITE_API_PROXY_TARGET=http://localhost:8080
```

Build and run the CLI natively:

```bash
go build -o gigtape ./apps/cli
./gigtape --help
```

Common Make targets:

```bash
make build-api
make build-cli
make serve-web
make test
```

## Web Usage

1. Open `http://localhost:5173`.
2. Click **Connect Spotify** and/or **Connect Apple Music** and complete consent in the browser.
3. Search for an artist.
4. Pick the correct artist result.
5. Preview the setlist, remove songs, or add manual tracks.
6. Choose a primary provider and optionally enable the second provider.
7. Create the private playlist or playlists.
8. Open the returned playlist links.

Festival mode is available from the web UI. Search for a festival or venue,
review the lineup, deselect artists, add manual artists if needed, and choose
either a merged playlist or one playlist per artist.

To copy playlists between Spotify and Apple Music, open the transfer tool,
connect both services, choose the source and destination, select one or more
source playlists, preview their tracks, and start the transfer job. Transfer is
copy-only: Gigtape never deletes, moves, renames, or mutates source playlists.
The copy preserves title, description, and track order for matched tracks.
After playlist creation or transfer, unmatched tracks can be retried with wider
matching and appended only after you confirm the retry preview.

## CLI Usage

Authenticate first:

```bash
./gigtape auth
```

Create a playlist from an artist's latest setlist:

```bash
./gigtape artist "Radiohead"
```

Create a festival playlist:

```bash
./gigtape festival "Glastonbury 2024"
```

CLI OAuth tokens are cached at `$TMPDIR/gigtape-token.json` until they expire.

## API Usage

Start OAuth:

```bash
curl -s http://localhost:8080/auth/login | jq
```

Open the returned `auth_url`, complete Spotify consent, and copy the returned
`session_id` if the callback is configured to return JSON. Protected API routes
require this header:

```text
X-Session-ID: <session-id>
```

Provider-specific web routes can also receive independent session headers when
both services are connected:

```text
X-Spotify-Session-ID: <spotify-session-id>
X-Apple-Music-Session-ID: <apple-music-session-id>
```

Available endpoints:

| Method | Path | Purpose |
|---|---|---|
| GET | `/auth/login` | Start Spotify PKCE OAuth |
| GET | `/auth/callback` | Spotify OAuth callback |
| GET | `/auth/apple-music/developer-token` | Get a MusicKit developer token |
| POST | `/auth/apple-music/session` | Start an Apple Music web session from a Music User Token |
| GET | `/artists/search?q=` | Search artist candidates |
| GET | `/setlists?artist_ref=&artist_name=` | Fetch recent setlists |
| POST | `/playlists/artist` | Create an artist playlist |
| GET | `/events/search?q=` | Search festival/event candidates |
| POST | `/playlists/festival` | Create merged or per-artist festival playlists |
| GET | `/transfer/spotify/playlists` | List the authenticated Spotify user's own playlists |
| GET | `/transfer/spotify/playlists/:id` | Preview one Spotify playlist |
| POST | `/transfer/spotify-to-apple-music` | Copy one Spotify playlist to Apple Music |
| GET | `/transfer/source/:service/playlists` | List source playlists for `spotify` or `apple_music` |
| GET | `/transfer/source/:service/playlists/:id` | Preview a source playlist for `spotify` or `apple_music` |
| POST | `/transfer/jobs` | Start a copy-only transfer job for one or more playlists |
| GET | `/transfer/jobs/:id` | Poll transfer job progress and per-playlist results |
| POST | `/transfer/retry/preview` | Preview widened retry matches for unresolved tracks |
| POST | `/transfer/retry/confirm` | Append confirmed recovered tracks to created playlists |

Example artist search:

```bash
curl -s "http://localhost:8080/artists/search?q=Radiohead" \
  -H "X-Session-ID: $SESSION_ID" | jq
```

## Testing

Run the Go test suite:

```bash
make test
```

Build the web app:

```bash
cd apps/web
npm ci
npm run build
```

Check the domain package stays framework-free:

```bash
( cd packages/domain && go list -f '{{ join .Imports "\n" }}' ./... | sort -u )
# expected: context, fmt, time
```

## Troubleshooting

| Symptom | Likely cause | Fix |
|---|---|---|
| `401 session_not_found` | Missing or unknown `X-Session-ID` | Re-run the Spotify login flow |
| `401 session_expired` | Session TTL expired | Re-authenticate |
| `429 rate_limited` | Per-session API rate limit | Wait and retry; honor `Retry-After` |
| Spotify redirect error | Redirect URI missing in Spotify app | Add the exact callback URI to the Spotify dashboard |
| Apple Music unavailable | Missing MusicKit credentials | Set `APPLE_MUSIC_TEAM_ID`, `APPLE_MUSIC_KEY_ID`, and `APPLE_MUSIC_PRIVATE_KEY` |
| CLI says `not authenticated` | Token file missing or expired | Run `./gigtape auth` |
| Playlist not created | Missing Spotify scope or auth issue | Re-authenticate and verify app scopes |
| No setlists found | Artist or event has no setlist.fm data | Try another artist/event or add tracks manually in the web UI |
| Some tracks are missing | The selected music service could not match them confidently | Review the unmatched tracks list and use retry preview when available |

## Known Caveats

- setlist.fm does not expose authoritative complete festival lineups, so
  festival search results should be treated as potentially partial.
- Festival search relies on setlist.fm setlist and venue data. Queries that
  depend on curated festival names may return fewer results than expected.
- Per-artist festival mode creates playlists sequentially, so large lineups can
  take a while.
- Apple Music support is web-only; CLI playlist creation remains Spotify-only.
- Playlist transfer is copy-only and supports the authenticated user's own
  Spotify or Apple Music playlists as the source.
- Transfer jobs are short-lived and stored in memory, so they disappear when
  the API process restarts.
- Sentry is disabled unless `SENTRY_DSN` is set.

## Roadmap

Phase 1 is the current baseline: Spotify playlist creation from setlist.fm
artist and festival-style setlist data, delivered through the web app, REST
API, and CLI, plus Apple Music web creation and copy-only web transfer between
Spotify and Apple Music. It is intentionally stateless, with in-memory sessions,
short-lived transfer jobs, and no stored accounts, playlist history, or
preferences.

Phase 2 is not implemented yet. The planned direction is:

- Ticketmaster-backed event discovery so users can search upcoming concerts
  and festivals from a more structured event source.
- A `DiscoverUpcomingConcerts` use case that can sit beside the current
  setlist and playlist use cases.
- Additional delivery surfaces such as Telegram and Discord bots.
- Stronger state management or caching if the beta user count grows beyond the
  current local/in-memory design.
- More complete automated coverage around interactive CLI and full API flows.

Apple Music support includes web playlist creation and copy-only web transfer
with Spotify. Future phases may add more services or persistent account
storage.

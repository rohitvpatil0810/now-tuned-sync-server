# now-tuned-sync-server

Receives "now playing" state from clients (Chrome extension, Android app)
and serves the current winner to readers.

## Authentication (writes only)

Only the owner can **send** state. `POST /music-state` and
`DELETE /music-state/delete` require:

```
Authorization: Bearer <token>
```

Reads stay public: `GET /music-state/winner` and
`GET /music-state/winner/ws`.

Tokens are configured with the `SYNC_WRITE_TOKENS` environment variable —
a comma-separated list, one token per device, so either device can be
revoked on its own. The server refuses to start if it is unset/empty.

```bash
# Generate one token per device
openssl rand -hex 32   # Chrome extension
openssl rand -hex 32   # Android app

# Server (Render/host dashboard env vars, or locally)
SYNC_WRITE_TOKENS=<chrome-token>,<android-token> PORT=8080 ./server
```

- **Chrome extension (sideloaded):** open the popup settings, paste the
  Chrome token into "Sync token", click Save. Token (and optionally the
  server URL, overriding the build-time default — e.g. to
  `http://localhost:8080` for local dev) are stored in
  `chrome.storage.local` — never commit a real token to git.
- **Android app:** send the same header with its own token on every
  `POST /music-state` / `DELETE /music-state/delete` call, e.g.
  `Authorization: Bearer <android-token>`.

To rotate a token: generate a new one, update `SYNC_WRITE_TOKENS`,
restart/redeploy the server, then paste the new token into that device.

## Run locally

```bash
go run ./cmd/server   # requires SYNC_WRITE_TOKENS, see above
```

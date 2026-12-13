# now-tuned-sync-server

The sync server for Now Tuned. It receives the currently playing music
state from clients, keeps the current "winner" (a playing client wins over
paused ones), and serves that state to readers over REST and WebSocket:

- Chrome extension: https://github.com/rohitvpatil0810/now-tuned-chrome-extension
- Android app: https://github.com/rohitvpatil0810/now-tuned-app

In a local checkout the three projects sit side by side:

```text
now-tuned/
  now-tuned-sync-server/   this repo (Go server)
  now-tuned/               Chrome extension
  now-tuned-app/           Android app
```

State is held in memory only. Restarting the server clears it; clients
re-post their current state automatically.

## API

| Endpoint | Auth | Description |
| --- | --- | --- |
| `POST /music-state` | Bearer token | Send a music state (`client`, `metadata`, `playbackState`) |
| `DELETE /music-state/delete?clientId=...` | Bearer token | Remove a client's state |
| `GET /music-state/winner` | Public | Current winning state as JSON |
| `GET /music-state/winner/ws` | Public | WebSocket stream of winner updates |
| `GET /` | Public | Health check text |

Example:

```bash
curl -X POST https://your-server.example.com/music-state \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"client":{"clientId":"my-device","clientType":"android","deviceId":"phone"},
       "metadata":{"title":"Song","artist":"Artist","album":"Album","artwork":[{"src":"https://example.com/art.jpg"}]},
       "playbackState":"playing"}'
```

## Authentication

Only the owner can send state. `POST` and `DELETE` require
`Authorization: Bearer <token>`; reads stay public.

Generate one token per device (64 hex characters, 256 bits of entropy):

```bash
openssl rand -hex 32   # Chrome extension
openssl rand -hex 32   # Android app
```

## Run locally

Requires Go 1.25 or newer.

```bash
export SYNC_WRITE_TOKENS="<chrome-token>,<android-token>"
export PORT=8080   # optional, this is the default
go run ./cmd/server
```

Environment variables:

| Variable | Required | Description |
| --- | --- | --- |
| `SYNC_WRITE_TOKENS` | Yes | Comma-separated write tokens, one per device. The server refuses to start when this is unset or empty. |
| `PORT` | No | Listen port. Defaults to `8080`. Hosting platforms such as Render set this automatically. |

To rotate or revoke a device: generate a new token, update
`SYNC_WRITE_TOKENS`, restart the server, and paste the new token into
that client (extension popup settings, or the Android app settings).

Both clients also have a **private listening session** setting (see
their READMEs). While it is on, the client sends nothing. When a user
turns it on, the client first deletes its current state with the
`DELETE` endpoint above, so the winner falls back to any other
connected client.

## Deploy on Render

1. Push this repo to GitHub.
2. In Render, create a **New Web Service** and connect this repo.
   Render detects the included `Dockerfile` (runtime: Docker). If you
   prefer a native Go build instead: build command
   `go build -o server ./cmd/server`, start command `./server`.
3. In **Settings > Environment**, add:
   - `SYNC_WRITE_TOKENS` = your comma-separated device tokens (required;
     the first deploy fails until this is set, by design).
   - `PORT` is provided by Render automatically; do not set it yourself.
4. Deploy. Verify with `curl https://<your-service>.onrender.com/`
   (returns the health check text), then point your clients at the
   service URL. You can attach a custom domain in Render settings.

## Build locally

```bash
go build -o server ./cmd/server
go test ./...
```

# Nest Backend

The backend is a Go 1.22+ application using Gin for HTTP routing and PostgreSQL through `pgx`.

For full repository startup and orchestration, see the repository-level [../README.md](../README.md).

## Prerequisites

- Go compatible with `go.mod`
- A running PostgreSQL server, such as `local-gemus-server` on port `5432`

## Database setup

From `backend/`, create a local configuration file if you do not already have one.

```sh
cp -n .env.example .env
```

Edit `.env` and set `PGUSER` and `PGPASSWORD` to your PostgreSQL credentials. The template uses `localhost:5432` and the `nestdb` database. Change `PGDATABASE` if your server uses a different database. Git ignores `backend/.env`.

## Environment variables

The PostgreSQL driver reads the exported `PG*` variables in [.env.example](.env.example).

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | Unset | Optional PostgreSQL connection string. Its settings take precedence over the corresponding `PG*` variables. |
| `PORT` | `8080` | HTTP listening port |
| `X_BEARER_TOKEN` | Unset | App-only bearer token required to import public X posts |

## Feature flags

The server reads [feature-flags.json](feature-flags.json) from its working directory at startup. To enable X author profile lookup for new imports, set `x_fetch_author_profile` to `true` and restart the server. The flag defaults to `false` if the file or key is absent.

Use `go run ./cmd/server -feature-flags /path/to/feature-flags.json` to load a file from a different location.

## Run

```sh
set -a
source ./.env
set +a
go run ./cmd/server
```

The server starts migrations automatically before accepting requests.

Verify the server:

```sh
curl http://localhost:8080/health
```

## API endpoints

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/health` | Health check |
| `GET` | `/api/threads` | List saved threads |
| `GET` | `/api/threads/search?q=...` | Search saved threads |
| `POST` | `/api/threads/fetch` | Fetch and save an X post |
| `PUT` | `/api/threads/:id/tags` | Replace an item's tags |

Send `{"tags":["Go","Developer tools"]}` to replace the tags. Send `{"tags":[]}` to clear them.

Generate an app-only bearer token in the [X Developer Console](https://console.x.com/), ensure the app has API read access and credits, and set `X_BEARER_TOKEN` in `backend/.env`. Restart the backend after updating the file. Imports use [X Post Lookup](https://docs.x.com/x-api/posts/get-post-by-id) and store the post text, publication time, and public metrics as of the import.

By default, the card displays the handle from the pasted URL when available. Enabling author profile lookup fetches the author's display name and handle from X. X bills the profile as an additional user read. [X API pricing](https://docs.x.com/x-api/getting-started/pricing)

Pasting the link for a post saved by the old placeholder importer replaces its placeholder text and metrics while preserving its tags and saved date.

Example fetch request:

```sh
curl -X POST http://localhost:8080/api/threads/fetch \
  -H 'Content-Type: application/json' \
  -d '{"url":"https://x.com/example/status/1234567890"}'
```

## Local CORS

The backend permits requests from:

- `http://localhost:5173`
- `http://127.0.0.1:5173`

These addresses correspond to the default Vite development server.

## Project structure

- `cmd/server/main.go` — application startup, routes, CORS, and database initialization
- `internal/db/` — PostgreSQL connection, migrations, and queries
- `internal/handlers/` — HTTP request handlers
- `internal/models/` — thread data models
- `.env.example` — environment variable template

## Commands

```sh
go run ./cmd/server       # Run the API server
go test ./...             # Run Go tests
go build ./cmd/server     # Build the server binary
go mod tidy               # Synchronize Go dependencies
```

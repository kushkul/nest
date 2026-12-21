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
| `POST` | `/api/threads/fetch` | Fetch and save a thread |
| `PUT` | `/api/threads/:id/tags` | Replace an item's tags |

Send `{"tags":["Go","Developer tools"]}` to replace the tags. Send `{"tags":[]}` to clear them.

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

# Nest Backend

The backend is a Go 1.22+ application using Gin for HTTP routing and PostgreSQL through `pgx`.

For full repository startup and orchestration, see the repository-level [../README.md](../README.md).

## Prerequisites

- Go compatible with `go.mod`
- PostgreSQL, preferably the repository Docker Compose service
- Docker Desktop or another Docker-compatible runtime

## Database setup

From the repository root:

```sh
cd /Users/kushkul/Documents/projects/nest
docker compose up -d postgres
```

PostgreSQL defaults:

- Host: `localhost`
- Port: `5432`
- Database: `nestdb`
- User: `postgres`
- Password: `postgres`

## Environment variables

The backend reads environment variables directly through `os.Getenv()`.

Available variables:

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/nestdb?sslmode=disable` | PostgreSQL connection string |
| `PORT` | `8080` | HTTP listening port |

Before starting the server, export them:

```sh
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/nestdb?sslmode=disable'
export PORT=8080
```

[.env.example](.env.example) documents these values, but it is not loaded automatically by the current Go code. Copying it to `.env` alone has no effect unless dotenv loading is added to the application or variables are exported in the shell.

## Run

```sh
cd /Users/kushkul/Documents/projects/nest/backend
go mod download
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

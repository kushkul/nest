# Nest

Nest is a React/Vite frontend and Go backend for saving and browsing X/Twitter threads. PostgreSQL is used as the local database.

## Architecture

```mermaid
flowchart LR
    Browser[Browser :5173] --> Frontend[React and Vite]
    Frontend --> API[Go and Gin :8080]
    API --> Database[PostgreSQL :5432]
```

Project areas:

- `frontend/` — React user interface
- `backend/` — Go API and database access
- `docker-compose.yml` — local PostgreSQL container
- `sample_data/` — static frontend prototype data

## Prerequisites

- Node.js `20.19+` or `22.12+`; Node `24` recommended
- npm `10+`
- Go compatible with `backend/go.mod`
- PostgreSQL, or Docker with Docker Compose to run the bundled PostgreSQL service
- macOS or Linux shell capable of exporting environment variables

The root `.nvmrc` pins the recommended Node major version:

```sh
nvm install
nvm use
node --version
npm --version
```

## Initial setup

From the repository root:

```sh
cd /Users/kushkul/Documents/projects/nest

cp frontend/.env.example frontend/.env
cd frontend
npm ci
cd ..

cp -n backend/.env.example backend/.env
```

Set `PGUSER` and `PGPASSWORD` in `backend/.env` to match your local PostgreSQL server. The template uses `localhost:5432` and database `nestdb`. Git ignores the local `.env` file.

If you need to start the bundled PostgreSQL service, run `docker compose --env-file backend/.env up -d postgres` from the repository root. Compose uses the credentials in `.env` when initializing a new database volume.

## Run the application

With PostgreSQL running, start the backend in terminal 1 from the repository root.

```sh
cd backend
set -a
source ./.env
set +a
go run ./cmd/server
```

Verify the backend:

```sh
curl http://localhost:8080/health
```

Start the frontend in terminal 2:

```sh
cd /Users/kushkul/Documents/projects/nest/frontend
npm run dev
```

Open `http://localhost:5173`.

## Environment configuration

### Frontend

Copy and edit `frontend/.env.example`:

```dotenv
VITE_API_URL=http://localhost:8080
```

Restart Vite after changing frontend environment values.

### Backend

See [backend/.env.example](backend/.env.example) for the PostgreSQL and HTTP settings.

## Local ports

| Service | Address |
|---|---|
| React/Vite frontend | `http://localhost:5173` |
| Go/Gin backend | `http://localhost:8080` |
| Backend health endpoint | `http://localhost:8080/health` |
| PostgreSQL | `localhost:5432` |

## Common commands

```sh
# Start PostgreSQL
docker compose --env-file backend/.env up -d postgres

# Inspect PostgreSQL status
docker compose --env-file backend/.env ps

# Stop PostgreSQL
docker compose --env-file backend/.env stop postgres

# Remove the PostgreSQL container and local volume
docker compose --env-file backend/.env down -v

# Start backend
cd backend
set -a
source ./.env
set +a
go run ./cmd/server

# Start frontend
cd frontend
npm run dev
```

## Documentation

- [frontend/README.md](frontend/README.md) — frontend-specific setup and commands
- [frontend/ARCHITECTURE.md](frontend/ARCHITECTURE.md) — frontend architecture and request flow
- [frontend/TODO.md](frontend/TODO.md) — implementation progress tracker
- [backend/README.md](backend/README.md) — backend setup and API documentation

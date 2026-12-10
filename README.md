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
- Docker with Docker Compose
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

docker compose up -d postgres
```

Do not commit `.env` files or `node_modules/`. Docker Compose initializes the database with:

- Database: `nestdb`
- User: `postgres`
- Password: `postgres`
- Port: `5432`

## Run the application

Start PostgreSQL if it is not already running:

```sh
cd /Users/kushkul/Documents/projects/nest
docker compose up -d postgres
```

Start the backend in terminal 1:

```sh
cd /Users/kushkul/Documents/projects/nest/backend
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/nestdb?sslmode=disable'
export PORT=8080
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

The Go process currently reads environment variables directly. Use shell exports, or adapt the backend later to load `backend/.env` automatically.

The supplied [backend/.env.example](backend/.env.example) documents:

```dotenv
DATABASE_URL=postgres://postgres:postgres@localhost:5432/nestdb?sslmode=disable
PORT=8080
```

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
docker compose up -d postgres

# Inspect PostgreSQL status
docker compose ps

# Stop PostgreSQL
docker compose stop postgres

# Remove the PostgreSQL container and local volume
docker compose down -v

# Start backend
cd backend
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/nestdb?sslmode=disable'
export PORT=8080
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

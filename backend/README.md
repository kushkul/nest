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
| `NEST_ASSETS_DIR` | `assets` | Local folder for imported photos, relative to the backend's working directory or an absolute path |
| `OPENAI_API_KEY` | Unset | Optional first-choice provider for post titles and summaries. OpenAI API billing applies. |
| `OPENAI_SUMMARY_MODEL` | `gpt-6-luna` | OpenAI model for post previews. Use a model that supports Structured Outputs on Chat Completions. |
| `OPENROUTER_API_KEY` | Unset | Optional provider for post previews and auto-tagging using `openrouter/free` |
| `GROQ_API_KEY` | Unset | Optional backup provider for post previews and auto-tagging using `openai/gpt-oss-20b` |

## Feature flags

The server reads [feature-flags.json](feature-flags.json) from its working directory at startup. To enable X author profile lookup for new imports, set `x_fetch_author_profile` to `true` and restart the server. The flag defaults to `false` if the file or key is absent.

Set `external_post_summarization` to `true` and restart the server to enable external inference for titles and summaries. The checked-in value is `false`, and an absent flag also defaults to `false`. While disabled, Nest builds previews from the original text even if provider keys are configured.

Set `external_post_tagging` to `true` and restart the server to enable AI tag assignment on new imports. It defaults to `false`. With a provider configured, Nest tries OpenRouter then Groq and saves up to three tags already used in the library. The import still saves if the catalog is empty or no provider selects valid tags. While auto-tagging is disabled or no provider is configured, users can add optional tags when fetching a post.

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
| `GET` | `/api/features` | Effective auto-tagging setting for the import form |
| `GET` | `/api/threads` | List saved threads |
| `GET` | `/api/threads/search?q=...` | Search saved threads |
| `GET` | `/api/threads/:id/images/:position` | Get an imported photo |
| `POST` | `/api/threads/fetch` | Fetch and save an X post |
| `PUT` | `/api/threads/:id/tags` | Replace an item's tags |

Send `{"tags":["Go","Developer tools"]}` to replace the tags. Send `{"tags":[]}` to clear them.

`POST /api/threads/fetch` also accepts an optional `tags` array in manual mode. Nest trims tags and removes duplicates case-insensitively before saving them with the post.

Generate an app-only bearer token in the [X Developer Console](https://console.x.com/), ensure the app has API read access and credits, and set `X_BEARER_TOKEN` in `backend/.env`. Restart the backend after updating the file. Imports use [X Post Lookup](https://docs.x.com/x-api/posts/get-post-by-id) and store the post text, publication time, and public metrics as of the import.

New imports store a title and summary alongside the original text. When `external_post_summarization` is enabled, Nest tries OpenRouter’s free router, then Groq, then OpenAI. Groq usage depends on the plan attached to its API key. To use OpenAI, set `OPENAI_API_KEY` in `backend/.env` and restart the backend. That key applies only to summarization. Nest uses `gpt-6-luna` with reasoning disabled for short previews. Set `OPENAI_SUMMARY_MODEL` in `backend/.env` to choose another supported model, which uses its own reasoning defaults. Each provider attempt has a five-second timeout. If a provider is unavailable, rate-limited, or returns an invalid preview, Nest tries the next provider. Single-post imports fall back to excerpts. Thread imports send all imported posts to the summarizer in reply order and save with the title “X thread” if an AI summary is unavailable. The prompt is in [internal/summary/prompt.go](internal/summary/prompt.go).

By default, the card displays the handle from the pasted URL when available. Enabling author profile lookup fetches the author's display name and handle from X. X bills the profile as an additional user read. [X API pricing](https://docs.x.com/x-api/getting-started/pricing)

New imports store quoted posts, external URLs, X Article links, and available video or broadcast details as attachments. The opened item displays those attachments below the post and its photos. Nest downloads up to three photos. For photo-only posts, X returns metadata for all attached photos through the post lookup. For mixed media, Nest looks up only the selected photos. X bills returned media metadata as media reads and expanded referenced posts as post reads. Links from the original response require no separate lookup. [X API pricing](https://docs.x.com/x-api/getting-started/pricing)

Nest saves each photo under `assets/x/<post-id>/<media-key>.<ext>` by default, with a 10 MiB limit per photo. The `item_images` table stores the relative path, display order, alt text, and content type. Back up the assets folder alongside PostgreSQL. On startup, Nest can copy photos from the previous `x-images/<post-id>/<media-key>` folder for matching saved posts.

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
- `internal/summary/` — preview prompt, provider clients, and excerpt fallback
- `.env.example` — environment variable template

## Commands

```sh
go run ./cmd/server       # Run the API server
go test ./...             # Run Go tests
go build ./cmd/server     # Build the server binary
go mod tidy               # Synchronize Go dependencies
```

### Test suites

- `cmd/server/inference_test.go` checks summarizer configuration and provider order.
- `internal/summary/summary_test.go` checks prompts, provider fallback, and one-request thread summaries.
- `internal/tagging/service_test.go` checks tag assignment and validation.
- `internal/xapi/client_test.go` checks X lookups, attachments, and thread ordering and fetch limits.

Keep one-off live probes, benchmarks, and database repair scripts in a temporary directory. Use `go test -overlay` when a probe needs access to a package's private helpers.

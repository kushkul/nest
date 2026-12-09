# Nest Frontend

The frontend is a React 19 application built with Vite.

For the complete database, backend, and frontend startup flow, see the repository-level [../README.md](../README.md).

## Prerequisites

- Node.js `20.19+` or `22.12+`
- npm `10+`
- A running Nest Go backend at `http://localhost:8080`

Node `24` is recommended. The repository root includes `.nvmrc`:

```sh
cd /Users/kushkul/Documents/projects/nest
nvm install
nvm use
node --version
npm --version
```

## Installation

```sh
cd /Users/kushkul/Documents/projects/nest/frontend
npm ci
```

`npm ci` installs the exact versions recorded in `package-lock.json`. Do not commit `node_modules/`.

## Environment

Create the local frontend environment file:

```sh
cp .env.example .env
```

The available variable is:

```dotenv
VITE_API_URL=http://localhost:8080
```

`VITE_*` variables are exposed to browser code, so they must never contain secrets. Restart Vite after changing `.env`.

The active prototype currently imports [../sample_data/threads.json](../sample_data/threads.json) directly and does not yet call the backend. When API integration is implemented, use:

```js
import.meta.env.VITE_API_URL
```

## Development

Start the backend first, then run:

```sh
npm run dev
```

Open `http://localhost:5173`.

The Vite development server will hot-reload changes automatically.

## Commands

| Command | Purpose |
|---|---|
| `npm run dev` | Start Vite with hot module replacement |
| `npm run build` | Run TypeScript compilation and create a production build |
| `npm run lint` | Run Oxlint |
| `npm run preview` | Preview the production build locally |

## Important files

- `index.html` — browser entry HTML
- `src/main.jsx` — active React entry point
- `src/App.jsx` — active dashboard implementation
- `src/styles.css` — active dashboard styles
- `src/main.tsx` and `src/App.tsx` — unused generated TypeScript starter files
- `package-lock.json` — reproducible dependency versions
- `.env.example` — environment template
- `ARCHITECTURE.md` — frontend architecture and intended request flow
- `TODO.md` — implementation progress tracker

## Troubleshooting

- If Vite does not start, verify `node --version` and `npm --version` against the prerequisites.
- If a frontend change is not reflected, restart `npm run dev` after updating `.env`.
- If API requests fail, verify that the backend is running and `VITE_API_URL` matches its address.

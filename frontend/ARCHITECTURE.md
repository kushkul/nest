# Frontend Architecture and Flow

## Overview

The frontend is a React 19 application served by Vite. It is currently a single-page, static UI prototype for browsing and saving X/Twitter threads.

```mermaid
flowchart LR
    HTML[index.html] --> Entry[src/main.jsx]
    Entry --> App[src/App.jsx]
    App --> JSON[sample_data/threads.json]
    App --> DOM[Rendered UI]
    CSS[src/styles.css] --> DOM
```

## Active Entry Flow

1. [index.html](index.html) provides the `<div id="root"></div>` mount node.
2. [index.html](index.html) loads `/src/main.jsx`.
3. [src/main.jsx](src/main.jsx) imports `App` and `styles.css`, creates a React root, and renders `App` inside `React.StrictMode`.
4. [src/App.jsx](src/App.jsx) is the entire active dashboard component.
5. [src/styles.css](src/styles.css) supplies the layout and responsive styles.

## Active UI Structure

`App.jsx` currently contains every section of the page:

- Thread URL input and fetch button
- Yet to visit, Working, and Done tabs
- Search and sort controls
- Engineering, Writing, Career, and Personal category chips
- A mapped list of thread cards
- Thread actions and a load-more control

The thread array comes directly from `../sample_data/threads.json` relative to the frontend directory (`../../sample_data/threads.json` in the import). Each JSON object supplies author details, title, summary, metrics, category, saved state, and avatar styling.

## Current Data Flow

```text
threads.json
    ↓
App.jsx import
    ↓
threads.map(...)
    ↓
React article/card elements
    ↓
styles.css and browser DOM
```

There is no API call, router, context store, custom hook, or external state-management library in the active implementation.

## JavaScript and TypeScript Files

The repository contains two parallel frontend implementations:

- **Active JavaScript implementation:** `src/main.jsx` and `src/App.jsx`
- **Unused generated TypeScript implementation:** `src/main.tsx` and `src/App.tsx`

`index.html` explicitly starts `main.jsx`, so the TypeScript demo does not execute.

## Backend Contract

The Go backend provides these relevant endpoints:

| Method | Endpoint | Purpose |
|---|---|---|
| `GET` | `/api/threads` | List saved threads |
| `GET` | `/api/threads/search?q=...` | Search saved threads |
| `POST` | `/api/threads/fetch` | Fetch and save a thread from a supplied URL |
| `GET` | `/health` | Check backend health |

The backend allows browser requests from `http://localhost:5173` and `http://127.0.0.1:5173`.

## Intended Full Flow

```mermaid
flowchart TD
    A[React UI] --> B[State and form handlers]
    B --> C[API service]
    C --> D[Go HTTP handler]
    D --> E[Database operations]
    E --> F[PostgreSQL]
    F --> E
    E --> D
    D --> C
    C --> B
    B --> A
```

The target frontend flow should look like:

```text
User action
  → React state/form handler
  → API service
  → Go endpoint
  → PostgreSQL
  → API response
  → React state update
  → Re-rendered UI
```

## Build and Tooling

- Vite provides the development server and production bundler.
- React 19 provides component rendering and hooks.
- Oxlint provides linting.
- TypeScript is configured but is not required by the active JavaScript application.
- `npm run dev` starts Vite on port `5173`.
- `npm run build` runs TypeScript project compilation before the Vite build.
- `npm run preview` serves the built frontend locally.

## Next Architectural Direction

The prototype should evolve into separate concerns:

- **Pages/components:** dashboard sections and reusable thread cards
- **State:** active tab, search, sort, categories, URL input, loading, and errors
- **API service:** HTTP calls for backend endpoints
- **Models:** typed or documented request and response shapes
- **Utilities/hooks:** fetching, search debounce, and state transformations
- **Tests:** component behavior and API integration coverage

Routing should remain unnecessary until the dashboard expands into multiple distinct screens.

# Frontend Improvement Todo

Use the **Status** column to track progress: `Not Started`, `In Progress`, `Completed`, or `Blocked`.

| No. | Recommendation | Status | Notes |
|---:|---|---|---|
| 1 | Choose one primary implementation language and remove duplicate/unused frontend entry points. Standardize on JavaScript or TypeScript, retain `main.jsx`/`App.jsx` or migrate completely to `main.tsx`/`App.tsx`. | Not Started | The active entry point is `main.jsx`; `main.tsx` and `App.tsx` are unused starter/demo files. |
| 2 | Split `App.jsx` into reusable components, such as `Topbar`, `StatusTabs`, `Toolbar`, `CategoryFilters`, `ThreadCard`, and `LoadMore`. | Not Started | Components currently exist only as sections in one large component. |
| 3 | Introduce frontend state for URL input, active tab, search text, selected category, sorting, and loading. | Not Started | The interface is currently static and no React state is used in `App.jsx`. |
| 4 | Replace direct `sample_data/threads.json` imports with backend API requests. | Not Started | Backend endpoints already exist for listing, searching, and fetching threads. |
| 5 | Add API service and data-model layers for thread requests and response typing. | Not Started | Keep HTTP concerns outside UI components and define clear thread structures. |
| 6 | Connect the fetch-thread form to `POST /api/threads/fetch`. | Not Started | Add request payload handling, loading feedback, success behavior, and API error handling. |
| 7 | Connect thread search and listing to `GET /api/threads/search?q=...` and `GET /api/threads`. | Not Started | Implement search states and reload behavior; debounce search if appropriate. |
| 8 | Add loading, empty, and error states for API operations. | Not Started | Prevent the UI from appearing frozen or silently failing. |
| 9 | Implement tabs, categories, sorting, save indicators, and load-more behavior. | Not Started | These controls are present in the UI but do not currently change application state. |
| 10 | Add client-side validation and accessibility improvements. | Not Started | Validate thread URLs, connect labels to inputs, manage focus, and use accessible status/error messages. |
| 11 | Remove or reorganize unused starter styles and assets. | Not Started | `App.css`, `index.css`, starter images, and icons may belong to the unused TypeScript demo. |
| 12 | Add tests for components, state transitions, filtering, search, and API interactions. | Not Started | Start with a test framework and integration tests around the primary dashboard workflow. |
| 13 | Add routing only if multiple frontend screens are introduced. | Not Started | A router is not needed for the current single-page prototype. |
| 14 | Improve responsive behavior and verify the interface across common screen sizes. | Not Started | The existing media query provides a starting point but needs visual validation. |
| 15 | Set up environment-based API configuration instead of hardcoding backend URLs. | In Progress | Added `.env.example` and local `.env` with `VITE_API_URL=http://localhost:8080`; API code integration remains. |
| 16 | Install and document the local Node/npm frontend environment. | Completed | Node `24.19.0`, npm `11.17.0`, `.nvmrc`, package engine requirements, dependencies, and setup documentation are present. |

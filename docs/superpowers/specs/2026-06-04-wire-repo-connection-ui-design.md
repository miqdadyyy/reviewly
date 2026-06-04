# Wiring the Backend API into the `/web` SPA — Design

**Date:** 2026-06-04
**Scope:** Repository connection flow + AI Connectors CRUD
**Status:** Approved (pending spec review)

## Goal

Replace the static prototype data and low-fidelity dialogs in the React SPA
(`web/`) with real, working integration against the Go/Fiber backend, focusing
on the **repository connection** flow (OAuth) and the **AI Connectors** CRUD.

## Context & Constraints

- The SPA is **served by the Go server**, not by Vite, in production. Fiber
  serves the built output:
  `fiberApp.Get("/web/*", static.New("./web/dist"))`
  in `cmd/cli/runner/http.go:63`. The app is reached at
  `http://localhost:8080/web`.
- Vite `base` is `/web/` (`web/vite.config.ts`).
- **Same origin**: SPA at `:8080/web`, API at `:8080/api/v1`. No CORS, no proxy,
  no API base URL needed at runtime — API calls use relative paths.
- The frontend is currently a **pure static prototype**: React 19 + Vite +
  shadcn/ui, **no router**, **no data-fetching library**, **no API client**, and
  **no env config**. Routing is a `useState<Screen>` switcher in `App.tsx`. Repo
  data is hardcoded in `src/data/constants.ts` (`repoRows`).
- **No authentication is currently enforced** by the backend. No
  `Authorization` header is required for these endpoints yet.
- Because Fiber serves built output, frontend changes require `bun run build` to
  appear at `:8080/web`.

## Backend API Contract (verified)

Server: Fiber v3, port `8080`, base path `/api/v1`.
Response envelope on all endpoints: `{ "metadata": {...}, "data": ..., "message": "..." }`.

### Repository / Provider (`/api/v1/repos`)

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/v1/repos/providers` | Register a VCS provider's OAuth credentials → `provider_id` |
| POST | `/api/v1/repos/connect/:provider_id` | Start OAuth → `{ authorize_url, state }` |
| GET | `/api/v1/repos/callback` | OAuth callback (backend-handled; 302 redirects to dashboard URL) |
| GET | `/api/v1/repos/` | List connected repositories |
| DELETE | `/api/v1/repos/:id` | Disconnect a connected repository |

Request/response shapes (from `internal/usecase/repo/models/repo.go`):

```go
RegisterProviderRequest {
  ProviderType string   // "github" | "gitlab" | "bitbucket"  (required)
  Name         ?string
  ClientID     string   // required
  ClientSecret string   // required
  RedirectURL  string   // required
  Scopes       []string
  BaseURL      ?string
}
RegisterProviderResponse { provider_id, provider_type, name }

ConnectResponse { authorize_url, state }

RepoResponse {
  id, provider_id, provider_type, provider_name, external_id,
  name, full_name, owner, default_branch, language,
  private (bool), html_url, last_synced_at (?time)
}
```

### AI Connectors (`/api/v1/connectors`)

| Method | Path | Purpose |
|---|---|---|
| POST | `/api/v1/connectors/` | Create connector |
| GET | `/api/v1/connectors/` | List connectors |
| GET | `/api/v1/connectors/:id` | Get connector |
| PUT | `/api/v1/connectors/:id` | Update connector |
| DELETE | `/api/v1/connectors/:id` | Delete connector |

Shapes (from `internal/usecase/aiconnector/models/ai_connector.go`):

```go
CreateConnectorRequest {
  ProviderType string   // "openai" | "anthropic" | "custom"  (required, oneof)
  Name         ?string
  APIKey       string   // required
  Model        string   // required
  BaseURL      ?string
}
UpdateConnectorRequest { Name?, APIKey?, Model?, BaseURL? }  // all optional
ConnectorResponse {
  id, provider_type, name, model, base_url,
  api_key (masked, last 4), created_at, updated_at
}
CreateConnectorResponse { id, provider_type, name, model }
```

### OAuth Flow (end-to-end)

1. Frontend registers a provider via `POST /repos/providers` (with
   `client_id` / `client_secret` / `redirect_url`) → `provider_id`.
2. Frontend calls `POST /repos/connect/:provider_id` → `{ authorize_url, state }`.
3. Frontend full-redirects the browser: `window.location.href = authorize_url`.
4. User authorizes on GitHub/GitLab/Bitbucket.
5. Provider redirects to backend `GET /repos/callback?code=...&state=...`.
6. Backend verifies signed `state` JWT (10-min TTL), exchanges the code for
   tokens, triggers async repo sync, then **302-redirects the browser** to
   `oauth.dashboard_url` = `http://localhost:8080/web/repos`
   (`config/local.yaml`; redirect issued in
   `internal/handler/http/repo.go` `HandleRepoCallback`).
7. The SPA lands on `/web/repos`; the repos query refetches and shows synced repos.

## Architecture

### 1. Backend SPA fallback (one Go change)

Fiber v3 `static.New` has **no built-in SPA fallback**; unmatched paths like
`/web/repos` return 404. Add a `NotFoundHandler` so react-router deep links and
the OAuth redirect target resolve to the SPA shell:

```go
fiberApp.Get("/web/*", static.New("./web/dist", static.Config{
    NotFoundHandler: func(c fiber.Ctx) error {
        return c.SendFile("./web/dist/index.html")
    },
}))
```

File: `cmd/cli/runner/http.go` (line 63).

### 2. Router (frontend)

- Add `react-router-dom`, `<BrowserRouter basename="/web">`.
- Routes mirror the existing `Screen` switcher: `/` (overview), `/queue`,
  `/detail` (or nested), `/repos`, `/ai`, `/pm`, `/rules`.
- Replace the `useState<Screen>` switcher in `App.tsx`; sidebar items become
  `<Link>` / `NavLink`.
- OAuth lands at `/web/repos` → resolves to the repos route.

### 3. Data layer (frontend)

- Add `@tanstack/react-query` + `axios`.
- `QueryClientProvider` wraps the app in `main.tsx`.
- `src/lib/api.ts`: shared axios instance.
  - `baseURL: "/api/v1"`.
  - Response interceptor unwraps the `{ metadata, data, message }` envelope so
    callers receive `data` directly.
  - Error interceptor normalizes failures to `{ httpCode, message }`.
- `src/lib/types.ts`: TS types mirroring the backend structs above.
- `src/lib/queries/repos.ts`:
  - `useRepos()` → GET `/repos/`
  - `useRegisterProvider()` → POST `/repos/providers`
  - `useConnectProvider()` → POST `/repos/connect/:provider_id`
  - `useDisconnectRepo()` → DELETE `/repos/:id`
  - Mutations invalidate `["repos"]`.
- `src/lib/queries/connectors.ts`:
  - `useConnectors()`, `useConnector(id)`, `useCreateConnector()`,
    `useUpdateConnector()`, `useDeleteConnector()`
  - Mutations invalidate `["connectors"]` / `["connectors", id]`.
- Query keys: `["repos"]`, `["connectors"]`, `["connectors", id]`.

### 4. Dev ergonomics

Add a Vite dev proxy so `bun run dev` (`:5173`) works against the running
backend:

```ts
server: { proxy: { "/api": "http://localhost:8080" } }
```

Production is unaffected (same-origin, served by Fiber).

## UI Wiring

### Repository connection (`screens/repositories-screen.tsx`, `App.tsx`)

- **Provider cards**: derive "connected" status from whether any repo in
  `useRepos()` has that `provider_type` (no list-providers endpoint exists).
  - No provider registered for that type → **"Set up"** → provider-registration
    dialog.
  - Provider registered → **"Connect"** → `useConnectProvider()` then
    `window.location.href = authorize_url`.
- **Provider registration dialog** (replaces the `"connect"` low-fi modal): real
  form for `provider_type` (preset), `name`, `client_id`, `client_secret`
  (password input), `redirect_url`, `scopes`, `base_url`. Submits via
  `useRegisterProvider()`; on success chains into connect.
- **Connected repositories list**: replace `repoRows` mock with `useRepos()`.
  - Loading → skeleton; empty → "No repositories connected yet."; error →
    inline message.
  - Row shows `full_name`, `provider_type`, `language`, `private`,
    `last_synced_at`, an `html_url` link, and a **Disconnect** button
    (`useDisconnectRepo()`, confirm dialog).
  - The mock `autoReview` / `trigger` / `model` columns have **no backend field**
    → **dropped** (YAGNI).
- **Post-OAuth landing**: browser lands at `/web/repos`; repos query refetches on
  mount. Optional success banner if a `?connected=1`-style hint is present.
- **Removed flows**: the manual **"Add repository"** trigger is removed (repos
  sync via OAuth, not added manually). `manage` / `edit` modals have no backend
  support → **out of scope** this pass.

### AI Connectors (`screens/ai-connectors-screen.tsx`)

- **List**: `useConnectors()` → cards/rows (name, provider_type, model, masked
  api_key). Loading skeleton, empty state, error message.
- **Create**: "Add connector" → dialog form: `provider_type`
  (`openai`/`anthropic`/`custom`), `name`, `api_key` (password, required),
  `model` (required), `base_url` (optional; relevant for `custom`). →
  `useCreateConnector()`.
- **Edit**: per-connector dialog (all fields optional) → `useUpdateConnector()`.
- **Delete**: confirm dialog → `useDeleteConnector()`.

## Shared Conventions

- **Loading**: shadcn skeletons, never a blank flash.
- **Empty**: explicit copy + primary action.
- **Error**: inline error card from normalized `{ message }`; mutation errors
  surface inside the dialog and do **not** close it on failure.
- **No optimistic updates**: invalidate-and-refetch (correct for low-traffic
  config screens).
- **Forms**: controlled inputs; client-side required validation matching backend
  `validate:"required"` tags; submit disabled until valid; secret fields
  (`client_secret`, `api_key`) use password inputs.

## Files Touched

**Go:**
- `cmd/cli/runner/http.go` — SPA fallback `NotFoundHandler`.

**Frontend (new):**
- `web/src/lib/api.ts`
- `web/src/lib/types.ts`
- `web/src/lib/queries/repos.ts`
- `web/src/lib/queries/connectors.ts`

**Frontend (modified):**
- `web/package.json` — add `react-router-dom`, `@tanstack/react-query`, `axios`.
- `web/vite.config.ts` — dev proxy.
- `web/src/main.tsx` — `QueryClientProvider`, `BrowserRouter`.
- `web/src/App.tsx` — replace state-switcher with router; remove dead repo
  modals.
- `web/src/screens/repositories-screen.tsx` — real provider/connect/list/disconnect.
- `web/src/screens/ai-connectors-screen.tsx` — real CRUD.
- `web/src/data/constants.ts` — drop `repoRows` (and connector mock if present).

## Out of Scope

Queue, detail, rules, project-management, overview screens remain on mock data.
Authentication (no backend enforcement yet). `manage` / `edit` provider modals.

## Verification

- `lsp_diagnostics` clean on all changed TS files.
- `bun run build` exits 0 (Fiber serves `web/dist`).
- `go build ./cmd/cli` after the `http.go` change.
- Optional live sanity check at `:8080/web`.

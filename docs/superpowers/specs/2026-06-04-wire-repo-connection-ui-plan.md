# Implementation Plan: Wire Repo Connection + AI Connectors into `/web` SPA

**Spec:** `docs/superpowers/specs/2026-06-04-wire-repo-connection-ui-design.md`
**Date:** 2026-06-04
**Execution model:** Subagent-driven, phase by phase. Each phase is independently verifiable.

## Conventions for All Phases

- Package manager: **bun** (repo has `bun.lock`). Use `bun add` / `bun run`.
- Path alias `@` → `web/src`. Vite base `/web/`.
- Follow existing code style: double-quote-free where the repo omits semicolons
  (prettier config present; run `bun run format` is optional, do not reformat
  unrelated files).
- API envelope: every successful response is `{ metadata, data, message }`.
  Errors return non-2xx with `{ metadata, data: null, message }` (or a
  validation payload in `data` for 422).
- TS types mirror backend structs exactly (snake_case JSON keys preserved).
- No toast library exists; use inline banners / state, not `sonner`.
- Run `bun run typecheck` (`tsc --noEmit`) after every phase that touches TS.

## Verification Commands

- Frontend types: `cd web && bun run typecheck`
- Frontend lint: `cd web && bun run lint`
- Frontend build: `cd web && bun run build`
- Backend build: `go build ./cmd/cli`
- LSP diagnostics on each changed file.

---

## Phase 0 — Dependencies & Backend SPA Fallback

**Goal:** Install deps and make deep links / OAuth redirect resolve.

**Tasks:**
1. `cd web && bun add react-router-dom @tanstack/react-query axios`
2. Edit `cmd/cli/runner/http.go` line 63. Replace:
   ```go
   fiberApp.Get("/web/*", static.New("./web/dist"))
   ```
   with:
   ```go
   fiberApp.Get("/web/*", static.New("./web/dist", static.Config{
       NotFoundHandler: func(c fiber.Ctx) error {
           return c.SendFile("./web/dist/index.html")
       },
   }))
   ```
   (Import `github.com/gofiber/fiber/v3/middleware/static` is already present.)
3. Edit `web/vite.config.ts`: add dev proxy.
   ```ts
   export default defineConfig({
     base: "/web/",
     plugins: [react(), tailwindcss()],
     resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
     server: { proxy: { "/api": "http://localhost:8080" } },
   })
   ```

**Verify:** `go build ./cmd/cli` exits 0. `web/package.json` lists the three new
deps. `bun run typecheck` still passes.

---

## Phase 1 — API Client & Type Layer

**Goal:** Typed axios client + TanStack Query hooks. No UI changes yet.

**New files:**

### `web/src/lib/api.ts`
- Create axios instance: `axios.create({ baseURL: "/api/v1", headers: { "Content-Type": "application/json" } })`.
- Response interceptor: return `response.data.data` (unwrap envelope). For
  `DELETE` / null-data endpoints, tolerate `data` being `null`.
- Error interceptor: throw a normalized object
  `{ httpCode: number, message: string }` derived from
  `error.response?.data?.message ?? error.message` and
  `error.response?.status ?? 0`.
- Export the instance as `api` and an `ApiError` type.

### `web/src/lib/types.ts`
Mirror backend structs:
```ts
export type VcsProviderType = "github" | "gitlab" | "bitbucket"
export type AiProviderType = "openai" | "anthropic" | "custom"

export interface RegisterProviderRequest {
  provider_type: VcsProviderType
  name?: string
  client_id: string
  client_secret: string
  redirect_url: string
  scopes?: string[]
  base_url?: string
}
export interface RegisterProviderResponse {
  provider_id: number; provider_type: string; name: string
}
export interface ConnectResponse { authorize_url: string; state: string }
export interface Repo {
  id: number; provider_id: number; provider_type: string; provider_name: string
  external_id: string; name: string; full_name: string; owner: string
  default_branch: string; language: string; private: boolean
  html_url: string; last_synced_at: string | null
}

export interface CreateConnectorRequest {
  provider_type: AiProviderType
  name?: string
  api_key: string
  model: string
  base_url?: string
}
export interface UpdateConnectorRequest {
  name?: string; api_key?: string; model?: string; base_url?: string
}
export interface Connector {
  id: number; provider_type: string; name: string; model: string
  base_url: string; api_key: string; created_at: string | null; updated_at: string | null
}
export interface CreateConnectorResponse {
  id: number; provider_type: string; name: string; model: string
}
```

### `web/src/lib/queries/repos.ts`
TanStack Query hooks (import `api` and types):
- `useRepos()` → `useQuery({ queryKey: ["repos"], queryFn: () => api.get<Repo[]>("/repos/") })`
  (account for the interceptor already unwrapping — typing accordingly).
- `useRegisterProvider()` → `useMutation` POST `/repos/providers`, returns
  `RegisterProviderResponse`. On success invalidate `["repos"]`.
- `useConnectProvider()` → `useMutation` POST `/repos/connect/${providerId}`,
  returns `ConnectResponse`.
- `useDisconnectRepo()` → `useMutation` DELETE `/repos/${id}`, on success
  invalidate `["repos"]`.

### `web/src/lib/queries/connectors.ts`
- `useConnectors()` → GET `/connectors/`, queryKey `["connectors"]`.
- `useConnector(id)` → GET `/connectors/${id}`, queryKey `["connectors", id]`.
- `useCreateConnector()` → POST `/connectors/`, invalidate `["connectors"]`.
- `useUpdateConnector()` → PUT `/connectors/${id}`, invalidate `["connectors"]`
  and `["connectors", id]`.
- `useDeleteConnector()` → DELETE `/connectors/${id}`, invalidate `["connectors"]`.

**Note on the interceptor + generics:** Because the response interceptor unwraps
to `data`, `api.get<T>(url)` will resolve to `T` at the call site but axios types
it as `AxiosResponse`. Implement small typed wrappers (e.g.
`apiGet<T>(url): Promise<T>`) inside `api.ts` to keep call sites clean, OR cast
in each query function. Pick one and be consistent. Recommended: typed wrappers
`apiGet`, `apiPost`, `apiPut`, `apiDelete` in `api.ts`.

**Verify:** `bun run typecheck` passes. `bun run lint` passes. No UI imports yet.

---

## Phase 2 — Providers Wiring (router + query client) in `main.tsx` / `App.tsx`

**Goal:** Replace state-switcher with react-router; wrap with QueryClient. App
still renders all existing screens.

### `web/src/main.tsx`
Wrap with `QueryClientProvider` and `BrowserRouter basename="/web"`:
```tsx
const queryClient = new QueryClient()
createRoot(...).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter basename="/web">
        <ThemeProvider>
          <TooltipProvider>
            <App />
          </TooltipProvider>
        </ThemeProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </StrictMode>,
)
```

### `web/src/data/types.ts`
Keep `Screen` union but add a path mapping, OR introduce a route table. Minimal
change: add `path: string` to `NavItem`. Decision: **add `path` to `NavItem`**
and a `screenToPath` / `pathToScreen` helper. Routes:
`overview → /`, `queue → /queue`, `detail → /detail`, `repos → /repos`,
`ai → /ai`, `pm → /pm`, `rules → /rules`.

### `web/src/data/constants.ts`
Add `path` to each `navGroups` item per the mapping above.

### `web/src/App.tsx`
- Remove `useState<Screen>`; derive active screen from `useLocation()`.
- Replace the conditional render block with `<Routes>`:
  ```tsx
  <Routes>
    <Route path="/" element={<OverviewScreen />} />
    <Route path="/queue" element={<QueueScreen />} />
    <Route path="/detail" element={<DetailScreen />} />
    <Route path="/repos" element={<RepositoriesScreen />} />
    <Route path="/ai" element={<AiConnectorsScreen />} />
    <Route path="/pm" element={<ProjectManagementScreen onOpenFlow={setPmModal} />} />
    <Route path="/rules" element={<RulesScreen onOpenFlow={setRuleModal} />} />
    <Route path="*" element={<Navigate to="/" replace />} />
  </Routes>
  ```
- `QueueScreen onOpenDetail`: replace with `useNavigate()` → `navigate("/detail")`
  (pass a prop or let QueueScreen use the hook; minimal: keep prop, pass
  `() => navigate("/detail")`).
- Header `useMemo` keyed on the current pathname instead of `screen`. The
  "+ Connect repo" overview action should `navigate("/repos")`.
- **Remove** the entire `repoModal` state and its `<Dialog>` block (repo flows
  move into the repos screen in Phase 3). Keep `pmModal` and `ruleModal`
  untouched (out of scope).

### `web/src/components/app-sidebar.tsx`
- Replace `screen` / `onChangeScreen` props with `react-router` `NavLink`s using
  `item.path`. Active state from `NavLink`'s `isActive`. Preserve all existing
  classes/styling exactly.

**Verify:** `bun run typecheck`, `bun run lint`, `bun run build` all pass.
Navigation between all screens works (manual: deep-link `/web/repos` after build
served by Go, or `bun run dev` and click through). PM and Rules modals still
function.

---

## Phase 3 — Repository Connection UI

**Goal:** Real provider register + OAuth connect + repo list + disconnect.

### `web/src/screens/repositories-screen.tsx` (rewrite)
- Drop `repoRows` import and the `onOpenFlow` prop.
- Use `useRepos()`. Derive connected providers:
  `const connectedTypes = new Set(repos.map(r => r.provider_type))`.
- **Provider cards** for `github`, `gitlab`, `bitbucket`:
  - Status label: connected if `connectedTypes.has(type)`, else "Not connected".
  - Button: opens a local `ProviderSetupDialog` (state in this component) with
    the `provider_type` preset.
- **ProviderSetupDialog** (new component, can live in same file or
  `web/src/components/provider-setup-dialog.tsx`):
  - shadcn `Dialog` + form. Fields: `name` (text, optional), `client_id`
    (required), `client_secret` (password, required), `redirect_url` (required,
    prefill `http://localhost:8080/api/v1/repos/callback`), `scopes`
    (comma-separated text → split to array), `base_url` (optional).
  - `provider_type` shown read-only (preset from the card).
  - Submit → `useRegisterProvider()`. On success, immediately call
    `useConnectProvider()` with the returned `provider_id`, then
    `window.location.href = res.authorize_url`.
  - Mutation error → inline error in the dialog; do not close on failure.
  - Required-field validation: disable submit until `client_id`,
    `client_secret`, `redirect_url` are non-empty.
- **Connected repositories list** (replace mock grid):
  - Loading → 3 skeleton rows (use a simple animated `bg-muted` block; no
    skeleton primitive exists — build a tiny inline one).
  - Error → inline error card with the normalized message.
  - Empty → "No repositories connected yet." copy.
  - Each row: `full_name`, `provider_type`, `language` (fallback "—"),
    `private ? "Private" : "Public"`, `last_synced_at` (formatted via
    `new Date(...).toLocaleString()` or "Never"), an external link to `html_url`
    (`<a target="_blank" rel="noreferrer">`), and a **Disconnect** button.
  - Disconnect → confirm `Dialog` → `useDisconnectRepo()`.
  - **Drop** the `autoReview` / `trigger` / `model` columns entirely.
- **Remove** the "Add repository" button (no manual add).
- **Post-OAuth banner**: on mount, read `useSearchParams()`. If `connected=1`,
  show a dismissible success banner ("Repositories connected"). (The backend
  redirect does not currently append this; banner is best-effort and harmless if
  absent. Do NOT change backend redirect for this.)

### `web/src/App.tsx`
- `<Route path="/repos" element={<RepositoriesScreen />} />` (no props now).

### `web/src/data/constants.ts`
- Remove the `repoRows` export.

**Verify:** `bun run typecheck`, `bun run lint`, `bun run build` pass. Manual:
repos list shows loading→empty/data; provider "Set up" opens the form;
submitting with a fake provider surfaces the backend error inline (not a crash).

---

## Phase 4 — AI Connectors CRUD UI

**Goal:** Wire list / create / edit / delete against `/connectors`.

### `web/src/screens/ai-connectors-screen.tsx` (rewrite)
- Drop `aiConnectors` mock import and the "Routing & fallback" card (it relied on
  mock priority ordering with no backend support — remove it; YAGNI).
- Use `useConnectors()`:
  - Loading → skeleton rows. Error → inline card. Empty → empty-state copy.
  - Each connector row/card: `name` (fallback to `provider_type`),
    `provider_type`, `model`, masked `api_key`, plus **Edit** and **Delete**
    buttons.
- **Create** ("Add connector" button → Dialog form):
  - Fields: `provider_type` (shadcn `Select`: openai / anthropic / custom),
    `name` (optional), `api_key` (password, required), `model` (required),
    `base_url` (optional; show hint it's for custom endpoints).
  - Submit → `useCreateConnector()`. Disable submit until `provider_type`,
    `api_key`, `model` set. Error inline; don't close on failure.
- **Edit** (per-connector Dialog):
  - All fields optional (`UpdateConnectorRequest`). Prefill from the connector
    (api_key field starts empty with placeholder "leave blank to keep").
  - Submit → `useUpdateConnector()`. Only send changed/non-empty fields.
- **Delete** (confirm Dialog) → `useDeleteConnector()`.
- Keep the existing visual layout/styling idiom (Cards, shadcn components).

### `web/src/data/constants.ts`
- Remove the `aiConnectors` export (and the now-unused `Bot` import only if no
  longer referenced — `Bot` is used in `navGroups`, so keep it).

**Verify:** `bun run typecheck`, `bun run lint`, `bun run build` pass. Manual:
connectors list loads; create/edit/delete dialogs submit and refetch.

---

## Phase 5 — Final Verification

**Goal:** Whole-system green.

**Tasks:**
1. `go build ./cmd/cli` → exit 0.
2. `cd web && bun run typecheck` → exit 0.
3. `cd web && bun run lint` → exit 0.
4. `cd web && bun run build` → exit 0 (regenerates `web/dist`).
5. `lsp_diagnostics` clean on all changed Go + TS files.
6. Confirm no leftover references to removed exports (`repoRows`, `aiConnectors`)
   via grep.
7. Confirm `App.tsx` has no dangling `repoModal` references.

**Done when:** all six commands pass and grep shows no dangling references.

---

## Dependency Order

```
Phase 0 (deps + Go fallback + proxy)
   └─> Phase 1 (api client + queries)        [needs deps]
          └─> Phase 2 (router + providers)    [needs deps; independent of Phase 1 code]
                 ├─> Phase 3 (repos UI)        [needs Phase 1 + Phase 2]
                 └─> Phase 4 (connectors UI)   [needs Phase 1 + Phase 2]
                        └─> Phase 5 (verify)
```

Phases 3 and 4 are independent of each other once 1 & 2 land — but to avoid merge
churn in shared files (`App.tsx`, `constants.ts`) they will run **sequentially**
(3 then 4) in execution.

## Rollback

All work is on the current branch; each phase is a logical unit. If a phase
fails verification after 3 attempts, revert that phase's edits
(`git checkout -- <files>`) and consult before proceeding.

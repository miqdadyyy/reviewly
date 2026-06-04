# Implementation Plan: GitHub App Manifest Provider Flow

**Spec:** `docs/superpowers/specs/2026-06-04-github-app-manifest-flow-design.md`
**Date:** 2026-06-04

## Phase 0 — Context Confirmation

Read and verify exact current code before editing:

- `internal/repository/provider/models/provider.go`
- `internal/usecase/repo/models/repo.go`
- `internal/usecase/repo/implementation/repo.go`
- `internal/handler/http/repo.go`
- `cmd/http/routes/repo.go`
- `internal/services/vcs/implementation/github.go`
- `web/src/screens/repositories-screen.tsx`
- `web/src/lib/types.ts`
- `web/src/lib/queries/repos.ts`

## Phase 1 — Backend Models + Route Contract

Add model structs in `internal/usecase/repo/models/repo.go`:

- `GithubAppManifestRequest`
- `GithubAppManifestResponse`
- `GithubAppInstallURLResponse`

Add metadata fields in `internal/repository/provider/models/provider.go`:

- `AppSlug string`
- `AppHTMLURL string`

Add routes in `cmd/http/routes/repo.go`:

- `POST /github-app/manifest`
- `GET /github-app/setup`
- `GET /github-app/install-url/:provider_id`
- `GET /github-app/install`

Add handler methods in `internal/handler/http/repo.go` for the four routes.

## Phase 2 — Backend Usecase: Manifest State + GitHub Conversion

Implement in `internal/usecase/repo/implementation/repo.go`:

- `GenerateGithubAppManifest(ctx, req)`
- `HandleGithubAppSetup(ctx, code, state)`
- `GetGithubAppInstallURL(ctx, providerID)`
- `HandleGithubAppInstall(ctx, installationID, setupAction, state)`

Implementation details:

- State tokens signed with existing JWT secret or internal signing helper.
- Use distinct state purposes:
  - `github_app_manifest`
  - `github_app_install`
- Expire state quickly (10 minutes, reuse `constant.RepoOAuthStateTTL`).
- Convert manifest code by HTTP POST to `https://api.github.com/app-manifests/{code}/conversions`.
- Store provider metadata with `AuthMode = github_app`, app id, private key PEM, webhook secret, app slug/html URL, OAuth client id/secret if returned.
- Redirect setup callback to `/web/repos?github_app_created=1&provider_id=<id>`.
- Install callback stores `installation_id`, syncs repos, redirects `/web/repos?connected=1`.

## Phase 3 — VCS GitHub Service: Installation Repository Listing

Update `internal/services/vcs/implementation/github.go`:

- For OAuth mode, keep current `/user/repos` flow.
- For GitHub App mode, use installation token and call `GET /installation/repositories`.
- Map response shape `{ repositories: [...] }` to existing repository model.
- Ensure installation token is used, not app JWT, for listing repos.

## Phase 4 — Frontend Types + Query Hooks

Update `web/src/lib/types.ts`:

- `GithubAppManifestRequest`
- `GithubAppManifestResponse`
- `GithubAppInstallURLResponse`

Update `web/src/lib/queries/repos.ts`:

- `useGithubAppManifest()`
- `useGithubAppInstallURL()`

Keep existing OAuth provider hooks for GitLab/Bitbucket.

## Phase 5 — Frontend GitHub Modal + Install Banner

Update `web/src/screens/repositories-screen.tsx`:

- GitHub `Set up` opens GitHub App modal.
- GitLab/Bitbucket still open existing OAuth setup dialog.
- Modal mirrors provided screenshot:
  - title `Github Provider` + GitHub icon
  - organization toggle
  - organization name input when enabled
  - `Create GitHub App` button
- Button calls manifest endpoint, then submits hidden form to `action_url` with `manifest`.
- Read URL params `github_app_created=1&provider_id=<id>`.
- Show install-required banner with `Install GitHub App` button.
- Button calls install-url endpoint and redirects to `install_url`.

## Phase 6 — Verification

Run:

- `go build ./cmd/cli`
- `go test ./internal/usecase/repo/implementation ./internal/services/vcs/implementation` if tests compile; otherwise targeted `go test ./...` if practical
- `cd web && bun run typecheck`
- `cd web && bun run build`
- `cd web && bun run lint` (known pre-existing shadcn fast-refresh errors may remain)
- LSP diagnostics on all modified Go/TS files
- grep for old GitHub credential-only assumptions in `repositories-screen.tsx`

## Notes / Risks

- Current backend has no auth, so signed state is the only callback binding.
- No DB migration required because metadata is encrypted JSON.
- GitHub webhook endpoint can remain placeholder/out of scope.
- App slug/html URL should be stored from conversion response for installation URL generation.


## Oracle Review Adjustments

The final implementation must incorporate these safeguards from Oracle review:

- Include `setup_url` in the GitHub App manifest and point it at the install callback.
- Set `request_oauth_on_install: false`; this flow uses installation tokens, not OAuth-on-install.
- Use strict signed-state purposes (`github_app_manifest`, `github_app_install`) and short expiry.
- Use server-built HTTPS/root URLs and fixed frontend redirect paths; do not echo user-controlled redirect URLs.
- Validate organization names before constructing the GitHub organization action URL.
- Store app slug/html URL in encrypted provider metadata.
- For installation repo sync, use installation access tokens and `/installation/repositories`.
- Keep the code structured so a one-time nonce store and async sync can be added later.


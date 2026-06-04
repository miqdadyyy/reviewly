# GitHub App Manifest Provider Flow — Design

**Date:** 2026-06-04
**Status:** Approved
**Scope:** Replace the GitHub provider setup UI with a Dokploy-style GitHub App Manifest flow while keeping GitLab/Bitbucket on the existing OAuth credential flow.

## Goal

Change the GitHub connection flow so users do not manually enter OAuth `client_id` / `client_secret`. Instead, Reviewly generates a GitHub App manifest, sends the user to GitHub to create the app, receives the generated app credentials from GitHub, then guides the user through installing the app so repositories can be synced through a GitHub App installation token.

## Reference

The UX is modeled after Dokploy’s GitHub provider modal. Dokploy uses GitHub’s **App Manifest flow**:

1. Browser submits a hidden `manifest` form field to GitHub:
   - personal account: `https://github.com/settings/apps/new?state=...`
   - organization: `https://github.com/organizations/{org}/settings/apps/new?state=...`
2. User creates the app in GitHub.
3. GitHub redirects to the app’s setup URL with `code` and `state`.
4. Backend converts `code` via `POST https://api.github.com/app-manifests/{code}/conversions`.
5. Backend stores returned app credentials.
6. User installs the app to produce `installation_id`.

## Current Reviewly Context

- The current GitHub flow is OAuth-App based: frontend registers `client_id` / `client_secret`, calls `/api/v1/repos/connect/:provider_id`, and GitHub redirects to `/api/v1/repos/callback`.
- `ProviderGithubMetadata` already has encrypted metadata fields for GitHub App credentials: `AppID`, `PrivateKey`, `InstallationID`, `WebhookSecret`, plus `OAuthApp` and `OAuth`.
- Existing repository sync must be updated for GitHub App mode because installation tokens list repositories with `GET /installation/repositories`, not `/user/repos`.
- No auth is currently enforced in the backend. The new flow should still use signed, expiring state tokens to prevent callback tampering.

## Frontend UX

### GitHub Provider Modal

When the user clicks **Set up** on the GitHub card, show a modal like the provided screenshot:

- Title: `Github Provider` plus GitHub icon.
- Description: explain that Reviewly will create and install a GitHub App.
- Toggle: `Organization?`
- If organization is enabled, show `Organization name`.
- Helper text: `Unsure if you already have an app?`
- Button: `Create GitHub App`

Button flow:

1. Call `POST /api/v1/repos/github-app/manifest`.
2. Receive `{ action_url, manifest, state }`.
3. Submit a hidden HTML form with `method=post`, `action=action_url`, and `<input name="manifest" value={manifest}>`.
4. Browser navigates to GitHub.

GitLab and Bitbucket keep the existing OAuth credential setup form.

### App Created But Not Installed

After GitHub app creation, backend redirects to:

```txt
/web/repos?github_app_created=1&provider_id=<id>
```

The repositories screen shows a banner/card:

> GitHub App created. Installation required to sync repositories.

Button: **Install GitHub App**

Click flow:

1. Call `GET /api/v1/repos/github-app/install-url/:provider_id`.
2. Redirect browser to returned `install_url`.

### Installed And Synced

After installation, backend redirects to:

```txt
/web/repos?connected=1
```

The existing success banner appears and `useRepos()` refetches repositories.

## Backend API

### Generate Manifest

`POST /api/v1/repos/github-app/manifest`

Request:

```json
{
  "organization": false,
  "organization_name": ""
}
```

Response:

```json
{
  "action_url": "https://github.com/settings/apps/new?state=<signed-state>",
  "manifest": "{...json string...}",
  "state": "<signed-state>"
}
```

If `organization=true`, `action_url` is:

```txt
https://github.com/organizations/{organization_name}/settings/apps/new?state=<signed-state>
```

Backend creates a signed, expiring state token with claims:

- `purpose: github_app_manifest`
- `organization: bool`
- `organization_name`
- `expires_at`
- nonce / issued timestamp

The manifest includes:

- `redirect_url`: `http://localhost:8080/api/v1/repos/github-app/setup` (or derived runtime URL)
- `name`: generated unique app name, e.g. `Reviewly-2026-06-04-abcdef`
- `url`: frontend/base app URL
- `hook_attributes.url`: Reviewly webhook endpoint placeholder
- `callback_urls`: setup callback URL
- `public: false`
- `request_oauth_on_install: true`
- permissions: `contents: read`, `metadata: read`, `emails: read`, `pull_requests: write`
- events: `pull_request`, `push`

### Manifest Setup Callback

`GET /api/v1/repos/github-app/setup?code=...&state=...`

Backend:

1. Verifies signed state with purpose `github_app_manifest`.
2. Exchanges manifest code with GitHub:
   `POST https://api.github.com/app-manifests/{code}/conversions`.
3. Creates a `Provider`:
   - category `vcs`
   - type `github`
   - metadata `auth_mode = github_app`
   - store `app_id`, `private_key`, `webhook_secret`, app slug/html URL, and optionally returned OAuth client id/secret.
4. Redirects to `/web/repos?github_app_created=1&provider_id=<id>`.

### Install URL

`GET /api/v1/repos/github-app/install-url/:provider_id`

Backend:

1. Loads provider and verifies it is a GitHub App provider.
2. Signs state with purpose `github_app_install` and `provider_id`.
3. Returns:

```json
{
  "install_url": "https://github.com/apps/{app_slug}/installations/new?state=<signed-install-state>"
}
```

### Installation Callback

`GET /api/v1/repos/github-app/install?installation_id=...&setup_action=install&state=...`

Backend:

1. Verifies signed state with purpose `github_app_install`.
2. Extracts `provider_id`.
3. Saves `installation_id` into provider metadata.
4. Generates an installation access token using GitHub App JWT + private key.
5. Syncs repositories using `GET /installation/repositories`.
6. Redirects to `/web/repos?connected=1`.

## Metadata Changes

Add to `ProviderGithubMetadata`:

```go
AppSlug    string `json:"app_slug,omitempty"`
AppHTMLURL string `json:"app_html_url,omitempty"`
```

No database schema migration is needed because metadata is encrypted JSON.

## Repository Sync Change

`GithubVCSService.ListRepos` must branch by auth mode:

- `oauth`: existing `/user/repos` path.
- `github_app`: call `/installation/repositories` and map the `repositories` array from GitHub’s response.

## Out Of Scope

- Full provider status listing endpoint. First pass uses URL state (`github_app_created=1&provider_id=...`) plus repository presence.
- GitHub webhook processing. The manifest includes webhook configuration, but webhook handlers can be implemented separately.
- User authentication / organization ownership enforcement. Current backend has no auth layer.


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


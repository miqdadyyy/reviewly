# Reviewly

**Reviewly** is a self-hostable, AI-powered code review platform. It connects to your Git providers (GitHub, GitLab, Bitbucket), listens for pull-request webhooks, runs the diff through a configurable LLM, and posts provider-native inline review comments, a summary comment, and a merge-gate check/status back on the pull request.

It runs as a single service that exposes an HTTP API, a background worker, and an embedded message queue together, plus a web dashboard served from the same server.

---

## Table of Contents

- [What Reviewly Does](#what-reviewly-does)
- [How It Works](#how-it-works)
- [Architecture](#architecture)
- [Quick Start (Docker Compose)](#quick-start-docker-compose)
- [Run with Docker](#run-with-docker)
- [Configuration](#configuration)
- [Endpoints & Dashboard](#endpoints--dashboard)
- [Operating the Service](#operating-the-service)
- [Production Notes](#production-notes)
- [Development](#development)
- [Releasing](#releasing)

---

## What Reviewly Does

Reviewly automates pull-request reviews end-to-end:

1. **Connect a Git provider** — register a VCS provider (GitHub App / OAuth / Personal Access Token) and connect the repositories you want reviewed.
2. **Configure an AI connector** — register an LLM provider (OpenAI-compatible, Anthropic, or a custom proxy) and assign one per repository.
3. **Pick a review method** — choose how diffs are analyzed (see [Review methods](#review-methods)) and optionally define repository-specific review rules.
4. **Receive webhooks** — when a PR is opened or updated, the Git provider notifies Reviewly.
5. **Review & report** — Reviewly fetches the diff, sends it to the configured LLM, keeps the most severe findings (at most 3 per file and 10 per pull request), posts inline comments plus a summary, and sets a merge-gate check named `reviewly`. By default, `high` or `critical` findings fail the check; each repository can configure the blocking threshold from Review Rules.

| Category | Supported Providers |
|---|---|
| **Version Control (VCS)** | GitHub, GitLab, Bitbucket |
| **AI / LLM** | OpenAI (and any OpenAI-compatible endpoint: LiteLLM, vLLM, Ollama, Azure OpenAI), Anthropic, custom proxy |
| **Project Management** *(planned)* | Jira, Linear, ClickUp |

Provider credentials, LLM API keys, and OAuth secrets are **never** stored in plain config — they are encrypted at rest in the database.


### Review methods

Every method makes one LLM call per unit of work and caps the result at 3 comments per call and 10 per pull request.

| Method | What the model sees | Best for |
| --- | --- | --- |
| `diff_only` | The diff of each changed file | Fast, cheap feedback on small pull requests |
| `file_by_file` | The diff plus the full file | Everyday reviews where surrounding code matters |
| `two_pass` | A cheap triage call per file, then the diff plus the full file for flagged files | Large pull requests where most files are routine |
| `dependency_aware` | The diff, the full file and the diffs of related files changed in the same pull request | Changes that span files, such as a new signature and its callers |
| `semantic_chunk` | Groups of nearby hunks with the lines of code around them | Very large files that the other methods skip |

`dependency_aware` relates files by name (same directory, or one diff mentions the other file or its package) and only looks at files changed in the pull request. `semantic_chunk` chunks by line windows around each hunk; it does not use embeddings.

---

## How It Works

```text
                        ┌──────────────────────────────────────────────┐
   Git provider ──────► │  HTTP API                                     │
   (PR webhook)         │  POST /api/v1/git/webhook/<provider>          │
                        │   1. verify the webhook signature (see note)  │
                        │   2. parse the normalized PR event            │
                        │   3. match an active connected repository     │
                        │      that has an AI connector assigned        │
                        │   4. create a "queued" merge-gate check       │
                        │   5. enqueue a review job onto the queue       │
                        └──────────────────────┬───────────────────────┘
                                               │  (NATS JetStream)
                                               ▼
                        ┌──────────────────────────────────────────────┐
                        │  Background Worker                            │
                        │   1. mark the review "analyzing"              │
                        │   2. update the check -> in progress          │
                        │   3. fetch the PR diff / changed files        │
                        │   4. review each chunk via the LLM            │
                        │      (with retry + backoff)                   │
                        │   5. keep the most severe findings            │
                        │   6. post inline comments + a summary         │
                        │   7. finalize the check                       │
                        │      (fails by configured severity threshold) │
                        │   8. persist the review + findings            │
                        └──────────────────────────────────────────────┘
```

- The webhook endpoint is intentionally fast: it verifies, parses, and enqueues, then returns immediately.
- The heavy lifting (diff fetch, LLM calls, comment posting) happens asynchronously in the worker, so slow provider/LLM APIs never block webhook delivery.
- Only repositories switched to **active** on the Repositories screen are reviewed. Newly synced repositories start inactive.
- A pull request that already has a review running for the same head commit is not queued twice.
- A failing review job is retried up to 3 times, then the review is marked `failed`.
- **Webhook signatures** are verified when the provider has a webhook secret stored, which today means GitHub App connections. OAuth-mode GitHub, GitLab, and Bitbucket connections have no secret yet, so their webhooks are accepted unverified (a warning is logged).

---

## Architecture

Reviewly is a single deployable unit that internally runs **three cooperating components** in one process:

| Component | Responsibility |
|---|---|
| **HTTP API** | Serves the REST API, receives webhooks, and serves the dashboard. |
| **Worker** | Consumes review jobs from the message queue and performs the actual review. |
| **Message Queue** | Decouples webhook intake from review processing (NATS JetStream; can run embedded inside the process). |

```text
            ┌─────────────────────────────────────────────┐
            │                Reviewly (one process)        │
            │                                              │
   client ──┼─► HTTP API ──► Message Queue ──► Worker ──┐   │
   webhook  │      │              ▲                     │   │
            │      │              └─────── enqueue ──────┘   │
            │      ▼                                   ▼     │
            │   Dashboard                          Database  │
            │   (static web)              (SQLite or Postgres)│
            └─────────────────────────────────────────────┘
                         │                         │
                         ▼                         ▼
                  Git providers              LLM providers
              (GitHub/GitLab/Bitbucket)   (OpenAI/Anthropic/…)
```

**Key design points**

- **Single binary, three roles.** The HTTP server, worker, and (optionally) an embedded NATS server boot together and shut down together. If any one fails on startup, the others stop gracefully.
- **Pluggable providers.** Git and LLM integrations sit behind a common interface, so adding or swapping a provider does not change the review workflow.
- **Stateless workers.** All durable state lives in the database and the message queue, so the service can be restarted safely.
- **Secrets encrypted at rest.** Tokens and API keys are stored AES-encrypted using a configured key.
- **Database flexibility.** Runs on **SQLite** out of the box (zero setup, great for single-node) or **PostgreSQL** (with optional read replicas) for larger deployments. The schema is created/updated automatically on startup.

---

## Quick Start (Docker Compose)

This is the fastest way to get a running instance. It uses SQLite and an embedded message queue — no external database or NATS server required.

### 1. Create your environment file

```bash
cp .env.sample .env
```

Open `.env` and replace every `CHANGE_ME` value. Generate secrets with, for example, `openssl rand -hex 32`. At minimum set:

| Variable | What to put there |
|---|---|
| `ENCRYPTION__DATABASE_IV_KEY` | Master key that encrypts stored provider tokens and API keys. Keep it safe; changing it later makes stored secrets unreadable. |
| `JWT__SECRET_KEY`, `JWT__REFRESH_SECRET_KEY` | Long random strings. |
| `FLAGGO__AUTH__USERNAME`, `FLAGGO__AUTH__PASSWORD` | Login for the feature-flag UI. |
| `HTTP_APP__PUBLIC_URL` | The URL your Git provider can reach, e.g. `https://reviewly.example.com`. |
| `OAUTH__DASHBOARD_URL` | `<public url>/web/git`. |

> Every value maps to a config key using **double-underscore** notation for nested keys (e.g. `worker_app.nats.url` → `WORKER_APP__NATS__URL`). See [Configuration](#configuration).

### 2. Start it

The bundled `docker-compose.yaml` reads `.env` and keeps data in a named volume mounted at `/app/storage`.

```bash
docker compose up -d            # pull the published image
docker compose up -d --build    # or build from this checkout
```

The image defaults to `miqdadyyy/reviewly:latest`; set `REVIEWLY_IMAGE` to use a different name or tag.

To follow logs and stop:

```bash
docker compose logs -f
docker compose down          # stop (keeps the storage volume)
docker compose down -v       # stop and delete persisted data
```

### 3. First-time setup in the dashboard

Open `http://localhost:8080/` (it redirects to `/web/`). The Overview page shows the same checklist:

1. **AI Connectors** — add an LLM connector and test it.
2. **Repositories** — connect a Git provider, then switch on the repositories you want reviewed.
3. Point the provider's webhook at `<public url>/api/v1/git/webhook/<github|gitlab|bitbucket>` (GitHub App connections configure this for you).
4. Open or update a pull request. The review appears under **Reviews** and on the pull request.

---

## Run with Docker

```bash
docker run -d \
  --name reviewly \
  --env-file .env \
  -p 8080:8080 \
  -v reviewly-storage:/app/storage \
  miqdadyyy/reviewly:latest
```

To build the image yourself, run `docker build -t reviewly .` and use `reviewly` as the image name.

The container starts the HTTP API, the worker, and the embedded message queue together. It listens on port `8080`, serves the dashboard at `/web/`, and reports health at `/healthz` (used by the image's `HEALTHCHECK`).

### Using PostgreSQL instead of SQLite

For multi-node or higher-throughput deployments, point Reviewly at PostgreSQL by changing the database section of your `.env`:

```dotenv
DATABASE__DRIVER=postgres
DATABASE__DSN=host=db user=postgres password=postgres dbname=reviewly port=5432 sslmode=disable
DATABASE__MAX_IDLE_CONNECTIONS=10
DATABASE__MAX_OPEN_CONNECTIONS=100
```

Example Compose snippet adding a Postgres service:

```yaml
services:
  app:
    # ...as above...
    env_file:
      - .env
    depends_on:
      - db

  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_DB: reviewly
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes:
      - reviewly-db:/var/lib/postgresql/data

volumes:
  reviewly-storage:
  reviewly-db:
```

The database schema is created and migrated automatically on first boot — no migration step is required.

---

## Configuration

Reviewly is configured through environment variables (ideal for containers) or YAML files. Both map to the same set of keys.

**How configuration is resolved**

- `APP_ENV` selects the base config profile (default `local`; use `production` in containers).
- Environment variables override any value using **double-underscore** notation for nested keys:
  - `app.name` → `APP__NAME`
  - `database.driver` → `DATABASE__DRIVER`
  - `worker_app.nats.url` → `WORKER_APP__NATS__URL`
  - `http_app.public_url` → `HTTP_APP__PUBLIC_URL`

**Configuration sections**

| Section | Purpose |
|---|---|
| `app` | Application name. |
| `database` | Driver (`sqlite` / `postgres`), DSN or discrete connection fields, pool limits, SQLite path, optional read replicas. |
| `http_app` | Bind host/port, `public_url` (the externally reachable URL providers call back to), debug toggle, feature-flag UI toggle. |
| `worker_app` | Message-queue provider (`nats`) and NATS connection / embedded-server settings. |
| `flaggo` | Feature-flag store (`file` / `redis`) and dashboard auth. |
| `redis` | Optional Redis connection (cache / flag store). |
| `storage` | S3-compatible object storage (endpoint, keys, bucket, region). |
| `jwt` | Secret keys and token expiration. |
| `encryption` | Key used to encrypt sensitive data (provider tokens, API keys) at rest. **Set a strong value.** |
| `oauth` | `dashboard_url` the OAuth callback redirects to after connecting a provider. |
| `log` | File logging and rotation. |

**Important values to set for any real deployment**

- `ENCRYPTION__DATABASE_IV_KEY` — encrypts all provider secrets; treat it like a master key and never rotate it casually.
- `JWT__SECRET_KEY` / `JWT__REFRESH_SECRET_KEY` — long random strings.
- `HTTP_APP__PUBLIC_URL` and `OAUTH__DASHBOARD_URL` — must be the real public URL so OAuth callbacks and webhooks resolve correctly.
- `FLAGGO__AUTH__USERNAME` / `FLAGGO__AUTH__PASSWORD` — protects the feature-flag UI.

The full set of available variables lives in [`.env.sample`](.env.sample).

---

## Endpoints & Dashboard

Once running, the service exposes:

| URL | Purpose |
|---|---|
| `/web/` | Web dashboard (connect providers, configure connectors, browse reviews). `/` redirects here. |
| `/healthz` | Liveness check; returns `200` when the HTTP server is up. |
| `/api/v1` | REST API base. |
| `/api/v1/git/webhook/<provider>` | Inbound webhook endpoint for `github` / `gitlab` / `bitbucket`. Point your provider's webhook here. |
| `/utility/flaggo` | Feature-flag UI (when enabled). |

The merge-gate check posted on pull requests is named **`reviewly`**. By default it turns red when a `high` or `critical` issue is found; the per-repository Review Rules screen can raise, lower, or disable that blocking threshold.

> When configuring a provider's webhook, use your public base URL plus the webhook path, e.g. `https://reviewly.example.com/api/v1/git/webhook/github`.

---

## Operating the Service

**Health & lifecycle**

- The process boots the API, worker, and queue together and shuts them down cleanly on `SIGINT`/`SIGTERM` (Docker stop).
- Restarting is safe at any time — durable state is in the database and the queue's store directory.

**Persistence**

- With SQLite + embedded NATS, persist `/app/storage` (the database file, NATS store, and flag file all live here). The Compose/Docker examples above mount a named volume for exactly this reason.
- With PostgreSQL, persist the Postgres data volume; the queue store still lives under `/app/storage`.

**Backups**

- Back up the database (SQLite file or Postgres dump) and the `/app/storage` directory.
- The encryption key (`ENCRYPTION__DATABASE_IV_KEY`) is required to decrypt stored secrets — back it up securely and separately.

---

## Production Notes

- **Restrict access.** The dashboard and REST API have no login. Do not expose them to the public internet: put them behind a VPN, an authenticating reverse proxy, or an IP allow-list, and expose only `/api/v1/git/webhook/*` and the OAuth callback paths under `/api/v1/git/` to your Git provider.
- **Run behind TLS.** Terminate HTTPS at a reverse proxy (nginx, Caddy, Traefik) or your platform's load balancer, and set `HTTP_APP__PUBLIC_URL` to the public `https://` URL.
- **Set `APP_ENV=production`** to get production error handling (internal errors are not leaked to clients).
- **Turn off debug** (`HTTP_APP__DEBUG=false`) and secure the feature-flag UI in production.
- **Scaling.** For a single node, SQLite + embedded NATS is sufficient. To scale out, move to PostgreSQL and an external NATS server so multiple instances can share state and review jobs.
- **Secrets management.** Inject secrets via your platform's secret store rather than committing them; the provided `.env` workflow is a convenient default for self-hosting.

---

## Development

Requirements: Go 1.26, [Bun](https://bun.sh), and a C toolchain (the SQLite driver needs CGO).

```bash
make mod                                         # download Go dependencies
WORKER_APP__NATS__EMBEDDED__ENABLE=true make run # API + worker + embedded queue on :8080
cd web && bun install && bun run dev             # dashboard dev server, proxies /api to :8080
```

`make run` uses `config/local.yaml`, which expects a NATS server on `127.0.0.1:4222` unless the embedded one is enabled as above.

Checks that CI runs:

```bash
make lint                        # golangci-lint
make cover                       # Go tests with coverage (CI requires 60%)
cd web && bun run lint && bun run build
```

Conventions for contributors are in [`CLAUDE.md`](CLAUDE.md).

## Releasing

`.github/workflows/docker.yaml` builds the image on every pull request and publishes it to Docker Hub from `main` (`latest`) and from `v*` tags (`1.2.3`, `1.2`), for `linux/amd64` and `linux/arm64`.

It needs two repository secrets: `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN` (a Docker Hub access token). The image is pushed as `<DOCKERHUB_USERNAME>/reviewly`.

```bash
git tag v1.0.0 && git push origin v1.0.0
```

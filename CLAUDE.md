# CLAUDE.md

Development guide and conventions for **Reviewly** — an AI-powered code review platform.

Reviewly connects to Git providers (GitHub/GitLab/Bitbucket), receives pull-request webhooks, reviews diffs with a configurable LLM connector, and posts provider-native inline comments, a summary comment, and a merge-gate check. It ships as a single `cli` binary running the HTTP API + background worker + embedded NATS, plus a React/Vite dashboard served from `./web/dist`.

## Build & Run

```bash
make mod              # Download Go dependencies
make wire             # Generate Wire DI code (run after changing cmd/cli/wire.go)
make run              # Start HTTP + worker + embedded NATS together
make cli              # Run the CLI (no args -> shows available commands)
make build            # Build frontend (bun) AND cli binary
make build-cli        # Build Go binary only -> ./bin/cli
make build-web        # Build frontend only -> web/dist
make lint             # Run golangci-lint
make cover            # Run tests with coverage
make mock             # Regenerate mocks (mockery)
```

Direct CLI lifecycle commands:

```bash
go run ./cmd/cli/ start              # Start background (daemonized) runtime
go run ./cmd/cli/ start --foreground # Start attached runtime (HTTP + worker + NATS)
go run ./cmd/cli/ stop               # Stop background runtime
go run ./cmd/cli/ restart            # Restart background runtime
go run ./cmd/cli/ status             # Show PID, uptime, CPU, memory, service status
```

`start` boots NATS, HTTP, and the worker concurrently via `errgroup` with fail-fast semantics; if one fails the others shut down gracefully. `SIGINT`/`SIGTERM` triggers the same clean shutdown. There is **no cron service** in the current runtime.

## Project Layout

```
cmd/cli/main.go         CLI entrypoint (urfave/cli v2)
cmd/cli/wire.go         Unified Wire provider sets (CLI + HTTP + worker)
cmd/cli/wire_gen.go     Generated Wire code — DO NOT EDIT manually
cmd/cli/command.go      CLI command registration/aggregation
cmd/cli/commands/       CLI command implementations (start/stop/restart, status, example)
cmd/cli/runner/         Runtime orchestration (RunAll), HTTP/worker/NATS runners, daemon, status
cmd/cli/ui/             Lip Gloss terminal rendering helpers
cmd/http/routes/        Fiber route registration per domain
internal/handler/       Transport layer (http, worker, cli)
internal/usecase/       Business logic layer
internal/repository/    Data access layer (GORM)
internal/services/      External integrations behind factory interfaces (git, llm, review, project_management)
internal/entity/        Domain entities and shared response models
internal/constant/      Application-wide constants
internal/middleware/    Middleware per transport (http, cron)
internal/pkg/           Internal shared packages (config, errors, log, pubsub, response, validator,
                        repository, provider, cache, encryption, jwt, mask, graceful, str, storage)
config/                 YAML config files (loaded by APP_ENV, default: local)
web/                    React + Vite + shadcn/ui dashboard (served from web/dist)
docs/                   Design specs and implementation plans
```

> Database schema is managed via **GORM `AutoMigrate`** in `internal/pkg/provider/database.go`. There are **no SQL migration files** and no `tools/migrations/` directory.

## Architecture Conventions

### Clean Architecture Layers

```
Handler → Usecase → Repository
                 ↘  Service (external: VCS / LLM / review-method)
```

- **Handler**: Transport-specific request handling. Never contains business logic.
- **Usecase**: Business rules. Depends on repository and service interfaces, never on concrete implementations.
- **Repository**: Data access. Embeds the shared `BaseRepository` and uses GORM.
- **Service**: External integrations (Git providers, LLMs, review strategies) behind **factory interfaces** so each provider has one swappable implementation.

All layers communicate through **interfaces**. Dependencies are injected via Google Wire at compile time.

### Adding a New Domain Feature

1. **Define the repository interface** in `internal/repository/<domain>/interface.go`
2. **Create GORM models** in `internal/repository/<domain>/models/`
3. **Implement the repository** in `internal/repository/<domain>/implementation/`
4. **Define the usecase interface** in `internal/usecase/<domain>/interface.go`
5. **Create usecase request/response models** in `internal/usecase/<domain>/models/`
6. **Implement the usecase** in `internal/usecase/<domain>/implementation/`
7. **(Optional) Add an external service** in `internal/services/<service>/` with a factory + interface in `interface.go` and implementation in `implementation/`
8. **Create handlers** in `internal/handler/<transport>/` (e.g., `internal/handler/http/`)
9. **Register routes** in `cmd/http/routes/<domain>.go` and wire the group in `cmd/cli/runner/http.go`
10. **Register any new GORM model** for AutoMigrate in `internal/pkg/provider/database.go`
11. **Wire it up** — add providers to the appropriate set in `cmd/cli/wire.go` and run `make wire`

### Interface Naming

- Interfaces are prefixed with `I`: `IReviewUsecase`, `IProviderRepository`, `IGitService`, `IGitFactory`, `IPubSub`, `IJWTClient`
- Interface files are always named `interface.go` in the domain package root
- Implementations live in a sibling `implementation/` directory
- Factories (services) follow `IXxxFactory` with a `ForProvider`/`ForMethod` selector returning `IXxxService`

### Constructor Pattern

All constructors follow `NewXxx(deps...) InterfaceType`:

```go
func NewReviewUsecase(
    providerRepository providerrp.IProviderRepository,
    reviewRepository reviewrp.IReviewRepository,
    gitFactory gitsvc.IGitFactory,
    llmFactory llmsvc.ILLMFactory,
    pubsubClient pubsub.IPubSub,
) reviewuc.IReviewUsecase {
    return &ReviewUsecase{
        providerRepository: providerRepository,
        reviewRepository:   reviewRepository,
        gitFactory:         gitFactory,
        llmFactory:         llmFactory,
        pubsubClient:       pubsubClient,
    }
}
```

Constructors return the **interface type**, not the concrete struct.

### Handler and Validation Pattern

- Validation is handled at the **handler layer**, not repeated in usecases.
- Use [go-playground/validator v10](https://github.com/go-playground/validator) through `internal/pkg/validator/`.
- Use Fiber HTTP status constants (`fiber.StatusOK`, `fiber.StatusBadRequest`, etc.), not `net/http` constants (`http.StatusOK`).
- Attach validation tags to **usecase models** in `internal/usecase/<domain>/models/`:

```go
type CreateThingRequest struct {
    Name        string      `json:"name" validate:"required"`
    CallbackURL null.String `json:"callback_url"`
}
```

- Optional request values should use `gopkg.in/guregu/null.v4` where callers need to distinguish omitted/null values from present values.
- Handlers bind, validate, then call the usecase:

```go
func (h *Handler) HandleCreateThing(ctx fiber.Ctx) error {
    var req thingucm.CreateThingRequest
    if err := ctx.Bind().Body(&req); err != nil {
        return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
    }

    if err := h.validator.ValidateStruct(req); err != nil {
        return response.New(fiber.StatusUnprocessableEntity, "validation failed", err).Render(ctx)
    }

    resp, errs := h.thingUsecase.Create(ctx.Context(), req)
    if errs != nil {
        return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
    }
    return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}
```

- Usecases should assume handler-level validation already ran. Do not duplicate `required`, empty-string, or basic shape validation in usecases.
- Usecases should only enforce business rules and invariants that cannot be expressed as request validation tags.

### Routes

Routes are registered per domain in `cmd/http/routes/<domain>.go` and grouped under `/api/v1` in `cmd/cli/runner/http.go`:

```go
// cmd/http/routes/review.go
func InitReviewRouter(router fiber.Router, h *http.Handler) {
    router.Get("/", h.HandleGetReviewList)
    router.Get("/:id", h.HandleGetReviewDetail)
}

// cmd/cli/runner/http.go
reviewRouter := apiV1.Group("/reviews")
routes.InitReviewRouter(reviewRouter, app.HTTPHandler)
```

The dashboard SPA is served at `/web/*` from `./web/dist`. Inbound VCS webhooks land at `POST /api/v1/git/webhook/:provider`.

### Constants

All application constants belong under `internal/constant/`.

- Do **not** define `const` values in service, usecase, or repository packages.
- Group constants by domain/purpose. Current files include:
  - `internal/constant/provider.go` — provider categories (`vcs`/`ai`/`project_management`), types (`github`, `openai`, ...), auth modes
  - `internal/constant/git.go` — Git/VCS URLs, timeouts, paging, webhook event/check enums, status codes (`200` active)
  - `internal/constant/llm.go` — LLM defaults (base URLs, models, retries/backoff, token heuristics)
  - `internal/constant/review.go` — review methods, severities, statuses, default prompts
  - `internal/constant/setting.go` — setting types and keys
  - `internal/constant/pubsub.go` — topic/channel names
  - `internal/constant/worker.go` — worker provider names (`nats`, ...)
  - `internal/constant/context.go` — context keys
- Service/usecase/repository code should reference constants via the `constant` package:

```go
time.Now().Add(constant.GitOAuthStateTTL)
if provider.Type == constant.ProviderTypeGitHub { ... }
```

### Import Aliasing

When importing domain packages, rename them using the pattern `<domain><layer><sublevel>`:

**Usecase layer** (`uc`):

```
internal/usecase/review/                  → reviewuc
internal/usecase/review/models/           → reviewucm
internal/usecase/review/implementation/   → reviewuci
```

**Repository layer** (`rp`):

```
internal/repository/provider/               → providerrp
internal/repository/provider/models/        → providerrpm
internal/repository/provider/implementation/→ providerrpi
```

**Service layer** (`sv`):

```
internal/services/git/               → gitsvc (or gitsv)
internal/services/git/models/        → gitsm
internal/services/git/implementation/→ gitsvi
```

Full import example:

```go
import (
    providerrp  "github.com/miqdadyyy/reviewly/internal/repository/provider"
    providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
    providerrpi "github.com/miqdadyyy/reviewly/internal/repository/provider/implementation"

    reviewuc  "github.com/miqdadyyy/reviewly/internal/usecase/review"
    reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
    reviewuci "github.com/miqdadyyy/reviewly/internal/usecase/review/implementation"

    gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
    gitsm  "github.com/miqdadyyy/reviewly/internal/services/git/models"
    gitsvi "github.com/miqdadyyy/reviewly/internal/services/git/implementation"

    httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
    httphandler    "github.com/miqdadyyy/reviewly/internal/handler/http"
)
```

Summary table:

| Directory level            | Usecase | Repository | Service       |
|----------------------------|---------|------------|---------------|
| `<domain>/`                | `uc`    | `rp`       | `svc` / `sv`  |
| `<domain>/models/`         | `ucm`   | `rpm`      | `sm`          |
| `<domain>/implementation/` | `uci`   | `rpi`      | `svi`         |

## Error Handling

Custom error type in `internal/pkg/errors/`:

```go
type IError interface {
    Error() string
    GetHttpCode() int
    GetMessage() string
    GetSysMessage() error
}

// Create errors with HTTP status codes:
errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
```

Usecases return `errors.IError` (not stdlib `error`). Handlers use `err.GetHttpCode()` and `err.GetMessage()` for response formatting.

Custom reusable errors must be declared in `internal/pkg/errors/constant.go` (stdlib `errors.New`):

```go
var (
    ErrUnsupportedProvider = errors.New("unsupported provider type")
    ErrProviderNotFound    = errors.New("provider not found")
    ErrConnectorNotFound   = errors.New("ai connector not found")
    ErrPullRequestNotFound = errors.New("pull request not found")
)
```

Use these error variables from usecases/services instead of creating static custom errors inline with `fmt.Errorf`.

```go
if unsupported {
    logger.Errorf("unsupported provider type: %s", req.ProviderType)
    return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
}
```

For `errors.IError` local variables, use the name `errs`. Keep stdlib errors as `err`.

```go
provider, errs := u.loadProvider(ctx, providerID)
if errs != nil {
    logger.Errorf("failed to load provider %d: %s", providerID, errs.Error())
    return nil, errs
}

if err := u.providerRepo.Create(ctx, provider); err != nil {
    logger.Errorf("failed to create provider: %s", err.Error())
    return nil, errors.New(fiber.StatusInternalServerError, err)
}
```

Error logging is mandatory when an error is handled. Use `logger.Errorf` directly with format arguments; do not wrap `fmt.Sprintf` inside `logger.Error`.

## HTTP Response Format

All HTTP responses use `internal/pkg/response/`:

```go
response.New(fiber.StatusOK, "OK", data).Render(ctx)
```

For HTTP status codes, always import/use Fiber constants. Do **not** import `net/http` only for status codes.

```go
// Correct
response.New(fiber.StatusOK, "OK", data).Render(ctx)
errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)

// Wrong
response.New(http.StatusOK, "OK", data).Render(ctx)
errors.New(http.StatusBadRequest, errors.ErrUnsupportedProvider)
```

Response JSON shape:

```json
{
  "metadata": {
    "request_uuid": "...",
    "latency": "1.23ms"
  },
  "data": { ... },
  "message": "OK"
}
```

## Configuration

- Config structs: `internal/pkg/config/entity.go`
- Config loader: `internal/pkg/config/config.go` (Viper-based)
- Config files: `config/<env>.yaml` (`local.yaml`, `production.yaml`)
- `APP_ENV` selects the config file (default: `local`)
- Environment variables override config via double-underscore notation (`DATABASE__DSN`)
- `-config` flag overrides the config file path entirely

Top-level sections: `app`, `database`, `http_app`, `worker_app`, `flaggo`, `redis`, `storage`, `jwt`, `encryption`, `oauth`, `log`.

> Provider credentials, LLM API keys, and OAuth secrets are **not** stored in YAML — they live encrypted in the database (`providers.metadata`, AES-encrypted with `encryption.database_iv_key`).

## Wire (Dependency Injection)

The project uses a unified `cmd/cli/wire.go` graph for CLI, HTTP, and worker handlers. Providers are grouped into sets:

```go
var (
    PkgSet = wire.NewSet(
        provider.ProvideConfig,
        provider.ProvideValidator,
        provider.ProvideDatabase,
        provider.ProvidePubSub,
        provider.ProvideAppLogger,
        provider.ProvideEncryptionProvider,
        provider.ProvideJWTClient,
        provider.ProvideFlaggo,
        provider.ProvideCache,
        pkgrepository.NewBaseRepository,
    )

    ServiceSet = wire.NewSet(
        gitsvi.NewGitFactory,
        llmsvi.NewLLMFactory,
        reviewsvi.NewReviewMethodFactory,
    )

    RepoSet = wire.NewSet(/* ...NewXxxRepository */)
    UsecaseSet = wire.NewSet(/* ...NewXxxUsecase */)

    AllSet = wire.NewSet(
        PkgSet, ServiceSet, RepoSet, UsecaseSet,
        httphandler.NewHandler,
        workerhandler.NewHandler,
        clihandler.NewHandler,
        httpmiddleware.NewHttpMiddleware,
        wire.Struct(new(runner.App), "*"),
    )
)
```

After modifying `wire.go`, always run `make wire` to regenerate `wire_gen.go`.

**Never edit `wire_gen.go` manually.**

## PubSub (Message Queue)

Abstracted behind `internal/pkg/pubsub.IPubSub` (`Publish` / `Subscribe` / `Start` / `Stop`). The only implemented backend is:

- **NATS JetStream** (`internal/pkg/pubsub/nats_jetstream/`)

Provider selection is config-driven via `worker_app.provider`. `ProvidePubSub` currently supports `constant.WorkerProviderNATS` and **panics** for any other value. An embedded NATS server can be enabled via `worker_app.nats.embedded.enable`.

Subscribe with options (registered in `cmd/cli/runner/worker.go`):

```go
app.Subscribe(ctx, constant.PubSubTopicAnalyzeSourceCode, handler.HandleProcessAnalyzeSourceCode,
    pubsub.WithGroup(constant.PubSubChannelProcessAnalyzeSourceCode),
)
```

## Database

- ORM: GORM with Postgres and SQLite drivers
- Read replica support via `gorm.io/plugin/dbresolver`
- **Schema migrations: GORM `AutoMigrate`** in `internal/pkg/provider/database.go`. Register new models there. No SQL migration files exist.
- Base repository: `internal/pkg/repository/` provides `GetDatabaseInstance(opts...)`, cache/encryption accessors, and an `EncryptedField[T]` GORM Scanner/Valuer for AES-encrypted columns
- GORM models go in `internal/repository/<domain>/models/`

Current auto-migrated tables: `providers`, `repositories`, `reviews`, `review_result_items`, `settings`.

## Middleware

### HTTP (Fiber)

- `RequestMetaMiddleware()` (`internal/middleware/http/meta.go`) — injects request UUID and start time into context (applied globally)
- `NewHttpMiddleware(jwtClient)` (`internal/middleware/http/middleware.go`) — middleware struct holding the JWT client (wired; auth is not currently applied to the API routes)
- Global Fiber built-ins in `cmd/cli/runner/http.go`: recover, CORS, logger (piped to the app logger)

### Cron

- cron interceptors exist in `internal/middleware/cron/` (logger), but no cron service is started by the current runtime.

## Context Keys

Defined in `internal/constant/context.go` as typed `ContextKey` strings:

- `ContextRequestUUID`, `ContextRequestStartTime`, `ContextRequestFinishTime`
- `ContextWorkerConsumerName`, `ContextWorkerMessageID`, `ContextWorkerTopic`
- `ContextUserID`
- `ContextCronName`

## Logging

Structured logging via Logrus with context propagation:

```go
logger := log.WithContext(ctx)
logger.Info("message")
logger.Errorf("error message: %s", err.Error())
```

The runtime uses a unified app logger provider in `internal/pkg/provider/logger.go`, which propagates context keys (request UUID, user ID, worker message ID, etc.) into structured logs.

## Testing

```bash
make cover    # Run tests with coverage (excludes cmd/, pkg/, usecase/example, constant/, entity/, mocks, models)
```

Coverage excludes non-logic packages. Test files use `*_test.go` convention with `testify`. Mocks are generated by `mockery` (`make mock`) into each package's `mocks/` directory.

### Unit Test Pattern

Use table-driven unit tests for usecases and repositories. Follow the pattern in `internal/usecase/review/implementation/review_test.go`:

- Test files live beside the implementation: `internal/usecase/<domain>/implementation/<domain>_test.go`.
- Use `testing` + `testify/assert` (+ `testify/mock`).
- Use generated mocks from each dependency package, for example:
  - `internal/repository/<domain>/mocks`
  - `internal/services/<service>/mocks`
- Define test cases with:
  - `name`
  - `args`
  - expected response
  - expected `errors.IError` named `wantErrs`
  - `mock func(args args)` to configure dependency expectations

Example shape:

```go
func TestReviewUsecase_GetReviewDetail(t *testing.T) {
    type args struct {
        ctx context.Context
        id  int64
    }

    tests := []struct {
        name     string
        args     args
        wantResp *reviewucm.GetReviewDetailResponse
        wantErrs errors.IError
        mock     func(args args)
    }{
        {
            name:     "[failed-1] failed to load review",
            args:     args{ctx: context.Background(), id: 1},
            wantErrs: errors.New(fiber.StatusNotFound, errors.ErrPRReviewNotFound),
            mock: func(args args) {
                mockReviewRepository.On("First", args.ctx, mock.Anything).
                    Return(nil, errors.ErrPRReviewNotFound)
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.mock(tt.args)

            resp, errs := usecase.GetReviewDetail(tt.args.ctx, tt.args.id)
            if tt.wantErrs != nil {
                assert.EqualError(t, errs, tt.wantErrs.Error())
                return
            }
            assert.Equal(t, tt.wantResp, resp)
        })
    }
}
```

Keep test case names descriptive and prefix failure scenarios consistently, e.g. `[failed-1] failed to load review`.

## Linting

```bash
make lint     # golangci-lint run ./...
```

Config in `.golangci.yml`:
- Go version: 1.26
- Timeout: 5 minutes
- govet enabled (defers check disabled)
- errcheck excluded for defer statements

## Docker

Multi-stage build:
1. **web-builder** (`oven/bun`): installs frozen deps and builds the frontend into `web/dist`
2. **builder** (`golang:1.26-alpine`): builds the `cli` binary with `CGO_ENABLED=1` (required by the SQLite driver)
3. **runtime** (`alpine`): copies the `cli` binary, `config/production.yaml`, and `web/dist`; creates `/app/storage`

Default `APP_ENV=production`, exposes port 8080, entrypoint `/app/cli start --foreground`. A `docker-compose.yaml` defines a single `app` service mapping `8080:8080`.

## CI/CD

GitHub Actions (`.github/workflows/build.yaml`) on push/PR to `main`:
1. golangci-lint
2. `go build -v ./cmd/cli`
3. `make cover` — fails the build if total coverage drops below **60%**; posts a coverage comment on PRs

## Module

```
module: github.com/miqdadyyy/reviewly
go: 1.26.2
```

Private repo prefix in Makefile: `GOPRIVATE=github.com/miqdadyyy`

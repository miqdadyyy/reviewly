# CLAUDE.md

Development guide and conventions for the Go Project Template.

## Build & Run

```bash
make mod              # Download dependencies
make wire             # Generate Wire DI code (run after changing wire.go)
make run              # Start HTTP + worker + cron together
make cli              # Run CLI commands
make lint             # Run golangci-lint
make cover            # Run tests with coverage
make proto-gen        # Generate protobuf Go code
```

Direct CLI lifecycle commands:

```bash
go run ./cmd/cli/ start              # Start background runtime
go run ./cmd/cli/ start --foreground # Start attached runtime
go run ./cmd/cli/ stop               # Stop background runtime
go run ./cmd/cli/ restart            # Restart background runtime
go run ./cmd/cli/ status             # Show PID, uptime, CPU, memory, HTTP/Cron/Worker status
```

## Project Layout

```
cmd/cli/wire.go         Unified Wire provider sets for CLI + HTTP + worker + cron
cmd/cli/wire_gen.go     Generated Wire code — DO NOT EDIT manually
cmd/cli/commands/       CLI command implementations (`start`, `stop`, `restart`, `status`, etc.)
cmd/cli/runner/         Runtime orchestration, daemon helpers, status collection
cmd/cli/ui/             Lip Gloss terminal rendering helpers
internal/handler/       Transport layer (one subdir per transport)
internal/usecase/       Business logic layer
internal/repository/    Data access layer
internal/entity/        Domain entities and shared response models
internal/constant/      Application-wide constants
internal/middleware/     Middleware per transport
internal/pkg/           Internal shared packages (config, errors, log, pubsub, etc.)
config/                 YAML config files (loaded by APP_ENV, default: local)
tools/migrations/       Database migration files (golang-migrate format)
```

## Architecture Conventions

### Clean Architecture Layers

```
Handler → Usecase → Repository
```

- **Handler**: Transport-specific request handling. Never contains business logic.
- **Usecase**: Business rules. Depends on repository interfaces, never on concrete implementations.
- **Repository**: Data access. Depends on GORM and base repository utilities.

All layers communicate through **interfaces**. Dependencies are injected via Google Wire at compile time.

### Adding a New Domain Feature

1. **Define the repository interface** in `internal/repository/<domain>/interface.go`
2. **Create GORM models** in `internal/repository/<domain>/models/`
3. **Implement the repository** in `internal/repository/<domain>/implementation/`
4. **Define the usecase interface** in `internal/usecase/<domain>/interface.go`
5. **Create usecase request/response models** in `internal/usecase/<domain>/models/`
6. **Implement the usecase** in `internal/usecase/<domain>/implementation/`
7. **Create handlers** in `internal/handler/<transport>/` (e.g., `internal/handler/http/`)
8. **Register routes/services** in `cmd/cli/runner/` or shared route packages (for example `cmd/http/routes/`)
9. **Wire it up** — add providers to `cmd/cli/wire.go` and run `make wire`

### Interface Naming

- Interfaces are prefixed with `I`: `IExampleUsecase`, `IExampleRepository`, `IPubSub`, `IJWTClient`
- Interface files are always named `interface.go` in the domain package root
- Implementations live in a sibling `implementation/` directory

### Constructor Pattern

All constructors follow `NewXxx(deps...) InterfaceType`:

```go
func NewExampleUsecase(
    exampleRepository examplerp.IExampleRepository,
    pubsubClient pubsub.IPubSub,
) exampleuc.IExampleUsecase {
    return &ExampleUsecase{
        exampleRepository: exampleRepository,
        pubsubClient:      pubsubClient,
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

### Constants

All application constants belong under `internal/constant/`.

- Do **not** define `const` values in service, usecase, or repository packages.
- Group constants by domain/purpose, for example:
  - `internal/constant/provider.go` — provider categories, provider types, provider auth modes
  - `internal/constant/repo.go` — repo usecase constants
  - `internal/constant/vcs.go` — VCS URLs, timeouts, paging, normalized VCS enum values
  - `internal/constant/context.go` — context keys
- Service/usecase/repository code should reference constants via the `constant` package:

```go
time.Now().Add(constant.RepoOAuthStateTTL)
if provider.Type == constant.ProviderTypeGitHub { ... }
```

### Import Aliasing

When importing domain packages, rename them using the pattern `<domain><layer><sublevel>`:

**Usecase layer** (`uc`):

```
internal/usecase/example/                  → exampleuc
internal/usecase/example/models/           → exampleucm
internal/usecase/example/implementation/   → exampleuci
```

**Repository layer** (`rp`):

```
internal/repository/example/               → examplerp
internal/repository/example/models/        → examplerpm
internal/repository/example/implementation/→ examplerpi
```

Full import example:

```go
import (
    examplerp  "github.com/miqdadyyy/reviewly/internal/repository/example"
    examplerpm "github.com/miqdadyyy/reviewly/internal/repository/example/models"
    examplerpi "github.com/miqdadyyy/reviewly/internal/repository/example/implementation"

    exampleuc  "github.com/miqdadyyy/reviewly/internal/usecase/example"
    exampleucm "github.com/miqdadyyy/reviewly/internal/usecase/example/models"
    exampleuci "github.com/miqdadyyy/reviewly/internal/usecase/example/implementation"

    httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
    httphandler    "github.com/miqdadyyy/reviewly/internal/handler/http"
)
```

Summary table:

| Directory level    | Usecase suffix | Repository suffix |
|--------------------|----------------|-------------------|
| `<domain>/`        | `uc`           | `rp`              |
| `<domain>/models/` | `ucm`          | `rpm`             |
| `<domain>/implementation/` | `uci`  | `rpi`             |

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

Custom reusable errors must be declared in `internal/pkg/errors/constant.go`:

```go
var (
    ErrUnsupportedProvider = errors.New("unsupported provider type")
    ErrProviderNotFound    = errors.New("provider not found")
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
- Config files: `config/<env>.yaml`
- `APP_ENV` selects the config file (default: `local`)
- Environment variables override config via double-underscore notation (`DATABASE__DSN`)
- `-config` flag overrides the config file path entirely

## Wire (Dependency Injection)

The project now uses a unified `cmd/cli/wire.go` graph for CLI, HTTP, worker, and cron handlers:

```go
var (
    PkgSet     = wire.NewSet(provider.ProvideConfig, provider.ProvidePubSub, provider.ProvideAppLogger)
    RepoSet    = wire.NewSet(examplerpi.NewExampleRepository)
    UsecaseSet = wire.NewSet(exampleuci.NewExampleUsecase)
    AllSet     = wire.NewSet(PkgSet, RepoSet, UsecaseSet, httphandler.NewHandler, workerhandler.NewHandler, cronhandler.NewHandler, clihandler.NewHandler)
)
```

After modifying `wire.go`, always run `make wire` to regenerate `wire_gen.go`.

**Never edit `wire_gen.go` manually.**

## PubSub (Message Queue)

Abstracted behind `internal/pkg/pubsub/IPubSub` interface with three implementations:

- **NSQ** (`internal/pkg/pubsub/nsq/`)
- **NATS JetStream** (`internal/pkg/pubsub/nats_jetstream/`)
- **Redis** (`internal/pkg/pubsub/redis/`)

Provider selection is config-driven via `worker_app.provider` (`nsq`, `nats`, `redis`).

Subscribe with options:

```go
app.Subscribe(ctx, constant.PubSubTopicTest, handler.HandleExample,
    pubsub.WithGroup(constant.PubSubChannelTest),
    pubsub.WithConcurrency(10),
)
```

## Database

- ORM: GORM with Postgres and SQLite drivers
- Read replica support via `gorm.io/plugin/dbresolver`
- Migrations: `tools/migrations/` using golang-migrate format (`000001_name.up.sql` / `000001_name.down.sql`)
- Base repository: `internal/pkg/repository/` provides common CRUD operations
- GORM models go in `internal/repository/<domain>/models/`

## Middleware

### HTTP (Fiber)

- `RequestMetaMiddleware()` — injects request UUID and start time into context (applied globally)
- `AuthorizationMiddleware()` — Bearer token validation via JWT, injects user ID into context
- Fiber built-ins: recover, CORS, logger

### Cron

- cronx interceptors: RequestID, Recover, DefaultWorkerPool, LoggerInterceptor

## Context Keys

Defined in `internal/constant/context.go` as typed `ContextKey` strings:

- `ContextRequestUUID`, `ContextRequestStartTime`, `ContextRequestFinishTime`
- `ContextWorkerConsumerName`, `ContextWorkerMessageID`, `ContextWorkerTopic`
- `ContextUserID`, `ContextCronName`

## Logging

Structured logging via Logrus with context propagation:

```go
logger := log.WithContext(ctx)
logger.Info("message")
logger.Error("error message")
```

The runtime now uses a unified app logger provider in `internal/pkg/provider/logger.go`.

## Testing

```bash
make cover    # Run tests with coverage (excludes cmd/, pkg/, tools/, constant/, entity/)
```

Coverage excludes non-logic packages. Test files use `*_test.go` convention with `testify`.

### Unit Test Pattern

Use table-driven unit tests for usecases. Follow the pattern in `internal/usecase/repo/implementation/repo_test.go`:

- Test files live beside the implementation: `internal/usecase/<domain>/implementation/<domain>_test.go`.
- Use `testing` + `testify/assert`.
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
func TestThingUsecase_DoSomething(t *testing.T) {
    type args struct {
        ctx context.Context
        id  int64
    }

    tests := []struct {
        name     string
        args     args
        wantResp *thingucm.DoSomethingResponse
        wantErrs errors.IError
        mock     func(args args)
    }{
        {
            name: "[failed-1] failed to load thing",
            args: args{ctx: context.Background(), id: 1},
            wantErrs: errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound),
            mock: func(args args) {
                mockThingRepository.On("First", args.ctx, mock.Anything).
                    Return(nil, errors.ErrProviderNotFound)
            },
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.mock(tt.args)

            resp, errs := usecase.DoSomething(tt.args.ctx, tt.args.id)
            if tt.wantErrs != nil {
                assert.EqualError(t, errs, tt.wantErrs.Error())
                return
            }
            assert.Equal(t, tt.wantResp, resp)
        })
    }
}
```

Keep test case names descriptive and prefix failure scenarios consistently, e.g. `[failed-1] failed to load provider`.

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
1. **Builder** (golang:1.26): builds the single `cli` binary with `CGO_ENABLED=0`
2. **Runtime** (alpine): copies the `cli` binary, config, storage, and tools

Default `APP_ENV=production`, exposes port 8080, entrypoint `/app/cli start --foreground`.

## CI/CD

GitHub Actions on push/PR to `main`:
1. golangci-lint
2. `go build -v ./cmd/cli`
3. `make cover`

## Module

```
module: github.com/miqdadyyy/reviewly
go: 1.26.2
```

Private repo prefix in Makefile: `GOPRIVATE=github.com/miqdadyyy`

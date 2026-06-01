# CLAUDE.md

Development guide and conventions for the Go Project Template.

## Build & Run

```bash
make mod              # Download dependencies
make wire             # Generate Wire DI code (run after changing wire.go)
make http             # Run HTTP server (0.0.0.0:8080)
make grpc             # Run gRPC server (0.0.0.0:8082)
make worker           # Run message queue worker
make cron             # Run cron scheduler (0.0.0.0:8081)
make cli              # Run CLI commands
make lint             # Run golangci-lint
make cover            # Run tests with coverage
make proto-gen        # Generate protobuf Go code
```

## Project Layout

```
cmd/<app>/main.go       Entry point per application (http, grpc, worker, cron, cli)
cmd/<app>/wire.go       Wire provider sets for DI
cmd/<app>/wire_gen.go   Generated Wire code — DO NOT EDIT manually
internal/handler/       Transport layer (one subdir per transport)
internal/usecase/       Business logic layer
internal/repository/    Data access layer
internal/entity/        Domain entities and shared response models
internal/constant/      Application-wide constants
internal/middleware/     Middleware per transport
internal/pkg/           Internal shared packages (config, errors, log, pubsub, etc.)
config/                 YAML config files (loaded by APP_ENV, default: local)
tools/migrations/       Database migration files (golang-migrate format)
api/grpc/               Protobuf definitions and generated code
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
5. **Implement the usecase** in `internal/usecase/<domain>/implementation/`
6. **Create handlers** in `internal/handler/<transport>/` (e.g., `internal/handler/http/`)
7. **Register routes/services** in `cmd/<app>/` (e.g., `cmd/http/routes/`, `cmd/grpc/services.go`)
8. **Wire it up** — add providers to `cmd/<app>/wire.go` and run `make wire`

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
    examplerp  "github.com/Aincrads/go-project-template/internal/repository/example"
    examplerpm "github.com/Aincrads/go-project-template/internal/repository/example/models"
    examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"

    exampleuc  "github.com/Aincrads/go-project-template/internal/usecase/example"
    exampleucm "github.com/Aincrads/go-project-template/internal/usecase/example/models"
    exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"

    httpmiddleware "github.com/Aincrads/go-project-template/internal/middleware/http"
    httphandler    "github.com/Aincrads/go-project-template/internal/handler/http"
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
errors.New(http.StatusBadRequest, fmt.Errorf("some error"))
```

Usecases return `errors.IError` (not stdlib `error`). Handlers use `err.GetHttpCode()` and `err.GetMessage()` for response formatting.

## HTTP Response Format

All HTTP responses use `internal/pkg/response/`:

```go
response.New(http.StatusOK, "OK", data).Render(ctx)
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

Each `cmd/<app>/` has its own `wire.go` with provider sets:

```go
var (
    PkgSet     = wire.NewSet(provider.ProvideConfig, provider.ProvidePubSub, provider.ProvideHttpLogger)
    RepoSet    = wire.NewSet(examplerpi.NewExampleRepository)
    UsecaseSet = wire.NewSet(exampleuci.NewExampleUsecase)
    AllSet     = wire.NewSet(PkgSet, RepoSet, UsecaseSet, httpmiddleware.NewHttpMiddleware, httphandler.NewHandler)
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

### gRPC

- `AttachMetadataInterceptor` — unary interceptor for request metadata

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

Per-transport logger providers in `internal/pkg/provider/logger.go` (HTTP, gRPC, cron, CLI, worker).

## Testing

```bash
make cover    # Run tests with coverage (excludes cmd/, pkg/, tools/, constant/, entity/)
```

Coverage excludes non-logic packages. Test files use `*_test.go` convention with `testify`.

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
1. **Builder** (golang:1.24): builds all binaries with `CGO_ENABLED=0`
2. **Runtime** (alpine): copies binaries, config, storage, and tools

Default `APP_ENV=production`, exposes port 8080, entrypoint `/app/http`.

## CI/CD

GitHub Actions on push/PR to `main`:
1. golangci-lint
2. `go build -v ./cmd/http`
3. `make cover`

## Module

```
module: github.com/Aincrads/go-project-template
go: 1.26.2
```

Private repo prefix in Makefile: `GOPRIVATE=github.com/miqdadyyy`

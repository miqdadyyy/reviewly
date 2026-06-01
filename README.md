# Golang Project Template

A production-ready Go project template with multiple application entry points (HTTP, gRPC, Worker, Cron, CLI), clean architecture, and common infrastructure packages built-in.

## Quick Start

### Prerequisites

- Go 1.26.2+
- [Wire](https://github.com/google/wire) — dependency injection code generation
- [golangci-lint](https://golangci-lint.run/) — linting
- [protoc](https://grpc.io/docs/protoc-installation/) + Go plugins — only if using gRPC

### Setup

1. Clone and configure your environment:
   ```bash
   cp config/local.yaml config/dev.yaml  # optional: create env-specific config
   # Edit config/local.yaml with your database credentials, ports, etc.
   ```

2. Install dependencies and generate DI wiring:
   ```bash
   make mod    # Download Go module dependencies
   make wire   # Generate Wire dependency injection code
   ```

3. Run the desired application:
   ```bash
   make http     # HTTP server  (default: 0.0.0.0:8080)
   make grpc     # gRPC server  (default: 0.0.0.0:8082)
   make worker   # Message queue worker
   make cron     # Cron job scheduler (default: 0.0.0.0:8081)
   make cli      # CLI commands
   ```

## Environment Configuration

The app reads `APP_ENV` to determine which config file to load from `config/`. Defaults to `local` (i.e., `config/local.yaml`).

```bash
# Use a different environment
APP_ENV=dev make http

# Or pass a config path directly
go run ./cmd/http/ -config /path/to/config.yaml
```

Environment variables can override config values using double-underscore notation (e.g., `DATABASE__DSN` overrides `database.dsn`).

## Project Structure

Based on [Golang Standard Project Layout](https://github.com/golang-standards/project-layout) with modifications.

```
.
├── api/
│   └── grpc/                        # Protobuf definitions (.proto) and generated Go code
├── cmd/                             # Application entry points
│   ├── http/                        # HTTP server (Fiber v3)
│   │   ├── main.go                  # Server bootstrap, middleware chain, graceful shutdown
│   │   ├── route.go                 # Top-level route registration
│   │   ├── routes/                  # Route group definitions (one file per domain)
│   │   ├── wire.go                  # Wire provider sets
│   │   └── wire_gen.go              # Generated Wire code (do not edit)
│   ├── grpc/                        # gRPC server
│   │   ├── main.go                  # Server bootstrap with interceptors
│   │   └── services.go              # gRPC service registration
│   ├── worker/                      # Message queue consumer
│   │   ├── main.go                  # PubSub client bootstrap, graceful shutdown
│   │   └── consumers.go             # Topic subscription registration
│   ├── cron/                        # Cron job scheduler (cronx)
│   │   ├── main.go                  # Cron manager bootstrap with interceptors
│   │   └── job.go                   # Job schedule registration
│   └── cli/                         # CLI commands (urfave/cli)
│       ├── main.go                  # CLI app bootstrap
│       ├── command.go               # Command registration
│       └── commands/                # Command implementations
├── config/
│   └── local.yaml                   # Application configuration (per-environment)
├── internal/
│   ├── constant/                    # Application-wide constants (context keys, providers, topics)
│   ├── entity/                      # Domain entities and shared response models
│   ├── handler/                     # Request handlers per transport
│   │   ├── http/                    # HTTP handlers (Fiber)
│   │   ├── grpc/                    # gRPC handlers
│   │   ├── worker/                  # Worker message handlers
│   │   ├── cron/                    # Cron job handlers
│   │   └── cli/                     # CLI command handlers
│   ├── middleware/                   # Middleware per transport
│   │   ├── http/                    # HTTP middleware (auth, request meta)
│   │   ├── grpc/                    # gRPC interceptors
│   │   └── cron/                    # Cron interceptors
│   ├── repository/                  # Data access layer
│   │   └── <domain>/
│   │       ├── interface.go         # Repository interface
│   │       ├── models/              # GORM models (DB schema)
│   │       └── implementation/      # Interface implementation
│   ├── usecase/                     # Business logic layer
│   │   └── <domain>/
│   │       ├── interface.go         # Usecase interface
│   │       └── implementation/      # Interface implementation
│   └── pkg/                         # Internal shared packages
│       ├── cache/                   # Redis cache (go-redis/v9)
│       ├── config/                  # Configuration loader (Viper) + config entity structs
│       ├── encryption/              # AES encryption utilities
│       ├── errors/                  # Custom error types with HTTP code mapping
│       ├── featureflag/             # Feature flag support
│       ├── graceful/                # Graceful shutdown helpers
│       ├── jwt/                     # JWT authentication (sign + parse)
│       ├── log/                     # Structured logging (Logrus) with context propagation
│       ├── provider/                # Infrastructure providers (DB, logger, pubsub) for Wire
│       ├── pubsub/                  # Message queue abstraction
│       │   ├── interface.go         # IPubSub interface (Publish, Subscribe, Start, Stop)
│       │   ├── nsq/                 # NSQ implementation
│       │   ├── nats_jetstream/      # NATS JetStream implementation
│       │   └── redis/               # Redis Pub/Sub implementation
│       ├── repository/              # Base repository with common CRUD operations
│       ├── response/                # HTTP & gRPC response helpers (with request metadata)
│       ├── storage/                 # Object storage (S3/MinIO)
│       ├── str/                     # String utilities
│       └── validator/               # Request validation (go-playground/validator)
├── tools/
│   └── migrations/                  # Database migration files (golang-migrate format)
├── storage/                         # Local storage (SQLite DB, uploaded files)
├── Dockerfile                       # Multi-stage build (builder → alpine)
├── .github/workflows/build.yaml     # CI: lint → build → test
├── .golangci.yml                    # Linter configuration
└── Makefile                         # Development commands
```

## Architecture

The project follows **Clean Architecture** with three main layers:

```
Handler (Transport) → Usecase (Business Logic) → Repository (Data Access)
```

- **Handler** — Transport layer (HTTP, gRPC, worker, cron, CLI). Handles request parsing, validation, and response formatting. Each transport has its own handler package.
- **Usecase** — Business logic layer. Contains application rules independent of transport. Receives repository interfaces and infrastructure clients via constructor injection.
- **Repository** — Data access layer. Abstracts database operations behind interfaces. Uses GORM models for schema definition.

Each layer communicates through **interfaces**, and dependencies are injected at compile time via [Google Wire](https://github.com/google/wire).

### Dependency Injection Flow

```
cmd/<app>/wire.go          → Defines provider sets (Pkg, Repo, Usecase, Handler)
cmd/<app>/wire_gen.go      → Generated initialization code (do not edit)
internal/pkg/provider/     → Infrastructure providers (config, DB, logger, pubsub)
```

## Configuration

All configuration is managed via YAML files in `config/`. Key sections:

| Section      | Description                                          |
|--------------|------------------------------------------------------|
| `app`        | Application name                                     |
| `database`   | Database driver (`sqlite`/`postgres`), DSN, connection pool settings |
| `http_app`   | HTTP server host, port, debug mode                   |
| `grpc_app`   | gRPC server host and port                            |
| `cron_app`   | Cron server host and port                            |
| `worker_app` | Worker provider (`nsq`, `nats`, `redis`) and provider-specific config |
| `log`        | Log file settings (enable, rotation, stdout format)  |
| `redis`      | Redis connection, timeout, pool settings             |
| `storage`    | Object storage (S3/MinIO) endpoint and credentials   |
| `jwt`        | JWT secret keys and token expiration                 |
| `encryption` | Database encryption IV key                           |

## Commands

```bash
# Run applications
make http             # Run HTTP server
make grpc             # Run gRPC server
make worker           # Run message queue worker
make cron             # Run cron scheduler
make cli              # Run CLI commands

# Build binaries
make build-http       # Build HTTP binary
make build-cli        # Build CLI binary
make build-cron       # Build cron binary

# Code generation
make wire             # Generate dependency injection (Wire)
make proto-gen        # Generate protobuf Go code

# Quality
make lint             # Run golangci-lint
make cover            # Run tests with coverage report

# Dependencies
make mod              # Download Go module dependencies
```

## Docker

Multi-stage Dockerfile builds all binaries into a minimal Alpine image:

```bash
docker build -t go-project-template .
docker run -p 8080:8080 -e APP_ENV=production go-project-template
```

The image includes `http`, `nsq`, `cron`, and `cli` binaries. Default entrypoint is `/app/http`.

## CI/CD

GitHub Actions workflow (`.github/workflows/build.yaml`) runs on push/PR to `main`:

1. **Lint** — golangci-lint
2. **Build** — `go build -v ./cmd/http`
3. **Test** — `make cover` (tests with coverage)

## Key Dependencies

| Package | Purpose |
|---------|---------|
| [Fiber v3](https://gofiber.io/) | HTTP framework |
| [gRPC](https://grpc.io/) | RPC framework |
| [GORM](https://gorm.io/) | ORM (Postgres, SQLite) with read replica support |
| [Viper](https://github.com/spf13/viper) | Configuration management |
| [Wire](https://github.com/google/wire) | Compile-time dependency injection |
| [Logrus](https://github.com/sirupsen/logrus) | Structured logging |
| [go-redis/v9](https://github.com/redis/go-redis) | Redis client and cache |
| [go-nsq](https://github.com/nsqio/go-nsq) | NSQ message queue |
| [NATS JetStream](https://github.com/nats-io/nats.go) | NATS message queue |
| [cronx](https://github.com/rizalgowandy/cronx) | Cron scheduler with interceptors |
| [golang-migrate](https://github.com/golang-migrate/migrate) | Database migrations |
| [urfave/cli](https://github.com/urfave/cli) | CLI framework |
| [go-playground/validator](https://github.com/go-playground/validator) | Struct validation |
| [golang-jwt](https://github.com/golang-jwt/jwt) | JWT authentication |
| [AWS SDK v2](https://github.com/aws/aws-sdk-go-v2) | S3/MinIO object storage |
| [golangci-lint](https://golangci-lint.run/) | Linter |


---

### HTTP Utilities (Docs, Feature Flags, Metrics)

These utilities are exposed under the `/utility` route group and can be toggled via `http_app` config flags.

- API Docs UI (Swagger via Scalar)
  - Toggle: `http_app.docs: true`
  - URL: `http://localhost:8080/utility/docs`
  - Backing spec lives in `docs/http/swagger.json` (generated; see section below).

- Feature Flags (Flaggo UI)
  - Toggle: `http_app.flaggo: true`
  - URL: `http://localhost:8080/utility/flaggo`
  - Provider and store are configured under the top-level `flaggo` section in your config. Example for file provider:
    ```yaml
    flaggo:
      provider: file # file | redis
      auth:
        enabled: true
        username: admin
        password: admin
      file:
        path: storage/flags.json
    ```
  - Default sample file: `storage/flags.json`.

- Debug Metrics (Fiber Monitor)
  - Toggle: `http_app.debug: true`
  - URL: `http://localhost:8080/utility/debug-metrics`

#### Generating/Updating API Docs

If you change handlers or annotations, regenerate the Swagger files located in `docs/http` using your preferred Swagger generation tool. This project currently checks in `docs/http/swagger.json` and `docs/http/docs.go` (for runtime registration), and serves an interactive UI via Scalar at `/utility/docs`.

### Configuration Additions

- `http_app` now supports:
  - `host` (string)
  - `port` (int)
  - `debug` (bool) — enables `/utility/debug-metrics`
  - `docs` (bool) — enables `/utility/docs`
  - `flaggo` (bool) — enables `/utility/flaggo`

- New top-level `flaggo` configuration block to select provider and storage:
  - `provider`: `file` or `redis`
  - `auth.enabled`, `auth.username`, `auth.password` — optional UI basic auth
  - `file.path` — path to JSON file for flags (e.g., `storage/flags.json`)
  - `redis.connection`, `redis.prefix`, `redis.database`

See `config/local.yaml` for a complete example.

### Project Structure Notes

In addition to the existing layout, the following are relevant to the new utilities:

- `docs/http/` — checked-in Swagger files (e.g., `swagger.json`, `docs.go`)
- `storage/flags.json` — sample Flaggo file provider store

### Additional Dependencies

The project uses the following new libraries for the utilities above:

- `github.com/miqdadyyy/flaggo` — lightweight feature flag engine + web UI
- `github.com/yokeTH/gofiber-scalar/scalar/v3` — Swagger UI for Fiber
- `github.com/gofiber/contrib/monitor` — Fiber monitoring dashboard

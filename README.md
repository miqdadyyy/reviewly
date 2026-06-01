# Golang Project Template

A production-ready Go project template with a single CLI entry point that manages HTTP, Worker, and Cron runtime services, plus clean architecture and common infrastructure packages built-in.

## Quick Start

### Prerequisites

- Go 1.26.2+
- [Wire](https://github.com/google/wire) — dependency injection code generation
- [golangci-lint](https://golangci-lint.run/) — linting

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

3. Generate the CLI binary or run commands directly:
   ```bash
   make run      # Start HTTP + worker + cron in one process
   make cli      # Run CLI commands directly
   ```

## Environment Configuration

The app reads `APP_ENV` to determine which config file to load from `config/`. Defaults to `local` (i.e., `config/local.yaml`).

```bash
# Use a different environment
APP_ENV=dev make run

# Or pass a config path directly
go run ./cmd/cli/ start -config /path/to/config.yaml
```

Environment variables can override config values using double-underscore notation (e.g., `DATABASE__DSN` overrides `database.dsn`).

## Project Structure

Based on [Golang Standard Project Layout](https://github.com/golang-standards/project-layout) with modifications.

```
.
├── cmd/                             # Application entry points
│   └── cli/                         # CLI commands (urfave/cli)
│       ├── main.go                  # CLI app bootstrap
│       ├── command.go               # Command registration
│       ├── commands/                # start/stop/restart/status/example commands
│       ├── runner/                  # HTTP/worker/cron orchestration and daemon helpers
│       └── ui/                      # Lip Gloss-based terminal rendering helpers
├── config/
│   └── local.yaml                   # Application configuration (per-environment)
├── internal/
│   ├── constant/                    # Application-wide constants (context keys, providers, topics)
│   ├── entity/                      # Domain entities and shared response models
│   ├── handler/                     # Request handlers per transport
│   │   ├── http/                    # HTTP handlers (Fiber)
│   │   ├── worker/                  # Worker message handlers
│   │   ├── cron/                    # Cron job handlers
│   │   └── cli/                     # CLI command handlers
│   ├── middleware/                   # Middleware per transport
│   │   ├── http/                    # HTTP middleware (auth, request meta)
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
│       ├── response/                # HTTP response helpers (with request metadata)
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

- **Handler** — Transport layer (HTTP, worker, cron, CLI). Handles request parsing, validation, and response formatting. Each transport still has its own handler package even though runtime startup is unified under `cmd/cli`.
- **Usecase** — Business logic layer. Contains application rules independent of transport. Receives repository interfaces and infrastructure clients via constructor injection.
- **Repository** — Data access layer. Abstracts database operations behind interfaces. Uses GORM models for schema definition.

Each layer communicates through **interfaces**, and dependencies are injected at compile time via [Google Wire](https://github.com/google/wire).

### Dependency Injection Flow

```
cmd/cli/wire.go            → Unified provider sets for CLI + HTTP + worker + cron handlers
cmd/cli/wire_gen.go        → Generated initialization code (do not edit)
internal/pkg/provider/     → Infrastructure providers (config, DB, logger, pubsub)
```

## Configuration

All configuration is managed via YAML files in `config/`. Key sections:

| Section      | Description                                          |
|--------------|------------------------------------------------------|
| `app`        | Application name                                     |
| `database`   | Database driver (`sqlite`/`postgres`), DSN, connection pool settings |
| `http_app`   | HTTP server host, port, debug mode                   |
| `cron_app`   | Cron server host and port                            |
| `worker_app` | Worker provider (`nsq`, `nats`, `redis`) and provider-specific config |
| `log`        | Log file settings (enable, rotation, stdout format)  |
| `redis`      | Redis connection, timeout, pool settings             |
| `storage`    | Object storage (S3/MinIO) endpoint and credentials   |
| `jwt`        | JWT secret keys and token expiration                 |
| `encryption` | Database encryption IV key                           |

## Commands

```bash
# Start all runtime services
make run              # Start HTTP server + worker + cron together

# Run CLI commands
make cli              # Run CLI command entrypoint

# Direct CLI examples
go run ./cmd/cli/ start              # Start in background
go run ./cmd/cli/ start --foreground # Start attached
go run ./cmd/cli/ stop               # Stop background process
go run ./cmd/cli/ restart            # Restart background process
go run ./cmd/cli/ status             # Show PID, uptime, CPU, memory, HTTP/Cron/Worker status

# Build binaries
make build-cli        # Build CLI binary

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

Multi-stage Dockerfile builds a single CLI binary into a minimal Alpine image:

```bash
docker build -t go-project-template .
docker run -p 8080:8080 -e APP_ENV=production go-project-template
```

The image includes only the `cli` binary. Default entrypoint is `/app/cli start --foreground`.

## CI/CD

GitHub Actions workflow (`.github/workflows/build.yaml`) runs on push/PR to `main`:

1. **Lint** — golangci-lint
2. **Build** — `go build -v ./cmd/cli`
3. **Test** — `make cover` (tests with coverage)

## Key Dependencies

| Package | Purpose |
|---------|---------|
| [Fiber v3](https://gofiber.io/) | HTTP framework |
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
| [Lip Gloss](https://github.com/charmbracelet/lipgloss) | Styled terminal output for lifecycle/status commands |
| [gopsutil](https://github.com/shirou/gopsutil) | Process metrics for `cli status` |
| [go-playground/validator](https://github.com/go-playground/validator) | Struct validation |
| [golang-jwt](https://github.com/golang-jwt/jwt) | JWT authentication |
| [AWS SDK v2](https://github.com/aws/aws-sdk-go-v2) | S3/MinIO object storage |
| [golangci-lint](https://golangci-lint.run/) | Linter |


---

### HTTP Utilities (Docs, Feature Flags, Metrics)

These utilities are exposed under the `/utility` route group and can be toggled via `http_app` config flags. They are served by the HTTP service started via `cli start` / `make run`.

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

If you change handlers or annotations, regenerate the Swagger files located in `docs/http` using your preferred Swagger generation tool. This project currently checks in `docs/http/swagger.json` and `docs/http/docs.go` (for runtime registration), serves an interactive UI via Scalar at `/utility/docs`, and points the `swag` Make target at `cmd/cli/runner/http.go`.

## CLI Lifecycle Commands

The unified runtime is managed through `cmd/cli`.

- `start` — starts HTTP, worker, and cron together
  - default: daemonized/background mode
  - `--foreground`: attached mode for Docker and local debugging
- `stop` — stops the background runtime using the PID file at `/tmp/reviewly-cli.pid`
- `restart` — restarts the background runtime, or starts it if not already running
- `status` — shows process/runtime details including:
  - running state
  - PID
  - uptime
  - CPU usage
  - memory RSS
  - executable path
  - HTTP bind/port status
  - Cron bind/port status
  - Worker provider/state

Background `start` writes stdout/stderr to the configured app log destination (for example `go-app-app.log` when `log.file.stdout` is `go-app-%s.log`).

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

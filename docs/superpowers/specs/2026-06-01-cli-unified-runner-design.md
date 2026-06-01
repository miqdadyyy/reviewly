# Design: Unified CLI Binary with `run` Command

**Date:** 2026-06-01
**Status:** Approved (design phase)
**Scope:** Consolidate `cmd/http`, `cmd/worker`, `cmd/cron` into `cmd/cli`. Add `./cli run` to boot all three concurrently. Single binary, single Wire graph.

---

## 1. Goals

1. One binary (`cli`) replaces four (`http`, `worker`, `cron`, `cli`).
2. `./cli run` starts HTTP server + worker + cron scheduler concurrently with fail-fast semantics.
3. Other CLI subcommands (e.g., `example:execute`) continue to work unchanged.
4. Docker entrypoint auto-runs `./cli run`.

## 2. Non-Goals

- Changing handler, usecase, or repository layer code.
- Refactoring `internal/pkg/pubsub` or `internal/pkg/log`.
- Adding new features beyond consolidation.
- Test coverage for `cmd/*` (already excluded from `make cover`).

## 3. Decisions Locked

| Decision | Choice |
|---|---|
| Wire graph | Single merged graph; one `InitApp()` returns `*runner.App` holding all handlers |
| Lifecycle | Fail-fast, all-or-nothing via `errgroup` |
| Code layout | `cmd/cli/runner/` package holds orchestrator + per-service runners + `App` struct |
| Makefile/Dockerfile | Aggressive cleanup — drop all old targets; Docker `ENTRYPOINT ["/app/cli", "run"]` |
| Logger | Single unified `ProvideAppLogger` replacing 4 per-transport providers |

## 4. Architecture

### Target directory layout

```
cmd/cli/
├── main.go                  # urfave/cli app bootstrap (unchanged)
├── command.go               # Registers all CLI commands
├── wire.go                  # Unified Wire graph → returns *runner.App
├── wire_gen.go              # Generated (do not edit)
├── commands/
│   ├── example.go           # Existing: example:execute
│   └── run.go               # NEW: "run" command
└── runner/
    ├── app.go               # App struct (Wire output target)
    ├── runner.go            # RunAll: errgroup orchestrator + signal handling
    ├── http.go              # HTTP server boot (Fiber + middleware + routes)
    ├── worker.go            # Worker consumer registration + pubsub Start/Stop
    └── cron.go              # Cron manager setup + jobs + server
```

### Deleted

- `cmd/http/` (entire directory)
- `cmd/worker/` (entire directory)
- `cmd/cron/` (entire directory)

## 5. Component Specifications

### 5.1 `cmd/cli/runner/app.go`

Holds the unified Wire output struct.

```go
package runner

type App struct {
    Config         config.Config
    PubSub         pubsub.IPubSub
    Flaggo         *flaggo.Flaggo
    HTTPHandler    *httphandler.Handler
    WorkerHandler  *workerhandler.Handler
    CronHandler    *cronhandler.Handler
    CLIHandler     *clihandler.Handler
    HTTPMiddleware *httpmiddleware.HttpMiddleware
}
```

All fields are exported because `wire.Struct(new(App), "*")` requires this.

### 5.2 `cmd/cli/wire.go`

Single injector returning `*runner.App`. Merged provider sets:

```go
var (
    PkgSet = wire.NewSet(
        provider.ProvideConfig,
        provider.ProvideDatabase,
        provider.ProvidePubSub,
        provider.ProvideAppLogger,
        provider.ProvideEncryptionProvider,
        provider.ProvideFlaggo,
        repository.NewBaseRepository,
    )
    RepoSet    = wire.NewSet(examplerpi.NewExampleRepository)
    UsecaseSet = wire.NewSet(exampleuci.NewExampleUsecase)
    AllSet     = wire.NewSet(
        PkgSet, RepoSet, UsecaseSet,
        httphandler.NewHandler,
        workerhandler.NewHandler,
        cronhandler.NewHandler,
        clihandler.NewHandler,
        httpmiddleware.NewHttpMiddleware,
        wire.Struct(new(runner.App), "*"),
    )
)

func InitApp() *runner.App {
    wire.Build(AllSet)
    return nil
}
```

`make wire` regenerates `wire_gen.go`.

### 5.3 `internal/pkg/provider/logger.go`

Replace the four per-transport functions with one unified provider. Delete:
- `ProvideCLILogger`
- `ProvideWorkerLogger`
- `ProvideCronLogger`
- `ProvideHttpLogger`

Add:

```go
func ProvideAppLogger(cfg config.Config) *log.Logger {
    return log.InitLogger(cfg, []constant.ContextKey{
        constant.ContextRequestUUID,
        constant.ContextUserID,
        constant.ContextRequestStartTime,
        constant.ContextRequestFinishTime,
        constant.ContextWorkerConsumerName,
        constant.ContextWorkerMessageID,
        constant.ContextWorkerTopic,
        constant.ContextCronName,
    }, "app")
}
```

All handler constructors keep their `*log.Logger` parameter — only the wire-provided source changes. Log file label becomes `"app"`.

### 5.4 `cmd/cli/runner/http.go`

Moves `cmd/http/main.go` boot logic + `cmd/http/route.go` registrations. Carries the swag annotation comment block.

```go
// @title           Go Project API
// @version         1.0
// @description     ...
// @BasePath  /
func RunHTTP(ctx context.Context, app *App) error {
    fiberApp := fiber.New(fiber.Config{
        AppName:   "Default Example Go Project App",
        BodyLimit: 10 * 1024 * 1024,
        ErrorHandler: func(ctx fiber.Ctx, err error) error {
            env := os.Getenv("APP_ENV")
            if env != "production" {
                return response.New(fiber.StatusInternalServerError, err.Error(), nil).Render(ctx)
            }
            return response.New(fiber.StatusInternalServerError, "Internal Server Error", nil).Render(ctx)
        },
    })
    fiberApp.Use(recovermiddleware.New())
    fiberApp.Use(httpmiddleware.RequestMetaMiddleware())
    fiberApp.Use(corsmiddleware.New())
    fiberApp.Use(fiberlogger.New(fiberlogger.Config{
        Format:        "${ip} ${status} - ${method} - ${path}\n",
        TimeFormat:    time.RFC3339,
        TimeZone:      "Asia/Jakarta",
        DisableColors: true,
        Stream:        io.Discard,
        Done: func(c fiber.Ctx, logString []byte) {
            log.WithContext(c.Context()).Info(string(logString))
        },
    }))

    // Routes (moved from cmd/http/route.go)
    app.HTTPHandler.ConfigureHttpUtility(fiberApp.Group("/utility"))
    exampleRouter := fiberApp.Group("/example")
    routes.InitExampleRouter(exampleRouter, app.HTTPHandler)

    addr := fmt.Sprintf("%s:%d", app.Config.HttpApp.Host, app.Config.HttpApp.Port)
    errCh := make(chan error, 1)
    go func() { errCh <- fiberApp.Listen(addr) }()

    select {
    case <-ctx.Done():
        return fiberApp.ShutdownWithTimeout(10 * time.Second)
    case err := <-errCh:
        return err
    }
}
```

### 5.5 `cmd/cli/runner/worker.go`

Moves `cmd/worker/main.go` + `cmd/worker/consumers.go`.

```go
func RunWorker(ctx context.Context, app *App) error {
    _ = app.PubSub.Subscribe(ctx, constant.PubSubTopicTest,
        app.WorkerHandler.HandleExample,
        pubsub.WithGroup(constant.PubSubChannelTest),
    )
    if err := app.PubSub.Start(ctx); err != nil {
        return err
    }
    <-ctx.Done()
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    return app.PubSub.Stop(shutdownCtx)
}
```

Note: `pubsub.Stop` uses a fresh context with timeout because the parent `ctx` is already cancelled.

### 5.6 `cmd/cli/runner/cron.go`

Moves `cmd/cron/main.go` + `cmd/cron/job.go`.

```go
func RunCron(ctx context.Context, app *App) error {
    mw := cronx.Chain(
        interceptor.RequestID,
        interceptor.Recover(),
        interceptor.DefaultWorkerPool(),
        cron.LoggerInterceptor(),
    )
    mgr := cronx.NewManager(cronx.WithInterceptor(mw))
    defer mgr.Stop()

    // Jobs (moved from cmd/cron/job.go)
    _ = mgr.ScheduleFunc("* * * * *", constant.CronExample, app.CronHandler.HandleExample)

    addr := fmt.Sprintf("%s:%d", app.Config.CronApp.Host, app.Config.CronApp.Port)
    server, err := cronx.NewServer(mgr, addr)
    if err != nil {
        return err
    }

    errCh := make(chan error, 1)
    go func() { errCh <- graceful.Serve(addr, server.Handler) }()

    select {
    case <-ctx.Done():
        return nil
    case err := <-errCh:
        return err
    }
}
```

### 5.7 `cmd/cli/runner/runner.go`

Fail-fast orchestrator. Uses `golang.org/x/sync/errgroup`.

```go
func RunAll(app *App) error {
    ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer cancel()

    g, gctx := errgroup.WithContext(ctx)
    g.Go(func() error { return RunHTTP(gctx, app) })
    g.Go(func() error { return RunWorker(gctx, app) })
    g.Go(func() error { return RunCron(gctx, app) })

    err := g.Wait()
    if err != nil && !errors.Is(err, context.Canceled) {
        return err
    }
    return nil
}
```

`context.Canceled` is swallowed because it's the expected outcome of SIGTERM (not a failure).

### 5.8 `cmd/cli/commands/run.go`

```go
package commands

import (
    "github.com/urfave/cli/v2"
    "github.com/Aincrads/go-project-template/cmd/cli/runner"
)

func InitRunCommand(app *runner.App) []*cli.Command {
    return []*cli.Command{
        {
            Name:  "run",
            Usage: "Run HTTP server, worker, and cron scheduler concurrently",
            Action: func(c *cli.Context) error {
                return runner.RunAll(app)
            },
        },
    }
}
```

### 5.9 `cmd/cli/command.go`

```go
package main

import (
    "github.com/urfave/cli/v2"
    "github.com/Aincrads/go-project-template/cmd/cli/commands"
)

func InitializeCommands() []*cli.Command {
    app := InitApp()
    cmds := make([]*cli.Command, 0)
    cmds = append(cmds, commands.InitRunCommand(app)...)
    cmds = append(cmds, commands.InitExampleCommand(app.CLIHandler)...)
    return cmds
}
```

### 5.10 `cmd/cli/main.go`

Unchanged.

## 6. Lifecycle & Error Semantics

### Startup

1. `main()` → `InitializeCommands()` → `InitApp()` builds full DI graph (config, DB, pubsub, all handlers).
2. If `InitApp()` panics (provider failure), the binary exits non-zero before urfave/cli runs.
3. urfave/cli dispatches subcommand. For `run`: `runner.RunAll(app)`.

### Concurrent run

- `errgroup.WithContext` derives `gctx`. All three goroutines see `gctx`.
- HTTP listener, pubsub `Start`, cron HTTP server all run.
- First non-nil error from any → `gctx` cancelled → other two see `ctx.Done()` → graceful shutdown.

### Signals

- `signal.NotifyContext(ctx, SIGINT, SIGTERM)` cancels root ctx on signal.
- All three runners see `ctx.Done()` simultaneously.
- HTTP: `ShutdownWithTimeout(10s)`.
- Worker: `PubSub.Stop(fresh 10s ctx)`.
- Cron: `mgr.Stop()` via `defer`; cronx HTTP server stops when its goroutine exits.

### Exit codes

- Clean shutdown (signal): `g.Wait()` returns `context.Canceled` → swallowed → exit 0.
- Service error: bubbles to `cli.Action` return → urfave/cli prints + exits non-zero.

### Panics

Not caught by `errgroup`. Matches current behavior of each `cmd/*/main.go`.

## 7. Makefile Changes

Drop targets: `http`, `worker`, `cron`, `build-http`, `build-nsq`, `build-cron`.

Add:

```makefile
run:
	GOPRIVATE=${REPO} go run ./cmd/cli/ run
```

Keep `cli`, `build-cli`, `wire`, `lint`, `cover`, `mod`, `migrate-*`.

Update `swag`:

```makefile
swag:
	swag init -g cmd/cli/runner/http.go -o docs/http --parseDependency
```

(Swagger annotation comment block moves to top of `RunHTTP` in `cmd/cli/runner/http.go`.)

## 8. Dockerfile Changes

```dockerfile
FROM golang:1.26 AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download -x
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o bin/cli ./cmd/cli

FROM alpine
WORKDIR /app
COPY --from=builder /build/bin/cli .
COPY --from=builder /build/config ./config
COPY --from=builder /build/storage ./storage
COPY --from=builder /build/tools ./tools
ENV APP_ENV=production
EXPOSE 8080
ENTRYPOINT ["/app/cli", "run"]
```

Removed: builds and copies of `http`, `nsq`, `cron` binaries. Replaced `CMD` with `ENTRYPOINT`.

## 9. Dependencies

Add to `go.mod` if not already present:

- `golang.org/x/sync/errgroup` (likely transitively present; confirm via `go mod tidy`).

No removals — all packages used by the deleted `cmd/*/main.go` files are still consumed by the runner package.

## 10. Verification Plan

1. `make wire` succeeds; `wire_gen.go` regenerated.
2. `go build ./cmd/cli/` succeeds.
3. `go vet ./...` clean.
4. `make lint` clean.
5. `./cli help` lists both `run` and `example:execute`.
6. `./cli run`:
   - HTTP listens on `cfg.HttpApp.Host:cfg.HttpApp.Port`.
   - Cron HTTP listens on `cfg.CronApp.Host:cfg.CronApp.Port`.
   - Worker subscribes to `PubSubTopicTest`.
7. SIGINT during `./cli run`: all three shut down within ~10s, exit 0.
8. Bind a port already in use → HTTP returns error → `errgroup` cancels others → exit non-zero.
9. `./cli example:execute` runs as before (no HTTP/worker/cron started).
10. `docker build . -t app && docker run app` → entrypoint runs `cli run`.

## 11. Out of Scope (Explicit)

- README updates beyond a brief note about `make run` (optional follow-up).
- Test scaffolding for runners.
- Logger refactor beyond replacing 4 providers with 1.
- Any change to handler/usecase/repository layers.
- `cmd/nsq/` references in old Makefile/Dockerfile (already dead — silently dropped).

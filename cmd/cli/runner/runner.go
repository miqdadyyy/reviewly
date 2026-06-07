package runner

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"
)

// RunAll boots HTTP, worker, and cron concurrently. Fail-fast: if any
// service returns a non-nil error, the shared context is cancelled and the
// other services shut down gracefully. SIGINT/SIGTERM triggers the same path.
//
// Returns nil on clean shutdown (signal). Returns the first service error otherwise.
func RunAll(app *App) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	g, gctx := errgroup.WithContext(ctx)
	g.Go(func() error { return RunNATS(gctx, app) })
	g.Go(func() error { return RunHTTP(gctx, app) })
	g.Go(func() error { return RunWorker(gctx, app) })
	g.Go(func() error { return RunCron(gctx, app) })

	err := g.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

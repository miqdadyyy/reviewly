package runner

import (
	"context"
	"fmt"

	"github.com/rizalgowandy/cronx"
	"github.com/rizalgowandy/cronx/interceptor"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/middleware/cron"
	"github.com/Aincrads/go-project-template/internal/pkg/graceful"
)

func RunCron(ctx context.Context, app *App) error {
	cronMiddleware := cronx.Chain(
		interceptor.RequestID,
		interceptor.Recover(),
		interceptor.DefaultWorkerPool(),
		cron.LoggerInterceptor(),
	)

	cronManager := cronx.NewManager(cronx.WithInterceptor(cronMiddleware))
	defer cronManager.Stop()

	_ = cronManager.ScheduleFunc("* * * * *", constant.CronExample, app.CronHandler.HandleExample)

	addr := fmt.Sprintf("%s:%d", app.Config.CronApp.Host, app.Config.CronApp.Port)
	server, err := cronx.NewServer(cronManager, addr)
	if err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- graceful.Serve(addr, server.Handler)
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}

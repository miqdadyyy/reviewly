package runner

import (
	"context"
	"time"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
)

func RunWorker(ctx context.Context, app *App) error {
	_ = app.PubSub.Subscribe(
		ctx,
		constant.PubSubTopicTest,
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

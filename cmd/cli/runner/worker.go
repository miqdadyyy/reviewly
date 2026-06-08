package runner

import (
	"context"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
)

func RunWorker(ctx context.Context, app *App) error {
	_ = app.PubSub.Subscribe(
		ctx,
		constant.PubSubTopicTest,
		app.WorkerHandler.HandleExample,
		pubsub.WithGroup(constant.PubSubChannelTest),
	)

	_ = app.PubSub.Subscribe(
		ctx,
		constant.PubSubTopicAnalyzeSourceCode,
		app.WorkerHandler.HandleProcessAnalyzeSourceCode,
		pubsub.WithGroup(constant.PubSubChannelProcessAnalyzeSourceCode),
	)

	_ = app.PubSub.Subscribe(
		ctx,
		constant.PubSubTopicPostAnalyze,
		app.WorkerHandler.HandleProcessPostAnalyzeSourceCode,
		pubsub.WithGroup(constant.PubSubChannelProcessPostAnalyzeResult),
	)

	if err := app.PubSub.Start(ctx); err != nil {
		return err
	}

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return app.PubSub.Stop(shutdownCtx)
}

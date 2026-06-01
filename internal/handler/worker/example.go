package worker

import (
	"context"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"

	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

func (h *Handler) HandleExample(ctx context.Context, message *pubsub.Message) error {
	logger := log.WithContext(ctx)

	logger.Infof("Running Worker with data: %s", message.Body)
	return nil
}

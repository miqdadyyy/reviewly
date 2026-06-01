package cron

import (
	"context"

	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

func (h *Handler) HandleExample(ctx context.Context) error {
	logger := log.WithContext(ctx)
	logger.Info("This code will executed by cron")
	return nil
}

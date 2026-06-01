package provider

import (
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
)

func ProvideAppLogger(cfg config.Config) *log.Logger {
	return log.InitLogger(
		cfg,
		[]constant.ContextKey{
			constant.ContextRequestUUID,
			constant.ContextUserID,
			constant.ContextRequestStartTime,
			constant.ContextRequestFinishTime,
			constant.ContextWorkerConsumerName,
			constant.ContextWorkerMessageID,
			constant.ContextWorkerTopic,
			constant.ContextCronName,
		},
		"app",
	)
}

package provider

import (
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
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

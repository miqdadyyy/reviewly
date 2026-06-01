package cron

import (
	"context"
	"time"

	uuid2 "github.com/gofrs/uuid"
	"github.com/rizalgowandy/cronx"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

func LoggerInterceptor() cronx.Interceptor {
	return func(ctx context.Context, job *cronx.Job, handler cronx.Handler) error {
		uid, _ := uuid2.NewV4()
		ctx = context.WithValue(ctx, constant.ContextRequestStartTime, time.Now())
		ctx = context.WithValue(ctx, constant.ContextCronName, job.Name)
		ctx = context.WithValue(ctx, constant.ContextRequestUUID, uid.String())

		logger := log.WithContext(ctx)

		start := time.Now()
		err := handler(ctx, job)
		if err != nil {
			logger.Error(err)
			return err
		}

		logger.Info("operation cron success with latency ", time.Since(start).String())
		return nil
	}
}

package http

import (
	"context"
	"github.com/gofiber/utils/v2"
	"github.com/google/uuid"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/Aincrads/go-project-template/internal/constant"
)

func RequestMetaMiddleware() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		userContext := context.Background()
		userContext = context.WithValue(userContext, constant.ContextRequestUUID, uuid.New().String())
		userContext = context.WithValue(userContext, constant.ContextRequestStartTime, time.Now())

		ctx.SetContext(userContext)
		return ctx.Next()
	}
}

func (m *HttpMiddleware) MetaMiddleware() func(ctx fiber.Ctx) error {
	return func(ctx fiber.Ctx) error {
		userContext := context.Background()
		userContext = context.WithValue(userContext, constant.ContextRequestUUID, utils.UUIDv4())
		userContext = context.WithValue(userContext, constant.ContextRequestStartTime, time.Now())

		ctx.SetContext(userContext)
		return ctx.Next()
	}
}

package http

import (
	"context"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"github.com/miqdadyyy/flaggo"

	"github.com/Aincrads/go-project-template/internal/pkg/response"

	"github.com/Aincrads/go-project-template/internal/constant"
)

func (m *HttpMiddleware) AuthorizationMiddleware() func(c fiber.Ctx) error {
	return func(c fiber.Ctx) error {
		authorizationHeader := c.Get("Authorization")
		if authorizationHeader == "" || !strings.Contains(authorizationHeader, "Bearer ") {
			return response.New(fiber.StatusUnauthorized, "unauthorized", nil).Render(c)
		}

		bearerToken := strings.Split(authorizationHeader, " ")[1]
		userID, err := m.jwtClient.ParseUserToken(bearerToken)
		if err != nil {
			return response.New(fiber.StatusUnauthorized, "unauthorized", nil).Render(c)
		}

		// TODO: Validate user
		userContext := c.Context()
		userContext = context.WithValue(userContext, constant.ContextUserID, userID)
		userContext = flaggo.WithActor(userContext, flaggo.Actor{Attributes: map[string]string{
			"user_id":    userID,
			"session_id": session.FromContext(c).Get("key").(string),
		}})
		c.SetContext(userContext)

		return c.Next()
	}
}

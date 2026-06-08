package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitRuleRouter(router fiber.Router, h *http.Handler) {
	router.Get("/", h.HandleGetRepositoryRule)
	router.Put("/", h.HandleUpsertRepositoryRule)
}

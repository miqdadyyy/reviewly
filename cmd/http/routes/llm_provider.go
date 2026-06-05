package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitAIConnectorRouter(router fiber.Router, h *http.Handler) {
	router.Post("/", h.HandleCreateConnector)
	router.Post("/test", h.HandleTestConnector)
	router.Get("/", h.HandleListConnectors)
	router.Get("/:id", h.HandleGetConnector)
	router.Put("/:id", h.HandleUpdateConnector)
	router.Delete("/:id", h.HandleDeleteConnector)
}

package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitRepoRouter(router fiber.Router, h *http.Handler) {
	router.Post("/providers", h.HandleRegisterProvider)
	router.Post("/connect/:provider_id", h.HandleConnectRepo)
	router.Get("/callback", h.HandleRepoCallback)
	router.Get("/", h.HandleListRepos)
	router.Delete("/:id", h.HandleDisconnectRepo)
}

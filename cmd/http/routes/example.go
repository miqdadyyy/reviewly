package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/Aincrads/go-project-template/internal/handler/http"
)

func InitExampleRouter(router fiber.Router, h *http.Handler) {
	router.Get("/", h.HandleExample)
	router.Get("/success", h.HandleExampleSuccess)
	router.Get("/bad-request", h.HandleExampleBadRequest)
}

package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitPRFetcherRouter(router fiber.Router, h *http.Handler) {
	router.Get("/:repo_id/pulls/:number/diff", h.HandleFetchPRDiff)
}

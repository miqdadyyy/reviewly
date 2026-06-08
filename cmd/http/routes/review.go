package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitReviewRouter(router fiber.Router, h *http.Handler) {
	router.Get("/", h.HandleGetReviewList)
	router.Get("/:id", h.HandleGetReviewDetail)
}

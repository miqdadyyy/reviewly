package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitSettingRouter(router fiber.Router, h *http.Handler) {
	router.Get("/review-method", h.HandleGetReviewMethodSetting)
	router.Put("/review-method", h.HandleUpdateReviewMethodSetting)
}

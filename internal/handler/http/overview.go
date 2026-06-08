package http

import (
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/response"
)

func (h *Handler) HandleGetOverview(ctx fiber.Ctx) error {
	resp, errs := h.overviewUsecase.GetOverview(ctx.Context())
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

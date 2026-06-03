package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

func (h *Handler) HandleReviewDiff(ctx fiber.Ctx) error {
	var req reviewucm.ReviewDiffRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, "validation failed", err).Render(ctx)
	}

	resp, err := h.reviewUsecase.ReviewDiff(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

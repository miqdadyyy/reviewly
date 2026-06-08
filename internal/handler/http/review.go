package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

func (h *Handler) HandleGetReviewList(ctx fiber.Ctx) error {
	repositoryID, err := strconv.ParseInt(ctx.Query("repository_id", "0"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid repository id", nil).Render(ctx)
	}

	limit, err := strconv.Atoi(ctx.Query("limit", "50"))
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid limit", nil).Render(ctx)
	}

	page, err := strconv.Atoi(ctx.Query("page", "1"))
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid page", nil).Render(ctx)
	}

	resp, errs := h.reviewUsecase.GetReviewList(ctx.Context(), reviewucm.GetReviewListRequest{
		RepositoryID: repositoryID,
		Status:       ctx.Query("status"),
		Limit:        limit,
		Page:         page,
	})
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGetReviewDetail(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid review id", nil).Render(ctx)
	}

	resp, errs := h.reviewUsecase.GetReviewDetail(
		ctx.Context(),
		reviewucm.GetReviewDetailRequest{ID: id},
	)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

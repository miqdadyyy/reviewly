package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
)

func (h *Handler) HandleGetRepositoryRule(ctx fiber.Ctx) error {
	repositoryID, err := strconv.ParseInt(ctx.Query("repository_id", "0"), 10, 64)
	if err != nil || repositoryID <= 0 {
		return response.New(fiber.StatusBadRequest, "invalid repository id", nil).Render(ctx)
	}

	req := settingucm.GetRepositoryRuleRequest{RepositoryID: repositoryID}
	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.settingUsecase.GetRepositoryRule(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleUpsertRepositoryRule(ctx fiber.Ctx) error {
	var req settingucm.UpsertRepositoryRuleRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.settingUsecase.UpsertRepositoryRule(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

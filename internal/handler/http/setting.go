package http

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
)

func (h *Handler) HandleGetReviewMethodSetting(ctx fiber.Ctx) error {
	resp, errs := h.settingUsecase.GetReviewMethodSetting(ctx.Context())
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleUpdateReviewMethodSetting(ctx fiber.Ctx) error {
	var request settingucm.UpdateReviewMethodSettingRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.settingUsecase.UpdateReviewMethodSetting(ctx.Context(), request)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	aiconnectorucm "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/models"
)

func (h *Handler) HandleCreateConnector(ctx fiber.Ctx) error {
	var req aiconnectorucm.CreateConnectorRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
	}

	resp, err := h.aiConnectorUsecase.Create(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}

func (h *Handler) HandleListConnectors(ctx fiber.Ctx) error {
	resp, err := h.aiConnectorUsecase.List(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleTestConnector(ctx fiber.Ctx) error {
	var req aiconnectorucm.TestConnectorRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
	}

	resp, err := h.aiConnectorUsecase.Test(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGetConnector(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	resp, err := h.aiConnectorUsecase.Get(ctx.Context(), id)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleUpdateConnector(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	var req aiconnectorucm.UpdateConnectorRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
	}

	resp, err := h.aiConnectorUsecase.Update(ctx.Context(), id, req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleDeleteConnector(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	if err := h.aiConnectorUsecase.Delete(ctx.Context(), id); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

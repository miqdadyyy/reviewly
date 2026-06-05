package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	llm_connectorucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

func (h *Handler) HandleCreateConnector(ctx fiber.Ctx) error {
	var request llm_connectorucm.CreateLLMProviderRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.llmConnectorUsecase.CreateLLMProvider(ctx.Context(), request)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}

func (h *Handler) HandleListConnectors(ctx fiber.Ctx) error {
	resp, err := h.llmConnectorUsecase.GetLLMProviderList(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleTestConnector(ctx fiber.Ctx) error {
	var request llm_connectorucm.TestLLMProviderRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.llmConnectorUsecase.TestLLMProvider(ctx.Context(), request)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGetConnector(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	resp, errs := h.llmConnectorUsecase.GetLLMProviderDetail(
		ctx.Context(),
		llm_connectorucm.GetLLMProviderDetailRequest{ID: id},
	)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleUpdateConnector(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	var request llm_connectorucm.UpdateLLMProviderRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	request.ID = id
	resp, errs := h.llmConnectorUsecase.UpdateLLMProvider(ctx.Context(), request)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleDeleteConnector(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid connector id", nil).Render(ctx)
	}

	if errs := h.llmConnectorUsecase.DeleteLLMProvider(
		ctx.Context(),
		llm_connectorucm.DeleteLLMProviderRequest{ID: id},
	); errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

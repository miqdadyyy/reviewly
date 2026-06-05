package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	llm_connectorucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_connector/models"
)

func (h *Handler) HandleCreateConnector(ctx fiber.Ctx) error {
	var request llm_connectorucm.CreateConnectorRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.llmConnectorUsecase.CreateConnector(ctx.Context(), request)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}

func (h *Handler) HandleListConnectors(ctx fiber.Ctx) error {
	resp, err := h.llmConnectorUsecase.GetConnectorList(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleTestConnector(ctx fiber.Ctx) error {
	var request llm_connectorucm.TestConnectorRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.llmConnectorUsecase.TestConnector(ctx.Context(), request)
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

	resp, errs := h.llmConnectorUsecase.GetConnectorDetail(
		ctx.Context(),
		llm_connectorucm.GetConnectorDetailRequest{ID: id},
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

	var request llm_connectorucm.UpdateConnectorRequest
	if err := ctx.Bind().Body(&request); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(request); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	request.ID = id
	resp, errs := h.llmConnectorUsecase.UpdateConnector(ctx.Context(), request)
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

	if errs := h.llmConnectorUsecase.DeleteConnector(
		ctx.Context(),
		llm_connectorucm.DeleteConnectorRequest{ID: id},
	); errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

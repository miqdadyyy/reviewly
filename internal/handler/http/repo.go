package http

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

func (h *Handler) HandleConnectRepo(ctx fiber.Ctx) error {
	var req repoucm.ConnectRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(http.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	resp, err := h.repoUsecase.Connect(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleRepoCallback(ctx fiber.Ctx) error {
	req := repoucm.CallbackRequest{
		Code:  ctx.Query("code"),
		State: ctx.Query("state"),
		Error: ctx.Query("error"),
	}

	resp, err := h.repoUsecase.HandleCallback(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	if resp.RedirectURL != "" {
		return ctx.Redirect().To(resp.RedirectURL)
	}
	return response.New(http.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleListRepos(ctx fiber.Ctx) error {
	repos, err := h.repoUsecase.List(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "OK", repos).Render(ctx)
}

func (h *Handler) HandleDisconnectRepo(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(http.StatusBadRequest, "invalid repo id", nil).Render(ctx)
	}

	if err := h.repoUsecase.Disconnect(ctx.Context(), id); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(http.StatusOK, "OK", nil).Render(ctx)
}

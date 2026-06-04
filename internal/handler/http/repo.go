package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

func (h *Handler) HandleRegisterProvider(ctx fiber.Ctx) error {
	var req repoucm.RegisterProviderRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
	}

	resp, err := h.repoUsecase.RegisterProvider(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}

func (h *Handler) HandleConnectRepo(ctx fiber.Ctx) error {
	providerID, parseErr := strconv.ParseInt(ctx.Params("provider_id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid provider id", nil).Render(ctx)
	}

	resp, err := h.repoUsecase.Connect(ctx.Context(), providerID)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleRepoCallback(ctx fiber.Ctx) error {
	providerErr := ctx.Query("error")
	req := repoucm.CallbackRequest{
		Code:  ctx.Query("code"),
		State: ctx.Query("state"),
		Error: null.NewString(providerErr, providerErr != ""),
	}

	if !req.Error.Valid {
		if err := h.validator.ValidateStruct(req); err != nil {
			return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
		}
	}

	resp, err := h.repoUsecase.HandleCallback(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	if resp.RedirectURL != "" {
		return ctx.Redirect().To(resp.RedirectURL)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppManifest(ctx fiber.Ctx) error {
	var req repoucm.GithubAppManifestRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	resp, err := h.repoUsecase.GenerateGithubAppManifest(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppSetup(ctx fiber.Ctx) error {
	redirectURL, err := h.repoUsecase.HandleGithubAppSetup(
		ctx.Context(),
		ctx.Query("code"),
		ctx.Query("state"),
	)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}
	return ctx.Redirect().To(redirectURL)
}

func (h *Handler) HandleGithubAppInstallURL(ctx fiber.Ctx) error {
	providerID, parseErr := strconv.ParseInt(ctx.Params("provider_id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid provider id", nil).Render(ctx)
	}

	resp, err := h.repoUsecase.GetGithubAppInstallURL(ctx.Context(), providerID)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppInstall(ctx fiber.Ctx) error {
	redirectURL, err := h.repoUsecase.HandleGithubAppInstall(
		ctx.Context(),
		ctx.Query("installation_id"),
		ctx.Query("setup_action"),
		ctx.Query("state"),
	)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}
	return ctx.Redirect().To(redirectURL)
}

func (h *Handler) HandleListRepos(ctx fiber.Ctx) error {
	repos, err := h.repoUsecase.List(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", repos).Render(ctx)
}

func (h *Handler) HandleDisconnectRepo(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid repo id", nil).Render(ctx)
	}

	if err := h.repoUsecase.Disconnect(ctx.Context(), id); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func (h *Handler) HandleUpdateRepoStatus(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid repo id", nil).Render(ctx)
	}

	var req repoucm.UpdateRepoStatusRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).Render(ctx)
	}

	if err := h.repoUsecase.UpdateStatus(ctx.Context(), id, req); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

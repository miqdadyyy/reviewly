package http

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	gitucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
)

func (h *Handler) HandleRegisterGitProvider(ctx fiber.Ctx) error {
	var req gitucm.RegisterGitProviderRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.gitUsecase.RegisterGitProvider(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusCreated, "OK", resp).Render(ctx)
}

func (h *Handler) HandleConnectGitProvider(ctx fiber.Ctx) error {
	providerID, parseErr := strconv.ParseInt(ctx.Params("provider_id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid provider id", nil).Render(ctx)
	}

	resp, errs := h.gitUsecase.ConnectGitProvider(
		ctx.Context(),
		gitucm.ConnectGitProviderRequest{ID: providerID},
	)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleProcessGitCallback(ctx fiber.Ctx) error {
	providerErr := ctx.Query("error")
	req := gitucm.ProcessGitCallbackRequest{
		Code:  ctx.Query("code"),
		State: ctx.Query("state"),
		Error: null.NewString(providerErr, providerErr != ""),
	}

	if !req.Error.Valid {
		if err := h.validator.ValidateStruct(req); err != nil {
			return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
				Render(ctx)
		}
	}

	resp, errs := h.gitUsecase.ProcessGitCallback(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	if resp.RedirectURL != "" {
		return ctx.Redirect().To(resp.RedirectURL)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGenerateGithubAppManifest(ctx fiber.Ctx) error {
	var req gitucm.GithubAppManifestRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.gitUsecase.GenerateGithubAppManifest(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleProcessGithubAppSetup(ctx fiber.Ctx) error {
	var req gitucm.ProcessGithubAppSetupRequest
	req.State = ctx.Query("state")
	req.Code = ctx.Query("code")

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.gitUsecase.ProcessGithubAppSetup(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return ctx.Redirect().To(resp.RedirectURL)
}

func (h *Handler) HandleGetGithubAppInstallURL(ctx fiber.Ctx) error {
	providerID, err := strconv.ParseInt(ctx.Params("provider_id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid provider id", nil).Render(ctx)
	}

	resp, errs := h.gitUsecase.GetGithubAppInstallURL(
		ctx.Context(),
		gitucm.GetGithubAppInstallURLRequest{ProviderID: providerID},
	)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppInstall(ctx fiber.Ctx) error {
	var req gitucm.ProcessGithubAppInstallRequest
	req.InstallationID = ctx.Query("installation_id")
	req.SetupAction = ctx.Query("setup_action")
	req.State = ctx.Query("state")

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.gitUsecase.ProcessGithubAppInstall(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return ctx.Redirect().To(resp.RedirectURL)
}

func (h *Handler) HandleListGitRepositories(ctx fiber.Ctx) error {
	repos, errs := h.gitUsecase.ListGitRepositories(ctx.Context())
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", repos).Render(ctx)
}

func (h *Handler) HandleDisconnectGitRepository(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid git id", nil).Render(ctx)
	}

	if errs := h.gitUsecase.DisconnectGitRepository(
		ctx.Context(),
		gitucm.DisconnectGitRepositoryRequest{ID: id},
	); errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func (h *Handler) HandleUpdateGitRepositoryStatus(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid git id", nil).Render(ctx)
	}

	var req gitucm.UpdateGitRepositoryStatusRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	req.ID = id
	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	if errs := h.gitUsecase.UpdateGitRepositoryStatus(ctx.Context(), req); errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func (h *Handler) HandleUpdateGitRepositoryAIConnector(ctx fiber.Ctx) error {
	id, err := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if err != nil {
		return response.New(fiber.StatusBadRequest, "invalid git id", nil).Render(ctx)
	}

	var req gitucm.UpdateGitRepositoryAIConnectorRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	req.ID = id
	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	if errs := h.gitUsecase.UpdateGitRepositoryAIConnector(ctx.Context(), req); errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func (h *Handler) HandleProcessWebhook(ctx fiber.Ctx) error {
	var req gitucm.ProcessIncomingWebhookRequest
	req.Provider = ctx.Params("provider")
	req.Content = ctx.Body()
	req.Headers = make(map[string]string)
	ctx.Request().Header.VisitAll(func(k, v []byte) {
		req.Headers[strings.ToLower(string(k))] = string(v)
	})

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.gitUsecase.ProcessIncomingWebhook(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

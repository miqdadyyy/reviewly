package http

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
)

func (h *Handler) HandleRegisterProvider(ctx fiber.Ctx) error {
	var req repoucm.RegisterProviderRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, err := h.gitUsecase.RegisterGitProvider(ctx.Context(), req)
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

	resp, err := h.gitUsecase.ConnectGitProvider(ctx.Context(), providerID)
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
			return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
				Render(ctx)
		}
	}

	resp, err := h.gitUsecase.HandleGitCallback(ctx.Context(), req)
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

	resp, err := h.gitUsecase.GenerateGithubAppManifest(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppSetup(ctx fiber.Ctx) error {
	redirectURL, err := h.gitUsecase.HandleGithubAppSetup(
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

	resp, err := h.gitUsecase.GetGithubAppInstallURL(ctx.Context(), providerID)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleGithubAppInstall(ctx fiber.Ctx) error {
	redirectURL, err := h.gitUsecase.HandleGithubAppInstall(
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
	repos, err := h.gitUsecase.ListGitProviders(ctx.Context())
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", repos).Render(ctx)
}

func (h *Handler) HandleDisconnectRepo(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid git id", nil).Render(ctx)
	}

	if err := h.gitUsecase.Disconnect(ctx.Context(), id); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func (h *Handler) HandleUpdateRepoStatus(ctx fiber.Ctx) error {
	id, parseErr := strconv.ParseInt(ctx.Params("id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid git id", nil).Render(ctx)
	}

	var req repoucm.UpdateRepoStatusRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	if err := h.gitUsecase.UpdateGitProviderStatus(ctx.Context(), id, req); err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", nil).Render(ctx)
}

func providerTypeFromPath(path string) (constant.ProviderType, bool) {
	switch {
	case strings.Contains(path, "github-app"):
		return constant.ProviderTypeGitHub, true
	case strings.Contains(path, "gitlab"):
		return constant.ProviderTypeGitLab, true
	case strings.Contains(path, "bitbucket"):
		return constant.ProviderTypeBitbucket, true
	default:
		return "", false
	}
}

func (h *Handler) HandleVCSWebhook(ctx fiber.Ctx) error {
	providerType, ok := providerTypeFromPath(ctx.Path())
	if !ok {
		log.Errorf("unknown webhook path: %s", ctx.Path())
		return response.New(fiber.StatusBadRequest, "unknown webhook path", nil).Render(ctx)
	}

	body := ctx.Body()

	headers := make(map[string]string)
	ctx.Request().Header.VisitAll(func(key, value []byte) {
		headers[strings.ToLower(string(key))] = string(value)
	})

	webhookReq := vcssm.WebhookRequest{
		Headers: headers,
		Body:    body,
	}

	providers, err := h.providerRepo.FindByPayload(ctx.Context(), providerrpm.FindByPayload{
		Type: null.StringFrom(string(providerType)),
	})
	if err != nil || len(providers) == 0 {
		log.Errorf("no provider found for type %s: %v", providerType, err)
		return response.New(fiber.StatusUnauthorized, "unauthorized", nil).Render(ctx)
	}

	var (
		matchedProvider *providerrpm.Provider
		vcsService      vcs.IVCSService
	)

	for _, p := range providers {
		// TODO: pass a real TokenPersister when GitHub App installation token
		// refresh is needed during webhook verification; current auth modes
		// (app JWT + PAT) do not rotate tokens in this path.
		svc, factoryErr := h.vcsFactory.ForProvider(p, nil)
		if factoryErr != nil {
			log.WithContext(ctx.Context()).
				Errorf("vcs factory failed for provider %d: %s", p.ID, factoryErr.Error())
			continue
		}
		if verifyErr := svc.VerifyWebhook(ctx.Context(), webhookReq); verifyErr == nil {
			matchedProvider = p
			vcsService = svc
			break
		}
	}

	if matchedProvider == nil {
		return response.New(fiber.StatusUnauthorized, "invalid webhook signature", nil).Render(ctx)
	}

	event, parseErr := vcsService.ParseWebhook(ctx.Context(), webhookReq)
	if parseErr != nil {
		log.Errorf(
			"failed to parse webhook for provider %d: %s",
			matchedProvider.ID,
			parseErr.Error(),
		)
		return response.New(parseErr.GetHttpCode(), parseErr.GetMessage(), nil).Render(ctx)
	}

	if event == nil || event.Type == constant.WebhookEventUnsupported {
		return response.New(fiber.StatusOK, "event not handled", nil).Render(ctx)
	}

	if errs := h.reviewUsecase.HandleWebhookEvent(
		ctx.Context(),
		*event,
		matchedProvider.ID,
	); errs != nil {
		if errs.GetHttpCode() == fiber.StatusUnprocessableEntity {
			return response.New(fiber.StatusOK, "event not handled", nil).Render(ctx)
		}
		log.Errorf(
			"handle webhook event failed for provider %d: %s",
			matchedProvider.ID,
			errs.Error(),
		)
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusAccepted, "accepted", nil).Render(ctx)
}

func (h *Handler) HandleRetryPRReview(ctx fiber.Ctx) error {
	token := ctx.Query("token")
	if token == "" {
		return response.New(fiber.StatusBadRequest, "token is required", nil).Render(ctx)
	}

	resp, errs := h.reviewUsecase.RetryReviewForPR(ctx.Context(), token)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}

	accept := ctx.Get(fiber.HeaderAccept)
	if strings.Contains(accept, "text/html") {
		ctx.Set(fiber.HeaderContentType, "text/html; charset=utf-8")
		return ctx.Status(fiber.StatusOK).SendString(
			`<!DOCTYPE html><html><head><title>Review Queued</title></head>` +
				`<body><h1>Review queued</h1><p>A new PR review has been enqueued.</p></body></html>`,
		)
	}

	return response.New(fiber.StatusOK, "review queued", resp).Render(ctx)
}

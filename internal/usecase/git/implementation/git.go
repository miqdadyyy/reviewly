package implementation

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/jwt"
	jwtpkgm "github.com/miqdadyyy/reviewly/internal/pkg/jwt/models"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/miqdadyyy/reviewly/internal/util"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrp "github.com/miqdadyyy/reviewly/internal/repository/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gituc "github.com/miqdadyyy/reviewly/internal/usecase/git"
	gitucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
	"gorm.io/gorm"
)

type GitUsecase struct {
	cfg                config.Config
	jwtClient          jwt.IJWTClient
	pubSubClient       pubsub.IPubSub
	gitHostFactory     gitsvc.IGitFactory
	providerRepository providerrp.IProviderRepository
	gitRepository      repositoryrp.IRepository
	settingRepository  settingrp.ISettingRepository
	reviewUsecase      reviewuc.IReviewUsecase
}

func (u *GitUsecase) RegisterGitProvider(
	ctx context.Context,
	request gitucm.RegisterGitProviderRequest,
) (response gitucm.RegisterGitProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	name := request.Name.String
	if !request.Name.Valid {
		name = string(request.ProviderType)
	}

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     request.ProviderType,
		Name:     name,
	}

	app := &providerrpm.OAuthApp{
		ClientID:     request.ClientID,
		ClientSecret: request.ClientSecret,
		RedirectURL:  request.RedirectURL,
	}

	var meta any
	switch request.ProviderType {
	case constant.ProviderTypeGitHub:
		meta = providerrpm.ProviderGithubMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			OAuthApp: app,
		}
	case constant.ProviderTypeGitLab:
		meta = providerrpm.ProviderGitlabMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			BaseURL:  request.BaseURL.String,
			OAuthApp: app,
		}
	case constant.ProviderTypeBitbucket:
		meta = providerrpm.ProviderBitbucketMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			OAuthApp: app,
		}
	default:
		logger.Errorf("unsupported git provider type: %s", request.ProviderType)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set provider metadata: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create git provider: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return gitucm.RegisterGitProviderResponse{
		ProviderID:   provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
	}, nil
}

func (u *GitUsecase) ConnectGitProvider(
	ctx context.Context,
	request gitucm.ConnectGitProviderRequest,
) (response gitucm.ConnectGitProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadProvider(ctx, request.ID)
	if errs != nil {
		logger.Errorf("failed to load git provider %d: %s", request.ID, errs.Error())
		return response, errs
	}

	gitHostService, errs := u.gitHostFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf("failed to create vcs service for provider %d: %s", provider.ID, errs.Error())
		return response, errs
	}

	stateToken, err := u.jwtClient.SignGithubAppState(
		ctx,
		jwtpkgm.SignGithubAppStatePayload{
			Purpose: constant.GitStatePurposeOAuth,
			ID:      null.IntFrom(provider.ID),
		},
	)
	if err != nil {
		logger.Errorf("failed to sign github app state: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	authorizeURL, errs := gitHostService.AuthorizeURL(stateToken)
	if errs != nil {
		logger.Errorf(
			"failed to build authorize url for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return response, errs
	}

	return gitucm.ConnectGitProviderResponse{
		AuthorizeURL: authorizeURL,
		State:        stateToken,
	}, nil
}

func (u *GitUsecase) ProcessGitCallback(
	ctx context.Context,
	request gitucm.ProcessGitCallbackRequest,
) (response gitucm.ProcessGitCallbackResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	if request.Error.Valid {
		logger.Errorf("oauth provider returned error: %s", request.Error.String)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrOAuthProviderFailed)
	}

	claims, err := u.jwtClient.VerifyGithubAppState(ctx, jwtpkgm.VerifyGithubAppStatePayload{
		Purpose: constant.GitStatePurposeOAuth,
		State:   request.State,
	})
	if err != nil {
		logger.Errorf("failed to verify github app state: %s", err.Error())
		return response, errors.New(fiber.StatusBadRequest, err)
	}

	if !claims.ID.Valid {
		logger.Errorf("invalid github app state")
		return response, errors.New(fiber.StatusBadRequest, errors.ErrOAuthProviderFailed)
	}

	providerID := claims.ID.Int64
	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to load callback provider %d: %s", providerID, errs.Error())
		return response, errs
	}

	gitHostService, errs := u.gitHostFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf(
			"failed to create callback vcs service for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return response, errs
	}

	tokens, errs := gitHostService.ExchangeCode(ctx, request.Code)
	if errs != nil {
		logger.Errorf(
			"failed to exchange oauth code for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return response, errs
	}

	if err := u.providerRepository.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
		logger.Errorf("failed to update oauth tokens for provider %d: %s", provider.ID, err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	provider, errs = u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf(
			"failed to reload provider %d after oauth token update: %s",
			providerID,
			errs.Error(),
		)
		return response, errs
	}

	repoCount, errs := u.syncGitRepositories(ctx, provider)
	if errs != nil {
		logger.Errorf("connected provider %d but git sync failed: %s", provider.ID, errs.Error())
		return response, errs
	}

	return gitucm.ProcessGitCallbackResponse{
		ProviderID:  provider.ID,
		RepoCount:   repoCount,
		RedirectURL: u.cfg.OAuth.DashboardURL,
	}, nil
}

func (u *GitUsecase) GenerateGithubAppManifest(
	ctx context.Context,
	request gitucm.GithubAppManifestRequest,
) (response gitucm.GithubAppManifestResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	state, err := u.jwtClient.SignGithubAppState(ctx, jwtpkgm.SignGithubAppStatePayload{
		Purpose:          constant.GithubStatePurposeGithubAppManifest,
		Organization:     null.BoolFrom(request.Organization),
		OrganizationName: request.OrganizationName,
	})
	if err != nil {
		logger.Errorf("failed to sign github app state: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	manifest, errs := u.buildGithubAppManifest(ctx)
	if errs != nil {
		logger.Errorf("failed to build github app manifest: %s", errs.Error())
		return response, errs
	}

	actionURL := "https://github.com/settings/apps/new"
	if request.Organization {
		actionURL = fmt.Sprintf(
			"https://github.com/organizations/%s/settings/apps/new",
			request.OrganizationName.String,
		)
	}
	parsed, err := url.Parse(actionURL)
	if err != nil {
		logger.Errorf("failed to parse github manifest action url: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	query := parsed.Query()
	query.Set("state", state)
	parsed.RawQuery = query.Encode()

	return gitucm.GithubAppManifestResponse{
		ActionURL: parsed.String(),
		Manifest:  manifest,
		State:     state,
	}, nil

}

func (u *GitUsecase) ProcessGithubAppSetup(
	ctx context.Context,
	request gitucm.ProcessGithubAppSetupRequest,
) (response gitucm.ProcessGithubAppSetupResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	if _, err := u.jwtClient.VerifyGithubAppState(ctx, jwtpkgm.VerifyGithubAppStatePayload{
		Purpose: constant.GithubStatePurposeGithubAppManifest,
		State:   request.State,
	}); err != nil {
		logger.Errorf("failed to verify github app state: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	conversion, errs := u.convertGithubAppManifest(ctx, request.Code)
	if errs != nil {
		logger.Errorf("failed to convert github app manifest: %s", errs.Error())
		return response, errs
	}

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     constant.ProviderTypeGitHub,
		Name:     util.FirstNonEmpty(conversion.Name, conversion.Slug, "github"),
	}
	meta := providerrpm.ProviderGithubMetadata{
		AuthMode: constant.ProviderAuthModeGithubApp,
		AppID:    fmt.Sprint(conversion.ID),
		AppSlug: util.FirstNonEmpty(
			conversion.Slug,
			githubAppSlugFromHTMLURL(conversion.HTMLURL),
		),
		AppHTMLURL:    conversion.HTMLURL,
		PrivateKey:    conversion.PEM,
		WebhookSecret: conversion.WebhookSecret,
	}
	if conversion.ClientID != "" || conversion.ClientSecret != "" {
		meta.OAuthApp = &providerrpm.OAuthApp{
			ClientID:     conversion.ClientID,
			ClientSecret: conversion.ClientSecret,
			RedirectURL:  u.cfg.HttpApp.PublicURL + "/api/v1/git/callback",
		}
	}
	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set github app provider metadata: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create github app provider: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.RedirectURL = fmt.Sprintf(
		"%s/web/git?github_app_created=1&provider_id=%d",
		u.cfg.HttpApp.PublicURL,
		provider.ID,
	)
	return response, nil
}

func (u *GitUsecase) GetGithubAppInstallURL(
	ctx context.Context,
	request gitucm.GetGithubAppInstallURLRequest,
) (response gitucm.GetGithubAppInstallURLResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadProvider(ctx, request.ProviderID)
	if errs != nil {
		logger.Errorf("failed to load github app provider %d: %s", request.ProviderID, errs.Error())
		return response, errs
	}
	if provider.Type != constant.ProviderTypeGitHub {
		logger.Errorf("provider %d is not github", request.ProviderID)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}
	var meta providerrpm.ProviderGithubMetadata
	if err := provider.GetMetadata(&meta); err != nil {
		logger.Errorf(
			"failed to read github app metadata for provider %d: %s",
			request.ProviderID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	if meta.AuthMode != constant.ProviderAuthModeGithubApp || meta.AppSlug == "" {
		logger.Errorf("provider %d is not an installable github app", request.ProviderID)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}

	state, err := u.jwtClient.SignGithubAppState(ctx, jwtpkgm.SignGithubAppStatePayload{
		Purpose: constant.GithubStatePurposeGithubAppInstall,
		ID:      null.IntFrom(request.ProviderID),
	})
	if err != nil {
		logger.Errorf("failed to sign github app state: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	installationURL := fmt.Sprintf("https://github.com/apps/%s/installations/new", meta.AppSlug)
	parsed, err := url.Parse(installationURL)
	if err != nil {
		logger.Errorf("failed to parse github app install url: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	query := parsed.Query()
	query.Set("state", state)
	parsed.RawQuery = query.Encode()
	response.InstallationURL = parsed.String()

	return response, nil
}

func (u *GitUsecase) ProcessGithubAppInstall(
	ctx context.Context,
	request gitucm.ProcessGithubAppInstallRequest,
) (response gitucm.ProcessGithubAppInstallResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	claims, err := u.jwtClient.VerifyGithubAppState(ctx, jwtpkgm.VerifyGithubAppStatePayload{
		Purpose: constant.GithubStatePurposeGithubAppInstall,
		State:   request.State,
	})
	if err != nil {
		logger.Errorf("failed to verify github app state: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if !claims.ID.Valid {
		logger.Errorf("invalid github app state")
		return response, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}
	providerID := claims.ID.Int64

	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf(
			"failed to load github app install provider %d: %s",
			providerID,
			errs.Error(),
		)
		return response, errs
	}

	var meta providerrpm.ProviderGithubMetadata
	if err := provider.GetMetadata(&meta); err != nil {
		logger.Errorf(
			"failed to read github app metadata for provider %d: %s",
			providerID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	meta.InstallationID = request.InstallationID
	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf(
			"failed to update github app install metadata for provider %d: %s",
			providerID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.providerRepository.Update(ctx, provider); err != nil {
		logger.Errorf(
			"failed to persist github app installation for provider %d: %s",
			providerID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	refreshed, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to reload github app provider %d: %s", providerID, errs.Error())
		return response, errs
	}

	if _, errs := u.syncGitRepositories(ctx, refreshed); errs != nil {
		logger.Errorf(
			"github app provider %d installed but git sync failed: %s",
			providerID,
			errs.Error(),
		)
		return response, errs
	}
	response.RedirectURL = fmt.Sprintf(
		"%s/web/git?connected=1",
		u.cfg.HttpApp.PublicURL,
	)

	return response, nil
}

func (u *GitUsecase) ListGitRepositories(
	ctx context.Context,
) (response gitucm.ListGitRepositoriesResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	items, err := u.gitRepository.FindByPayload(ctx, repositoryrpm.FindByPayload{})
	if err != nil {
		logger.Errorf("failed to list connected repos: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	defaultAIConnector, errs := u.loadDefaultAIConnector(ctx)
	if errs != nil {
		return response, errs
	}
	if defaultAIConnector != nil {
		response.DefaultAIConnector = &gitucm.AIConnectorListItem{
			ID:           defaultAIConnector.ID,
			ProviderType: string(defaultAIConnector.Type),
			Name:         defaultAIConnector.Name,
		}
	}

	response.Repositories = make([]gitucm.RepositoryListItem, 0, len(items))
	for _, item := range items {
		listItem := gitucm.RepositoryListItem{
			ID:            item.ID,
			ProviderID:    item.ProviderID,
			ExternalID:    item.ExternalID,
			Name:          item.Name,
			FullName:      item.FullName,
			Owner:         item.Owner,
			DefaultBranch: item.DefaultBranch,
			Language:      item.Language,
			Private:       item.Private,
			Status:        item.Status,
			HTMLURL:       item.HTMLURL,
			LastSyncedAt:  item.LastSyncedAt,
		}
		if item.Provider != nil {
			listItem.ProviderType = string(item.Provider.Type)
			listItem.ProviderName = item.Provider.Name
		}
		if item.AIConnectorID.Valid {
			connectorID := item.AIConnectorID.Int64
			listItem.AIConnectorID = &connectorID
		}
		if item.AIConnector != nil {
			listItem.AIConnector = null.StringFrom(item.AIConnector.Name)
		}
		response.Repositories = append(response.Repositories, listItem)
	}

	return response, nil
}

func (u *GitUsecase) UpdateGitRepositoryStatus(
	ctx context.Context,
	request gitucm.UpdateGitRepositoryStatusRequest,
) (errs errors.IError) {
	logger := log.WithContext(ctx)
	if request.Status != constant.GitStatusInactive &&
		request.Status != constant.GitStatusActive {
		logger.Errorf("invalid git status %d for git %d", request.Status, request.ID)
		return errors.New(fiber.StatusBadRequest, errors.ErrInvalidRepoStatus)
	}

	if _, err := u.gitRepository.First(
		ctx,
		repositoryrpm.FindByPayload{ID: null.IntFrom(request.ID)},
	); err != nil {
		logger.Errorf("connected git %d not found: %s", request.ID, err.Error())
		return errors.New(fiber.StatusNotFound, errors.ErrRepositoryNotFound)
	}

	if err := u.gitRepository.UpdateStatus(ctx, request.ID, request.Status); err != nil {
		logger.Errorf("failed to update connected git %d status: %s", request.ID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *GitUsecase) UpdateGitRepositoryAIConnector(
	ctx context.Context,
	request gitucm.UpdateGitRepositoryAIConnectorRequest,
) (errs errors.IError) {
	logger := log.WithContext(ctx)
	if _, err := u.gitRepository.First(
		ctx,
		repositoryrpm.FindByPayload{ID: null.IntFrom(request.ID)},
	); err != nil {
		logger.Errorf("connected git %d not found: %s", request.ID, err.Error())
		return errors.New(fiber.StatusNotFound, errors.ErrRepositoryNotFound)
	}

	if request.AIConnectorID.Valid {
		if request.AIConnectorID.Int64 <= 0 {
			logger.Errorf(
				"invalid ai connector id %d for git %d",
				request.AIConnectorID.Int64,
				request.ID,
			)
			return errors.New(fiber.StatusBadRequest, errors.ErrConnectorNotFound)
		}
		if _, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
			ID:       request.AIConnectorID,
			Category: null.StringFrom(string(constant.ProviderCategoryAI)),
		}); err != nil {
			logger.Errorf(
				"ai connector %d not found for git %d: %s",
				request.AIConnectorID.Int64,
				request.ID,
				err.Error(),
			)
			return errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
		}
	}

	if err := u.gitRepository.UpdateAIConnector(
		ctx,
		request.ID,
		request.AIConnectorID,
	); err != nil {
		logger.Errorf("failed to update connected git %d ai connector: %s", request.ID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *GitUsecase) DisconnectGitRepository(
	ctx context.Context,
	request gitucm.DisconnectGitRepositoryRequest,
) (errs errors.IError) {
	logger := log.WithContext(ctx)
	if err := u.gitRepository.Delete(ctx, request.ID); err != nil {
		logger.Errorf("failed to disconnect git %d: %s", request.ID, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *GitUsecase) ProcessIncomingWebhook(
	ctx context.Context,
	request gitucm.ProcessIncomingWebhookRequest,
) (response gitucm.ProcessIncomingWebhookResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryVCS)),
		Type:     null.StringFrom(request.Provider),
	})
	if err != nil {
		logger.Errorf("failed to find provider: %s", err.Error())
		return response, errors.New(fiber.StatusBadRequest, err)
	}

	gitHostService, err := u.gitHostFactory.ForProvider(
		provider,
		nil,
	)
	if err != nil {
		logger.Errorf("failed to find git host service: %s", err.Error())
		return response, errors.New(fiber.StatusBadRequest, err)
	}

	// TODO: uncomment this later
	//if errs = gitHostService.VerifyWebhook(ctx, gitsvm.WebhookRequest{
	//	Headers: request.Headers,
	//	Body:    request.Content,
	//}); errs != nil {
	//	logger.Errorf("failed to verify webhook: %s", errs.Error())
	//	return response, errs
	//}

	event, errs := gitHostService.ParseWebhook(ctx, gitsvm.WebhookRequest{
		Headers: request.Headers,
		Body:    request.Content,
	})
	if errs != nil {
		logger.Errorf("failed to parse webhook: %s", errs.Error())
		return response, errs
	}

	if event == nil || event.Type == constant.GitWebhookEventUnsupported {
		return response, errors.New(fiber.StatusOK, errors.ErrEventNotHandled)
	}

	resp, errs := u.reviewUsecase.ProcessReview(ctx, reviewucm.ProcessReviewRequest{
		ProviderID: provider.ID,
		Ref:        event.Ref,
	})
	if errs != nil {
		logger.Errorf("failed to process review: %s", errs.Error())
		return response, errs
	}
	logger.Infof("hahaha: %v", resp)

	//if err = u.pubSubClient.Publish(
	//	ctx,
	//	constant.PubSubChannelPRReview,
	//	reviewucm.ProcessReviewRequest{
	//		ProviderID:    provider.ID,
	//		PullRequestID: event.Ref.Number,
	//		Owner:         event.Ref.Owner,
	//		Repository:    event.Ref.Repo,
	//	},
	//); err != nil {
	//	logger.Errorf("failed to publish PR review: %s", err.Error())
	//	return response, errors.New(fiber.StatusInternalServerError, err)
	//}

	return response, nil
}

func NewGitUsecase(
	cfg config.Config,
	jwtClient jwt.IJWTClient,
	gitHostFactory gitsvc.IGitFactory,
	providerRepository providerrp.IProviderRepository,
	gitRepository repositoryrp.IRepository,
	settingRepository settingrp.ISettingRepository,
	reviewUsecase reviewuc.IReviewUsecase,
) gituc.IGitUsecase {
	return &GitUsecase{
		cfg:                cfg,
		jwtClient:          jwtClient,
		gitHostFactory:     gitHostFactory,
		providerRepository: providerRepository,
		gitRepository:      gitRepository,
		settingRepository:  settingRepository,
		reviewUsecase:      reviewUsecase,
	}
}

func (u *GitUsecase) loadProvider(
	ctx context.Context,
	providerID int64,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(
		ctx,
		providerrpm.FindByPayload{ID: null.IntFrom(providerID)},
	)
	if err != nil {
		logger.Errorf("provider %d not found: %s", providerID, err.Error())
		return nil, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}
	return provider, nil
}

func (u *GitUsecase) loadDefaultAIConnector(
	ctx context.Context,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)

	if connectorID, errs := u.defaultConnectorID(ctx); errs != nil {
		return nil, errs
	} else if connectorID.Valid {
		provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
			ID:       connectorID,
			Category: null.StringFrom(string(constant.ProviderCategoryAI)),
		})
		if err == nil {
			return provider, nil
		}
		if !stderrors.Is(err, gorm.ErrRecordNotFound) {
			logger.Errorf(
				"failed to load default ai connector %d: %s",
				connectorID.Int64,
				err.Error(),
			)
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		// Configured default no longer exists; fall through to type-based default.
	}

	payload := providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	}
	if u.cfg.LLM.DefaultProvider != "" {
		payload.Type = null.StringFrom(u.cfg.LLM.DefaultProvider)
	}

	provider, err := u.providerRepository.First(ctx, payload)
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logger.Errorf("failed to load default ai connector: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	return provider, nil
}

func (u *GitUsecase) defaultConnectorID(
	ctx context.Context,
) (null.Int, errors.IError) {
	logger := log.WithContext(ctx)
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	})
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return null.Int{}, nil
		}
		logger.Errorf("failed to load default ai connector setting: %s", err.Error())
		return null.Int{}, errors.New(fiber.StatusInternalServerError, err)
	}
	id, parseErr := strconv.ParseInt(setting.Value, 10, 64)
	if parseErr != nil || id <= 0 {
		return null.Int{}, nil
	}
	return null.IntFrom(id), nil
}

func (u *GitUsecase) syncGitRepositories(
	ctx context.Context,
	provider *providerrpm.Provider,
) (int, errors.IError) {
	logger := log.WithContext(ctx)

	gitHostService, errs := u.gitHostFactory.ForProvider(
		provider,
		u.gitHostFactory.WithUpdateOAuthTokenPersist(provider),
	)
	if errs != nil {
		logger.Errorf(
			"failed to create sync vcs service for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return 0, errs
	}

	repos, errs := gitHostService.ListRepos(ctx)
	if errs != nil {
		logger.Errorf("failed to list repos from provider %d: %s", provider.ID, errs.Error())
		return 0, errs
	}

	now := time.Now()
	rows := make([]*repositoryrpm.Repository, 0, len(repos))
	for _, r := range repos {
		rows = append(rows, &repositoryrpm.Repository{
			ProviderID:    provider.ID,
			ExternalID:    r.ExternalID,
			Name:          r.Name,
			FullName:      r.FullName,
			Owner:         r.Owner,
			DefaultBranch: r.DefaultBranch,
			Language:      r.Language,
			Private:       r.Private,
			Status:        constant.GitStatusInactive,
			HTMLURL:       r.HTMLURL,
			LastSyncedAt:  &now,
		})
	}

	if err := u.gitRepository.BulkUpsert(ctx, rows); err != nil {
		logger.Errorf(
			"failed to upsert connected repos for provider %d: %s",
			provider.ID,
			err.Error(),
		)
		return 0, errors.New(fiber.StatusInternalServerError, err)
	}
	return len(rows), nil
}

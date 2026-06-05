package implementation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/str"
	connectedreporp "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	repouc "github.com/miqdadyyy/reviewly/internal/usecase/git"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
)

type RepoUsecase struct {
	cfg                config.Config
	gitHostFactory     vcs.IVCSFactory
	providerRepository providerrp.IProviderRepository
	connectedRepo      connectedreporp.IConnectedRepoRepository
	stateMu            sync.Mutex
	stateNonces        map[string]time.Time
}

func (u *RepoUsecase) RegisterGitProvider(
	ctx context.Context,
	request repoucm.RegisterGitProviderRequest,
) (response repoucm.RegisterGitProviderResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.buildProvider(ctx, request)
	if errs != nil {
		logger.Errorf("failed to build git provider: %s", errs.Error())
		return response, errs
	}

	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create git provider: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return repoucm.RegisterGitProviderResponse{
		ProviderID:   provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
	}, nil
}

func (u *RepoUsecase) ConnectGitProvider(
	ctx context.Context,
	request repoucm.ConnectGitProviderRequest,
) (response repoucm.ConnectGitProviderResponse, errs errors.IError) {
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

	state, errs := u.signState(ctx, provider.ID)
	if errs != nil {
		logger.Errorf("failed to sign oauth state for provider %d: %s", provider.ID, errs.Error())
		return response, errs
	}

	authorizeURL, errs := gitHostService.AuthorizeURL(state)
	if errs != nil {
		logger.Errorf(
			"failed to build authorize url for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return response, errs
	}

	return repoucm.ConnectGitProviderResponse{
		AuthorizeURL: authorizeURL,
		State:        state,
	}, nil
}

func (u *RepoUsecase) ProcessGitCallback(
	ctx context.Context,
	request gitucm.ProcessGitCallbackRequest,
) (response gitucm.ProcessGitCallbackResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) GenerateGithubAppManifest(
	ctx context.Context,
	request repoucm.GithubAppManifestRequest,
) (response repoucm.GithubAppManifestResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) ProcessGithubAppSetup(
	ctx context.Context,
	request gitucm.ProcessGithubAppSetupRequest,
) (response gitucm.ProcessGithubAppSetupResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) GetGithubAppInstallURL(
	ctx context.Context,
	request gitucm.GetGithubAppInstallURLRequest,
) (response gitucm.GetGithubAppInstallURLResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) ProcessGithubAppInstall(
	ctx context.Context,
	request gitucm.ProcessGithubAppInstallRequest,
) (response gitucm.ProcessGithubAppInstallResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) ListGitProviders(
	ctx context.Context,
) (response gitucm.ListGitProvidersResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) UpdateGitRepositoryStatus(
	ctx context.Context,
	request gitucm.UpdateGitRepositoryStatusRequest,
) (errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *RepoUsecase) DisconnectGitRepository(
	ctx context.Context,
	request gitucm.DisconnectGitRepositortRequest,
) (errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func NewRepoUsecase(
	cfg config.Config,
	vcsFactory vcs.IVCSFactory,
	providerRepo providerrp.IProviderRepository,
	connectedRepo connectedreporp.IConnectedRepoRepository,
) repouc.IGitUsecase {
	return &RepoUsecase{
		cfg:                cfg,
		vcsFactory:         vcsFactory,
		providerRepository: providerRepo,
		connectedRepo:      connectedRepo,
		stateNonces:        make(map[string]time.Time),
	}
}

func (u *RepoUsecase) Connect(
	ctx context.Context,
	providerID int64,
) (*repoucm.ConnectGitProviderResponse, errors.IError) {

}

func (u *RepoUsecase) HandleCallback(
	ctx context.Context,
	req repoucm.CallbackRequest,
) (*repoucm.CallbackResponse, errors.IError) {
	logger := log.WithContext(ctx)
	if req.Error.Valid {
		logger.Errorf("oauth provider returned error: %s", req.Error.String)
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrOAuthProviderFailed)
	}

	providerID, errs := u.verifyState(ctx, req.State)
	if errs != nil {
		logger.Errorf("failed to verify oauth state: %s", errs.Error())
		return nil, errs
	}

	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to load callback provider %d: %s", providerID, errs.Error())
		return nil, errs
	}

	vcsSvc, errs := u.vcsFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf(
			"failed to create callback vcs service for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return nil, errs
	}

	tokens, errs := vcsSvc.ExchangeCode(ctx, req.Code)
	if errs != nil {
		logger.Errorf(
			"failed to exchange oauth code for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return nil, errs
	}

	if err := u.providerRepository.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
		logger.Errorf("failed to update oauth tokens for provider %d: %s", provider.ID, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	refreshed, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf(
			"failed to reload provider %d after oauth token update: %s",
			providerID,
			errs.Error(),
		)
		return nil, errs
	}

	repoCount, errs := u.syncRepos(ctx, refreshed)
	if errs != nil {
		logger.Errorf("connected provider %d but git sync failed: %s", provider.ID, errs.Error())
		return nil, errs
	}

	return &repoucm.CallbackResponse{
		ProviderID:  provider.ID,
		RepoCount:   repoCount,
		RedirectURL: u.cfg.OAuth.DashboardURL,
	}, nil
}

func (u *RepoUsecase) GenerateGithubAppManifest(
	ctx context.Context,
	req repoucm.GithubAppManifestRequest,
) (*repoucm.GithubAppManifestResponse, errors.IError) {
	logger := log.WithContext(ctx)
	organizationName := strings.TrimSpace(req.OrganizationName.String)
	if req.Organization && !validGithubOrganizationName(organizationName) {
		logger.Errorf("invalid github organization name: %s", organizationName)
		return nil, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("invalid github organization name"),
		)
	}

	state, errs := u.signGithubAppState(
		ctx,
		constant.RepoStatePurposeGithubAppManifest,
		jwt.MapClaims{
			"organization":      req.Organization,
			"organization_name": organizationName,
		},
	)
	if errs != nil {
		logger.Errorf("failed to sign github app manifest state: %s", errs.Error())
		return nil, errs
	}

	manifest, errs := u.buildGithubAppManifest(ctx)
	if errs != nil {
		logger.Errorf("failed to build github app manifest: %s", errs.Error())
		return nil, errs
	}

	actionURL := "https://github.com/settings/apps/new"
	if req.Organization {
		actionURL = fmt.Sprintf(
			"https://github.com/organizations/%s/settings/apps/new",
			organizationName,
		)
	}
	parsed, err := url.Parse(actionURL)
	if err != nil {
		logger.Errorf("failed to parse github manifest action url: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	query := parsed.Query()
	query.Set("state", state)
	parsed.RawQuery = query.Encode()

	return &repoucm.GithubAppManifestResponse{
		ActionURL: parsed.String(),
		Manifest:  manifest,
		State:     state,
	}, nil
}

func (u *RepoUsecase) HandleGithubAppSetup(
	ctx context.Context,
	code, state string,
) (string, errors.IError) {
	logger := log.WithContext(ctx)
	if strings.TrimSpace(code) == "" || strings.TrimSpace(state) == "" {
		logger.Errorf("github app setup callback missing code or state")
		return "", errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}

	if _, errs := u.verifyStateClaims(
		ctx,
		state,
		constant.RepoStatePurposeGithubAppManifest,
	); errs != nil {
		logger.Errorf("failed to verify github app manifest state: %s", errs.Error())
		return "", errs
	}

	conversion, errs := u.convertGithubAppManifest(ctx, code)
	if errs != nil {
		logger.Errorf("failed to convert github app manifest: %s", errs.Error())
		return "", errs
	}

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     constant.ProviderTypeGitHub,
		Name:     firstNonEmpty(conversion.Name, conversion.Slug, "github"),
	}
	meta := providerrpm.ProviderGithubMetadata{
		AuthMode:      constant.ProviderAuthModeGithubApp,
		AppID:         fmt.Sprint(conversion.ID),
		AppSlug:       firstNonEmpty(conversion.Slug, githubAppSlugFromHTMLURL(conversion.HTMLURL)),
		AppHTMLURL:    conversion.HTMLURL,
		PrivateKey:    conversion.PEM,
		WebhookSecret: conversion.WebhookSecret,
	}
	if conversion.ClientID != "" || conversion.ClientSecret != "" {
		meta.OAuthApp = &providerrpm.OAuthApp{
			ClientID:     conversion.ClientID,
			ClientSecret: conversion.ClientSecret,
			RedirectURL:  u.cfg.HttpApp.PublicURL + "/api/v1/repos/github-app/setup",
		}
	}
	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set github app provider metadata: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, err)
	}
	if err := u.providerRepository.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create github app provider: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, err)
	}

	return u.dashboardURLWithQuery(map[string]string{
		"github_app_created": "1",
		"provider_id":        strconv.FormatInt(provider.ID, 10),
	}), nil
}

func (u *RepoUsecase) GetGithubAppInstallURL(
	ctx context.Context,
	providerID int64,
) (*repoucm.GithubAppInstallURLResponse, errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to load github app provider %d: %s", providerID, errs.Error())
		return nil, errs
	}
	if provider.Type != constant.ProviderTypeGitHub {
		logger.Errorf("provider %d is not github", providerID)
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}
	var meta providerrpm.ProviderGithubMetadata
	if err := provider.GetMetadata(&meta); err != nil {
		logger.Errorf(
			"failed to read github app metadata for provider %d: %s",
			providerID,
			err.Error(),
		)
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	if meta.AuthMode != constant.ProviderAuthModeGithubApp || meta.AppSlug == "" {
		logger.Errorf("provider %d is not an installable github app", providerID)
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}

	state, errs := u.signGithubAppState(
		ctx,
		constant.RepoStatePurposeGithubAppInstall,
		jwt.MapClaims{
			"provider_id": providerID,
		},
	)
	if errs != nil {
		logger.Errorf(
			"failed to sign github app install state for provider %d: %s",
			providerID,
			errs.Error(),
		)
		return nil, errs
	}
	installURL := fmt.Sprintf("https://github.com/apps/%s/installations/new", meta.AppSlug)
	parsed, err := url.Parse(installURL)
	if err != nil {
		logger.Errorf("failed to parse github app install url: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	query := parsed.Query()
	query.Set("state", state)
	parsed.RawQuery = query.Encode()
	return &repoucm.GithubAppInstallURLResponse{InstallURL: parsed.String()}, nil
}

func (u *RepoUsecase) HandleGithubAppInstall(
	ctx context.Context,
	installationID, setupAction, state string,
) (string, errors.IError) {
	logger := log.WithContext(ctx)
	if strings.TrimSpace(installationID) == "" || strings.TrimSpace(state) == "" {
		logger.Errorf("github app install callback missing installation_id or state")
		return "", errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}
	if setupAction != "" && setupAction != "install" && setupAction != "update" {
		logger.Errorf("unsupported github app setup action: %s", setupAction)
		return "", errors.New(fiber.StatusBadRequest, fmt.Errorf("unsupported github setup action"))
	}

	claims, errs := u.verifyStateClaims(ctx, state, constant.RepoStatePurposeGithubAppInstall)
	if errs != nil {
		logger.Errorf("failed to verify github app install state: %s", errs.Error())
		return "", errs
	}
	providerID, errs := claimInt64(ctx, claims, "provider_id")
	if errs != nil {
		logger.Errorf("failed to read provider id from github app install state: %s", errs.Error())
		return "", errs
	}

	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to load github app install provider %d: %s", providerID, errs.Error())
		return "", errs
	}
	var meta providerrpm.ProviderGithubMetadata
	if err := provider.GetMetadata(&meta); err != nil {
		logger.Errorf(
			"failed to read github app metadata for provider %d: %s",
			providerID,
			err.Error(),
		)
		return "", errors.New(fiber.StatusInternalServerError, err)
	}
	meta.InstallationID = installationID
	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf(
			"failed to update github app install metadata for provider %d: %s",
			providerID,
			err.Error(),
		)
		return "", errors.New(fiber.StatusInternalServerError, err)
	}
	if err := u.providerRepository.Update(ctx, provider); err != nil {
		logger.Errorf(
			"failed to persist github app installation for provider %d: %s",
			providerID,
			err.Error(),
		)
		return "", errors.New(fiber.StatusInternalServerError, err)
	}

	refreshed, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to reload github app provider %d: %s", providerID, errs.Error())
		return "", errs
	}
	if _, errs := u.syncRepos(ctx, refreshed); errs != nil {
		logger.Errorf(
			"github app provider %d installed but git sync failed: %s",
			providerID,
			errs.Error(),
		)
		return "", errs
	}

	return u.dashboardURLWithQuery(map[string]string{"connected": "1"}), nil
}

func (u *RepoUsecase) List(ctx context.Context) ([]*repoucm.RepoResponse, errors.IError) {
	logger := log.WithContext(ctx)
	items, err := u.connectedRepo.FindByPayload(ctx, connectedreporpm.FindByPayload{})
	if err != nil {
		logger.Errorf("failed to list connected repos: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	out := make([]*repoucm.RepoResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toRepoResponse(item))
	}
	return out, nil
}

func (u *RepoUsecase) Disconnect(ctx context.Context, id int64) errors.IError {
	logger := log.WithContext(ctx)
	if err := u.connectedRepo.Delete(ctx, id); err != nil {
		logger.Errorf("failed to disconnect git %d: %s", id, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *RepoUsecase) UpdateStatus(
	ctx context.Context,
	id int64,
	req repoucm.UpdateRepoStatusRequest,
) errors.IError {
	logger := log.WithContext(ctx)
	if req.Status != constant.RepoStatusInactive && req.Status != constant.RepoStatusActive {
		logger.Errorf("invalid git status %d for git %d", req.Status, id)
		return errors.New(fiber.StatusBadRequest, errors.ErrInvalidRepoStatus)
	}

	if _, err := u.connectedRepo.First(
		ctx,
		connectedreporpm.FindByPayload{ID: null.IntFrom(id)},
	); err != nil {
		logger.Errorf("connected git %d not found: %s", id, err.Error())
		return errors.New(fiber.StatusNotFound, errors.ErrConnectedRepoNotFound)
	}

	if err := u.connectedRepo.UpdateStatus(ctx, id, req.Status); err != nil {
		logger.Errorf("failed to update connected git %d status: %s", id, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *RepoUsecase) loadProvider(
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

func (u *RepoUsecase) syncRepos(
	ctx context.Context,
	provider *providerrpm.Provider,
) (int, errors.IError) {
	logger := log.WithContext(ctx)
	persist := func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError {
		if err := u.providerRepository.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
			logger.Errorf(
				"failed to persist refreshed oauth tokens for provider %d: %s",
				provider.ID,
				err.Error(),
			)
			return errors.New(fiber.StatusInternalServerError, err)
		}
		return nil
	}

	vcsSvc, errs := u.vcsFactory.ForProvider(provider, persist)
	if errs != nil {
		logger.Errorf(
			"failed to create sync vcs service for provider %d: %s",
			provider.ID,
			errs.Error(),
		)
		return 0, errs
	}

	repos, errs := vcsSvc.ListRepos(ctx)
	if errs != nil {
		logger.Errorf("failed to list repos from provider %d: %s", provider.ID, errs.Error())
		return 0, errs
	}

	now := time.Now()
	rows := make([]*connectedreporpm.ConnectedRepo, 0, len(repos))
	for _, r := range repos {
		rows = append(rows, &connectedreporpm.ConnectedRepo{
			ProviderID:    provider.ID,
			ExternalID:    r.ExternalID,
			Name:          r.Name,
			FullName:      r.FullName,
			Owner:         r.Owner,
			DefaultBranch: r.DefaultBranch,
			Language:      r.Language,
			Private:       r.Private,
			Status:        constant.RepoStatusInactive,
			HTMLURL:       r.HTMLURL,
			LastSyncedAt:  &now,
		})
	}

	if err := u.connectedRepo.BulkUpsert(ctx, rows); err != nil {
		logger.Errorf(
			"failed to upsert connected repos for provider %d: %s",
			provider.ID,
			err.Error(),
		)
		return 0, errors.New(fiber.StatusInternalServerError, err)
	}
	return len(rows), nil
}

func (u *RepoUsecase) buildProvider(
	ctx context.Context,
	request repoucm.RegisterGitProviderRequest,
) (provider *providerrpm.Provider, errs errors.IError) {
	logger := log.WithContext(ctx)
	name := request.Name.String
	if !request.Name.Valid {
		name = string(request.ProviderType)
	}

	provider = &providerrpm.Provider{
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
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set provider metadata: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	return provider, nil
}

func (u *RepoUsecase) buildGithubAppManifest(ctx context.Context) (string, errors.IError) {
	logger := log.WithContext(ctx)
	origin := u.cfg.HttpApp.PublicURL
	setupURL := origin + "/api/v1/repos/github-app/setup"
	installURL := origin + "/api/v1/repos/github-app/install"
	manifest := map[string]any{
		"redirect_url": setupURL,
		"setup_url":    installURL,
		"name": fmt.Sprintf(
			"Reviewly-%s-%s",
			time.Now().Format("2006-01-02"),
			strings.ToLower(str.RandomString(6)),
		),
		"url": origin,
		"hook_attributes": map[string]string{
			"url": origin + "/api/v1/repos/github-app/webhook",
		},
		"callback_urls":            []string{setupURL},
		"public":                   false,
		"request_oauth_on_install": false,
		"setup_on_update":          true,
		"default_permissions": map[string]string{
			"contents":      "read",
			"metadata":      "read",
			"emails":        "read",
			"pull_requests": "write",
			"checks":        "write",
		},
		"default_events": []string{"pull_request", "push"},
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		logger.Errorf("failed to marshal github app manifest: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, err)
	}
	return string(raw), nil
}

func (u *RepoUsecase) convertGithubAppManifest(
	ctx context.Context,
	code string,
) (*githubAppManifestConversionResponse, errors.IError) {
	body := bytes.NewReader([]byte("{}"))
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf(
			"%s/app-manifests/%s/conversions",
			constant.VCSGitHubAPIBaseURL,
			url.PathEscape(code),
		),
		body,
	)
	if err != nil {
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	req.Header.Set("Accept", constant.VCSGitHubAcceptHeader)
	req.Header.Set("X-GitHub-Api-Version", constant.VCSGitHubAPIVersion)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: constant.VCSRequestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("github app manifest conversion failed: %w", err),
		)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < fiber.StatusOK || resp.StatusCode >= fiber.StatusMultipleChoices {
		raw, _ := io.ReadAll(resp.Body)
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf(
				"github app manifest conversion returned %d: %s",
				resp.StatusCode,
				string(raw),
			),
		)
	}
	var out githubAppManifestConversionResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("decode github app manifest conversion: %w", err),
		)
	}
	if out.ID == 0 || out.PEM == "" {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("github app manifest conversion response is missing app credentials"),
		)
	}
	return &out, nil
}

func (u *RepoUsecase) dashboardURLWithQuery(values map[string]string) string {
	dashboardURL := u.cfg.OAuth.DashboardURL
	if dashboardURL == "" {
		dashboardURL = "http://localhost:8080/web/repos"
	}
	parsed, err := url.Parse(dashboardURL)
	if err != nil {
		return dashboardURL
	}
	query := parsed.Query()
	for key, value := range values {
		query.Set(key, value)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func (u *RepoUsecase) signState(ctx context.Context, providerID int64) (string, errors.IError) {
	return u.signGithubAppState(ctx, constant.RepoStatePurposeOAuth, jwt.MapClaims{
		"provider_id": providerID,
	})
}

func (u *RepoUsecase) signGithubAppState(
	ctx context.Context,
	purpose string,
	claims jwt.MapClaims,
) (string, errors.IError) {
	logger := log.WithContext(ctx)
	expiresAt := time.Now().Add(constant.RepoOAuthStateTTL)
	nonce := u.issueStateNonce(expiresAt)
	claims["purpose"] = purpose
	claims["nonce"] = nonce
	claims["exp"] = expiresAt.Unix()
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(u.cfg.JWT.SecretKey))
	if err != nil {
		u.consumeStateNonce(nonce)
		logger.Errorf("failed to sign oauth state: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, errors.ErrSignOAuthState)
	}
	return signed, nil
}

func (u *RepoUsecase) verifyState(ctx context.Context, state string) (int64, errors.IError) {
	claims, errs := u.verifyStateClaims(ctx, state, constant.RepoStatePurposeOAuth)
	if errs != nil {
		return 0, errs
	}
	providerID, errs := claimInt64(ctx, claims, "provider_id")
	if errs != nil {
		log.WithContext(ctx).Errorf("failed to read provider id from oauth state: %s", errs.Error())
		return 0, errs
	}
	return providerID, nil
}

func (u *RepoUsecase) verifyStateClaims(
	ctx context.Context,
	state, purpose string,
) (jwt.MapClaims, errors.IError) {
	logger := log.WithContext(ctx)
	token, err := jwt.Parse(state, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.ErrInvalidOAuthState
		}
		return []byte(u.cfg.JWT.SecretKey), nil
	})
	if err != nil || !token.Valid {
		if err != nil {
			logger.Errorf("failed to parse oauth state: %s", err.Error())
		} else {
			logger.Errorf("oauth state token is invalid")
		}
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		logger.Errorf("oauth state claims have invalid type")
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthClaims)
	}
	if claims["purpose"] != purpose {
		logger.Errorf("oauth state purpose mismatch")
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}
	nonce, ok := claims["nonce"].(string)
	if !ok || !u.consumeStateNonce(nonce) {
		logger.Errorf("oauth state nonce is invalid or already consumed")
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}
	return claims, nil
}

func (u *RepoUsecase) issueStateNonce(expiresAt time.Time) string {
	nonce := str.RandomString(32)
	u.stateMu.Lock()
	defer u.stateMu.Unlock()
	if u.stateNonces == nil {
		u.stateNonces = make(map[string]time.Time)
	}
	now := time.Now()
	for key, exp := range u.stateNonces {
		if now.After(exp) {
			delete(u.stateNonces, key)
		}
	}
	u.stateNonces[nonce] = expiresAt
	return nonce
}

func (u *RepoUsecase) consumeStateNonce(nonce string) bool {
	u.stateMu.Lock()
	defer u.stateMu.Unlock()
	expiresAt, ok := u.stateNonces[nonce]
	if !ok {
		return false
	}
	delete(u.stateNonces, nonce)
	return time.Now().Before(expiresAt)
}

func validGithubOrganizationName(name string) bool {
	if name == "" || len(name) > 39 || strings.HasPrefix(name, "-") ||
		strings.HasSuffix(name, "-") {
		return false
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			continue
		}
		return false
	}
	return true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func githubAppSlugFromHTMLURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) == 2 && parts[0] == "apps" {
		return parts[1]
	}
	return ""
}

type githubAppManifestConversionResponse struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	HTMLURL       string `json:"html_url"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	WebhookSecret string `json:"webhook_secret"`
	PEM           string `json:"pem"`
}

func claimInt64(ctx context.Context, claims jwt.MapClaims, key string) (int64, errors.IError) {
	logger := log.WithContext(ctx)
	switch v := claims[key].(type) {
	case float64:
		return int64(v), nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			logger.Errorf("invalid oauth state %s value: %s", key, err.Error())
			return 0, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
		}
		return parsed, nil
	default:
		logger.Errorf("invalid oauth state %s value type", key)
		return 0, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}
}

func toRepoResponse(item *connectedreporpm.ConnectedRepo) *repoucm.RepoResponse {
	resp := &repoucm.RepoResponse{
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
		resp.ProviderType = string(item.Provider.Type)
		resp.ProviderName = item.Provider.Name
	}
	return resp
}

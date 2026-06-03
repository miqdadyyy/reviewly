package implementation

import (
	"context"
	"strconv"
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
	repouc "github.com/miqdadyyy/reviewly/internal/usecase/repo"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

type RepoUsecase struct {
	cfg           config.Config
	vcsFactory    vcs.IVCSFactory
	providerRepo  providerrp.IProviderRepository
	connectedRepo connectedreporp.IConnectedRepoRepository
}

func NewRepoUsecase(
	cfg config.Config,
	vcsFactory vcs.IVCSFactory,
	providerRepo providerrp.IProviderRepository,
	connectedRepo connectedreporp.IConnectedRepoRepository,
) repouc.IRepoUsecase {
	return &RepoUsecase{
		cfg:           cfg,
		vcsFactory:    vcsFactory,
		providerRepo:  providerRepo,
		connectedRepo: connectedRepo,
	}
}

func (u *RepoUsecase) RegisterProvider(
	ctx context.Context,
	req repoucm.RegisterProviderRequest,
) (*repoucm.RegisterProviderResponse, errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.buildProvider(ctx, req)
	if errs != nil {
		logger.Errorf("failed to build repo provider: %s", errs.Error())
		return nil, errs
	}

	if err := u.providerRepo.Create(ctx, provider); err != nil {
		logger.Errorf("failed to create repo provider: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	return &repoucm.RegisterProviderResponse{
		ProviderID:   provider.ID,
		ProviderType: string(provider.Type),
		Name:         provider.Name,
	}, nil
}

func (u *RepoUsecase) Connect(
	ctx context.Context,
	providerID int64,
) (*repoucm.ConnectResponse, errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to load repo provider %d: %s", providerID, errs.Error())
		return nil, errs
	}

	vcsSvc, errs := u.vcsFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf("failed to create vcs service for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	state, errs := u.signState(ctx, provider.ID)
	if errs != nil {
		logger.Errorf("failed to sign oauth state for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	authorizeURL, errs := vcsSvc.AuthorizeURL(state)
	if errs != nil {
		logger.Errorf("failed to build authorize url for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	return &repoucm.ConnectResponse{
		AuthorizeURL: authorizeURL,
		State:        state,
	}, nil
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
		logger.Errorf("failed to create callback vcs service for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	tokens, errs := vcsSvc.ExchangeCode(ctx, req.Code)
	if errs != nil {
		logger.Errorf("failed to exchange oauth code for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	if err := u.providerRepo.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
		logger.Errorf("failed to update oauth tokens for provider %d: %s", provider.ID, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	refreshed, errs := u.loadProvider(ctx, providerID)
	if errs != nil {
		logger.Errorf("failed to reload provider %d after oauth token update: %s", providerID, errs.Error())
		return nil, errs
	}

	repoCount, errs := u.syncRepos(ctx, refreshed)
	if errs != nil {
		logger.Errorf("connected provider %d but repo sync failed: %s", provider.ID, errs.Error())
		return nil, errs
	}

	return &repoucm.CallbackResponse{
		ProviderID:  provider.ID,
		RepoCount:   repoCount,
		RedirectURL: u.cfg.OAuth.DashboardURL,
	}, nil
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
		logger.Errorf("failed to disconnect repo %d: %s", id, err.Error())
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}

func (u *RepoUsecase) loadProvider(
	ctx context.Context,
	providerID int64,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepo.First(ctx, providerrpm.FindByPayload{ID: null.IntFrom(providerID)})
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
		if err := u.providerRepo.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
			logger.Errorf("failed to persist refreshed oauth tokens for provider %d: %s", provider.ID, err.Error())
			return errors.New(fiber.StatusInternalServerError, err)
		}
		return nil
	}

	vcsSvc, errs := u.vcsFactory.ForProvider(provider, persist)
	if errs != nil {
		logger.Errorf("failed to create sync vcs service for provider %d: %s", provider.ID, errs.Error())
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
			HTMLURL:       r.HTMLURL,
			LastSyncedAt:  &now,
		})
	}

	if err := u.connectedRepo.BulkUpsert(ctx, rows); err != nil {
		logger.Errorf("failed to upsert connected repos for provider %d: %s", provider.ID, err.Error())
		return 0, errors.New(fiber.StatusInternalServerError, err)
	}
	return len(rows), nil
}

func (u *RepoUsecase) buildProvider(
	ctx context.Context,
	req repoucm.RegisterProviderRequest,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)
	name := req.Name.String
	if !req.Name.Valid {
		name = string(req.ProviderType)
	}

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     req.ProviderType,
		Name:     name,
	}

	app := &providerrpm.OAuthApp{
		ClientID:     req.ClientID,
		ClientSecret: req.ClientSecret,
		RedirectURL:  req.RedirectURL,
		Scopes:       req.Scopes,
	}

	var meta any
	switch req.ProviderType {
	case constant.ProviderTypeGitHub:
		meta = providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth, OAuthApp: app}
	case constant.ProviderTypeGitLab:
		meta = providerrpm.ProviderGitlabMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			BaseURL:  req.BaseURL.String,
			OAuthApp: app,
		}
	case constant.ProviderTypeBitbucket:
		meta = providerrpm.ProviderBitbucketMetadata{AuthMode: constant.ProviderAuthModeOAuth, OAuthApp: app}
	default:
		logger.Errorf("unsupported repo provider type: %s", req.ProviderType)
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedProvider)
	}

	if err := provider.SetMetadata(meta); err != nil {
		logger.Errorf("failed to set provider metadata: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	return provider, nil
}

func (u *RepoUsecase) signState(ctx context.Context, providerID int64) (string, errors.IError) {
	logger := log.WithContext(ctx)
	claims := jwt.MapClaims{
		"provider_id": providerID,
		"nonce":       str.RandomString(16),
		"exp":         time.Now().Add(constant.RepoOAuthStateTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(u.cfg.JWT.SecretKey))
	if err != nil {
		logger.Errorf("failed to sign oauth state: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, errors.ErrSignOAuthState)
	}
	return signed, nil
}

func (u *RepoUsecase) verifyState(ctx context.Context, state string) (int64, errors.IError) {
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
		return 0, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthState)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		logger.Errorf("oauth state claims have invalid type")
		return 0, errors.New(fiber.StatusBadRequest, errors.ErrInvalidOAuthClaims)
	}

	providerID, errs := claimInt64(ctx, claims, "provider_id")
	if errs != nil {
		logger.Errorf("failed to read provider id from oauth state: %s", errs.Error())
		return 0, errs
	}
	return providerID, nil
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
		HTMLURL:       item.HTMLURL,
		LastSyncedAt:  item.LastSyncedAt,
	}
	if item.Provider != nil {
		resp.ProviderType = string(item.Provider.Type)
		resp.ProviderName = item.Provider.Name
	}
	return resp
}

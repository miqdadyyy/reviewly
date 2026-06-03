package implementation

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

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

const oauthStateTTL = 10 * time.Minute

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
	provider, ierr := u.buildProvider(req)
	if ierr != nil {
		return nil, ierr
	}

	if err := u.providerRepo.Create(ctx, provider); err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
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
	provider, ierr := u.loadProvider(ctx, providerID)
	if ierr != nil {
		return nil, ierr
	}

	vcsSvc, ierr := u.vcsFactory.ForProvider(provider, nil)
	if ierr != nil {
		return nil, ierr
	}

	state, ierr := u.signState(provider.ID)
	if ierr != nil {
		return nil, ierr
	}

	authorizeURL, ierr := vcsSvc.AuthorizeURL(state)
	if ierr != nil {
		return nil, ierr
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

	if req.Error != "" {
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("oauth provider error: %s", req.Error))
	}
	if req.Code == "" {
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("missing oauth code"))
	}

	providerID, ierr := u.verifyState(req.State)
	if ierr != nil {
		return nil, ierr
	}

	provider, ierr := u.loadProvider(ctx, providerID)
	if ierr != nil {
		return nil, ierr
	}

	vcsSvc, ierr := u.vcsFactory.ForProvider(provider, nil)
	if ierr != nil {
		return nil, ierr
	}

	tokens, ierr := vcsSvc.ExchangeCode(ctx, req.Code)
	if ierr != nil {
		return nil, ierr
	}

	if err := u.providerRepo.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
	}

	refreshed, ierr := u.loadProvider(ctx, providerID)
	if ierr != nil {
		return nil, ierr
	}

	repoCount, ierr := u.syncRepos(ctx, refreshed)
	if ierr != nil {
		logger.Error(fmt.Sprintf("connected provider %d but repo sync failed: %s", provider.ID, ierr.Error()))
		return nil, ierr
	}

	return &repoucm.CallbackResponse{
		ProviderID:  provider.ID,
		RepoCount:   repoCount,
		RedirectURL: u.cfg.OAuth.DashboardURL,
	}, nil
}

func (u *RepoUsecase) List(ctx context.Context) ([]*repoucm.RepoResponse, errors.IError) {
	items, err := u.connectedRepo.FindByPayload(ctx, connectedreporpm.FindByPayload{})
	if err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
	}

	out := make([]*repoucm.RepoResponse, 0, len(items))
	for _, item := range items {
		out = append(out, toRepoResponse(item))
	}
	return out, nil
}

func (u *RepoUsecase) Disconnect(ctx context.Context, id int64) errors.IError {
	if err := u.connectedRepo.Delete(ctx, id); err != nil {
		return errors.New(http.StatusInternalServerError, err)
	}
	return nil
}

func (u *RepoUsecase) loadProvider(
	ctx context.Context,
	providerID int64,
) (*providerrpm.Provider, errors.IError) {
	provider, err := u.providerRepo.First(ctx, providerrpm.FindByPayload{ID: null.IntFrom(providerID)})
	if err != nil {
		return nil, errors.New(http.StatusNotFound, fmt.Errorf("provider %d not found", providerID))
	}
	return provider, nil
}

func (u *RepoUsecase) syncRepos(
	ctx context.Context,
	provider *providerrpm.Provider,
) (int, errors.IError) {
	persist := func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError {
		if err := u.providerRepo.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
			return errors.New(http.StatusInternalServerError, err)
		}
		return nil
	}

	vcsSvc, ierr := u.vcsFactory.ForProvider(provider, persist)
	if ierr != nil {
		return 0, ierr
	}

	repos, ierr := vcsSvc.ListRepos(ctx)
	if ierr != nil {
		return 0, ierr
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
		return 0, errors.New(http.StatusInternalServerError, err)
	}
	return len(rows), nil
}

func (u *RepoUsecase) buildProvider(
	req repoucm.RegisterProviderRequest,
) (*providerrpm.Provider, errors.IError) {
	name := req.Name
	if name == "" {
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
		meta = providerrpm.ProviderGithubMetadata{AuthMode: providerrpm.AuthModeOAuth, OAuthApp: app}
	case constant.ProviderTypeGitLab:
		meta = providerrpm.ProviderGitlabMetadata{
			AuthMode: providerrpm.AuthModeOAuth,
			BaseURL:  req.BaseURL,
			OAuthApp: app,
		}
	case constant.ProviderTypeBitbucket:
		meta = providerrpm.ProviderBitbucketMetadata{AuthMode: providerrpm.AuthModeOAuth, OAuthApp: app}
	default:
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("unsupported provider type: %q", req.ProviderType))
	}

	if err := provider.SetMetadata(meta); err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
	}
	return provider, nil
}

func (u *RepoUsecase) signState(providerID int64) (string, errors.IError) {
	claims := jwt.MapClaims{
		"provider_id": providerID,
		"nonce":       str.RandomString(16),
		"exp":         time.Now().Add(oauthStateTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(u.cfg.JWT.SecretKey))
	if err != nil {
		return "", errors.New(http.StatusInternalServerError, fmt.Errorf("sign oauth state: %w", err))
	}
	return signed, nil
}

func (u *RepoUsecase) verifyState(state string) (int64, errors.IError) {
	if state == "" {
		return 0, errors.New(http.StatusBadRequest, fmt.Errorf("missing oauth state"))
	}

	token, err := jwt.Parse(state, func(token *jwt.Token) (any, error) {
		return []byte(u.cfg.JWT.SecretKey), nil
	})
	if err != nil || !token.Valid {
		return 0, errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state"))
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state claims"))
	}

	providerID, ierr := claimInt64(claims, "provider_id")
	if ierr != nil {
		return 0, ierr
	}
	return providerID, nil
}

func claimInt64(claims jwt.MapClaims, key string) (int64, errors.IError) {
	switch v := claims[key].(type) {
	case float64:
		return int64(v), nil
	case string:
		parsed, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state %s", key))
		}
		return parsed, nil
	default:
		return 0, errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state %s", key))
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

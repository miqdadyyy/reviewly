package implementation

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/str"
	connectedreporp "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	oauth "github.com/miqdadyyy/reviewly/internal/services/oauth"
	oauthsm "github.com/miqdadyyy/reviewly/internal/services/oauth/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	repouc "github.com/miqdadyyy/reviewly/internal/usecase/repo"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

const oauthStateTTL = 10 * time.Minute

type RepoUsecase struct {
	cfg              config.Config
	oauthFactory     oauth.IOAuthFactory
	vcsFactory       vcs.IVCSFactory
	providerRepo     providerrp.IProviderRepository
	connectedRepo    connectedreporp.IConnectedRepoRepository
}

func NewRepoUsecase(
	cfg config.Config,
	oauthFactory oauth.IOAuthFactory,
	vcsFactory vcs.IVCSFactory,
	providerRepo providerrp.IProviderRepository,
	connectedRepo connectedreporp.IConnectedRepoRepository,
) repouc.IRepoUsecase {
	return &RepoUsecase{
		cfg:           cfg,
		oauthFactory:  oauthFactory,
		vcsFactory:    vcsFactory,
		providerRepo:  providerRepo,
		connectedRepo: connectedRepo,
	}
}

func (u *RepoUsecase) Connect(
	ctx context.Context,
	req repoucm.ConnectRequest,
) (*repoucm.ConnectResponse, errors.IError) {
	oauthSvc, ierr := u.oauthFactory.ForType(req.ProviderType)
	if ierr != nil {
		return nil, ierr
	}

	state, ierr := u.signState(req.ProviderType)
	if ierr != nil {
		return nil, ierr
	}

	return &repoucm.ConnectResponse{
		AuthorizeURL: oauthSvc.AuthorizeURL(state),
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

	providerType, ierr := u.verifyState(req.State)
	if ierr != nil {
		return nil, ierr
	}

	oauthSvc, ierr := u.oauthFactory.ForType(providerType)
	if ierr != nil {
		return nil, ierr
	}

	token, ierr := oauthSvc.Exchange(ctx, req.Code)
	if ierr != nil {
		return nil, ierr
	}

	provider, ierr := u.buildProvider(providerType, token)
	if ierr != nil {
		return nil, ierr
	}
	if err := u.providerRepo.Create(ctx, provider); err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
	}

	repoCount, ierr := u.syncRepos(ctx, provider)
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
	providerType constant.ProviderType,
	token *oauthsm.TokenResponse,
) (*providerrpm.Provider, errors.IError) {
	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     providerType,
		Name:     string(providerType),
	}

	tokens := &providerrpm.OAuthTokens{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		ExpiresAt:    token.ExpiresAt,
		Scope:        token.Scope,
	}

	var meta any
	switch providerType {
	case constant.ProviderTypeGitHub:
		meta = providerrpm.ProviderGithubMetadata{AuthMode: providerrpm.AuthModeOAuth, OAuth: tokens}
	case constant.ProviderTypeGitLab:
		meta = providerrpm.ProviderGitlabMetadata{
			AuthMode: providerrpm.AuthModeOAuth,
			BaseURL:  u.cfg.OAuth.GitLab.BaseURL,
			OAuth:    tokens,
		}
	case constant.ProviderTypeBitbucket:
		meta = providerrpm.ProviderBitbucketMetadata{AuthMode: providerrpm.AuthModeOAuth, OAuth: tokens}
	default:
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("unsupported provider type: %q", providerType))
	}

	if err := provider.SetMetadata(meta); err != nil {
		return nil, errors.New(http.StatusInternalServerError, err)
	}
	return provider, nil
}

func (u *RepoUsecase) signState(providerType constant.ProviderType) (string, errors.IError) {
	claims := jwt.MapClaims{
		"provider_type": string(providerType),
		"nonce":         str.RandomString(16),
		"exp":           time.Now().Add(oauthStateTTL).Unix(),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).
		SignedString([]byte(u.cfg.JWT.SecretKey))
	if err != nil {
		return "", errors.New(http.StatusInternalServerError, fmt.Errorf("sign oauth state: %w", err))
	}
	return signed, nil
}

func (u *RepoUsecase) verifyState(state string) (constant.ProviderType, errors.IError) {
	if state == "" {
		return "", errors.New(http.StatusBadRequest, fmt.Errorf("missing oauth state"))
	}

	token, err := jwt.Parse(state, func(token *jwt.Token) (any, error) {
		return []byte(u.cfg.JWT.SecretKey), nil
	})
	if err != nil || !token.Valid {
		return "", errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state"))
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state claims"))
	}
	providerType, ok := claims["provider_type"].(string)
	if !ok || providerType == "" {
		return "", errors.New(http.StatusBadRequest, fmt.Errorf("invalid oauth state provider"))
	}
	return constant.ProviderType(providerType), nil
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

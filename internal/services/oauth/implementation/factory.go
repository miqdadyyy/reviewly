package implementation

import (
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/bitbucket"
	"golang.org/x/oauth2/endpoints"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	oauth "github.com/miqdadyyy/reviewly/internal/services/oauth"
)

type OAuthFactory struct {
	cfg config.OAuthConfig
}

func NewOAuthFactory(cfg config.Config) oauth.IOAuthFactory {
	return &OAuthFactory{cfg: cfg.OAuth}
}

func (f *OAuthFactory) ForType(providerType constant.ProviderType) (oauth.IOAuthService, errors.IError) {
	switch providerType {
	case constant.ProviderTypeGitHub:
		return f.build(f.cfg.GitHub, endpoints.GitHub), nil
	case constant.ProviderTypeGitLab:
		return f.build(f.cfg.GitLab, gitlabEndpoint(f.cfg.GitLab.BaseURL)), nil
	case constant.ProviderTypeBitbucket:
		return f.build(f.cfg.Bitbucket, bitbucket.Endpoint), nil
	default:
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("unsupported oauth provider type: %q", providerType))
	}
}

func (f *OAuthFactory) build(providerCfg config.OAuthProviderConfig, endpoint oauth2.Endpoint) oauth.IOAuthService {
	return newOAuthService(&oauth2.Config{
		ClientID:     providerCfg.ClientID,
		ClientSecret: providerCfg.ClientSecret,
		RedirectURL:  providerCfg.RedirectURL,
		Scopes:       providerCfg.Scopes,
		Endpoint:     endpoint,
	})
}

func gitlabEndpoint(baseURL string) oauth2.Endpoint {
	base := strings.TrimSuffix(baseURL, "/")
	if base == "" {
		base = "https://gitlab.com"
	}
	return oauth2.Endpoint{
		AuthURL:  base + "/oauth/authorize",
		TokenURL: base + "/oauth/token",
	}
}

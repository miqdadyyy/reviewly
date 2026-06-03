package oauth

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	oauthsm "github.com/miqdadyyy/reviewly/internal/services/oauth/models"
)

type IOAuthFactory interface {
	ForType(providerType constant.ProviderType) (service IOAuthService, err errors.IError)
}

type IOAuthService interface {
	AuthorizeURL(state string) string
	Exchange(ctx context.Context, code string) (token *oauthsm.TokenResponse, err errors.IError)
	Refresh(ctx context.Context, refreshToken string) (token *oauthsm.TokenResponse, err errors.IError)
}

package implementation

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	oauth "github.com/miqdadyyy/reviewly/internal/services/oauth"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
)

const oauthExpirySkew = 30 * time.Second

const (
	listReposPageSize = 100
	listReposPageCap  = 10
)

// oauthAuthenticator centralizes the OAuth access-token lifecycle shared by all
// VCS providers: serve the cached token while valid, otherwise refresh and
// persist the rotated credentials before the new token is handed back.
type oauthAuthenticator struct {
	mu       sync.Mutex
	tokens   *providerrpm.OAuthTokens
	oauthSvc oauth.IOAuthService
	persist  vcs.TokenPersister
}

func (a *oauthAuthenticator) accessToken(ctx context.Context) (vcssm.AccessToken, errors.IError) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.tokens == nil {
		return vcssm.AccessToken{}, errors.New(http.StatusUnauthorized, fmt.Errorf("oauth not connected"))
	}

	if a.tokens.AccessToken != "" && !a.isExpired() {
		return a.toAccessToken(), nil
	}

	if a.oauthSvc == nil || a.tokens.RefreshToken == "" {
		return vcssm.AccessToken{}, errors.New(http.StatusUnauthorized, fmt.Errorf("oauth token expired and not refreshable"))
	}

	refreshed, ierr := a.oauthSvc.Refresh(ctx, a.tokens.RefreshToken)
	if ierr != nil {
		return vcssm.AccessToken{}, ierr
	}

	newTokens := providerrpm.OAuthTokens{
		AccessToken:  refreshed.AccessToken,
		RefreshToken: firstNonEmpty(refreshed.RefreshToken, a.tokens.RefreshToken),
		TokenType:    refreshed.TokenType,
		ExpiresAt:    refreshed.ExpiresAt,
		Scope:        firstNonEmpty(refreshed.Scope, a.tokens.Scope),
	}

	// Persist the rotated tokens before using them; if persistence fails the
	// upstream refresh token may already be invalidated, so we must surface the
	// error rather than silently lose it.
	if a.persist != nil {
		if ierr := a.persist(ctx, newTokens); ierr != nil {
			return vcssm.AccessToken{}, ierr
		}
	}

	a.tokens = &newTokens
	return a.toAccessToken(), nil
}

func (a *oauthAuthenticator) isExpired() bool {
	if a.tokens.ExpiresAt == nil {
		return false
	}
	return time.Now().Add(oauthExpirySkew).After(*a.tokens.ExpiresAt)
}

func (a *oauthAuthenticator) toAccessToken() vcssm.AccessToken {
	out := vcssm.AccessToken{Token: a.tokens.AccessToken}
	if a.tokens.ExpiresAt != nil {
		out.ExpiresAt = null.TimeFrom(*a.tokens.ExpiresAt)
	}
	return out
}

package implementation

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
)

const oauthExpirySkew = 30 * time.Second

const (
	listReposPageSize = 100
	listReposPageCap  = 10
)

// oauthClient wraps the generic OAuth2 authorization-code mechanics. Each VCS
// provider constructs one with its own endpoint and the client credentials from
// its stored metadata.
type oauthClient struct {
	config *oauth2.Config
}

func newOAuthClient(app *providerrpm.OAuthApp, endpoint oauth2.Endpoint) *oauthClient {
	if app == nil {
		return nil
	}
	return &oauthClient{
		config: &oauth2.Config{
			ClientID:     app.ClientID,
			ClientSecret: app.ClientSecret,
			RedirectURL:  app.RedirectURL,
			Scopes:       app.Scopes,
			Endpoint:     endpoint,
		},
	}
}

func (c *oauthClient) authorizeURL(state string) (string, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return "", errors.New(http.StatusBadRequest, fmt.Errorf("oauth credentials not configured"))
	}
	return c.config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

func (c *oauthClient) exchange(ctx context.Context, code string) (providerrpm.OAuthTokens, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return providerrpm.OAuthTokens{}, errors.New(http.StatusBadRequest, fmt.Errorf("oauth credentials not configured"))
	}
	token, err := c.config.Exchange(ctx, code)
	if err != nil {
		return providerrpm.OAuthTokens{}, errors.New(http.StatusBadGateway, fmt.Errorf("oauth exchange: %w", err))
	}
	return oauthTokensFromToken(token), nil
}

func (c *oauthClient) refresh(ctx context.Context, refreshToken string) (providerrpm.OAuthTokens, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return providerrpm.OAuthTokens{}, errors.New(http.StatusBadRequest, fmt.Errorf("oauth credentials not configured"))
	}
	source := c.config.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken})
	token, err := source.Token()
	if err != nil {
		return providerrpm.OAuthTokens{}, errors.New(http.StatusBadGateway, fmt.Errorf("oauth refresh: %w", err))
	}
	return oauthTokensFromToken(token), nil
}

func oauthTokensFromToken(token *oauth2.Token) providerrpm.OAuthTokens {
	out := providerrpm.OAuthTokens{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
	}
	if scope, ok := token.Extra("scope").(string); ok {
		out.Scope = scope
	}
	if !token.Expiry.IsZero() {
		expiresAt := token.Expiry
		out.ExpiresAt = &expiresAt
	}
	return out
}

// oauthAuthenticator centralizes the OAuth access-token lifecycle shared by all
// VCS providers: serve the cached token while valid, otherwise refresh and
// persist the rotated credentials before the new token is handed back.
type oauthAuthenticator struct {
	mu      sync.Mutex
	tokens  *providerrpm.OAuthTokens
	client  *oauthClient
	persist vcs.TokenPersister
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

	if a.client == nil || a.tokens.RefreshToken == "" {
		return vcssm.AccessToken{}, errors.New(http.StatusUnauthorized, fmt.Errorf("oauth token expired and not refreshable"))
	}

	refreshed, ierr := a.client.refresh(ctx, a.tokens.RefreshToken)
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

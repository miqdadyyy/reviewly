package implementation

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
	"golang.org/x/oauth2"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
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
			Endpoint:     endpoint,
		},
	}
}

func (c *oauthClient) authorizeURL(state string) (string, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return "", errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("oauth credentials not configured"),
		)
	}
	return c.config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

func (c *oauthClient) exchange(
	ctx context.Context,
	code string,
) (providerrpm.OAuthTokens, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return providerrpm.OAuthTokens{}, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("oauth credentials not configured"),
		)
	}
	token, err := c.config.Exchange(ctx, code)
	if err != nil {
		return providerrpm.OAuthTokens{}, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("oauth exchange: %w", err),
		)
	}
	return oauthTokensFromToken(token), nil
}

func (c *oauthClient) refresh(
	ctx context.Context,
	refreshToken string,
) (providerrpm.OAuthTokens, errors.IError) {
	if c == nil || c.config.ClientID == "" {
		return providerrpm.OAuthTokens{}, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("oauth credentials not configured"),
		)
	}
	source := c.config.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken})
	token, err := source.Token()
	if err != nil {
		return providerrpm.OAuthTokens{}, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("oauth refresh: %w", err),
		)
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
	persist gitsvc.TokenPersister
}

func (a *oauthAuthenticator) accessToken(ctx context.Context) (gitsm.AccessToken, errors.IError) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.tokens == nil {
		return gitsm.AccessToken{}, errors.New(
			fiber.StatusUnauthorized,
			fmt.Errorf("oauth not connected"),
		)
	}

	if a.tokens.AccessToken != "" && !a.isExpired() {
		return a.toAccessToken(), nil
	}

	if a.client == nil || a.tokens.RefreshToken == "" {
		return gitsm.AccessToken{}, errors.New(
			fiber.StatusUnauthorized,
			fmt.Errorf("oauth token expired and not refreshable"),
		)
	}

	refreshed, ierr := a.client.refresh(ctx, a.tokens.RefreshToken)
	if ierr != nil {
		return gitsm.AccessToken{}, ierr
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
			return gitsm.AccessToken{}, ierr
		}
	}

	a.tokens = &newTokens
	return a.toAccessToken(), nil
}

func (a *oauthAuthenticator) isExpired() bool {
	if a.tokens.ExpiresAt == nil {
		return false
	}
	return time.Now().Add(constant.GitOAuthExpirySkew).After(*a.tokens.ExpiresAt)
}

func (a *oauthAuthenticator) toAccessToken() gitsm.AccessToken {
	out := gitsm.AccessToken{Token: a.tokens.AccessToken}
	if a.tokens.ExpiresAt != nil {
		out.ExpiresAt = null.TimeFrom(*a.tokens.ExpiresAt)
	}
	return out
}

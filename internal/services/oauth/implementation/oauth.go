package implementation

import (
	"context"
	"fmt"
	"net/http"

	"golang.org/x/oauth2"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	oauth "github.com/miqdadyyy/reviewly/internal/services/oauth"
	oauthsm "github.com/miqdadyyy/reviewly/internal/services/oauth/models"
)

type OAuthService struct {
	config *oauth2.Config
}

func newOAuthService(config *oauth2.Config) oauth.IOAuthService {
	return &OAuthService{config: config}
}

func (s *OAuthService) AuthorizeURL(state string) string {
	return s.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
}

func (s *OAuthService) Exchange(
	ctx context.Context,
	code string,
) (*oauthsm.TokenResponse, errors.IError) {
	token, err := s.config.Exchange(ctx, code)
	if err != nil {
		return nil, errors.New(http.StatusBadGateway, fmt.Errorf("oauth exchange: %w", err))
	}
	return toTokenResponse(token), nil
}

func (s *OAuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*oauthsm.TokenResponse, errors.IError) {
	source := s.config.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken})
	token, err := source.Token()
	if err != nil {
		return nil, errors.New(http.StatusBadGateway, fmt.Errorf("oauth refresh: %w", err))
	}
	return toTokenResponse(token), nil
}

func toTokenResponse(token *oauth2.Token) *oauthsm.TokenResponse {
	out := &oauthsm.TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		Scope:        scopeFromToken(token),
	}
	if !token.Expiry.IsZero() {
		expiresAt := token.Expiry
		out.ExpiresAt = &expiresAt
	}
	return out
}

func scopeFromToken(token *oauth2.Token) string {
	if scope, ok := token.Extra("scope").(string); ok {
		return scope
	}
	return ""
}

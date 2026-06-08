package implementation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
	"gopkg.in/guregu/null.v4"
)

func TestGitFactory_ForProvider(t *testing.T) {
	tests := []struct {
		name        string
		provider    *providerrpm.Provider
		wantType    any
		wantErrCode int
	}{
		{
			name:     "github provider",
			provider: providerForFactory(t, constant.ProviderTypeGitHub),
			wantType: &GithubGitService{},
		},
		{
			name:     "gitlab provider",
			provider: providerForFactory(t, constant.ProviderTypeGitLab),
			wantType: &GitlabGitService{},
		},
		{
			name:     "bitbucket provider",
			provider: providerForFactory(t, constant.ProviderTypeBitbucket),
			wantType: &BitbucketGitService{},
		},
		{
			name:        "unsupported provider",
			provider:    &providerrpm.Provider{Type: constant.ProviderTypeJira},
			wantErrCode: fiber.StatusBadRequest,
		},
		{
			name:        "metadata error",
			provider:    &providerrpm.Provider{Type: constant.ProviderTypeGitHub},
			wantErrCode: fiber.StatusInternalServerError,
		},
	}

	factory := &GitFactory{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, err := factory.ForProvider(tt.provider, nil)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				assert.Nil(t, service)
				return
			}
			require.Nil(t, err)
			assert.IsType(t, tt.wantType, service)
		})
	}
}

func TestNewGitFactory(t *testing.T) {
	assert.IsType(t, &GitFactory{}, NewGitFactory(nil))
}

func TestOAuthClientAuthorizeURL(t *testing.T) {
	tests := []struct {
		name    string
		client  *oauthClient
		wantErr bool
	}{
		{name: "missing client", client: nil, wantErr: true},
		{
			name:    "missing credentials",
			client:  newOAuthClient(&providerrpm.OAuthApp{}, oauth2.Endpoint{}),
			wantErr: true,
		},
		{
			name: "success",
			client: newOAuthClient(
				&providerrpm.OAuthApp{
					ClientID:     "client",
					ClientSecret: "secret",
					RedirectURL:  "https://reviewly.test/callback",
				},
				oauth2.Endpoint{
					AuthURL:  "https://oauth.test/authorize",
					TokenURL: "https://oauth.test/token",
				},
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := tt.client.authorizeURL("state")

			if tt.wantErr {
				require.NotNil(t, err)
				assert.Equal(t, fiber.StatusBadRequest, err.GetHttpCode())
				assert.Empty(t, url)
				return
			}
			require.Nil(t, err)
			assert.Contains(t, url, "https://oauth.test/authorize")
			assert.Contains(t, url, "client_id=client")
			assert.Contains(t, url, "state=state")
		})
	}
}

func TestOAuthClientExchange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/token", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write(
			[]byte(
				`{"access_token":"access","refresh_token":"refresh","token_type":"Bearer","expires_in":3600,"scope":"git"}`,
			),
		)
		require.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	client := newOAuthClient(
		&providerrpm.OAuthApp{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURL:  "https://reviewly.test/callback",
		},
		oauth2.Endpoint{TokenURL: server.URL + "/token"},
	)

	tokens, err := client.exchange(mockCtx, "code")

	require.Nil(t, err)
	assert.Equal(t, "access", tokens.AccessToken)
	assert.Equal(t, "refresh", tokens.RefreshToken)
	assert.Equal(t, "Bearer", tokens.TokenType)
	assert.Equal(t, "git", tokens.Scope)
	require.NotNil(t, tokens.ExpiresAt)
}

func TestOAuthAuthenticatorAccessToken(t *testing.T) {
	future := time.Now().Add(time.Hour)
	past := time.Now().Add(-time.Hour)
	tests := []struct {
		name    string
		auth    *oauthAuthenticator
		want    string
		wantErr int
	}{
		{name: "missing tokens", auth: &oauthAuthenticator{}, wantErr: fiber.StatusUnauthorized},
		{
			name: "valid cached token",
			auth: &oauthAuthenticator{
				tokens: &providerrpm.OAuthTokens{AccessToken: "access", ExpiresAt: &future},
			},
			want: "access",
		},
		{
			name: "expired without refresh token",
			auth: &oauthAuthenticator{
				tokens: &providerrpm.OAuthTokens{AccessToken: "old", ExpiresAt: &past},
			},
			wantErr: fiber.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.auth.accessToken(mockCtx)

			if tt.wantErr > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErr, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.want, got.Token)
			assert.True(t, got.ExpiresAt.Valid)
		})
	}
}

func TestOAuthAuthenticatorAccessTokenPersistFailure(t *testing.T) {
	past := time.Now().Add(-time.Hour)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write(
			[]byte(
				`{"access_token":"new-access","refresh_token":"new-refresh","token_type":"Bearer","expires_in":3600}`,
			),
		)
		require.NoError(t, err)
	}))
	t.Cleanup(server.Close)

	auth := &oauthAuthenticator{
		tokens: &providerrpm.OAuthTokens{
			AccessToken:  "old",
			RefreshToken: "old-refresh",
			ExpiresAt:    &past,
		},
		client: newOAuthClient(
			&providerrpm.OAuthApp{ClientID: "client", ClientSecret: "secret"},
			oauth2.Endpoint{TokenURL: server.URL},
		),
		persist: func(context.Context, providerrpm.OAuthTokens) errors.IError {
			return errors.New(fiber.StatusInternalServerError, assert.AnError)
		},
	}

	got, err := auth.accessToken(mockCtx)

	require.NotNil(t, err)
	assert.Equal(t, fiber.StatusInternalServerError, err.GetHttpCode())
	assert.Empty(t, got.Token)
}

func TestOAuthTokensFromToken(t *testing.T) {
	expiresAt := time.Now().Add(time.Hour).Round(time.Second)
	token := &oauth2.Token{
		AccessToken:  "access",
		RefreshToken: "refresh",
		TokenType:    "Bearer",
		Expiry:       expiresAt,
	}
	token = token.WithExtra(map[string]any{"scope": "git"})

	got := oauthTokensFromToken(token)

	assert.Equal(t, "access", got.AccessToken)
	assert.Equal(t, "refresh", got.RefreshToken)
	assert.Equal(t, "Bearer", got.TokenType)
	assert.Equal(t, "git", got.Scope)
	require.NotNil(t, got.ExpiresAt)
	assert.Equal(t, expiresAt, got.ExpiresAt.Round(time.Second))
}

func providerForFactory(t *testing.T, providerType constant.ProviderType) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{Type: providerType}
	switch providerType {
	case constant.ProviderTypeGitHub:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderGithubMetadata{
					AuthMode: constant.ProviderAuthModeOAuth,
					OAuthApp: &providerrpm.OAuthApp{ClientID: "client"},
					OAuth:    &providerrpm.OAuthTokens{AccessToken: "access"},
				},
			),
		)
	case constant.ProviderTypeGitLab:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderGitlabMetadata{
					AuthMode:      constant.ProviderAuthModeOAuth,
					OAuthApp:      &providerrpm.OAuthApp{ClientID: "client"},
					OAuth:         &providerrpm.OAuthTokens{AccessToken: "access"},
					WebhookSecret: null.StringFrom("secret"),
				},
			),
		)
	case constant.ProviderTypeBitbucket:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderBitbucketMetadata{
					AuthMode:      constant.ProviderAuthModeOAuth,
					OAuthApp:      &providerrpm.OAuthApp{ClientID: "client"},
					OAuth:         &providerrpm.OAuthTokens{AccessToken: "access"},
					WebhookSecret: null.StringFrom("secret"),
				},
			),
		)
	}
	return provider
}

var _ gitsvc.TokenPersister

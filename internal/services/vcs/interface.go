package vcs

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
)

// TokenPersister writes refreshed OAuth tokens back to durable storage. It must
// be called before a freshly refreshed access token is used, so a rotated
// refresh token is never lost on a persistence failure.
type TokenPersister func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError

type IVCSFactory interface {
	ForProvider(provider *providerrpm.Provider, persist TokenPersister) (service IVCSService, err errors.IError)
}

type IVCSService interface {
	GetAccessToken(ctx context.Context) (token vcssm.AccessToken, err errors.IError)

	AuthorizeURL(state string) (url string, err errors.IError)
	ExchangeCode(ctx context.Context, code string) (tokens providerrpm.OAuthTokens, err errors.IError)

	ListRepos(ctx context.Context) (repos []*vcssm.Repository, err errors.IError)

	GetPullRequest(ctx context.Context, ref vcssm.PullRequestRef) (pr *vcssm.PullRequest, err errors.IError)
	GetChangedFiles(ctx context.Context, ref vcssm.PullRequestRef) (files []*vcssm.ChangedFile, err errors.IError)
	GetFileContent(ctx context.Context, ref vcssm.FileContentRef) (content *vcssm.FileContent, err errors.IError)

	VerifyWebhook(ctx context.Context, req vcssm.WebhookRequest) (err errors.IError)
	ParseWebhook(ctx context.Context, req vcssm.WebhookRequest) (event *vcssm.WebhookEvent, err errors.IError)
}

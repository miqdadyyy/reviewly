package git

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
)

// TokenPersister writes refreshed OAuth tokens back to durable storage. It must
// be called before a freshly refreshed access token is used, so a rotated
// refresh token is never lost on a persistence failure.
type TokenPersister func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError

type IGitFactory interface {
	ForProvider(
		provider *providerrpm.Provider,
		persist TokenPersister,
	) (service IGitService, errs errors.IError)
	WithUpdateOAuthTokenPersist(provider *providerrpm.Provider) TokenPersister
}

type IGitService interface {
	GetAccessToken(ctx context.Context) (token gitsm.AccessToken, err errors.IError)

	AuthorizeURL(state string) (url string, err errors.IError)
	ExchangeCode(
		ctx context.Context,
		code string,
	) (tokens providerrpm.OAuthTokens, err errors.IError)

	ListRepos(ctx context.Context) (repos []*gitsm.Repository, err errors.IError)

	GetPullRequest(
		ctx context.Context,
		ref gitsm.PullRequestRef,
	) (pr *gitsm.PullRequest, err errors.IError)
	GetChangedFiles(
		ctx context.Context,
		ref gitsm.PullRequestRef,
	) (files []*gitsm.ChangedFile, err errors.IError)
	GetFileContent(
		ctx context.Context,
		ref gitsm.FileContentRef,
	) (content *gitsm.FileContent, err errors.IError)

	VerifyWebhook(ctx context.Context, req gitsm.WebhookRequest) (err errors.IError)
	ParseWebhook(
		ctx context.Context,
		req gitsm.WebhookRequest,
	) (event *gitsm.WebhookEvent, err errors.IError)

	PostInlineComment(
		ctx context.Context,
		req gitsm.InlineCommentRequest,
	) (out gitsm.PostedComment, err errors.IError)
	PostSummaryComment(
		ctx context.Context,
		req gitsm.SummaryCommentRequest,
	) (out gitsm.PostedComment, err errors.IError)
	UpdateComment(ctx context.Context, ref gitsm.CommentRef, body string) (err errors.IError)
	ResolveComment(ctx context.Context, ref gitsm.CommentRef) (err errors.IError)
	CreateCheck(
		ctx context.Context,
		req gitsm.CreateCheckRequest,
	) (out gitsm.CheckRef, err errors.IError)
	UpdateCheck(
		ctx context.Context,
		ref gitsm.CheckRef,
		req gitsm.UpdateCheckRequest,
	) (err errors.IError)
	UpdatePullRequestDescription(
		ctx context.Context,
		ref gitsm.PullRequestRef,
		description string,
	) (err errors.IError)
}

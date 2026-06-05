package http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	repoucmocks "github.com/miqdadyyy/reviewly/internal/usecase/git/mocks"
	aiconnectorucmocks "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/mocks"
	prfetcherucmocks "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/mocks"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func noopProviderRepo() *fakeProviderRepo { return &fakeProviderRepo{} }
func noopGitFactory() *fakeGitFactory     { return &fakeGitFactory{} }

type fakeReviewUsecase struct {
	handleWebhookEventFn func(ctx context.Context, event gitsm.WebhookEvent, providerID int64) apperrors.IError
	retryReviewForPRFn   func(ctx context.Context, token string) (*reviewucm.EnqueueReviewResponse, apperrors.IError)
	runReviewForPRFn     func(ctx context.Context, req reviewucm.PRReviewJob) (*reviewucm.PRReviewResult, apperrors.IError)
}

var _ reviewuc.IReviewUsecase = (*fakeReviewUsecase)(nil)

func (f *fakeReviewUsecase) EnqueueReviewDiff(
	_ context.Context,
	_ reviewucm.ReviewDiffRequest,
) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
	return nil, nil
}

func (f *fakeReviewUsecase) ReviewDiff(
	_ context.Context,
	_ reviewucm.ReviewDiffRequest,
) (*reviewucm.ReviewDiffResponse, apperrors.IError) {
	return nil, nil
}

func (f *fakeReviewUsecase) HandleWebhookEvent(
	ctx context.Context,
	event gitsm.WebhookEvent,
	providerID int64,
) apperrors.IError {
	if f.handleWebhookEventFn != nil {
		return f.handleWebhookEventFn(ctx, event, providerID)
	}
	return nil
}

func (f *fakeReviewUsecase) EnqueueReviewForPR(
	_ context.Context,
	_ reviewucm.PRReviewJob,
) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
	return nil, nil
}

func (f *fakeReviewUsecase) RunReviewForPR(
	ctx context.Context,
	req reviewucm.PRReviewJob,
) (*reviewucm.PRReviewResult, apperrors.IError) {
	if f.runReviewForPRFn != nil {
		return f.runReviewForPRFn(ctx, req)
	}
	return nil, nil
}

func (f *fakeReviewUsecase) RetryReviewForPR(
	ctx context.Context,
	token string,
) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
	if f.retryReviewForPRFn != nil {
		return f.retryReviewForPRFn(ctx, token)
	}
	return nil, nil
}
func (f *fakeReviewUsecase) ReapStalePRReviews(_ context.Context) apperrors.IError {
	return nil
}

type fakeProviderRepo struct {
	providers []*providerrpm.Provider
	err       error
}

var _ providerrp.IProviderRepository = (*fakeProviderRepo)(nil)

func (f *fakeProviderRepo) First(
	_ context.Context,
	_ providerrpm.FindByPayload,
	_ ...pkgrepository.Options,
) (*providerrpm.Provider, error) {
	if f.err != nil {
		return nil, f.err
	}
	if len(f.providers) == 0 {
		return nil, apperrors.ErrProviderNotFound
	}
	return f.providers[0], nil
}

func (f *fakeProviderRepo) FindByPayload(
	_ context.Context,
	_ providerrpm.FindByPayload,
	_ ...pkgrepository.Options,
) ([]*providerrpm.Provider, error) {
	return f.providers, f.err
}

func (f *fakeProviderRepo) CountByPayload(
	_ context.Context,
	_ providerrpm.FindByPayload,
	_ ...pkgrepository.Options,
) (int64, error) {
	return int64(len(f.providers)), f.err
}

func (f *fakeProviderRepo) Create(
	_ context.Context,
	_ *providerrpm.Provider,
	_ ...pkgrepository.Options,
) error {
	return f.err
}

func (f *fakeProviderRepo) Update(
	_ context.Context,
	_ *providerrpm.Provider,
	_ ...pkgrepository.Options,
) error {
	return f.err
}

func (f *fakeProviderRepo) UpdateOAuthTokens(
	_ context.Context,
	_ int64,
	_ providerrpm.OAuthTokens,
	_ ...pkgrepository.Options,
) error {
	return f.err
}
func (f *fakeProviderRepo) Delete(_ context.Context, _ int64, _ ...pkgrepository.Options) error {
	return f.err
}

type fakeGitService struct {
	verifyErr apperrors.IError
	event     *gitsm.WebhookEvent
	parseErr  apperrors.IError
}

func (f *fakeGitService) GetAccessToken(_ context.Context) (gitsm.AccessToken, apperrors.IError) {
	return gitsm.AccessToken{}, nil
}
func (f *fakeGitService) AuthorizeURL(_ string) (string, apperrors.IError) { return "", nil }

func (f *fakeGitService) ExchangeCode(
	_ context.Context,
	_ string,
) (providerrpm.OAuthTokens, apperrors.IError) {
	return providerrpm.OAuthTokens{}, nil
}
func (f *fakeGitService) ListRepos(_ context.Context) ([]*gitsm.Repository, apperrors.IError) {
	return nil, nil
}

func (f *fakeGitService) GetPullRequest(
	_ context.Context,
	_ gitsm.PullRequestRef,
) (*gitsm.PullRequest, apperrors.IError) {
	return nil, nil
}

func (f *fakeGitService) GetChangedFiles(
	_ context.Context,
	_ gitsm.PullRequestRef,
) ([]*gitsm.ChangedFile, apperrors.IError) {
	return nil, nil
}

func (f *fakeGitService) GetFileContent(
	_ context.Context,
	_ gitsm.FileContentRef,
) (*gitsm.FileContent, apperrors.IError) {
	return nil, nil
}
func (f *fakeGitService) VerifyWebhook(_ context.Context, _ gitsm.WebhookRequest) apperrors.IError {
	return f.verifyErr
}

func (f *fakeGitService) ParseWebhook(
	_ context.Context,
	_ gitsm.WebhookRequest,
) (*gitsm.WebhookEvent, apperrors.IError) {
	return f.event, f.parseErr
}

func (f *fakeGitService) PostInlineComment(
	_ context.Context,
	_ gitsm.InlineCommentRequest,
) (gitsm.PostedComment, apperrors.IError) {
	return gitsm.PostedComment{}, nil
}

func (f *fakeGitService) PostSummaryComment(
	_ context.Context,
	_ gitsm.SummaryCommentRequest,
) (gitsm.PostedComment, apperrors.IError) {
	return gitsm.PostedComment{}, nil
}

func (f *fakeGitService) UpdateComment(
	_ context.Context,
	_ gitsm.CommentRef,
	_ string,
) apperrors.IError {
	return nil
}
func (f *fakeGitService) ResolveComment(_ context.Context, _ gitsm.CommentRef) apperrors.IError {
	return nil
}

func (f *fakeGitService) CreateCheck(
	_ context.Context,
	_ gitsm.CreateCheckRequest,
) (gitsm.CheckRef, apperrors.IError) {
	return gitsm.CheckRef{}, nil
}

func (f *fakeGitService) UpdateCheck(
	_ context.Context,
	_ gitsm.CheckRef,
	_ gitsm.UpdateCheckRequest,
) apperrors.IError {
	return nil
}

type fakeGitFactory struct {
	svc gitsvc.IGitService
	err apperrors.IError
}

var _ gitsvc.IGitFactory = (*fakeGitFactory)(nil)

func (f *fakeGitFactory) ForProvider(
	_ *providerrpm.Provider,
	_ gitsvc.TokenPersister,
) (gitsvc.IGitService, apperrors.IError) {
	return f.svc, f.err
}

func newWebhookTestApp(
	t *testing.T,
	reviewUsecase reviewuc.IReviewUsecase,
	providerRepo providerrp.IProviderRepository,
	factory gitsvc.IGitFactory,
) (*fiber.App, *Handler) {
	t.Helper()

	if providerRepo == nil {
		providerRepo = noopProviderRepo()
	}
	if factory == nil {
		factory = noopGitFactory()
	}

	handler := NewHandler(
		config.Config{},
		&log.Logger{},
		nil,
		validator.NewValidator(),
		exampleucmocks.NewMockIExampleUsecase(t),
		repoucmocks.NewMockIRepoUsecase(t),
		prfetcherucmocks.NewMockIPRFetcherUsecase(t),
		aiconnectorucmocks.NewMockIAIConnectorUsecase(t),
		reviewUsecase,
		providerRepo,
		factory,
	)

	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		userContext := context.Background()
		userContext = context.WithValue(userContext, constant.ContextRequestUUID, uuid.NewString())
		userContext = context.WithValue(userContext, constant.ContextRequestStartTime, time.Now())
		ctx.SetContext(userContext)
		return ctx.Next()
	})
	return app, handler
}

func TestHandleVCSWebhook(t *testing.T) {
	githubProvider := &providerrpm.Provider{ID: 1, Type: constant.ProviderTypeGitHub}

	tests := []struct {
		name         string
		path         string
		providerRepo providerrp.IProviderRepository
		factory      gitsvc.IGitFactory
		reviewUC     reviewuc.IReviewUsecase
		wantStatus   int
	}{
		{
			name:         "no providers found returns 401",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: nil},
			factory:      &fakeGitFactory{},
			reviewUC:     &fakeReviewUsecase{},
			wantStatus:   fiber.StatusUnauthorized,
		},
		{
			name:         "invalid signature returns 401",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					verifyErr: apperrors.New(
						fiber.StatusUnauthorized,
						apperrors.ErrUnsupportedProvider,
					),
				},
			},
			reviewUC:   &fakeReviewUsecase{},
			wantStatus: fiber.StatusUnauthorized,
		},
		{
			name:         "unsupported event returns 200",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					event: &gitsm.WebhookEvent{Type: constant.GitWebhookEventUnsupported},
				},
			},
			reviewUC:   &fakeReviewUsecase{},
			wantStatus: fiber.StatusOK,
		},
		{
			name:         "nil event returns 200",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					event: nil,
				},
			},
			reviewUC:   &fakeReviewUsecase{},
			wantStatus: fiber.StatusOK,
		},
		{
			name:         "valid event delegated to usecase returns 202",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					event: &gitsm.WebhookEvent{Type: constant.GitWebhookEventPullRequestOpened},
				},
			},
			reviewUC: &fakeReviewUsecase{
				handleWebhookEventFn: func(_ context.Context, _ gitsm.WebhookEvent, _ int64) apperrors.IError {
					return nil
				},
			},
			wantStatus: fiber.StatusAccepted,
		},
		{
			name:         "gitlab webhook path maps correctly",
			path:         "/gitlab/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					event: &gitsm.WebhookEvent{Type: constant.GitWebhookEventPullRequestOpened},
				},
			},
			reviewUC: &fakeReviewUsecase{
				handleWebhookEventFn: func(_ context.Context, _ gitsm.WebhookEvent, _ int64) apperrors.IError {
					return nil
				},
			},
			wantStatus: fiber.StatusAccepted,
		},
		{
			name:         "usecase error surfaces",
			path:         "/github-app/webhook",
			providerRepo: &fakeProviderRepo{providers: []*providerrpm.Provider{githubProvider}},
			factory: &fakeGitFactory{
				svc: &fakeGitService{
					event: &gitsm.WebhookEvent{Type: constant.GitWebhookEventPullRequestOpened},
				},
			},
			reviewUC: &fakeReviewUsecase{
				handleWebhookEventFn: func(_ context.Context, _ gitsm.WebhookEvent, _ int64) apperrors.IError {
					return apperrors.New(
						fiber.StatusInternalServerError,
						apperrors.ErrRepositoryNotFound,
					)
				},
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler := newWebhookTestApp(t, tt.reviewUC, tt.providerRepo, tt.factory)
			app.Post("/github-app/webhook", handler.HandleVCSWebhook)
			app.Post("/gitlab/webhook", handler.HandleVCSWebhook)
			app.Post("/bitbucket/webhook", handler.HandleVCSWebhook)

			req := httptest.NewRequest(http.MethodPost, tt.path, bytes.NewBufferString(`{}`))
			req.Header.Set("Content-Type", "application/json")
			resp, err := app.Test(req)
			require.NoError(t, err)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleRetryPRReview(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		accept     string
		reviewUC   reviewuc.IReviewUsecase
		wantStatus int
	}{
		{
			name:       "empty token returns 400",
			query:      "",
			reviewUC:   &fakeReviewUsecase{},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:  "invalid token returns 404",
			query: "?token=badtoken",
			reviewUC: &fakeReviewUsecase{
				retryReviewForPRFn: func(_ context.Context, _ string) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
					return nil, apperrors.New(fiber.StatusNotFound, apperrors.ErrRetryTokenInvalid)
				},
			},
			wantStatus: fiber.StatusNotFound,
		},
		{
			name:  "success returns JSON 200",
			query: "?token=validtoken",
			reviewUC: &fakeReviewUsecase{
				retryReviewForPRFn: func(_ context.Context, _ string) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
					return &reviewucm.EnqueueReviewResponse{JobID: "j1", Status: "queued"}, nil
				},
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:   "browser accept returns HTML 200",
			query:  "?token=validtoken",
			accept: "text/html,application/xhtml+xml",
			reviewUC: &fakeReviewUsecase{
				retryReviewForPRFn: func(_ context.Context, _ string) (*reviewucm.EnqueueReviewResponse, apperrors.IError) {
					return &reviewucm.EnqueueReviewResponse{JobID: "j1", Status: "queued"}, nil
				},
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler := newWebhookTestApp(t, tt.reviewUC, nil, nil)
			app.Get("/reviews/retry", handler.HandleRetryPRReview)

			req := httptest.NewRequest(http.MethodGet, "/reviews/retry"+tt.query, nil)
			if tt.accept != "" {
				req.Header.Set("Accept", tt.accept)
			}

			resp, err := app.Test(req)
			require.NoError(t, err)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)

			if tt.accept != "" && tt.wantStatus == fiber.StatusOK {
				assert.Equal(t, "text/html; charset=utf-8", resp.Header.Get("Content-Type"))
			}
		})
	}
}

func TestProviderTypeFromPath(t *testing.T) {
	tests := []struct {
		path     string
		wantType constant.ProviderType
		wantOK   bool
	}{
		{"/github-app/webhook", constant.ProviderTypeGitHub, true},
		{"/gitlab/webhook", constant.ProviderTypeGitLab, true},
		{"/bitbucket/webhook", constant.ProviderTypeBitbucket, true},
		{"/unknown/webhook", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, ok := providerTypeFromPath(tt.path)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.wantType, got)
		})
	}
}

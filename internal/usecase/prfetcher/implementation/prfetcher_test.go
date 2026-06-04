package implementation

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	connectedreporpmocks "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/mocks"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssmocks "github.com/miqdadyyy/reviewly/internal/services/vcs/mocks"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	prfetcherucm "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/models"
)

const (
	mockRepoID     = int64(7)
	mockProviderID = int64(1)
	mockPRNumber   = int64(42)
)

var mockCtx = context.Background()

func newPRFetcherUsecase(t *testing.T) (
	*PRFetcherUsecase,
	*vcssmocks.MockIVCSFactory,
	*providerrpmocks.MockIProviderRepository,
	*connectedreporpmocks.MockIConnectedRepoRepository,
) {
	t.Helper()

	vcsFactory := vcssmocks.NewMockIVCSFactory(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	connectedRepoRepository := connectedreporpmocks.NewMockIConnectedRepoRepository(t)

	return &PRFetcherUsecase{
		vcsFactory:    vcsFactory,
		providerRepo:  providerRepository,
		connectedRepo: connectedRepoRepository,
		cache:         nil,
	}, vcsFactory, providerRepository, connectedRepoRepository
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func githubProvider(t *testing.T) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		ID:       mockProviderID,
		Category: constant.ProviderCategoryVCS,
		Type:     constant.ProviderTypeGitHub,
		Name:     "github",
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth}))
	return provider
}

func TestPRFetcherUsecase_FetchPRDiff(t *testing.T) {
	connected := &connectedreporpm.ConnectedRepo{
		ID:         mockRepoID,
		ProviderID: mockProviderID,
		ExternalID: "1001",
		Name:       "reviewly",
		FullName:   "miqdadyyy/reviewly",
		Owner:      "miqdadyyy",
	}
	pullRequest := &vcssm.PullRequest{
		Number:       mockPRNumber,
		Title:        "Add feature",
		State:        constant.PullRequestStateOpen,
		Author:       "miqdadyyy",
		SourceBranch: "feature",
		TargetBranch: "main",
		HeadSHA:      "head-sha",
		BaseSHA:      "base-sha",
	}
	changedFiles := []*vcssm.ChangedFile{
		{
			Path:       "main.go",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom("diff --git a/main.go b/main.go\n@@ -1 +1 @@\n-old\n+new"),
		},
		{
			Path:       "logo.png",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom("diff --git a/logo.png b/logo.png\nBinary files a/logo.png and b/logo.png differ"),
		},
	}

	baseReq := prfetcherucm.FetchPRDiffRequest{RepoID: mockRepoID, Number: mockPRNumber}

	tests := []struct {
		name     string
		req      prfetcherucm.FetchPRDiffRequest
		mock     func(*vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository, *connectedreporpmocks.MockIConnectedRepoRepository)
		assert   func(*testing.T, *prfetcherucm.FetchPRDiffResponse)
		wantErrs apperrors.IError
	}{
		{
			name: "[failed-1] connected repo not found",
			req:  baseReq,
			mock: func(_ *vcssmocks.MockIVCSFactory, _ *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).
					Return(nil, stderrors.New("not found"))
			},
			wantErrs: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectedRepoNotFound),
		},
		{
			name: "[failed-2] provider not found",
			req:  baseReq,
			mock: func(_ *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).Return(connected, nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErrs: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "[failed-3] vcs factory fails",
			req:  baseReq,
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := githubProvider(t)
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).Return(connected, nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, apperrors.ErrProviderMetadataIsEmpty))
			},
			wantErrs: apperrors.New(fiber.StatusInternalServerError, apperrors.ErrProviderMetadataIsEmpty),
		},
		{
			name: "[failed-4] get pull request fails",
			req:  baseReq,
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := githubProvider(t)
				vcsService := vcssmocks.NewMockIVCSService(t)
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).Return(connected, nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("GetPullRequest", mockCtx, mock.AnythingOfType("models.PullRequestRef")).
					Return(nil, apperrors.New(fiber.StatusBadGateway, stderrors.New("upstream failed")))
			},
			wantErrs: apperrors.New(fiber.StatusBadGateway, stderrors.New("upstream failed")),
		},
		{
			name: "[failed-5] get changed files fails",
			req:  baseReq,
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := githubProvider(t)
				vcsService := vcssmocks.NewMockIVCSService(t)
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).Return(connected, nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("GetPullRequest", mockCtx, mock.AnythingOfType("models.PullRequestRef")).Return(pullRequest, nil)
				vcsService.On("GetChangedFiles", mockCtx, mock.AnythingOfType("models.PullRequestRef")).
					Return(nil, apperrors.New(fiber.StatusBadGateway, stderrors.New("files failed")))
			},
			wantErrs: apperrors.New(fiber.StatusBadGateway, stderrors.New("files failed")),
		},
		{
			name: "[success] fetches metadata and chunks diff, skipping binary",
			req:  baseReq,
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := githubProvider(t)
				vcsService := vcssmocks.NewMockIVCSService(t)
				connectedRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(mockRepoID)}).Return(connected, nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Run(func(args mock.Arguments) {
					require.NotNil(t, args.Get(1))
				}).Return(vcsService, nil)
				vcsService.On("GetPullRequest", mockCtx, mock.MatchedBy(func(ref vcssm.PullRequestRef) bool {
					return ref.Owner == "miqdadyyy" && ref.Repo == "reviewly" && ref.ProjectID == "1001" && ref.Number == mockPRNumber
				})).Return(pullRequest, nil)
				vcsService.On("GetChangedFiles", mockCtx, mock.AnythingOfType("models.PullRequestRef")).Return(changedFiles, nil)
			},
			assert: func(t *testing.T, resp *prfetcherucm.FetchPRDiffResponse) {
				assert.Equal(t, mockRepoID, resp.RepoID)
				assert.Equal(t, "github", resp.ProviderType)
				assert.Equal(t, mockPRNumber, resp.PullRequest.Number)
				assert.Equal(t, "Add feature", resp.PullRequest.Title)
				assert.Equal(t, "head-sha", resp.PullRequest.HeadSHA)
				assert.Equal(t, 2, resp.FileCount)
				require.Len(t, resp.Chunks, 1)
				assert.Equal(t, "main.go", resp.Chunks[0].FilePath)
				require.Len(t, resp.SkippedFiles, 1)
				assert.Equal(t, "logo.png", resp.SkippedFiles[0].FilePath)
				assert.Equal(t, "binary file", resp.SkippedFiles[0].Reason)
				assert.False(t, resp.FromCache)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, vcsFactory, providerRepository, connectedRepository := newPRFetcherUsecase(t)
			tt.mock(vcsFactory, providerRepository, connectedRepository)

			resp, errs := u.FetchPRDiff(mockCtx, tt.req)

			if tt.wantErrs != nil {
				assert.Nil(t, resp)
				assertIError(t, errs, tt.wantErrs)
				return
			}
			require.Nil(t, errs)
			tt.assert(t, resp)
		})
	}
}

func TestBuildPullRequestRef(t *testing.T) {
	tests := []struct {
		name string
		repo *connectedreporpm.ConnectedRepo
		want vcssm.PullRequestRef
	}{
		{
			name: "uses owner and name when present",
			repo: &connectedreporpm.ConnectedRepo{Owner: "acme", Name: "widgets", ExternalID: "55", FullName: "acme/widgets"},
			want: vcssm.PullRequestRef{Owner: "acme", Repo: "widgets", ProjectID: "55", Workspace: "acme", Number: mockPRNumber},
		},
		{
			name: "derives owner and name from full name when missing",
			repo: &connectedreporpm.ConnectedRepo{ExternalID: "66", FullName: "globex/gadgets"},
			want: vcssm.PullRequestRef{Owner: "globex", Repo: "gadgets", ProjectID: "66", Workspace: "globex", Number: mockPRNumber},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := buildPullRequestRef(tt.repo, mockPRNumber)
			assert.Equal(t, tt.want, got)
		})
	}
}

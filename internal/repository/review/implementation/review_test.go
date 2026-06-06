package implementation

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
)

var reviewRepoCtx = context.Background()

func newReviewRepository(t *testing.T) (*ReviewRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON").Error)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
	))

	return &ReviewRepository{BaseRepository: pkgrepository.NewBaseRepository(db, nil)}, db
}

func newReviewResultItemRepository(t *testing.T) (*ReviewResultItemRepository, *gorm.DB) {
	t.Helper()
	reviewRepository, db := newReviewRepository(t)
	return &ReviewResultItemRepository{BaseRepository: reviewRepository.BaseRepository}, db
}

func seedReviewProvider(
	t *testing.T,
	db *gorm.DB,
	category constant.ProviderCategory,
	providerType constant.ProviderType,
	name string,
) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		Category:      category,
		Type:          providerType,
		Name:          name,
		EncryptionKey: "plain-test-key",
	}
	switch category {
	case constant.ProviderCategoryAI:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderAIMetadata{APIKey: "test-key", Model: "gpt-test"},
			),
		)
	default:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
			),
		)
	}
	provider.Metadata.EncryptedValue = string(provider.Metadata.Data)
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func seedReviewRepositoryRow(
	t *testing.T,
	db *gorm.DB,
	providerID int64,
) *repositoryrpm.Repository {
	t.Helper()
	repo := &repositoryrpm.Repository{
		ProviderID: providerID,
		ExternalID: "repo-1",
		Name:       "reviewly",
		FullName:   "miqdadyyy/reviewly",
		Owner:      "miqdadyyy",
	}
	require.NoError(t, db.Create(repo).Error)
	return repo
}

func TestReviewRepository_CreateUpdateAndLoadWithItems(t *testing.T) {
	repo, db := newReviewRepository(t)
	itemRepo := &ReviewResultItemRepository{BaseRepository: repo.BaseRepository}
	gitProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryVCS,
		constant.ProviderTypeGitHub,
		"GitHub",
	)
	llmProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryAI,
		constant.ProviderTypeOpenAI,
		"OpenAI",
	)
	gitRepo := seedReviewRepositoryRow(t, db, gitProvider.ID)

	prRef := gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 12}
	checkRef := gitsm.CheckRef{Ref: prRef, ExternalID: "check-123"}
	pullRequestRef, err := json.Marshal(prRef)
	require.NoError(t, err)
	gitCheckRef, err := json.Marshal(checkRef)
	require.NoError(t, err)

	review := &reviewrpm.Review{
		RepositoryID:        gitRepo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProvider.ID,
		PullRequestRef:      pullRequestRef,
		PullRequestMetadata: json.RawMessage(`{"head_sha":"abc123","title":"Add feature"}`),
		GitCheckRef:         gitCheckRef,
		Status:              constant.ReviewStatusQueued,
		Metadata:            json.RawMessage(`{"source":"webhook"}`),
	}

	err = repo.Create(reviewRepoCtx, review)
	require.NoError(t, err)
	require.NotZero(t, review.ID)

	item := &reviewrpm.ReviewResultItem{
		ReviewID:  review.ID,
		FilePath:  "internal/foo.go",
		Content:   "finding body",
		LineStart: 10,
		LineEnd:   10,
		Level:     constant.ReviewIssueLevelHigh,
		Status:    constant.ReviewResultItemStatusPending,
	}
	require.NoError(t, itemRepo.CreateBulk(reviewRepoCtx, []*reviewrpm.ReviewResultItem{item}))
	require.NotZero(t, item.ID)

	review.Status = constant.ReviewStatusPosting
	review.ReviewSummary = null.StringFrom("LLM summary")
	require.NoError(t, repo.Update(reviewRepoCtx, review))

	got, err := repo.GetByID(reviewRepoCtx, review.ID)
	require.NoError(t, err)
	assert.Equal(t, constant.ReviewStatusPosting, got.Status)
	assert.Equal(t, "LLM summary", got.ReviewSummary.String)
	assert.Len(t, got.ResultItems, 1)
	assert.Equal(t, constant.ReviewIssueLevelHigh, got.ResultItems[0].Level)
}

func TestReviewResultItemRepository_Update(t *testing.T) {
	itemRepo, db := newReviewResultItemRepository(t)
	gitProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryVCS,
		constant.ProviderTypeGitHub,
		"GitHub",
	)
	llmProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryAI,
		constant.ProviderTypeOpenAI,
		"OpenAI",
	)
	gitRepo := seedReviewRepositoryRow(t, db, gitProvider.ID)
	review := &reviewrpm.Review{
		RepositoryID:        gitRepo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProvider.ID,
		PullRequestRef:      json.RawMessage(`{"owner":"miqdadyyy","repo":"reviewly","number":1}`),
		PullRequestMetadata: json.RawMessage(`{}`),
		GitCheckRef:         json.RawMessage(`{}`),
		Status:              constant.ReviewStatusPosting,
		Metadata:            json.RawMessage(`{}`),
	}
	require.NoError(t, db.Create(review).Error)

	item := &reviewrpm.ReviewResultItem{
		ReviewID: review.ID,
		FilePath: "internal/foo.go",
		Content:  "finding body",
		Level:    constant.ReviewIssueLevelMedium,
		Status:   constant.ReviewResultItemStatusPending,
	}
	require.NoError(t, itemRepo.Create(reviewRepoCtx, item))

	item.Status = constant.ReviewResultItemStatusPosted
	item.ProviderCommentID = null.StringFrom("comment-1")
	require.NoError(t, itemRepo.Update(reviewRepoCtx, item))

	items, err := itemRepo.FindByReviewID(reviewRepoCtx, review.ID)
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, constant.ReviewResultItemStatusPosted, items[0].Status)
	assert.Equal(t, "comment-1", items[0].ProviderCommentID.String)
}

func TestReviewRepository_FindRunningByPullRequest(t *testing.T) {
	repo, db := newReviewRepository(t)
	gitProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryVCS,
		constant.ProviderTypeGitHub,
		"GitHub",
	)
	llmProvider := seedReviewProvider(
		t,
		db,
		constant.ProviderCategoryAI,
		constant.ProviderTypeOpenAI,
		"OpenAI",
	)
	gitRepo := seedReviewRepositoryRow(t, db, gitProvider.ID)

	prRef := gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 99}
	pullRequestRef, err := json.Marshal(prRef)
	require.NoError(t, err)
	review := &reviewrpm.Review{
		RepositoryID:        gitRepo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProvider.ID,
		PullRequestRef:      pullRequestRef,
		PullRequestMetadata: json.RawMessage(`{"head_sha":"target-sha"}`),
		GitCheckRef:         json.RawMessage(`{}`),
		Status:              constant.ReviewStatusAnalyzing,
		Metadata:            json.RawMessage(`{}`),
	}
	require.NoError(t, repo.Create(reviewRepoCtx, review))

	got, err := repo.FindRunningByPullRequest(reviewRepoCtx, gitRepo.ID, prRef, "target-sha")
	require.NoError(t, err)
	assert.Equal(t, review.ID, got.ID)
}

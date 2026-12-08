package implementation

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpi "github.com/miqdadyyy/reviewly/internal/repository/repository/implementation"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrpi "github.com/miqdadyyy/reviewly/internal/repository/review/implementation"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	settingrpmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	gitmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	reviewsvmocks "github.com/miqdadyyy/reviewly/internal/services/review/mocks"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

var reviewCtx = context.Background()

func TestNewReviewUsecase(t *testing.T) {
	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	gitRepository := repositoryrpi.NewRepository(&pkgrepository.BaseRepository{})
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	reviewRepository := reviewrpi.NewReviewRepository(&pkgrepository.BaseRepository{})
	reviewResultItemRepository := reviewrpi.NewReviewResultItemRepository(
		&pkgrepository.BaseRepository{},
	)
	reviewMethodServiceFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	llmServiceFactory := llmmocks.NewMockILLMFactory(t)

	got := NewReviewUsecase(
		config.Config{},
		pubSubClient,
		providerRepository,
		gitRepository,
		settingRepository,
		reviewRepository,
		reviewResultItemRepository,
		reviewMethodServiceFactory,
		gitHostServiceFactory,
		llmServiceFactory,
	)

	usecase, ok := got.(*ReviewUsecase)
	require.True(t, ok)
	assert.Same(t, pubSubClient, usecase.pubSubClient)
	assert.Same(t, providerRepository, usecase.providerRepository)
	assert.Same(t, gitRepository, usecase.gitRepository)
	assert.Same(t, settingRepository, usecase.settingRepository)
	assert.Same(t, reviewRepository, usecase.reviewRepository)
	assert.Same(t, reviewResultItemRepository, usecase.reviewResultItemRepository)
	assert.Same(t, reviewMethodServiceFactory, usecase.reviewMethodServiceFactory)
	assert.Same(t, gitHostServiceFactory, usecase.gitHostServiceFactory)
	assert.Same(t, llmServiceFactory, usecase.llmServiceFactory)
}

func TestReviewUsecase_resolveRepositoryLLMProviderID(t *testing.T) {
	aiCategory := null.StringFrom(string(constant.ProviderCategoryAI))
	defaultConnectorPayload := settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	}

	t.Run("[success-1] uses explicit repository ai connector", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		usecase := &ReviewUsecase{providerRepository: providerRepository}

		got, errs := usecase.resolveRepositoryLLMProviderID(
			reviewCtx,
			&repositoryrpm.Repository{ID: 7, AIConnectorID: null.IntFrom(42)},
		)

		require.Nil(t, errs)
		assert.Equal(t, int64(42), got)
	})

	t.Run("[success-2] falls back to stored default connector", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, defaultConnectorPayload).
			Return(&settingrpm.Setting{Value: "15"}, nil)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{
			ID:       null.IntFrom(15),
			Category: aiCategory,
		}).Return(&providerrpm.Provider{ID: 15}, nil)
		usecase := &ReviewUsecase{
			providerRepository: providerRepository,
			settingRepository:  settingRepository,
		}

		got, errs := usecase.resolveRepositoryLLMProviderID(
			reviewCtx,
			&repositoryrpm.Repository{ID: 7},
		)

		require.Nil(t, errs)
		assert.Equal(t, int64(15), got)
	})

	t.Run("[success-3] falls back to first ai provider", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, defaultConnectorPayload).
			Return(nil, gorm.ErrRecordNotFound)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{
			Category: aiCategory,
		}).Return(&providerrpm.Provider{ID: 9}, nil)
		usecase := &ReviewUsecase{
			providerRepository: providerRepository,
			settingRepository:  settingRepository,
		}

		got, errs := usecase.resolveRepositoryLLMProviderID(
			reviewCtx,
			&repositoryrpm.Repository{ID: 7},
		)

		require.Nil(t, errs)
		assert.Equal(t, int64(9), got)
	})

	t.Run("[failed-1] returns not configured when no default exists", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, defaultConnectorPayload).
			Return(nil, gorm.ErrRecordNotFound)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{
			Category: aiCategory,
		}).Return(nil, gorm.ErrRecordNotFound)
		usecase := &ReviewUsecase{
			providerRepository: providerRepository,
			settingRepository:  settingRepository,
		}

		_, errs := usecase.resolveRepositoryLLMProviderID(
			reviewCtx,
			&repositoryrpm.Repository{ID: 7},
		)

		require.NotNil(t, errs)
		assert.Equal(t, errors.ErrAIConnectorNotConfigured.Error(), errs.GetMessage())
	})
}

func TestReviewUsecase_ProcessReviewPersistsReviewAndPublishesReviewID(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON").Error)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
	))

	gitProvider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryVCS,
		Type:          constant.ProviderTypeGitHub,
		Name:          "GitHub",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		gitProvider.SetMetadata(
			providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
		),
	)
	gitProvider.Metadata.EncryptedValue = string(gitProvider.Metadata.Data)
	require.NoError(t, db.Create(gitProvider).Error)
	llmProvider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryAI,
		Type:          constant.ProviderTypeOpenAI,
		Name:          "OpenAI",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		llmProvider.SetMetadata(
			providerrpm.ProviderAIMetadata{APIKey: "test-key", Model: "gpt-test"},
		),
	)
	llmProvider.Metadata.EncryptedValue = string(llmProvider.Metadata.Data)
	require.NoError(t, db.Create(llmProvider).Error)
	gitRepo := &repositoryrpm.Repository{
		ProviderID:    gitProvider.ID,
		ExternalID:    "repo-1",
		Name:          "reviewly",
		FullName:      "miqdadyyy/reviewly",
		Owner:         "miqdadyyy",
		AIConnectorID: null.IntFrom(llmProvider.ID),
		Status:        constant.GitStatusActive,
	}
	require.NoError(t, db.Create(gitRepo).Error)

	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	gitHostService := gitmocks.NewMockIGitService(t)
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	settingRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(nil, gorm.ErrRecordNotFound).
		Once()
	usecase := &ReviewUsecase{
		settingRepository:  settingRepository,
		pubSubClient:       pubSubClient,
		providerRepository: providerRepository,
		gitRepository: repositoryrpi.NewRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
		reviewRepository: reviewrpi.NewReviewRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
		reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
		reviewMethodServiceFactory: reviewsvmocks.NewMockIReviewMethodServiceFactory(t),
		gitHostServiceFactory:      gitHostServiceFactory,
		llmServiceFactory:          llmmocks.NewMockILLMFactory(t),
	}

	ref := gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 7}
	providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(gitProvider, nil).
		Once()
	gitHostServiceFactory.On("ForProvider", gitProvider, mock.Anything).
		Return(gitHostService, nil).
		Once()
	gitHostService.On("GetPullRequest", reviewCtx, ref).
		Return(&gitsm.PullRequest{Number: 7, Title: "Add feature", HeadSHA: "head-sha", BaseSHA: "base-sha"}, nil).
		Once()
	gitHostService.On("CreateCheck", reviewCtx, mock.AnythingOfType("models.CreateCheckRequest")).
		Return(gitsm.CheckRef{Ref: ref, ExternalID: "check-1"}, nil).
		Once()
	pubSubClient.On("Publish", reviewCtx, constant.PubSubTopicAnalyzeSourceCode, mock.MatchedBy(func(req reviewucm.AnalyzeSourceCodeRequest) bool {
		return req.ReviewID > 0
	})).
		Return(nil).
		Once()

	_, errs := usecase.ProcessReview(
		reviewCtx,
		reviewucm.ProcessReviewRequest{ProviderID: gitProvider.ID, Ref: ref},
	)
	require.Nil(t, errs)

	var stored reviewrpm.Review
	require.NoError(t, db.First(&stored).Error)
	assert.Equal(t, gitRepo.ID, stored.RepositoryID)
	assert.Equal(t, constant.ReviewMethodDiffOnly, stored.ReviewMethod)
	assert.Equal(t, llmProvider.ID, stored.LLMProviderID)
	assert.Equal(t, constant.ReviewStatusQueued, stored.Status)
	var storedRef gitsm.PullRequestRef
	require.NoError(t, json.Unmarshal(stored.PullRequestRef, &storedRef))
	assert.Equal(t, ref, storedRef)
	assert.Contains(t, string(stored.GitCheckRef), "check-1")
}

func TestReviewUsecase_GetReviewListEmpty(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
	))

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
	}

	resp, errs := usecase.GetReviewList(reviewCtx, reviewucm.GetReviewListRequest{})
	require.Nil(t, errs)
	assert.Empty(t, resp.Items)
	assert.Equal(t, 0, resp.Total)
}

func TestReviewUsecase_GetReviewDetailMissing(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
	))

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
	}

	_, errs := usecase.GetReviewDetail(reviewCtx, reviewucm.GetReviewDetailRequest{ID: 999})
	require.NotNil(t, errs)
	assert.Equal(t, "pr review not found", errs.GetMessage())
}

func newReviewTestDB(t *testing.T) *gorm.DB {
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
	return db
}

func seedReviewProviders(
	t *testing.T,
	db *gorm.DB,
) (gitProv *providerrpm.Provider, llmProv *providerrpm.Provider, repo *repositoryrpm.Repository) {
	t.Helper()

	gitProv = &providerrpm.Provider{
		Category:      constant.ProviderCategoryVCS,
		Type:          constant.ProviderTypeGitHub,
		Name:          "GitHub",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		gitProv.SetMetadata(
			providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
		),
	)
	gitProv.Metadata.EncryptedValue = string(gitProv.Metadata.Data)
	require.NoError(t, db.Create(gitProv).Error)

	llmProv = &providerrpm.Provider{
		Category:      constant.ProviderCategoryAI,
		Type:          constant.ProviderTypeOpenAI,
		Name:          "OpenAI",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		llmProv.SetMetadata(providerrpm.ProviderAIMetadata{APIKey: "test-key", Model: "gpt-4"}),
	)
	llmProv.Metadata.EncryptedValue = string(llmProv.Metadata.Data)
	require.NoError(t, db.Create(llmProv).Error)

	repo = &repositoryrpm.Repository{
		ProviderID:    gitProv.ID,
		ExternalID:    "repo-seed",
		Name:          "reviewly",
		FullName:      "miqdadyyy/reviewly",
		Owner:         "miqdadyyy",
		AIConnectorID: null.IntFrom(llmProv.ID),
	}
	require.NoError(t, db.Create(repo).Error)

	return gitProv, llmProv, repo
}

func TestReviewUsecase_loadProvider(t *testing.T) {
	t.Run("[failed-1] db error propagates as internal server error", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(5)}).
			Return(nil, assert.AnError).
			Once()
		usecase := &ReviewUsecase{providerRepository: providerRepository}

		_, errs := usecase.loadProvider(reviewCtx, 5)
		require.NotNil(t, errs)
		assert.Equal(t, 500, errs.GetHttpCode())
		assert.Equal(t, assert.AnError, errs.GetSysMessage())
	})

	t.Run("[failed-2] nil provider returns not found", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(99)}).
			Return(nil, nil).
			Once()
		usecase := &ReviewUsecase{providerRepository: providerRepository}

		_, errs := usecase.loadProvider(reviewCtx, 99)
		require.NotNil(t, errs)
		assert.Equal(t, errors.ErrProviderNotFound.Error(), errs.GetMessage())
	})
}

func TestReviewUsecase_defaultConnectorID(t *testing.T) {
	payload := settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	}

	t.Run("[failed-1] db error (non-not-found) propagates", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, payload).
			Return(nil, assert.AnError).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		_, errs := usecase.defaultConnectorID(reviewCtx)
		require.NotNil(t, errs)
		assert.Equal(t, 500, errs.GetHttpCode())
		assert.Equal(t, assert.AnError, errs.GetSysMessage())
	})

	t.Run("[success-1] invalid value string returns null without error", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, payload).
			Return(&settingrpm.Setting{Value: "not-a-number"}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got, errs := usecase.defaultConnectorID(reviewCtx)
		require.Nil(t, errs)
		assert.False(t, got.Valid)
	})

	t.Run("[success-2] zero value returns null without error", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, payload).
			Return(&settingrpm.Setting{Value: "0"}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got, errs := usecase.defaultConnectorID(reviewCtx)
		require.Nil(t, errs)
		assert.False(t, got.Valid)
	})
}

func TestReviewUsecase_loadRepositoryRule(t *testing.T) {
	repoID := int64(42)
	rulePayload := settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
		Key:  null.StringFrom("42"),
	}

	t.Run("[success-1] enabled rule returns content", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(&settingrpm.Setting{Value: `{"content":"no panics","is_enabled":true}`}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Equal(t, "no panics", got.Content)
		assert.Equal(t, constant.ReviewAllIssueLevels, got.Severities)
		assert.Equal(t, constant.ReviewIssueLevelHigh, got.BlockThreshold)
		assert.Empty(t, got.IgnoredFileTypes)
	})

	t.Run("[success-2] disabled rule returns empty string", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(&settingrpm.Setting{Value: `{"content":"rules","is_enabled":false}`}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Empty(t, got.Content)
		assert.Equal(t, constant.ReviewAllIssueLevels, got.Severities)
		assert.Equal(t, constant.ReviewIssueLevelHigh, got.BlockThreshold)
		assert.Empty(t, got.IgnoredFileTypes)
	})

	t.Run("[success-3] not-found returns empty string", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(nil, gorm.ErrRecordNotFound).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Empty(t, got.Content)
		assert.Equal(t, constant.ReviewAllIssueLevels, got.Severities)
		assert.Equal(t, constant.ReviewIssueLevelHigh, got.BlockThreshold)
		assert.Empty(t, got.IgnoredFileTypes)
	})

	t.Run("[success-4] db error (non-not-found) returns empty string", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(nil, assert.AnError).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Empty(t, got.Content)
		assert.Equal(t, constant.ReviewAllIssueLevels, got.Severities)
		assert.Equal(t, constant.ReviewIssueLevelHigh, got.BlockThreshold)
		assert.Empty(t, got.IgnoredFileTypes)
	})

	t.Run("[success-5] invalid json value returns empty string", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(&settingrpm.Setting{Value: "not-json{"}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Empty(t, got.Content)
		assert.Equal(t, constant.ReviewAllIssueLevels, got.Severities)
		assert.Equal(t, constant.ReviewIssueLevelHigh, got.BlockThreshold)
		assert.Empty(t, got.IgnoredFileTypes)
	})

	t.Run("[success-6] structured rule returns configured fields", func(t *testing.T) {
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, rulePayload).
			Return(&settingrpm.Setting{Value: `{"content":"no docs","is_enabled":true,"severities":["high","critical"],"block_threshold":"critical","ignored_file_types":[".md","vendor/**"]}`}, nil).
			Once()
		usecase := &ReviewUsecase{settingRepository: settingRepository}

		got := usecase.loadRepositoryRule(reviewCtx, repoID)
		assert.Equal(t, "no docs", got.Content)
		assert.Equal(
			t,
			[]constant.ReviewIssueLevel{
				constant.ReviewIssueLevelHigh,
				constant.ReviewIssueLevelCritical,
			},
			got.Severities,
		)
		assert.Equal(t, constant.ReviewIssueLevelCritical, got.BlockThreshold)
		assert.Equal(t, []string{".md", "vendor/**"}, got.IgnoredFileTypes)
	})
}

func TestReviewUsecase_UpdateCheckStatus(t *testing.T) {
	checkRef := gitsm.CheckRef{ExternalID: "check-abc"}

	t.Run("[failed-1] loadProvider error propagates", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(1)}).
			Return(nil, nil).
			Once()
		usecase := &ReviewUsecase{providerRepository: providerRepository}

		_, errs := usecase.UpdateCheckStatus(reviewCtx, reviewucm.UpdateCheckStatusRequest{
			ProviderID: 1,
			CheckRef:   checkRef,
			Status:     constant.GitCheckStatusInProgress,
		})
		require.NotNil(t, errs)
		assert.Equal(t, errors.ErrProviderNotFound.Error(), errs.GetMessage())
	})

	t.Run("[failed-2] ForProvider error propagates", func(t *testing.T) {
		gitProvider := &providerrpm.Provider{ID: 2, Category: constant.ProviderCategoryVCS}
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(2)}).
			Return(gitProvider, nil).
			Once()
		gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
		gitHostServiceFactory.On("ForProvider", gitProvider, mock.Anything).
			Return(nil, errors.New(500, assert.AnError)).
			Once()
		usecase := &ReviewUsecase{
			providerRepository:    providerRepository,
			gitHostServiceFactory: gitHostServiceFactory,
		}

		_, errs := usecase.UpdateCheckStatus(reviewCtx, reviewucm.UpdateCheckStatusRequest{
			ProviderID: 2,
			CheckRef:   checkRef,
			Status:     constant.GitCheckStatusInProgress,
		})
		require.NotNil(t, errs)
	})

	t.Run("[success-1] updates check status without conclusion", func(t *testing.T) {
		gitProvider := &providerrpm.Provider{ID: 3, Category: constant.ProviderCategoryVCS}
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(3)}).
			Return(gitProvider, nil).
			Once()
		gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
		gitHostService := gitmocks.NewMockIGitService(t)
		gitHostServiceFactory.On("ForProvider", gitProvider, mock.Anything).
			Return(gitHostService, nil).
			Once()
		gitHostService.On("UpdateCheck", reviewCtx, checkRef, gitsm.UpdateCheckRequest{
			Status: constant.GitCheckStatusInProgress,
			Title:  null.StringFrom(constant.GitCheckTitleMap[constant.GitCheckStatusInProgress]),
			Summary: null.StringFrom(
				constant.GitCheckDescriptionMap[constant.GitCheckStatusInProgress],
			),
		}).Return(nil).Once()

		usecase := &ReviewUsecase{
			providerRepository:    providerRepository,
			gitHostServiceFactory: gitHostServiceFactory,
		}

		_, errs := usecase.UpdateCheckStatus(reviewCtx, reviewucm.UpdateCheckStatusRequest{
			ProviderID: 3,
			CheckRef:   checkRef,
			Status:     constant.GitCheckStatusInProgress,
		})
		require.Nil(t, errs)
	})

	t.Run("[success-2] updates check status with conclusion", func(t *testing.T) {
		gitProvider := &providerrpm.Provider{ID: 4, Category: constant.ProviderCategoryVCS}
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(4)}).
			Return(gitProvider, nil).
			Once()
		gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
		gitHostService := gitmocks.NewMockIGitService(t)
		gitHostServiceFactory.On("ForProvider", gitProvider, mock.Anything).
			Return(gitHostService, nil).
			Once()
		gitHostService.On("UpdateCheck", reviewCtx, checkRef, gitsm.UpdateCheckRequest{
			Status: constant.GitCheckStatusCompleted,
			Title: null.StringFrom(
				constant.GitCheckTitleMap[constant.GitCheckStatusCompleted],
			),
			Summary: null.StringFrom(
				constant.GitCheckDescriptionMap[constant.GitCheckStatusCompleted],
			),
			Conclusion: null.StringFrom(string(constant.GitCheckConclusionSuccess)),
		}).Return(nil).Once()

		usecase := &ReviewUsecase{
			providerRepository:    providerRepository,
			gitHostServiceFactory: gitHostServiceFactory,
		}

		_, errs := usecase.UpdateCheckStatus(reviewCtx, reviewucm.UpdateCheckStatusRequest{
			ProviderID: 4,
			CheckRef:   checkRef,
			Status:     constant.GitCheckStatusCompleted,
			Conclusion: constant.GitCheckConclusionSuccess,
		})
		require.Nil(t, errs)
	})
}

func TestReviewUsecase_AnalyzeSourceCode(t *testing.T) {
	t.Run("[failed-1] review not found returns internal error", func(t *testing.T) {
		db := newReviewTestDB(t)
		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
		}

		_, errs := usecase.AnalyzeSourceCode(
			reviewCtx,
			reviewucm.AnalyzeSourceCodeRequest{ReviewID: 9999},
		)
		require.NotNil(t, errs)
		assert.Equal(t, 500, errs.GetHttpCode())
	})

	t.Run("[failed-2] provider not found returns provider-not-found error", func(t *testing.T) {
		db := newReviewTestDB(t)
		_, llmProv, repo := seedReviewProviders(t, db)

		prRefBytes, _ := json.Marshal(gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 1})
		prMetaBytes, _ := json.Marshal(gitsm.PullRequest{Number: 1, Title: "t", HeadSHA: "sha"})
		review := &reviewrpm.Review{
			RepositoryID:        repo.ID,
			ReviewMethod:        constant.ReviewMethodDiffOnly,
			LLMProviderID:       llmProv.ID,
			PullRequestRef:      prRefBytes,
			PullRequestMetadata: prMetaBytes,
			GitCheckRef:         []byte(`{"external_id":"chk"}`),
			Status:              constant.ReviewStatusQueued,
			Metadata:            []byte("{}"),
		}
		require.NoError(t, db.Create(review).Error)

		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(nil, nil).
			Once()

		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			providerRepository: providerRepository,
		}

		_, errs := usecase.AnalyzeSourceCode(
			reviewCtx,
			reviewucm.AnalyzeSourceCodeRequest{ReviewID: review.ID},
		)
		require.NotNil(t, errs)
		assert.Equal(t, errors.ErrProviderNotFound.Error(), errs.GetMessage())
	})

	t.Run("[success-1] full analyze path with mock review method", func(t *testing.T) {
		db := newReviewTestDB(t)
		gitProv, llmProv, repo := seedReviewProviders(t, db)

		prRef := gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 2}
		prMeta := gitsm.PullRequest{Number: 2, Title: "feat", HeadSHA: "sha2"}
		prRefBytes, _ := json.Marshal(prRef)
		prMetaBytes, _ := json.Marshal(prMeta)
		checkRefBytes, _ := json.Marshal(gitsm.CheckRef{ExternalID: "chk-2"})

		review := &reviewrpm.Review{
			RepositoryID:        repo.ID,
			ReviewMethod:        constant.ReviewMethodDiffOnly,
			LLMProviderID:       llmProv.ID,
			PullRequestRef:      prRefBytes,
			PullRequestMetadata: prMetaBytes,
			GitCheckRef:         checkRefBytes,
			Status:              constant.ReviewStatusQueued,
			Metadata:            []byte("{}"),
		}
		require.NoError(t, db.Create(review).Error)

		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(gitProv.ID)}).
			Return(gitProv, nil).
			Once()
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(llmProv.ID)}).
			Return(llmProv, nil).
			Once()

		gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
		gitHostService := gitmocks.NewMockIGitService(t)
		gitHostServiceFactory.On("ForProvider", gitProv, mock.Anything).
			Return(gitHostService, nil).
			Once()

		llmServiceFactory := llmmocks.NewMockILLMFactory(t)
		llmService := llmmocks.NewMockILLMService(t)
		llmServiceFactory.On("ForProvider", llmProv).Return(llmService, nil).Once()

		gitHostService.On("UpdateCheck", reviewCtx, mock.AnythingOfType("models.CheckRef"),
			mock.AnythingOfType("models.UpdateCheckRequest")).Return(nil).Once()

		reviewMethodFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
		reviewMethod := reviewsvmocks.NewMockIReviewMethodService(t)
		reviewMethodFactory.On("ForMethod", constant.ReviewMethodDiffOnly).
			Return(reviewMethod).
			Once()
		reviewMethod.On("StartReviewPullRequest", reviewCtx, mock.AnythingOfType("models.StartReviewPullRequestPayload")).
			Return(reviewsvm.StartReviewPullRequestResult{
				Summary: "looks good",
				Items:   []reviewsvm.ReviewPullRequestItem{},
			}, nil).
			Once()

		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, settingrpm.FindByPayload{
			Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
			Key:  null.StringFrom(fmt.Sprintf("%d", repo.ID)),
		}).Return(nil, gorm.ErrRecordNotFound).Once()

		pubSubClient := pubsubmocks.NewMockIPubSub(t)
		pubSubClient.On("Publish", reviewCtx, constant.PubSubTopicPostAnalyze,
			mock.MatchedBy(func(req reviewucm.PostAnalyzedSourceCodeResultRequest) bool {
				return req.ReviewID == review.ID
			})).Return(nil).Once()

		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			providerRepository:         providerRepository,
			gitHostServiceFactory:      gitHostServiceFactory,
			llmServiceFactory:          llmServiceFactory,
			reviewMethodServiceFactory: reviewMethodFactory,
			settingRepository:          settingRepository,
			pubSubClient:               pubSubClient,
		}

		_, errs := usecase.AnalyzeSourceCode(
			reviewCtx,
			reviewucm.AnalyzeSourceCodeRequest{ReviewID: review.ID},
		)
		require.Nil(t, errs)

		var updated reviewrpm.Review
		require.NoError(t, db.First(&updated, review.ID).Error)
		assert.Equal(t, constant.ReviewStatusPosting, updated.Status)
	})
}

func TestReviewUsecase_PostAnalyzedSourceCodeResult(t *testing.T) {
	t.Run("[failed-1] review not found returns internal error", func(t *testing.T) {
		db := newReviewTestDB(t)
		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
		}

		_, errs := usecase.PostAnalyzedSourceCodeResult(
			reviewCtx,
			reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: 8888},
		)
		require.NotNil(t, errs)
		assert.Equal(t, 500, errs.GetHttpCode())
	})

	t.Run("[failed-2] provider not found propagates", func(t *testing.T) {
		db := newReviewTestDB(t)
		_, llmProv, repo := seedReviewProviders(t, db)

		prRefBytes, _ := json.Marshal(gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 1})
		prMetaBytes, _ := json.Marshal(gitsm.PullRequest{Number: 1, HeadSHA: "sha"})
		review := &reviewrpm.Review{
			RepositoryID:        repo.ID,
			ReviewMethod:        constant.ReviewMethodDiffOnly,
			LLMProviderID:       llmProv.ID,
			PullRequestRef:      prRefBytes,
			PullRequestMetadata: prMetaBytes,
			GitCheckRef:         []byte(`{}`),
			Status:              constant.ReviewStatusPosting,
			Metadata:            []byte("{}"),
		}
		require.NoError(t, db.Create(review).Error)

		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(nil, nil).Once()

		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			providerRepository: providerRepository,
		}

		_, errs := usecase.PostAnalyzedSourceCodeResult(
			reviewCtx,
			reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
		)
		require.NotNil(t, errs)
		assert.Equal(t, errors.ErrProviderNotFound.Error(), errs.GetMessage())
	})

	t.Run("[success-1] posts summary and completes check", func(t *testing.T) {
		db := newReviewTestDB(t)
		gitProv, llmProv, repo := seedReviewProviders(t, db)

		prRef := gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 3}
		prMeta := gitsm.PullRequest{Number: 3, HeadSHA: "sha3"}
		prRefBytes, _ := json.Marshal(prRef)
		prMetaBytes, _ := json.Marshal(prMeta)
		checkRef := gitsm.CheckRef{ExternalID: "chk-3"}
		checkRefBytes, _ := json.Marshal(checkRef)

		review := &reviewrpm.Review{
			RepositoryID:        repo.ID,
			ReviewMethod:        constant.ReviewMethodDiffOnly,
			LLMProviderID:       llmProv.ID,
			PullRequestRef:      prRefBytes,
			PullRequestMetadata: prMetaBytes,
			GitCheckRef:         checkRefBytes,
			Status:              constant.ReviewStatusPosting,
			ReviewSummary:       null.StringFrom("All good"),
			Metadata:            []byte("{}"),
		}
		require.NoError(t, db.Create(review).Error)

		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(gitProv.ID)}).
			Return(gitProv, nil).
			Once()
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, settingrpm.FindByPayload{
			Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
			Key:  null.StringFrom(fmt.Sprintf("%d", repo.ID)),
		}).Return(nil, gorm.ErrRecordNotFound).Once()

		gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
		gitHostService := gitmocks.NewMockIGitService(t)
		gitHostServiceFactory.On("ForProvider", gitProv, mock.Anything).
			Return(gitHostService, nil).
			Once()

		gitHostService.On("PostSummaryComment", reviewCtx, gitsm.SummaryCommentRequest{
			Ref:  prRef,
			Body: "All good",
		}).Return(gitsm.PostedComment{}, nil).Once()

		gitHostService.On("UpdateCheck", reviewCtx, checkRef, mock.AnythingOfType("models.UpdateCheckRequest")).
			Return(nil).
			Once()

		usecase := &ReviewUsecase{
			reviewRepository: reviewrpi.NewReviewRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
				pkgrepository.NewBaseRepository(db, nil),
			),
			providerRepository:    providerRepository,
			settingRepository:     settingRepository,
			gitHostServiceFactory: gitHostServiceFactory,
		}

		_, errs := usecase.PostAnalyzedSourceCodeResult(
			reviewCtx,
			reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
		)
		require.Nil(t, errs)

		var updated reviewrpm.Review
		require.NoError(t, db.First(&updated, review.ID).Error)
		assert.Equal(t, constant.ReviewStatusSucceeded, updated.Status)
		assert.True(t, updated.CompletedAt.Valid)
	})

	t.Run(
		"[success-2] block threshold none completes check successfully with high finding",
		func(t *testing.T) {
			db := newReviewTestDB(t)
			gitProv, llmProv, repo := seedReviewProviders(t, db)

			prRef := gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 4}
			prMeta := gitsm.PullRequest{Number: 4, HeadSHA: "sha4"}
			prRefBytes, _ := json.Marshal(prRef)
			prMetaBytes, _ := json.Marshal(prMeta)
			checkRef := gitsm.CheckRef{ExternalID: "chk-4"}
			checkRefBytes, _ := json.Marshal(checkRef)

			review := &reviewrpm.Review{
				RepositoryID:        repo.ID,
				ReviewMethod:        constant.ReviewMethodDiffOnly,
				LLMProviderID:       llmProv.ID,
				PullRequestRef:      prRefBytes,
				PullRequestMetadata: prMetaBytes,
				GitCheckRef:         checkRefBytes,
				Status:              constant.ReviewStatusPosting,
				ReviewSummary:       null.StringFrom("High issue present"),
				Metadata:            []byte("{}"),
			}
			require.NoError(t, db.Create(review).Error)
			reviewItem := &reviewrpm.ReviewResultItem{
				ReviewID:  review.ID,
				FilePath:  "main.go",
				Content:   "high finding",
				LineStart: 1,
				LineEnd:   1,
				Level:     constant.ReviewIssueLevelHigh,
				Status:    constant.ReviewResultItemStatusPending,
				Metadata:  []byte("{}"),
			}
			require.NoError(t, db.Create(reviewItem).Error)

			providerRepository := providerrpmocks.NewMockIProviderRepository(t)
			providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{ID: null.IntFrom(gitProv.ID)}).
				Return(gitProv, nil).
				Once()
			settingRepository := settingrpmocks.NewMockISettingRepository(t)
			settingRepository.On("First", reviewCtx, settingrpm.FindByPayload{
				Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
				Key:  null.StringFrom(fmt.Sprintf("%d", repo.ID)),
			}).Return(&settingrpm.Setting{
				Value: `{"content":"rules","is_enabled":true,"block_threshold":"none"}`,
			}, nil).Once()

			gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
			gitHostService := gitmocks.NewMockIGitService(t)
			gitHostServiceFactory.On("ForProvider", gitProv, mock.Anything).
				Return(gitHostService, nil).
				Once()
			gitHostService.On("PostInlineComment", reviewCtx, mock.AnythingOfType("models.InlineCommentRequest")).
				Return(gitsm.PostedComment{}, nil).
				Once()
			gitHostService.On("PostSummaryComment", reviewCtx, gitsm.SummaryCommentRequest{
				Ref:  prRef,
				Body: "High issue present",
			}).Return(gitsm.PostedComment{}, nil).Once()
			gitHostService.On("UpdateCheck", reviewCtx, checkRef, mock.MatchedBy(func(req gitsm.UpdateCheckRequest) bool {
				return req.Conclusion.Valid &&
					req.Conclusion.String == string(constant.GitCheckConclusionSuccess)
			})).
				Return(nil).
				Once()

			usecase := &ReviewUsecase{
				reviewRepository: reviewrpi.NewReviewRepository(
					pkgrepository.NewBaseRepository(db, nil),
				),
				reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
					pkgrepository.NewBaseRepository(db, nil),
				),
				providerRepository:    providerRepository,
				settingRepository:     settingRepository,
				gitHostServiceFactory: gitHostServiceFactory,
			}

			_, errs := usecase.PostAnalyzedSourceCodeResult(
				reviewCtx,
				reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
			)
			require.Nil(t, errs)
		},
	)
}

func TestReviewUsecase_GetReviewListPopulated(t *testing.T) {
	db := newReviewTestDB(t)
	gitProv, llmProv, repo := seedReviewProviders(t, db)

	prMeta := gitsm.PullRequest{
		Number:       7,
		Title:        "Add feature",
		HeadSHA:      "abc123",
		SourceBranch: "feature/x",
		TargetBranch: "main",
		Author:       "dev",
		State:        constant.GitPullRequestStateOpen,
	}
	prRefBytes, _ := json.Marshal(gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 7})
	prMetaBytes, _ := json.Marshal(prMeta)

	review := &reviewrpm.Review{
		RepositoryID:        repo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProv.ID,
		PullRequestRef:      prRefBytes,
		PullRequestMetadata: prMetaBytes,
		GitCheckRef:         []byte(`{}`),
		Status:              constant.ReviewStatusSucceeded,
		ReviewSummary:       null.StringFrom("great review"),
		LLMTotalTokens:      150,
		Metadata:            []byte("{}"),
	}
	require.NoError(t, db.Create(review).Error)

	item := &reviewrpm.ReviewResultItem{
		ReviewID:  review.ID,
		FilePath:  "main.go",
		Content:   "issue here",
		LineStart: 10,
		LineEnd:   12,
		Level:     constant.ReviewIssueLevelLow,
		Status:    constant.ReviewResultItemStatusPending,
		Metadata:  []byte("{}"),
	}
	require.NoError(t, db.Create(item).Error)

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(pkgrepository.NewBaseRepository(db, nil)),
	}

	resp, errs := usecase.GetReviewList(
		reviewCtx,
		reviewucm.GetReviewListRequest{Limit: 10, Page: 1},
	)
	require.Nil(t, errs)
	require.Len(t, resp.Items, 1)
	assert.Equal(t, 1, resp.Total)

	got := resp.Items[0]
	assert.Equal(t, review.ID, got.ID)
	assert.Equal(t, int64(7), got.PullRequest.Number)
	assert.Equal(t, "Add feature", got.PullRequest.Title)
	assert.Equal(t, "abc123", got.PullRequest.HeadSHA)
	assert.Equal(t, "great review", got.Summary)
	assert.Equal(t, 150, got.LLMTotalTokens)
	assert.Equal(t, 1, got.IssueCount)

	assert.Equal(t, repo.ID, got.Repository.ID)
	assert.Equal(t, "reviewly", got.Repository.Name)
	assert.Equal(t, string(constant.ProviderTypeGitHub), got.Repository.ProviderType)
	assert.Equal(t, gitProv.Name, got.Repository.ProviderName)

	assert.Equal(t, llmProv.ID, got.LLMProvider.ID)
	assert.Equal(t, string(constant.ProviderTypeOpenAI), got.LLMProvider.Type)
	assert.Equal(t, "OpenAI", got.LLMProvider.Name)
}

func TestReviewUsecase_GetReviewDetailPopulated(t *testing.T) {
	db := newReviewTestDB(t)
	gitProv, llmProv, repo := seedReviewProviders(t, db)

	prMeta := gitsm.PullRequest{
		Number:  5,
		Title:   "Fix bug",
		HeadSHA: "def456",
		Author:  "alice",
	}
	prRefBytes, _ := json.Marshal(gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 5})
	prMetaBytes, _ := json.Marshal(prMeta)

	review := &reviewrpm.Review{
		RepositoryID:        repo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProv.ID,
		PullRequestRef:      prRefBytes,
		PullRequestMetadata: prMetaBytes,
		GitCheckRef:         []byte(`{}`),
		Status:              constant.ReviewStatusSucceeded,
		ReviewSummary:       null.StringFrom("fixed"),
		Metadata:            []byte("{}"),
	}
	require.NoError(t, db.Create(review).Error)

	resultItem := &reviewrpm.ReviewResultItem{
		ReviewID:  review.ID,
		FilePath:  "bug.go",
		Content:   "null deref",
		LineStart: 20,
		LineEnd:   20,
		Level:     constant.ReviewIssueLevelHigh,
		Status:    constant.ReviewResultItemStatusPosted,
		Metadata:  []byte("{}"),
	}
	require.NoError(t, db.Create(resultItem).Error)

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(pkgrepository.NewBaseRepository(db, nil)),
	}

	resp, errs := usecase.GetReviewDetail(
		reviewCtx,
		reviewucm.GetReviewDetailRequest{ID: review.ID},
	)
	require.Nil(t, errs)

	got := resp.Review
	assert.Equal(t, review.ID, got.ID)
	assert.Equal(t, int64(5), got.PullRequest.Number)
	assert.Equal(t, "Fix bug", got.PullRequest.Title)
	assert.Equal(t, "def456", got.PullRequest.HeadSHA)
	assert.Equal(t, "alice", got.PullRequest.Author)
	assert.Equal(t, "fixed", got.Summary)
	assert.Equal(t, 1, got.IssueCount)

	assert.Equal(t, repo.ID, got.Repository.ID)
	assert.Equal(t, string(constant.ProviderTypeGitHub), got.Repository.ProviderType)
	assert.Equal(t, gitProv.Name, got.Repository.ProviderName)

	assert.Equal(t, llmProv.ID, got.LLMProvider.ID)
	assert.Equal(t, string(constant.ProviderTypeOpenAI), got.LLMProvider.Type)
	assert.Equal(t, "OpenAI", got.LLMProvider.Name)

	require.Len(t, got.Items, 1)
	assert.Equal(t, "bug.go", got.Items[0].FilePath)
	assert.Equal(t, constant.ReviewIssueLevelHigh, got.Items[0].Level)
}

func TestReviewUsecase_GetReviewDetailInvalidMetadataJSON(t *testing.T) {
	db := newReviewTestDB(t)
	_, llmProv, repo := seedReviewProviders(t, db)

	review := &reviewrpm.Review{
		RepositoryID:        repo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProv.ID,
		PullRequestRef:      []byte(`{}`),
		PullRequestMetadata: []byte(`{invalid-json`),
		GitCheckRef:         []byte(`{}`),
		Status:              constant.ReviewStatusQueued,
		Metadata:            []byte("{}"),
	}
	require.NoError(t, db.Create(review).Error)

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(pkgrepository.NewBaseRepository(db, nil)),
	}

	_, errs := usecase.GetReviewDetail(reviewCtx, reviewucm.GetReviewDetailRequest{ID: review.ID})
	require.NotNil(t, errs)
	assert.Equal(t, 500, errs.GetHttpCode())
}

func TestReviewUsecase_selectedReviewMethod(t *testing.T) {
	tests := []struct {
		name       string
		setting    *settingrpm.Setting
		err        error
		registered bool
		want       constant.ReviewMethod
	}{
		{name: "[success-1] no setting falls back to diff_only", err: gorm.ErrRecordNotFound, want: constant.ReviewMethodDiffOnly},
		{name: "[success-2] json encoded method is used", setting: &settingrpm.Setting{Value: `"two_pass"`}, registered: true, want: constant.ReviewMethodTwoPass},
		{name: "[success-3] unknown method falls back to diff_only", setting: &settingrpm.Setting{Value: `"nope"`}, want: constant.ReviewMethodDiffOnly},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settingRepository := settingrpmocks.NewMockISettingRepository(t)
			factory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
			settingRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
				Return(tt.setting, tt.err).
				Once()
			if tt.setting != nil {
				var service *reviewsvmocks.MockIReviewMethodService
				if tt.registered {
					service = reviewsvmocks.NewMockIReviewMethodService(t)
				}
				call := factory.On("ForMethod", mock.Anything)
				if service != nil {
					call.Return(service)
				} else {
					call.Return(nil)
				}
			}
			usecase := &ReviewUsecase{
				settingRepository:          settingRepository,
				reviewMethodServiceFactory: factory,
			}

			assert.Equal(t, tt.want, usecase.selectedReviewMethod(reviewCtx))
		})
	}
}

func TestReviewUsecase_ProcessReviewSkipsInactiveRepository(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&providerrpm.Provider{}, &repositoryrpm.Repository{}))
	gitProvider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     constant.ProviderTypeGitHub,
		Name:     "GitHub",
	}
	require.NoError(t, gitProvider.SetMetadata(
		providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
	))
	gitProvider.Metadata.EncryptedValue = string(gitProvider.Metadata.Data)
	require.NoError(t, db.Create(gitProvider).Error)
	// A second repo whose name contains the first must not be matched instead.
	for _, fullName := range []string{"miqdadyyy/reviewly-extra", "miqdadyyy/reviewly"} {
		require.NoError(t, db.Create(&repositoryrpm.Repository{
			ProviderID: gitProvider.ID,
			ExternalID: fullName,
			FullName:   fullName,
			Status:     map[bool]int{true: constant.GitStatusActive, false: constant.GitStatusInactive}[fullName == "miqdadyyy/reviewly-extra"],
		}).Error)
	}

	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	gitHostService := gitmocks.NewMockIGitService(t)
	usecase := &ReviewUsecase{
		providerRepository:    providerRepository,
		gitRepository:         repositoryrpi.NewRepository(pkgrepository.NewBaseRepository(db, nil)),
		gitHostServiceFactory: gitHostServiceFactory,
	}

	ref := gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 7}
	providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(gitProvider, nil).
		Once()
	gitHostServiceFactory.On("ForProvider", gitProvider, mock.Anything).
		Return(gitHostService, nil).
		Once()
	gitHostService.On("GetPullRequest", reviewCtx, ref).
		Return(&gitsm.PullRequest{Number: 7, HeadSHA: "head-sha"}, nil).
		Once()

	_, errs := usecase.ProcessReview(
		reviewCtx,
		reviewucm.ProcessReviewRequest{ProviderID: gitProvider.ID, Ref: ref},
	)

	assert.EqualError(t, errs, errors.New(fiber.StatusOK, errors.ErrRepositoryInactive).Error())
}

// seedPostingReview stores a review in posting state with the given items.
func seedPostingReview(
	t *testing.T,
	db *gorm.DB,
	repo *repositoryrpm.Repository,
	llmProv *providerrpm.Provider,
	items ...*reviewrpm.ReviewResultItem,
) (*reviewrpm.Review, gitsm.PullRequestRef) {
	t.Helper()
	prRef := gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 9}
	prRefBytes, _ := json.Marshal(prRef)
	prMetaBytes, _ := json.Marshal(gitsm.PullRequest{Number: 9, HeadSHA: "sha9"})
	review := &reviewrpm.Review{
		RepositoryID:        repo.ID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProv.ID,
		PullRequestRef:      prRefBytes,
		PullRequestMetadata: prMetaBytes,
		GitCheckRef:         []byte(`{}`),
		Status:              constant.ReviewStatusPosting,
		ReviewSummary:       null.StringFrom("summary"),
		Metadata:            []byte("{}"),
	}
	require.NoError(t, db.Create(review).Error)
	for _, item := range items {
		item.ReviewID = review.ID
		item.Metadata = []byte("{}")
		require.NoError(t, db.Create(item).Error)
	}
	return review, prRef
}

func TestReviewUsecase_PostAnalyzedSourceCodeResultCommentFailures(t *testing.T) {
	db := newReviewTestDB(t)
	gitProv, llmProv, repo := seedReviewProviders(t, db)
	alreadyPosted := &reviewrpm.ReviewResultItem{
		FilePath: "a.go", Content: "posted earlier", LineStart: 1, LineEnd: 1,
		Level: constant.ReviewIssueLevelLow, Status: constant.ReviewResultItemStatusPosted,
	}
	rejected := &reviewrpm.ReviewResultItem{
		FilePath: "b.go", Content: "line outside diff", LineStart: 2, LineEnd: 2,
		Level: constant.ReviewIssueLevelLow, Status: constant.ReviewResultItemStatusPending,
	}
	review, _ := seedPostingReview(t, db, repo, llmProv, alreadyPosted, rejected)

	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(gitProv, nil).
		Once()
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	settingRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(nil, gorm.ErrRecordNotFound).
		Once()
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	gitHostService := gitmocks.NewMockIGitService(t)
	gitHostServiceFactory.On("ForProvider", gitProv, mock.Anything).
		Return(gitHostService, nil).
		Once()
	// Only the pending item is sent; the already-posted one must not be re-posted.
	gitHostService.On("PostInlineComment", reviewCtx, mock.MatchedBy(func(req gitsm.InlineCommentRequest) bool {
		return req.FilePath == "b.go"
	})).
		Return(gitsm.PostedComment{}, errors.New(fiber.StatusUnprocessableEntity, assert.AnError)).
		Once()
	gitHostService.On("PostSummaryComment", reviewCtx, mock.AnythingOfType("models.SummaryCommentRequest")).
		Return(gitsm.PostedComment{}, nil).
		Once()
	gitHostService.On("UpdateCheck", reviewCtx, mock.Anything, mock.AnythingOfType("models.UpdateCheckRequest")).
		Return(nil).
		Once()

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(pkgrepository.NewBaseRepository(db, nil)),
		reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
		providerRepository:    providerRepository,
		settingRepository:     settingRepository,
		gitHostServiceFactory: gitHostServiceFactory,
	}

	_, errs := usecase.PostAnalyzedSourceCodeResult(
		reviewCtx,
		reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
	)
	require.Nil(t, errs)

	var storedRejected reviewrpm.ReviewResultItem
	require.NoError(t, db.First(&storedRejected, rejected.ID).Error)
	assert.Equal(t, constant.ReviewResultItemStatusFailedToPost, storedRejected.Status)
	var stored reviewrpm.Review
	require.NoError(t, db.First(&stored, review.ID).Error)
	assert.Equal(t, constant.ReviewStatusSucceeded, stored.Status)
}

func TestReviewUsecase_PostAnalyzedSourceCodeResultMarksReviewFailed(t *testing.T) {
	db := newReviewTestDB(t)
	gitProv, llmProv, repo := seedReviewProviders(t, db)
	review, _ := seedPostingReview(t, db, repo, llmProv)

	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	providerRepository.On("First", reviewCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(gitProv, nil).
		Once()
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	gitHostService := gitmocks.NewMockIGitService(t)
	gitHostServiceFactory.On("ForProvider", gitProv, mock.Anything).
		Return(gitHostService, nil).
		Once()
	gitHostService.On("PostSummaryComment", reviewCtx, mock.AnythingOfType("models.SummaryCommentRequest")).
		Return(gitsm.PostedComment{}, errors.New(fiber.StatusBadGateway, assert.AnError)).
		Once()

	usecase := &ReviewUsecase{
		reviewRepository: reviewrpi.NewReviewRepository(pkgrepository.NewBaseRepository(db, nil)),
		reviewResultItemRepository: reviewrpi.NewReviewResultItemRepository(
			pkgrepository.NewBaseRepository(db, nil),
		),
		providerRepository:    providerRepository,
		gitHostServiceFactory: gitHostServiceFactory,
	}

	_, errs := usecase.PostAnalyzedSourceCodeResult(
		reviewCtx,
		reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
	)
	require.NotNil(t, errs)

	var stored reviewrpm.Review
	require.NoError(t, db.First(&stored, review.ID).Error)
	assert.Equal(t, constant.ReviewStatusFailed, stored.Status)
	assert.True(t, stored.CompletedAt.Valid)
}

func TestComposePRDescriptionRoundTrip(t *testing.T) {
	composed := composePRDescription(" AI text ", "my description")

	assert.Contains(t, composed, constant.ReviewPRSummaryStartMarker)
	assert.Contains(t, composed, "AI text")
	// Re-summarizing must recover the author's text, not stack summaries.
	assert.Equal(t, "my description", stripReviewlySummaryBlock(composed))
	assert.Equal(t, "plain", stripReviewlySummaryBlock("plain"))
	assert.Empty(t, stripReviewlySummaryBlock(composePRDescription("AI text", "")))
}

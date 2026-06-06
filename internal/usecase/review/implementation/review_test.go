package implementation

import (
	"context"
	"encoding/json"
	"testing"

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

	t.Run("[success-3] falls back to configured default provider", func(t *testing.T) {
		providerRepository := providerrpmocks.NewMockIProviderRepository(t)
		settingRepository := settingrpmocks.NewMockISettingRepository(t)
		settingRepository.On("First", reviewCtx, defaultConnectorPayload).
			Return(nil, gorm.ErrRecordNotFound)
		providerRepository.On("First", reviewCtx, providerrpm.FindByPayload{
			Category: aiCategory,
			Type:     null.StringFrom("openai"),
		}).Return(&providerrpm.Provider{ID: 9}, nil)
		usecase := &ReviewUsecase{
			cfg:                config.Config{LLM: config.LLMConfig{DefaultProvider: "openai"}},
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
	}
	require.NoError(t, db.Create(gitRepo).Error)

	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	gitHostService := gitmocks.NewMockIGitService(t)
	usecase := &ReviewUsecase{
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

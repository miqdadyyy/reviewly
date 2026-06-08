package implementation

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	overviewmocks "github.com/miqdadyyy/reviewly/internal/repository/overview/mocks"
	overviewrpm "github.com/miqdadyyy/reviewly/internal/repository/overview/models"
	providermocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositorymocks "github.com/miqdadyyy/reviewly/internal/repository/repository/mocks"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewmocks "github.com/miqdadyyy/reviewly/internal/repository/review/mocks"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
)

var overviewCtx = context.Background()

type overviewMocks struct {
	overview *overviewmocks.MockIOverviewRepository
	provider *providermocks.MockIProviderRepository
	git      *repositorymocks.MockIRepository
	review   *reviewmocks.MockIReviewRepository
	setting  *settingmocks.MockISettingRepository
}

func newOverviewUsecase(t *testing.T) (*OverviewUsecase, overviewMocks) {
	t.Helper()

	mocks := overviewMocks{
		overview: overviewmocks.NewMockIOverviewRepository(t),
		provider: providermocks.NewMockIProviderRepository(t),
		git:      repositorymocks.NewMockIRepository(t),
		review:   reviewmocks.NewMockIReviewRepository(t),
		setting:  settingmocks.NewMockISettingRepository(t),
	}

	usecase := &OverviewUsecase{
		overviewRepository: mocks.overview,
		providerRepository: mocks.provider,
		gitRepository:      mocks.git,
		reviewRepository:   mocks.review,
		settingRepository:  mocks.setting,
	}
	return usecase, mocks
}

func assertOverviewIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func aiProvider(t *testing.T, id int64, name, model string) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		ID:       id,
		Category: constant.ProviderCategoryAI,
		Type:     constant.ProviderTypeOpenAI,
		Name:     name,
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderAIMetadata{
		APIKey: "test-key",
		Model:  model,
	}))
	return provider
}

func TestNewOverviewUsecase(t *testing.T) {
	_, mocks := newOverviewUsecase(t)

	got := NewOverviewUsecase(
		mocks.overview,
		mocks.provider,
		mocks.git,
		mocks.review,
		mocks.setting,
	)

	usecase, ok := got.(*OverviewUsecase)
	require.True(t, ok)
	assert.Same(t, mocks.overview, usecase.overviewRepository)
	assert.Same(t, mocks.provider, usecase.providerRepository)
	assert.Same(t, mocks.git, usecase.gitRepository)
	assert.Same(t, mocks.review, usecase.reviewRepository)
	assert.Same(t, mocks.setting, usecase.settingRepository)
}

// expectMetricsSuccess wires the four metric queries with the supplied values.
func expectMetricsSuccess(
	m overviewMocks,
	openReviews int64,
	avgSeconds float64,
	issues int64,
	tokens int64,
) {
	m.overview.On("CountReviewsByStatuses", overviewCtx, constant.OverviewOpenReviewStatuses).
		Return(openReviews, nil).Once()
	m.overview.On("AverageCompletedReviewSeconds", overviewCtx).
		Return(avgSeconds, nil).Once()
	m.overview.On("CountIssuesSince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return(issues, nil).Once()
	m.overview.On("SumReviewTokensSince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return(tokens, nil).Once()
}

func TestOverviewUsecase_GetOverview_Success(t *testing.T) {
	usecase, mocks := newOverviewUsecase(t)

	expectMetricsSuccess(mocks, 3, 120.4, 9, 4500)

	prMeta, err := json.Marshal(map[string]any{
		"Number": int64(42),
		"Title":  "Add feature",
		"URL":    "https://example.com/pr/42",
	})
	require.NoError(t, err)
	reviews := []*reviewrpm.Review{
		{
			ID:                  7,
			Status:              constant.ReviewStatusSucceeded,
			PullRequestMetadata: prMeta,
			ResultItems: []*reviewrpm.ReviewResultItem{
				{ID: 1}, {ID: 2},
			},
			Repository: &repositoryrpm.Repository{
				Name: "reviewly",
				Provider: &providerrpm.Provider{
					Type: constant.ProviderTypeGitHub,
				},
			},
		},
		{
			ID:                  8,
			Status:              constant.ReviewStatusQueued,
			PullRequestMetadata: nil,
		},
	}
	mocks.review.On("FindByPayload", overviewCtx, mock.MatchedBy(func(p reviewrpm.FindByPayload) bool {
		return p.Limit == constant.OverviewRecentActivitySize && p.Page == 1
	})).
		Return(reviews, nil).
		Once()

	providers := []*providerrpm.Provider{
		aiProvider(t, 11, "OpenAI", "gpt-4o"),
		aiProvider(t, 12, "Anthropic", "claude-3"),
	}
	mocks.provider.On("FindByPayload", overviewCtx, mock.MatchedBy(func(p providerrpm.FindByPayload) bool {
		return p.Category.String == string(constant.ProviderCategoryAI)
	})).
		Return(providers, nil).
		Once()

	mocks.setting.On("First", overviewCtx, mock.MatchedBy(func(p settingrpm.FindByPayload) bool {
		return p.Type.String == string(constant.SettingTypeLLM) &&
			p.Key.String == constant.SettingKeyLLMDefaultConnector
	})).Return(&settingrpm.Setting{
		Type:  constant.SettingTypeLLM,
		Key:   constant.SettingKeyLLMDefaultConnector,
		Value: "12",
	}, nil).Once()

	mocks.overview.On("CountIssuesByLevel", overviewCtx).Return([]overviewrpm.SeverityCount{
		{Level: constant.ReviewIssueLevelHigh, Count: 4},
		{Level: constant.ReviewIssueLevelCritical, Count: 1},
		{Level: constant.ReviewIssueLevelLow, Count: 2},
	}, nil).Once()

	now := time.Now()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	mocks.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return([]overviewrpm.DailyReviewCount{
			{Day: today, Count: 5},
			{Day: yesterday, Count: 2},
		}, nil).Once()

	repositories := []*repositoryrpm.Repository{
		{
			ID:       100,
			Name:     "reviewly",
			FullName: "miqdadyyy/reviewly",
			Provider: &providerrpm.Provider{Type: constant.ProviderTypeGitHub},
			AIConnector: &providerrpm.Provider{
				Name: "OpenAI",
			},
		},
		{
			ID:       101,
			Name:     "other",
			FullName: "miqdadyyy/other",
		},
	}
	mocks.git.On("FindByPayload", overviewCtx, mock.MatchedBy(func(p repositoryrpm.FindByPayload) bool {
		return p.Limit == constant.OverviewRepositoryListSize && p.Page == 1
	})).
		Return(repositories, nil).
		Once()

	mocks.overview.On("ReviewStatsByRepository", overviewCtx).
		Return([]overviewrpm.RepositoryReviewStat{
			{RepositoryID: 100, ReviewCount: 9, IssueCount: 12},
		}, nil).Once()

	resp, errs := usecase.GetOverview(overviewCtx)

	require.Nil(t, errs)

	assert.Equal(t, int64(3), resp.Metrics.OpenReviews)
	assert.Equal(t, 120, resp.Metrics.AvgReviewSeconds)
	assert.Equal(t, int64(9), resp.Metrics.IssuesFoundThisWeek)
	assert.Equal(t, int64(4500), resp.Metrics.TokensUsedThisMonth)

	require.Len(t, resp.RecentReviews, 2)
	assert.Equal(t, int64(7), resp.RecentReviews[0].ID)
	assert.Equal(t, int64(42), resp.RecentReviews[0].PullRequestNumber)
	assert.Equal(t, "Add feature", resp.RecentReviews[0].Title)
	assert.Equal(t, "https://example.com/pr/42", resp.RecentReviews[0].URL)
	assert.Equal(t, 2, resp.RecentReviews[0].IssueCount)
	assert.Equal(t, "reviewly", resp.RecentReviews[0].RepositoryName)
	assert.Equal(t, string(constant.ProviderTypeGitHub), resp.RecentReviews[0].ProviderType)
	assert.Equal(t, int64(8), resp.RecentReviews[1].ID)
	assert.Equal(t, int64(0), resp.RecentReviews[1].PullRequestNumber)
	assert.Equal(t, 0, resp.RecentReviews[1].IssueCount)

	require.Len(t, resp.AIConnectors, 2)
	assert.Equal(t, int64(11), resp.AIConnectors[0].ID)
	assert.Equal(t, "gpt-4o", resp.AIConnectors[0].Model)
	assert.False(t, resp.AIConnectors[0].IsDefault)
	assert.Equal(t, int64(12), resp.AIConnectors[1].ID)
	assert.True(t, resp.AIConnectors[1].IsDefault)

	require.Len(t, resp.IssueSeverity, 4)
	assert.Equal(t, string(constant.ReviewIssueLevelCritical), resp.IssueSeverity[0].Level)
	assert.Equal(t, int64(1), resp.IssueSeverity[0].Count)
	assert.Equal(t, string(constant.ReviewIssueLevelHigh), resp.IssueSeverity[1].Level)
	assert.Equal(t, int64(4), resp.IssueSeverity[1].Count)
	assert.Equal(t, string(constant.ReviewIssueLevelMedium), resp.IssueSeverity[2].Level)
	assert.Equal(t, int64(0), resp.IssueSeverity[2].Count)
	assert.Equal(t, string(constant.ReviewIssueLevelLow), resp.IssueSeverity[3].Level)
	assert.Equal(t, int64(2), resp.IssueSeverity[3].Count)

	require.Len(t, resp.ReviewsPerDay, constant.OverviewThroughputDays)
	assert.Equal(t, 5, resp.ReviewsPerDay[constant.OverviewThroughputDays-1])
	assert.Equal(t, 2, resp.ReviewsPerDay[constant.OverviewThroughputDays-2])
	assert.Equal(t, 0, resp.ReviewsPerDay[0])

	require.Len(t, resp.Repositories, 2)
	assert.Equal(t, int64(100), resp.Repositories[0].ID)
	assert.Equal(t, "reviewly", resp.Repositories[0].Name)
	assert.Equal(t, "miqdadyyy/reviewly", resp.Repositories[0].FullName)
	assert.Equal(t, string(constant.ProviderTypeGitHub), resp.Repositories[0].ProviderType)
	assert.Equal(t, "OpenAI", resp.Repositories[0].AIConnectorName)
	assert.Equal(t, int64(9), resp.Repositories[0].ReviewCount)
	assert.Equal(t, int64(12), resp.Repositories[0].IssueCount)
	assert.Equal(t, int64(101), resp.Repositories[1].ID)
	assert.Equal(t, int64(0), resp.Repositories[1].ReviewCount)
	assert.Empty(t, resp.Repositories[1].ProviderType)
	assert.Empty(t, resp.Repositories[1].AIConnectorName)
}

func TestOverviewUsecase_GetOverview_DefaultConnectorMissing(t *testing.T) {
	usecase, mocks := newOverviewUsecase(t)

	expectMetricsSuccess(mocks, 0, 0, 0, 0)
	mocks.review.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*reviewrpm.Review{}, nil).Once()

	providers := []*providerrpm.Provider{aiProvider(t, 11, "OpenAI", "gpt-4o")}
	mocks.provider.On("FindByPayload", overviewCtx, mock.Anything).
		Return(providers, nil).Once()

	mocks.setting.On("First", overviewCtx, mock.Anything).
		Return(nil, gorm.ErrRecordNotFound).Once()

	mocks.overview.On("CountIssuesByLevel", overviewCtx).
		Return([]overviewrpm.SeverityCount{}, nil).Once()
	mocks.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return([]overviewrpm.DailyReviewCount{}, nil).Once()
	mocks.git.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*repositoryrpm.Repository{}, nil).Once()
	mocks.overview.On("ReviewStatsByRepository", overviewCtx).
		Return([]overviewrpm.RepositoryReviewStat{}, nil).Once()

	resp, errs := usecase.GetOverview(overviewCtx)

	require.Nil(t, errs)
	require.Len(t, resp.AIConnectors, 1)
	assert.False(t, resp.AIConnectors[0].IsDefault)
}

func TestOverviewUsecase_GetOverview_MetricFailures(t *testing.T) {
	dbErr := stderrors.New("db down")

	tests := []struct {
		name string
		mock func(overviewMocks)
	}{
		{
			name: "[failed-1] count open reviews fails",
			mock: func(m overviewMocks) {
				m.overview.On("CountReviewsByStatuses", overviewCtx, constant.OverviewOpenReviewStatuses).
					Return(int64(0), dbErr).
					Once()
			},
		},
		{
			name: "[failed-2] average review duration fails",
			mock: func(m overviewMocks) {
				m.overview.On("CountReviewsByStatuses", overviewCtx, constant.OverviewOpenReviewStatuses).
					Return(int64(1), nil).
					Once()
				m.overview.On("AverageCompletedReviewSeconds", overviewCtx).
					Return(float64(0), dbErr).Once()
			},
		},
		{
			name: "[failed-3] count issues since fails",
			mock: func(m overviewMocks) {
				m.overview.On("CountReviewsByStatuses", overviewCtx, constant.OverviewOpenReviewStatuses).
					Return(int64(1), nil).
					Once()
				m.overview.On("AverageCompletedReviewSeconds", overviewCtx).
					Return(float64(10), nil).Once()
				m.overview.On("CountIssuesSince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return(int64(0), dbErr).Once()
			},
		},
		{
			name: "[failed-4] sum review tokens fails",
			mock: func(m overviewMocks) {
				m.overview.On("CountReviewsByStatuses", overviewCtx, constant.OverviewOpenReviewStatuses).
					Return(int64(1), nil).
					Once()
				m.overview.On("AverageCompletedReviewSeconds", overviewCtx).
					Return(float64(10), nil).Once()
				m.overview.On("CountIssuesSince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return(int64(2), nil).Once()
				m.overview.On("SumReviewTokensSince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return(int64(0), dbErr).
					Once()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, mocks := newOverviewUsecase(t)
			tt.mock(mocks)

			_, errs := usecase.GetOverview(overviewCtx)

			assertOverviewIError(t, errs, apperrors.New(fiber.StatusInternalServerError, dbErr))
		})
	}
}

func TestOverviewUsecase_GetOverview_DownstreamFailures(t *testing.T) {
	dbErr := stderrors.New("db down")

	tests := []struct {
		name string
		mock func(overviewMocks)
	}{
		{
			name: "[failed-1] recent reviews fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return(nil, dbErr).Once()
			},
		},
		{
			name: "[failed-2] ai connectors fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*reviewrpm.Review{}, nil).Once()
				m.provider.On("FindByPayload", overviewCtx, mock.Anything).
					Return(nil, dbErr).Once()
			},
		},
		{
			name: "[failed-3] count issues by level fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*reviewrpm.Review{}, nil).Once()
				m.provider.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*providerrpm.Provider{}, nil).Once()
				m.setting.On("First", overviewCtx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
				m.overview.On("CountIssuesByLevel", overviewCtx).
					Return(nil, dbErr).Once()
			},
		},
		{
			name: "[failed-4] reviews per day fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*reviewrpm.Review{}, nil).Once()
				m.provider.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*providerrpm.Provider{}, nil).Once()
				m.setting.On("First", overviewCtx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
				m.overview.On("CountIssuesByLevel", overviewCtx).
					Return([]overviewrpm.SeverityCount{}, nil).Once()
				m.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return(nil, dbErr).
					Once()
			},
		},
		{
			name: "[failed-5] list repositories fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*reviewrpm.Review{}, nil).Once()
				m.provider.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*providerrpm.Provider{}, nil).Once()
				m.setting.On("First", overviewCtx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
				m.overview.On("CountIssuesByLevel", overviewCtx).
					Return([]overviewrpm.SeverityCount{}, nil).Once()
				m.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return([]overviewrpm.DailyReviewCount{}, nil).
					Once()
				m.git.On("FindByPayload", overviewCtx, mock.Anything).
					Return(nil, dbErr).Once()
			},
		},
		{
			name: "[failed-6] review stats by repository fails",
			mock: func(m overviewMocks) {
				m.review.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*reviewrpm.Review{}, nil).Once()
				m.provider.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*providerrpm.Provider{}, nil).Once()
				m.setting.On("First", overviewCtx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
				m.overview.On("CountIssuesByLevel", overviewCtx).
					Return([]overviewrpm.SeverityCount{}, nil).Once()
				m.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
					Return([]overviewrpm.DailyReviewCount{}, nil).
					Once()
				m.git.On("FindByPayload", overviewCtx, mock.Anything).
					Return([]*repositoryrpm.Repository{}, nil).Once()
				m.overview.On("ReviewStatsByRepository", overviewCtx).
					Return(nil, dbErr).Once()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, mocks := newOverviewUsecase(t)
			expectMetricsSuccess(mocks, 1, 10, 2, 100)
			tt.mock(mocks)

			_, errs := usecase.GetOverview(overviewCtx)

			assertOverviewIError(t, errs, apperrors.New(fiber.StatusInternalServerError, dbErr))
		})
	}
}

func TestOverviewUsecase_GetOverview_DefaultConnectorSettingError(t *testing.T) {
	usecase, mocks := newOverviewUsecase(t)

	expectMetricsSuccess(mocks, 0, 0, 0, 0)
	mocks.review.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*reviewrpm.Review{}, nil).Once()
	mocks.provider.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*providerrpm.Provider{aiProvider(t, 11, "OpenAI", "gpt-4o")}, nil).Once()
	mocks.setting.On("First", overviewCtx, mock.Anything).
		Return(nil, stderrors.New("setting store down")).Once()
	mocks.overview.On("CountIssuesByLevel", overviewCtx).
		Return([]overviewrpm.SeverityCount{}, nil).Once()
	mocks.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return([]overviewrpm.DailyReviewCount{}, nil).Once()
	mocks.git.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*repositoryrpm.Repository{}, nil).Once()
	mocks.overview.On("ReviewStatsByRepository", overviewCtx).
		Return([]overviewrpm.RepositoryReviewStat{}, nil).Once()

	resp, errs := usecase.GetOverview(overviewCtx)

	require.Nil(t, errs)
	require.Len(t, resp.AIConnectors, 1)
	assert.False(t, resp.AIConnectors[0].IsDefault)
}

func TestOverviewUsecase_GetOverview_InvalidDefaultConnectorValue(t *testing.T) {
	usecase, mocks := newOverviewUsecase(t)

	expectMetricsSuccess(mocks, 0, 0, 0, 0)
	mocks.review.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*reviewrpm.Review{}, nil).Once()
	mocks.provider.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*providerrpm.Provider{aiProvider(t, 11, "OpenAI", "gpt-4o")}, nil).Once()
	mocks.setting.On("First", overviewCtx, mock.Anything).
		Return(&settingrpm.Setting{Value: "not-a-number"}, nil).Once()
	mocks.overview.On("CountIssuesByLevel", overviewCtx).
		Return([]overviewrpm.SeverityCount{}, nil).Once()
	mocks.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return([]overviewrpm.DailyReviewCount{}, nil).Once()
	mocks.git.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*repositoryrpm.Repository{}, nil).Once()
	mocks.overview.On("ReviewStatsByRepository", overviewCtx).
		Return([]overviewrpm.RepositoryReviewStat{}, nil).Once()

	resp, errs := usecase.GetOverview(overviewCtx)

	require.Nil(t, errs)
	require.Len(t, resp.AIConnectors, 1)
	assert.False(t, resp.AIConnectors[0].IsDefault)
}

func TestOverviewUsecase_GetOverview_NullDefaultConnectorOnZeroID(t *testing.T) {
	usecase, mocks := newOverviewUsecase(t)

	expectMetricsSuccess(mocks, 0, 0, 0, 0)
	mocks.review.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*reviewrpm.Review{}, nil).Once()
	mocks.provider.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*providerrpm.Provider{aiProvider(t, 11, "OpenAI", "gpt-4o")}, nil).Once()
	mocks.setting.On("First", overviewCtx, mock.Anything).
		Return(&settingrpm.Setting{Value: "0"}, nil).Once()
	mocks.overview.On("CountIssuesByLevel", overviewCtx).
		Return([]overviewrpm.SeverityCount{}, nil).Once()
	mocks.overview.On("CountReviewsPerDaySince", overviewCtx, mock.AnythingOfType("time.Time")).
		Return([]overviewrpm.DailyReviewCount{}, nil).Once()
	mocks.git.On("FindByPayload", overviewCtx, mock.Anything).
		Return([]*repositoryrpm.Repository{}, nil).Once()
	mocks.overview.On("ReviewStatsByRepository", overviewCtx).
		Return([]overviewrpm.RepositoryReviewStat{}, nil).Once()

	resp, errs := usecase.GetOverview(overviewCtx)

	require.Nil(t, errs)
	require.Len(t, resp.AIConnectors, 1)
	assert.False(t, resp.AIConnectors[0].IsDefault)
}

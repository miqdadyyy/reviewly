package implementation

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	overviewrp "github.com/miqdadyyy/reviewly/internal/repository/overview"
	overviewrpm "github.com/miqdadyyy/reviewly/internal/repository/overview/models"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrp "github.com/miqdadyyy/reviewly/internal/repository/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrp "github.com/miqdadyyy/reviewly/internal/repository/review"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	overviewuc "github.com/miqdadyyy/reviewly/internal/usecase/overview"
	overviewucm "github.com/miqdadyyy/reviewly/internal/usecase/overview/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

type OverviewUsecase struct {
	overviewRepository overviewrp.IOverviewRepository
	providerRepository providerrp.IProviderRepository
	gitRepository      repositoryrp.IRepository
	reviewRepository   reviewrp.IReviewRepository
	settingRepository  settingrp.ISettingRepository
}

func NewOverviewUsecase(
	overviewRepository overviewrp.IOverviewRepository,
	providerRepository providerrp.IProviderRepository,
	gitRepository repositoryrp.IRepository,
	reviewRepository reviewrp.IReviewRepository,
	settingRepository settingrp.ISettingRepository,
) overviewuc.IOverviewUsecase {
	return &OverviewUsecase{
		overviewRepository: overviewRepository,
		providerRepository: providerRepository,
		gitRepository:      gitRepository,
		reviewRepository:   reviewRepository,
		settingRepository:  settingRepository,
	}
}

func (u *OverviewUsecase) GetOverview(
	ctx context.Context,
) (response overviewucm.GetOverviewResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	now := time.Now()

	metrics, errs := u.buildMetrics(ctx, now)
	if errs != nil {
		return response, errs
	}
	response.Metrics = metrics

	recentReviews, errs := u.buildRecentReviews(ctx)
	if errs != nil {
		return response, errs
	}
	response.RecentReviews = recentReviews

	aiConnectors, errs := u.buildAIConnectors(ctx)
	if errs != nil {
		return response, errs
	}
	response.AIConnectors = aiConnectors

	severity, err := u.overviewRepository.CountIssuesByLevel(ctx)
	if err != nil {
		logger.Errorf("failed to count issues by level: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	response.IssueSeverity = buildSeverity(severity)

	reviewsPerDay, errs := u.buildReviewsPerDay(ctx, now)
	if errs != nil {
		return response, errs
	}
	response.ReviewsPerDay = reviewsPerDay

	repositories, errs := u.buildRepositories(ctx)
	if errs != nil {
		return response, errs
	}
	response.Repositories = repositories

	return response, nil
}

func (u *OverviewUsecase) buildMetrics(
	ctx context.Context,
	now time.Time,
) (overviewucm.OverviewMetrics, errors.IError) {
	logger := log.WithContext(ctx)
	var metrics overviewucm.OverviewMetrics

	openReviews, err := u.overviewRepository.CountReviewsByStatuses(
		ctx,
		constant.OverviewOpenReviewStatuses,
	)
	if err != nil {
		logger.Errorf("failed to count open reviews: %s", err.Error())
		return metrics, errors.New(fiber.StatusInternalServerError, err)
	}
	metrics.OpenReviews = openReviews

	avgSeconds, err := u.overviewRepository.AverageCompletedReviewSeconds(ctx)
	if err != nil {
		logger.Errorf("failed to compute average review duration: %s", err.Error())
		return metrics, errors.New(fiber.StatusInternalServerError, err)
	}
	metrics.AvgReviewSeconds = int(avgSeconds + 0.5)

	issuesSince := now.Add(-constant.OverviewIssuesWindow)
	issues, err := u.overviewRepository.CountIssuesSince(ctx, issuesSince)
	if err != nil {
		logger.Errorf("failed to count issues this week: %s", err.Error())
		return metrics, errors.New(fiber.StatusInternalServerError, err)
	}
	metrics.IssuesFoundThisWeek = issues

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	tokens, err := u.overviewRepository.SumReviewTokensSince(ctx, monthStart)
	if err != nil {
		logger.Errorf("failed to sum review tokens this month: %s", err.Error())
		return metrics, errors.New(fiber.StatusInternalServerError, err)
	}
	metrics.TokensUsedThisMonth = tokens

	return metrics, nil
}

func (u *OverviewUsecase) buildRecentReviews(
	ctx context.Context,
) ([]overviewucm.OverviewRecentReview, errors.IError) {
	logger := log.WithContext(ctx)
	reviews, err := u.reviewRepository.FindByPayload(ctx, reviewrpm.FindByPayload{
		Limit: constant.OverviewRecentActivitySize,
		Page:  1,
	})
	if err != nil {
		logger.Errorf("failed to list recent reviews: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	recent := make([]overviewucm.OverviewRecentReview, 0, len(reviews))
	for _, review := range reviews {
		var pullRequest gitsvm.PullRequest
		if len(review.PullRequestMetadata) > 0 {
			_ = json.Unmarshal(review.PullRequestMetadata, &pullRequest)
		}

		item := overviewucm.OverviewRecentReview{
			ID:                review.ID,
			PullRequestNumber: pullRequest.Number,
			Title:             pullRequest.Title,
			Status:            review.Status,
			IssueCount:        len(review.ResultItems),
			URL:               pullRequest.URL,
		}
		if review.Repository != nil {
			item.RepositoryName = review.Repository.Name
			if review.Repository.Provider != nil {
				item.ProviderType = string(review.Repository.Provider.Type)
			}
		}
		recent = append(recent, item)
	}
	return recent, nil
}

func (u *OverviewUsecase) buildAIConnectors(
	ctx context.Context,
) ([]overviewucm.OverviewAIConnector, errors.IError) {
	logger := log.WithContext(ctx)
	providers, err := u.providerRepository.FindByPayload(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("failed to list ai connectors: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	defaultConnectorID := u.defaultConnectorID(ctx)

	connectors := make([]overviewucm.OverviewAIConnector, 0, len(providers))
	for _, provider := range providers {
		connector := overviewucm.OverviewAIConnector{
			ID:           provider.ID,
			Name:         provider.Name,
			ProviderType: string(provider.Type),
			IsDefault:    defaultConnectorID.Valid && defaultConnectorID.Int64 == provider.ID,
		}
		if metadata, metaErr := provider.AIMetadata(); metaErr == nil && metadata != nil {
			connector.Model = metadata.Model
		}
		connectors = append(connectors, connector)
	}
	return connectors, nil
}

func (u *OverviewUsecase) buildReviewsPerDay(
	ctx context.Context,
	now time.Time,
) ([]int, errors.IError) {
	logger := log.WithContext(ctx)
	since := now.Add(-constant.OverviewThroughputWindow)
	dailyCounts, err := u.overviewRepository.CountReviewsPerDaySince(ctx, since)
	if err != nil {
		logger.Errorf("failed to count reviews per day: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	perDay := make(map[string]int64, len(dailyCounts))
	for _, count := range dailyCounts {
		perDay[count.Day] = count.Count
	}

	values := make([]int, 0, constant.OverviewThroughputDays)
	for offset := constant.OverviewThroughputDays - 1; offset >= 0; offset-- {
		day := now.AddDate(0, 0, -offset).Format("2006-01-02")
		values = append(values, int(perDay[day]))
	}
	return values, nil
}

func (u *OverviewUsecase) buildRepositories(
	ctx context.Context,
) ([]overviewucm.OverviewRepositoryStat, errors.IError) {
	logger := log.WithContext(ctx)
	repositories, err := u.gitRepository.FindByPayload(ctx, repositoryrpm.FindByPayload{
		Limit: constant.OverviewRepositoryListSize,
		Page:  1,
	})
	if err != nil {
		logger.Errorf("failed to list repositories: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	reviewStats, err := u.overviewRepository.ReviewStatsByRepository(ctx)
	if err != nil {
		logger.Errorf("failed to load review stats per repository: %s", err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	statByRepository := make(map[int64]overviewrpm.RepositoryReviewStat, len(reviewStats))
	for _, stat := range reviewStats {
		statByRepository[stat.RepositoryID] = stat
	}

	stats := make([]overviewucm.OverviewRepositoryStat, 0, len(repositories))
	for _, repository := range repositories {
		stat := overviewucm.OverviewRepositoryStat{
			ID:       repository.ID,
			Name:     repository.Name,
			FullName: repository.FullName,
		}
		if repository.Provider != nil {
			stat.ProviderType = string(repository.Provider.Type)
		}
		if repository.AIConnector != nil {
			stat.AIConnectorName = repository.AIConnector.Name
		}
		if matched, ok := statByRepository[repository.ID]; ok {
			stat.ReviewCount = matched.ReviewCount
			stat.IssueCount = matched.IssueCount
		}
		stats = append(stats, stat)
	}
	return stats, nil
}

func (u *OverviewUsecase) defaultConnectorID(ctx context.Context) null.Int {
	logger := log.WithContext(ctx)
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	})
	if err != nil {
		if !stderrors.Is(err, gorm.ErrRecordNotFound) {
			logger.Errorf("failed to load default ai connector setting: %s", err.Error())
		}
		return null.Int{}
	}
	id, parseErr := strconv.ParseInt(setting.Value, 10, 64)
	if parseErr != nil || id <= 0 {
		return null.Int{}
	}
	return null.IntFrom(id)
}

func buildSeverity(counts []overviewrpm.SeverityCount) []overviewucm.OverviewSeverityCount {
	byLevel := make(map[constant.ReviewIssueLevel]int64, len(counts))
	for _, count := range counts {
		byLevel[count.Level] = count.Count
	}

	ordered := []constant.ReviewIssueLevel{
		constant.ReviewIssueLevelCritical,
		constant.ReviewIssueLevelHigh,
		constant.ReviewIssueLevelMedium,
		constant.ReviewIssueLevelLow,
	}

	severity := make([]overviewucm.OverviewSeverityCount, 0, len(ordered))
	for _, level := range ordered {
		severity = append(severity, overviewucm.OverviewSeverityCount{
			Level: string(level),
			Count: byLevel[level],
		})
	}
	return severity
}

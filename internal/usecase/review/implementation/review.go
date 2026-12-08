package implementation

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrp "github.com/miqdadyyy/reviewly/internal/repository/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrp "github.com/miqdadyyy/reviewly/internal/repository/review"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	"github.com/miqdadyyy/reviewly/internal/services/git"
	gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"github.com/miqdadyyy/reviewly/internal/services/llm"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	review_methodsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
	"github.com/miqdadyyy/reviewly/internal/util"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

type ReviewUsecase struct {
	cfg                        config.Config
	pubSubClient               pubsub.IPubSub
	providerRepository         providerrp.IProviderRepository
	gitRepository              repositoryrp.IRepository
	settingRepository          settingrp.ISettingRepository
	reviewRepository           reviewrp.IReviewRepository
	reviewResultItemRepository reviewrp.IReviewResultItemRepository
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory
	gitHostServiceFactory      git.IGitFactory
	llmServiceFactory          llm.ILLMFactory
}

func (u *ReviewUsecase) ProcessReview(
	ctx context.Context,
	request reviewucm.ProcessReviewRequest,
) (response reviewucm.ProcessReviewResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, errs := u.loadProvider(ctx, request.ProviderID)
	if errs != nil {
		return response, errs
	}

	gitHostService, errs := u.gitHostServiceFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf("failed to create git host service: %v", errs)
		return response, errs
	}

	pr, errs := gitHostService.GetPullRequest(ctx, request.Ref)
	if errs != nil {
		logger.Errorf("failed to get pull request: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}
	if pr == nil {
		logger.Errorf("pull request not found: %+v", request.Ref)
		return response, errors.New(fiber.StatusNotFound, errors.ErrPullRequestNotFound)
	}

	// GitLab refs carry only the project id; GitHub/Bitbucket refs carry owner-or-workspace/repo.
	repositoryFilter := repositoryrpm.FindByPayload{ProviderID: null.IntFrom(provider.ID)}
	if request.Ref.ProjectID != "" {
		repositoryFilter.ExternalID = null.StringFrom(request.Ref.ProjectID)
	} else {
		repositoryFilter.FullName = null.StringFrom(fmt.Sprintf(
			"%s/%s",
			util.FirstNonEmpty(request.Ref.Owner, request.Ref.Workspace),
			request.Ref.Repo,
		))
	}
	gitRepository, err := u.gitRepository.First(ctx, repositoryFilter)
	if stderrors.Is(err, gorm.ErrRecordNotFound) {
		logger.Errorf("repository not found for provider_id=%d ref=%+v", provider.ID, request.Ref)
		return response, errors.New(fiber.StatusNotFound, errors.ErrRepositoryNotFound)
	}
	if err != nil {
		logger.Errorf(
			"failed to find repository for provider_id=%d ref=%+v: %v",
			provider.ID,
			request.Ref,
			err,
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	if gitRepository == nil {
		logger.Errorf("repository not found for provider_id=%d ref=%+v", provider.ID, request.Ref)
		return response, errors.New(fiber.StatusNotFound, errors.ErrRepositoryNotFound)
	}
	if gitRepository.Status != constant.GitStatusActive {
		logger.Infof("skip review: repository %d is not active", gitRepository.ID)
		return response, errors.New(fiber.StatusOK, errors.ErrRepositoryInactive)
	}
	llmProviderID, errs := u.resolveRepositoryLLMProviderID(ctx, gitRepository)
	if errs != nil {
		return response, errs
	}

	if runningReview, err := u.reviewRepository.FindRunningByPullRequest(
		ctx,
		gitRepository.ID,
		request.Ref,
		pr.HeadSHA,
	); err == nil && runningReview != nil {
		response.ReviewID = runningReview.ID
		return response, nil
	}

	pullRequestRef, err := json.Marshal(request.Ref)
	if err != nil {
		logger.Errorf("failed to marshal pull request ref: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	pullRequestMetadata, err := json.Marshal(pr)
	if err != nil {
		logger.Errorf("failed to marshal pull request metadata: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	review := &reviewrpm.Review{
		RepositoryID:        gitRepository.ID,
		ReviewMethod:        u.selectedReviewMethod(ctx),
		LLMProviderID:       llmProviderID,
		PullRequestRef:      pullRequestRef,
		PullRequestMetadata: pullRequestMetadata,
		GitCheckRef:         []byte("{}"),
		Status:              constant.ReviewStatusQueued,
		Metadata:            []byte("{}"),
	}
	if err = u.reviewRepository.Create(ctx, review); err != nil {
		logger.Errorf("failed to create review: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	checkRef, errs := gitHostService.CreateCheck(ctx, gitsvm.CreateCheckRequest{
		Ref:     request.Ref,
		HeadSHA: util.FirstNonEmpty(pr.HeadSHA, "unknown"),
		Name:    constant.PRReviewCheckName,
		Status:  constant.GitCheckStatusQueued,
	})
	if errs != nil {
		logger.Errorf("failed to create check: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	gitCheckRef, err := json.Marshal(checkRef)
	if err != nil {
		logger.Errorf("failed to marshal check ref: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	review.GitCheckRef = gitCheckRef
	if err = u.reviewRepository.Update(ctx, review); err != nil {
		logger.Errorf("failed to update review check ref: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err := u.pubSubClient.Publish(
		ctx,
		constant.PubSubTopicAnalyzeSourceCode,
		reviewucm.AnalyzeSourceCodeRequest{
			ReviewID: review.ID,
		},
	); err != nil {
		logger.Errorf("failed to publish analysis source code: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.ReviewID = review.ID
	return response, nil
}

func (u *ReviewUsecase) UpdateCheckStatus(
	ctx context.Context,
	request reviewucm.UpdateCheckStatusRequest,
) (response reviewucm.UpdateCheckStatusResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	provider, errs := u.loadProvider(ctx, request.ProviderID)
	if errs != nil {
		return response, errs
	}

	gitHostService, err := u.gitHostServiceFactory.ForProvider(provider, nil)
	if err != nil {
		logger.Errorf("failed to create git host service: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	logger.Infof(
		"updating review status for provider_id=%d to status: %s",
		request.ProviderID,
		request.Status,
	)

	var conclusion null.String
	if request.Conclusion != "" {
		conclusion = null.StringFrom(string(request.Conclusion))
	}

	if errs := gitHostService.UpdateCheck(ctx, request.CheckRef, gitsvm.UpdateCheckRequest{
		Status:     request.Status,
		Title:      null.StringFrom(constant.GitCheckTitleMap[request.Status]),
		Summary:    null.StringFrom(constant.GitCheckDescriptionMap[request.Status]),
		Conclusion: conclusion,
	}); errs != nil {
		logger.Errorf("failed to update check to in progress: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	return response, nil
}

func (u *ReviewUsecase) AnalyzeSourceCode(
	ctx context.Context,
	request reviewucm.AnalyzeSourceCodeRequest,
) (response reviewucm.AnalyzeSourceCodeResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	review, err := u.reviewRepository.GetByID(ctx, request.ReviewID)
	if err != nil {
		logger.Errorf("failed to load review %d: %v", request.ReviewID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	defer func() {
		if errs != nil {
			u.failReview(ctx, review)
		}
	}()
	provider, errs := u.loadProvider(ctx, review.Repository.ProviderID)
	if errs != nil {
		return response, errs
	}
	gitHostService, errs := u.gitHostServiceFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf("failed to create git host service: %v", errs)
		return response, errs
	}
	var pullRequestRef gitsvm.PullRequestRef
	if err = json.Unmarshal(review.PullRequestRef, &pullRequestRef); err != nil {
		logger.Errorf("failed to decode pull request ref for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	var pullRequest gitsvm.PullRequest
	if err = json.Unmarshal(review.PullRequestMetadata, &pullRequest); err != nil {
		logger.Errorf("failed to decode pull request metadata for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	var checkRef gitsvm.CheckRef
	if err = json.Unmarshal(review.GitCheckRef, &checkRef); err != nil {
		logger.Errorf("failed to decode check ref for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	llmProvider, err := u.providerRepository.First(
		ctx,
		providerrpm.FindByPayload{
			ID: null.IntFrom(review.LLMProviderID),
		},
	)
	if err != nil {
		logger.Errorf("failed to find llm provider: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	if llmProvider == nil {
		logger.Errorf("llm provider not found")
		return response, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}

	llmService, err := u.llmServiceFactory.ForProvider(llmProvider)
	if err != nil {
		logger.Errorf("failed to create llm service: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if errs = gitHostService.UpdateCheck(ctx, checkRef, gitsvm.UpdateCheckRequest{
		Status: constant.GitCheckStatusInProgress,
		Title:  null.StringFrom(constant.GitCheckTitleMap[constant.GitCheckStatusInProgress]),
		Summary: null.StringFrom(
			constant.GitCheckDescriptionMap[constant.GitCheckStatusInProgress],
		),
	}); errs != nil {
		logger.Errorf("failed to update check to in progress: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}
	review.Status = constant.ReviewStatusAnalyzing
	if err = u.reviewRepository.Update(ctx, review); err != nil {
		logger.Errorf("failed to update review to analyzing: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	reviewMethod := u.reviewMethodServiceFactory.ForMethod(review.ReviewMethod)
	if reviewMethod == nil {
		logger.Errorf("unsupported review method: %s", review.ReviewMethod)
		if updateErrs := gitHostService.UpdateCheck(ctx, checkRef, gitsvm.UpdateCheckRequest{
			Status:     constant.GitCheckStatusCompleted,
			Conclusion: null.StringFrom(string(constant.GitCheckConclusionFailure)),
			Title:      null.StringFrom("Review failed"),
			Summary:    null.StringFrom(errors.ErrUnsupportedReviewMethod.Error()),
		}); updateErrs != nil {
			logger.Errorf("failed to update check after unsupported review method: %v", updateErrs)
		}
		return response, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedReviewMethod)
	}

	repositoryRule := u.loadRepositoryRule(ctx, review.RepositoryID)
	reviewResult, err := reviewMethod.StartReviewPullRequest(
		ctx,
		reviewsvm.StartReviewPullRequestPayload{
			GitProvider:      provider,
			LLMProvider:      llmProvider,
			PullRequest:      &pullRequest,
			PullRequestRef:   pullRequestRef,
			GitService:       gitHostService,
			LLMService:       llmService,
			RepositoryRule:   repositoryRule.Content,
			Severities:       repositoryRule.Severities,
			BlockThreshold:   repositoryRule.BlockThreshold,
			IgnoredFileTypes: repositoryRule.IgnoredFileTypes,
		},
	)
	if err != nil {
		logger.Errorf("failed to review pull request: %v", err)
		if updateErrs := gitHostService.UpdateCheck(ctx, checkRef, gitsvm.UpdateCheckRequest{
			Status:     constant.GitCheckStatusCompleted,
			Conclusion: null.StringFrom(string(constant.GitCheckConclusionFailure)),
			Title:      null.StringFrom("Review failed"),
			Summary:    null.StringFrom(err.Error()),
		}); updateErrs != nil {
			logger.Errorf("failed to update check after review failure: %v", updateErrs)
		}
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if repositoryRule.SummarizePRDescription {
		changedFiles, filesErr := gitHostService.GetChangedFiles(ctx, pullRequestRef)
		if filesErr != nil {
			logger.Warnf("pr description summarize: failed to get changed files: %v", filesErr)
		} else {
			u.summarizePRDescription(
				ctx,
				llmService,
				gitHostService,
				&pullRequest,
				pullRequestRef,
				changedFiles,
			)
		}
	}

	review.ReviewSummary = null.StringFrom(reviewResult.Summary)
	review.LLMTotalTokens = reviewResult.Usage.TotalTokens
	review.Status = constant.ReviewStatusPosting
	if err = u.reviewRepository.Update(ctx, review); err != nil {
		logger.Errorf("failed to update review result summary: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	items := make([]*reviewrpm.ReviewResultItem, 0, len(reviewResult.Items))
	for _, item := range reviewResult.Items {
		items = append(items, &reviewrpm.ReviewResultItem{
			ReviewID:  review.ID,
			FilePath:  item.FilePath,
			Content:   item.Content,
			LineStart: item.LineStart,
			LineEnd:   item.LineEnd,
			Level:     item.Level,
			Status:    constant.ReviewResultItemStatusPending,
			Metadata:  []byte("{}"),
		})
	}
	if err = u.reviewResultItemRepository.CreateBulk(ctx, items); err != nil {
		logger.Errorf("failed to create review result items: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	if err = u.pubSubClient.Publish(
		ctx,
		constant.PubSubTopicPostAnalyze,
		reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: review.ID},
	); err != nil {
		logger.Errorf("failed to publish analyzed source code result: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return response, nil
}

func (u *ReviewUsecase) PostAnalyzedSourceCodeResult(
	ctx context.Context,
	request reviewucm.PostAnalyzedSourceCodeResultRequest,
) (response reviewucm.PostAnalyzedSourceCodeResultResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	review, err := u.reviewRepository.GetByID(ctx, request.ReviewID)
	if err != nil {
		logger.Errorf("failed to load review %d: %v", request.ReviewID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	defer func() {
		if errs != nil {
			u.failReview(ctx, review)
		}
	}()
	provider, errs := u.loadProvider(ctx, review.Repository.ProviderID)
	if errs != nil {
		return response, errs
	}
	gitHostService, errs := u.gitHostServiceFactory.ForProvider(provider, nil)
	if errs != nil {
		logger.Errorf("failed to create git host service: %v", errs)
		return response, errs
	}
	var pullRequestRef gitsvm.PullRequestRef
	if err = json.Unmarshal(review.PullRequestRef, &pullRequestRef); err != nil {
		logger.Errorf("failed to decode pull request ref for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	var pullRequest gitsvm.PullRequest
	if err = json.Unmarshal(review.PullRequestMetadata, &pullRequest); err != nil {
		logger.Errorf("failed to decode pull request metadata for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	var checkRef gitsvm.CheckRef
	if err = json.Unmarshal(review.GitCheckRef, &checkRef); err != nil {
		logger.Errorf("failed to decode check ref for review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	postedInlineComments := 0
	for _, item := range review.ResultItems {
		// A redelivered message must not post the same comment twice.
		if item.Status == constant.ReviewResultItemStatusPosted {
			postedInlineComments++
			continue
		}
		body := strings.TrimSpace(item.Content)
		if body == "" || strings.TrimSpace(item.FilePath) == "" {
			continue
		}

		line := item.LineEnd
		if line <= 0 {
			line = item.LineStart
		}
		if line <= 0 {
			logger.Warnf("skip review comment for %s without a valid line", item.FilePath)
			continue
		}

		if item.Level != "" {
			body = fmt.Sprintf(
				"![](https://img.shields.io/badge/Severity-%s-%s)\n\n%s",
				constant.ReviewIssueSeverityLevelLabelMap[item.Level],
				constant.ReviewIssueSeverityLevelColorMap[item.Level],
				body,
			)
		}

		// One rejected comment (e.g. a line outside the diff) must not sink the whole review.
		item.Status = constant.ReviewResultItemStatusPosted
		if _, postErrs := gitHostService.PostInlineComment(ctx, gitsvm.InlineCommentRequest{
			Ref:      pullRequestRef,
			HeadSHA:  util.FirstNonEmpty(pullRequest.HeadSHA, "unknown"),
			FilePath: item.FilePath,
			Line:     line,
			Body:     body,
		}); postErrs != nil {
			logger.Errorf(
				"failed to post inline review comment for %s:%d: %v",
				item.FilePath,
				line,
				postErrs,
			)
			item.Status = constant.ReviewResultItemStatusFailedToPost
		}
		if err = u.reviewResultItemRepository.Update(ctx, item); err != nil {
			logger.Errorf("failed to update review result item %d: %v", item.ID, err)
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
		if item.Status != constant.ReviewResultItemStatusPosted {
			continue
		}
		postedInlineComments++
	}

	summary := strings.TrimSpace(review.ReviewSummary.String)
	if summary == "" {
		summary = fmt.Sprintf("Review completed with %d issue(s).", len(review.ResultItems))
	}
	if _, errs = gitHostService.PostSummaryComment(ctx, gitsvm.SummaryCommentRequest{
		Ref:  pullRequestRef,
		Body: summary,
	}); errs != nil {
		logger.Errorf("failed to post review summary comment: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	repositoryRule := u.loadRepositoryRule(ctx, review.RepositoryID)
	conclusion := constant.GitCheckConclusionSuccess
	for _, item := range review.ResultItems {
		if constant.ReviewIssueLevelMeetsThreshold(item.Level, repositoryRule.BlockThreshold) {
			conclusion = constant.GitCheckConclusionFailure
			break
		}
	}

	if errs = gitHostService.UpdateCheck(ctx, checkRef, gitsvm.UpdateCheckRequest{
		Status:     constant.GitCheckStatusCompleted,
		Conclusion: null.StringFrom(string(conclusion)),
		Title:      null.StringFrom("Review completed"),
		Summary: null.StringFrom(fmt.Sprintf(
			"Review completed with %d issue(s), %d inline comment(s) posted.",
			len(review.ResultItems),
			postedInlineComments,
		)),
	}); errs != nil {
		logger.Errorf("failed to complete review check: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}
	review.Status = constant.ReviewStatusSucceeded
	review.CompletedAt = null.TimeFrom(time.Now())
	if err = u.reviewRepository.Update(ctx, review); err != nil {
		logger.Errorf("failed to complete review %d: %v", review.ID, err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	return response, nil
}

func (u *ReviewUsecase) GetReviewList(
	ctx context.Context,
	request reviewucm.GetReviewListRequest,
) (response reviewucm.GetReviewListResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	if request.Limit <= 0 {
		request.Limit = 50
	}
	if request.Page <= 0 {
		request.Page = 1
	}

	payload := reviewrpm.FindByPayload{
		RepositoryID: null.NewInt(request.RepositoryID, request.RepositoryID > 0),
		Status:       null.NewString(request.Status, strings.TrimSpace(request.Status) != ""),
		Limit:        request.Limit,
		Page:         request.Page,
	}
	items, err := u.reviewRepository.FindByPayload(ctx, payload)
	if err != nil {
		logger.Errorf("failed to list reviews: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	total, err := u.reviewRepository.CountByPayload(ctx, payload)
	if err != nil {
		logger.Errorf("failed to count reviews: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Items = make([]reviewucm.ReviewListItem, 0, len(items))
	for _, item := range items {
		var pullRequest gitsvm.PullRequest
		if len(item.PullRequestMetadata) > 0 {
			if err = json.Unmarshal(item.PullRequestMetadata, &pullRequest); err != nil {
				logger.Errorf(
					"failed to decode pull request metadata for review %d: %v",
					item.ID,
					err,
				)
				return response, errors.New(fiber.StatusInternalServerError, err)
			}
		}

		var createdAt *time.Time
		if pullRequest.CreatedAt.Valid {
			createdAt = &pullRequest.CreatedAt.Time
		}
		var updatedAt *time.Time
		if pullRequest.UpdatedAt.Valid {
			updatedAt = &pullRequest.UpdatedAt.Time
		}
		var completedAt *time.Time
		if item.CompletedAt.Valid {
			completedAt = &item.CompletedAt.Time
		}

		listItem := reviewucm.ReviewListItem{
			ID: item.ID,
			PullRequest: reviewucm.ReviewPullRequestInfo{
				Number:       pullRequest.Number,
				Title:        pullRequest.Title,
				State:        string(pullRequest.State),
				Author:       pullRequest.Author,
				URL:          pullRequest.URL,
				SourceBranch: pullRequest.SourceBranch,
				TargetBranch: pullRequest.TargetBranch,
				HeadSHA:      pullRequest.HeadSHA,
				CreatedAt:    createdAt,
				UpdatedAt:    updatedAt,
			},
			ReviewMethod:   item.ReviewMethod,
			Status:         item.Status,
			Summary:        item.ReviewSummary.String,
			LLMTotalTokens: item.LLMTotalTokens,
			IssueCount:     len(item.ResultItems),
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
			CompletedAt:    completedAt,
		}

		if item.Repository != nil {
			listItem.Repository = reviewucm.ReviewRepositoryInfo{
				ID:         item.Repository.ID,
				ProviderID: item.Repository.ProviderID,
				Name:       item.Repository.Name,
				FullName:   item.Repository.FullName,
				Owner:      item.Repository.Owner,
				HTMLURL:    item.Repository.HTMLURL,
			}
			if item.Repository.Provider != nil {
				listItem.Repository.ProviderType = string(item.Repository.Provider.Type)
				listItem.Repository.ProviderName = item.Repository.Provider.Name
			}
		}

		if item.LLMProvider != nil {
			listItem.LLMProvider = reviewucm.ReviewLLMProviderInfo{
				ID:   item.LLMProvider.ID,
				Type: string(item.LLMProvider.Type),
				Name: item.LLMProvider.Name,
			}
			var metadata providerrpm.ProviderAIMetadata
			if err = item.LLMProvider.GetMetadata(&metadata); err == nil {
				listItem.LLMProvider.Model = metadata.Model
			}
		}

		response.Items = append(response.Items, listItem)
	}
	response.Total = int(total)
	return response, nil
}

func (u *ReviewUsecase) GetReviewDetail(
	ctx context.Context,
	request reviewucm.GetReviewDetailRequest,
) (response reviewucm.GetReviewDetailResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	review, err := u.reviewRepository.GetByID(ctx, request.ID)
	if err != nil {
		logger.Errorf("failed to load review %d: %v", request.ID, err)
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return response, errors.New(fiber.StatusNotFound, errors.ErrPRReviewNotFound)
		}
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	var pullRequest gitsvm.PullRequest
	if len(review.PullRequestMetadata) > 0 {
		if err = json.Unmarshal(review.PullRequestMetadata, &pullRequest); err != nil {
			logger.Errorf(
				"failed to decode pull request metadata for review %d: %v",
				review.ID,
				err,
			)
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
	}

	var createdAt *time.Time
	if pullRequest.CreatedAt.Valid {
		createdAt = &pullRequest.CreatedAt.Time
	}
	var updatedAt *time.Time
	if pullRequest.UpdatedAt.Valid {
		updatedAt = &pullRequest.UpdatedAt.Time
	}
	var completedAt *time.Time
	if review.CompletedAt.Valid {
		completedAt = &review.CompletedAt.Time
	}

	response.Review.ReviewListItem = reviewucm.ReviewListItem{
		ID: review.ID,
		PullRequest: reviewucm.ReviewPullRequestInfo{
			Number:       pullRequest.Number,
			Title:        pullRequest.Title,
			State:        string(pullRequest.State),
			Author:       pullRequest.Author,
			URL:          pullRequest.URL,
			SourceBranch: pullRequest.SourceBranch,
			TargetBranch: pullRequest.TargetBranch,
			HeadSHA:      pullRequest.HeadSHA,
			CreatedAt:    createdAt,
			UpdatedAt:    updatedAt,
		},
		ReviewMethod:   review.ReviewMethod,
		Status:         review.Status,
		Summary:        review.ReviewSummary.String,
		LLMTotalTokens: review.LLMTotalTokens,
		IssueCount:     len(review.ResultItems),
		CreatedAt:      review.CreatedAt,
		UpdatedAt:      review.UpdatedAt,
		CompletedAt:    completedAt,
	}

	if review.Repository != nil {
		response.Review.Repository = reviewucm.ReviewRepositoryInfo{
			ID:         review.Repository.ID,
			ProviderID: review.Repository.ProviderID,
			Name:       review.Repository.Name,
			FullName:   review.Repository.FullName,
			Owner:      review.Repository.Owner,
			HTMLURL:    review.Repository.HTMLURL,
		}
		if review.Repository.Provider != nil {
			response.Review.Repository.ProviderType = string(review.Repository.Provider.Type)
			response.Review.Repository.ProviderName = review.Repository.Provider.Name
		}
	}

	if review.LLMProvider != nil {
		response.Review.LLMProvider = reviewucm.ReviewLLMProviderInfo{
			ID:   review.LLMProvider.ID,
			Type: string(review.LLMProvider.Type),
			Name: review.LLMProvider.Name,
		}
		var metadata providerrpm.ProviderAIMetadata
		if err = review.LLMProvider.GetMetadata(&metadata); err == nil {
			response.Review.LLMProvider.Model = metadata.Model
		}
	}

	response.Review.Items = make([]reviewucm.ReviewResultItem, 0, len(review.ResultItems))
	for _, item := range review.ResultItems {
		response.Review.Items = append(response.Review.Items, reviewucm.ReviewResultItem{
			ID:                 item.ID,
			FilePath:           item.FilePath,
			Content:            item.Content,
			LineStart:          item.LineStart,
			LineEnd:            item.LineEnd,
			Level:              item.Level,
			Status:             item.Status,
			ProviderCommentID:  item.ProviderCommentID.String,
			ProviderThreadID:   item.ProviderThreadID.String,
			ProviderCommentURL: item.ProviderCommentURL.String,
			CreatedAt:          item.CreatedAt,
			UpdatedAt:          item.UpdatedAt,
		})
	}

	return response, nil
}

func NewReviewUsecase(
	cfg config.Config,
	pubSubClient pubsub.IPubSub,
	providerRepository providerrp.IProviderRepository,
	gitRepository repositoryrp.IRepository,
	settingRepository settingrp.ISettingRepository,
	reviewRepository reviewrp.IReviewRepository,
	reviewResultItemRepository reviewrp.IReviewResultItemRepository,
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory,
	gitHostServiceFactory git.IGitFactory,
	llmServiceFactory llm.ILLMFactory,
) reviewuc.IReviewUsecase {
	return &ReviewUsecase{
		cfg:                        cfg,
		pubSubClient:               pubSubClient,
		providerRepository:         providerRepository,
		gitRepository:              gitRepository,
		settingRepository:          settingRepository,
		reviewRepository:           reviewRepository,
		reviewResultItemRepository: reviewResultItemRepository,
		reviewMethodServiceFactory: reviewMethodServiceFactory,
		gitHostServiceFactory:      gitHostServiceFactory,
		llmServiceFactory:          llmServiceFactory,
	}
}

func (u *ReviewUsecase) resolveRepositoryLLMProviderID(
	ctx context.Context,
	gitRepository *repositoryrpm.Repository,
) (int64, errors.IError) {
	logger := log.WithContext(ctx)
	if gitRepository.AIConnectorID.Valid {
		return gitRepository.AIConnectorID.Int64, nil
	}

	if connectorID, errs := u.defaultConnectorID(ctx); errs != nil {
		return 0, errs
	} else if connectorID.Valid {
		provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
			ID:       connectorID,
			Category: null.StringFrom(string(constant.ProviderCategoryAI)),
		})
		if err == nil {
			return provider.ID, nil
		}
		if !stderrors.Is(err, gorm.ErrRecordNotFound) {
			logger.Errorf(
				"failed to load default ai connector %d for repository %d: %v",
				connectorID.Int64,
				gitRepository.ID,
				err,
			)
			return 0, errors.New(fiber.StatusInternalServerError, err)
		}
		// Configured default no longer exists; fall through to type-based default.
	}

	provider, err := u.providerRepository.First(ctx, providerrpm.FindByPayload{
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf(
			"failed to load default ai connector for repository %d: %v",
			gitRepository.ID,
			err,
		)
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.New(fiber.StatusNotFound, errors.ErrAIConnectorNotConfigured)
		}
		return 0, errors.New(fiber.StatusInternalServerError, err)
	}

	return provider.ID, nil
}

// selectedReviewMethod returns the method chosen in settings, falling back to
// diff_only when nothing usable is stored.
func (u *ReviewUsecase) selectedReviewMethod(ctx context.Context) constant.ReviewMethod {
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
		Key:  null.StringFrom(constant.SettingKeyReviewMethodSelected),
	})
	if err != nil || setting == nil {
		if err != nil && !stderrors.Is(err, gorm.ErrRecordNotFound) {
			log.WithContext(ctx).Errorf("failed to load selected review method: %v", err)
		}
		return constant.ReviewMethodDiffOnly
	}
	// The value is stored JSON-encoded ("diff_only"); older rows may be bare.
	method := constant.ReviewMethod(strings.Trim(strings.TrimSpace(setting.Value), `"`))
	if u.reviewMethodServiceFactory.ForMethod(method) == nil {
		return constant.ReviewMethodDiffOnly
	}
	return method
}

// failReview records a failed run so it does not sit in a running state forever.
func (u *ReviewUsecase) failReview(ctx context.Context, review *reviewrpm.Review) {
	review.Status = constant.ReviewStatusFailed
	review.CompletedAt = null.TimeFrom(time.Now())
	if err := u.reviewRepository.Update(ctx, review); err != nil {
		log.WithContext(ctx).Errorf("failed to mark review %d as failed: %v", review.ID, err)
	}
}

type repositoryRuleConfig struct {
	Content                string
	Severities             []constant.ReviewIssueLevel
	BlockThreshold         constant.ReviewIssueLevel
	IgnoredFileTypes       []string
	SummarizePRDescription bool
}

func (u *ReviewUsecase) loadRepositoryRule(
	ctx context.Context,
	repositoryID int64,
) repositoryRuleConfig {
	logger := log.WithContext(ctx)
	cfg := defaultRepositoryRuleConfig()
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
		Key:  null.StringFrom(strconv.FormatInt(repositoryID, 10)),
	})
	if err != nil {
		if !stderrors.Is(err, gorm.ErrRecordNotFound) {
			logger.Errorf("failed to load repository rule for repository %d: %v", repositoryID, err)
		}
		// Reviews fail open to the historical defaults when rule config is unavailable.
		return cfg
	}

	value, parseErr := util.ParseStringToStruct[settingucm.RepositoryRuleValue](setting.Value)
	if parseErr != nil {
		logger.Errorf(
			"failed to parse repository rule for repository %d: %v",
			repositoryID,
			parseErr,
		)
		// Malformed legacy/config rows should not block review processing.
		return cfg
	}
	cfg.Severities = value.Severities
	if len(cfg.Severities) == 0 {
		cfg.Severities = append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...)
	}
	cfg.BlockThreshold = value.BlockThreshold
	if cfg.BlockThreshold == "" {
		cfg.BlockThreshold = constant.ReviewIssueLevelHigh
	}
	cfg.IgnoredFileTypes = value.IgnoredFileTypes
	if cfg.IgnoredFileTypes == nil {
		cfg.IgnoredFileTypes = []string{}
	}
	// IsEnabled gates only the free-text prompt rule. Structured controls remain active.
	cfg.SummarizePRDescription = value.SummarizePRDescription
	if value.IsEnabled {
		cfg.Content = value.Content
	}
	return cfg
}

func defaultRepositoryRuleConfig() repositoryRuleConfig {
	return repositoryRuleConfig{
		Severities: append(
			[]constant.ReviewIssueLevel(nil),
			constant.ReviewAllIssueLevels...),
		BlockThreshold:   constant.ReviewIssueLevelHigh,
		IgnoredFileTypes: []string{},
	}
}

func (u *ReviewUsecase) defaultConnectorID(
	ctx context.Context,
) (null.Int, errors.IError) {
	logger := log.WithContext(ctx)
	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	})
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return null.Int{}, nil
		}
		logger.Errorf("failed to load default ai connector setting: %v", err)
		return null.Int{}, errors.New(fiber.StatusInternalServerError, err)
	}
	id, parseErr := strconv.ParseInt(setting.Value, 10, 64)
	if parseErr != nil || id <= 0 {
		return null.Int{}, nil
	}
	return null.IntFrom(id), nil
}

func (u *ReviewUsecase) loadProvider(
	ctx context.Context,
	providerID int64,
) (provider *providerrpm.Provider, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(
		ctx,
		providerrpm.FindByPayload{ID: null.IntFrom(providerID)},
	)
	if err != nil {
		logger.Errorf("failed to find provider by id: %v", err)
		return provider, errors.New(fiber.StatusInternalServerError, err)
	}
	if provider == nil {
		logger.Errorf("provider not found by id: %d", providerID)
		return provider, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}

	return provider, nil
}

// stripReviewlySummaryBlock removes any existing Reviewly AI summary markers
// (and the subsequent "Original Description" header) from a PR description,
// returning the original user-written text.
func stripReviewlySummaryBlock(description string) string {
	startIdx := strings.Index(description, constant.ReviewPRSummaryStartMarker)
	if startIdx < 0 {
		return description
	}
	endIdx := strings.Index(description, constant.ReviewPRSummaryEndMarker)
	if endIdx < 0 {
		return description
	}
	endIdx += len(constant.ReviewPRSummaryEndMarker)

	remainder := strings.TrimPrefix(
		description[endIdx:],
		"\n\n---\n\n## Original Description\n\n",
	)
	return strings.TrimSpace(description[:startIdx] + remainder)
}

// composePRDescription builds the new PR body with AI summary followed by the
// original user-written description (if any).
func composePRDescription(aiSummary, originalDescription string) string {
	var sb strings.Builder
	sb.WriteString(constant.ReviewPRSummaryStartMarker)
	sb.WriteString("\n## AI Summary\n\n")
	sb.WriteString(strings.TrimSpace(aiSummary))
	sb.WriteString("\n\n")
	sb.WriteString(constant.ReviewPRSummaryEndMarker)

	original := strings.TrimSpace(originalDescription)
	if original != "" {
		sb.WriteString("\n\n---\n\n## Original Description\n\n")
		sb.WriteString(original)
	}
	return sb.String()
}

// summarizePRDescription generates an AI summary of the PR and updates the
// description on the Git provider. Failures are non-blocking: the review
// continues even if summarization fails.
func (u *ReviewUsecase) summarizePRDescription(
	ctx context.Context,
	llmService llm.ILLMService,
	gitService git.IGitService,
	pullRequest *gitsvm.PullRequest,
	pullRequestRef gitsvm.PullRequestRef,
	changedFiles []*gitsvm.ChangedFile,
) {
	logger := log.WithContext(ctx)

	var fileList strings.Builder
	var combinedDiff strings.Builder
	for _, f := range changedFiles {
		fileList.WriteString("- ")
		fileList.WriteString(f.Path)
		fileList.WriteString("\n")
		if f.Patch.Valid && combinedDiff.Len() < constant.ReviewPRSummarizeMaxDiffChars {
			combinedDiff.WriteString(f.Patch.String)
			combinedDiff.WriteString("\n")
		}
	}
	diffText := combinedDiff.String()
	if len(diffText) > constant.ReviewPRSummarizeMaxDiffChars {
		diffText = diffText[:constant.ReviewPRSummarizeMaxDiffChars]
	}

	req := llmsm.CompletionRequest{
		System: constant.ReviewPRSummarizeSystemPrompt,
		Messages: []llmsm.Message{{
			Role: "user",
			Content: fmt.Sprintf(
				constant.ReviewPRSummarizeUserPromptTemplate,
				pullRequest.Title,
				fileList.String(),
				diffText,
			),
		}},
		MaxTokens:   constant.ReviewPRSummarizeMaxTokens,
		Temperature: constant.ReviewPRSummarizeTemperature,
	}

	result, llmErr := llmService.Complete(ctx, req)
	if llmErr != nil {
		logger.Warnf("pr description summarize: llm error: %v", llmErr)
		return
	}
	if result == nil || strings.TrimSpace(result.Content) == "" {
		logger.Warnf("pr description summarize: empty llm response")
		return
	}

	originalDescription := stripReviewlySummaryBlock(pullRequest.Description)
	newDescription := composePRDescription(result.Content, originalDescription)

	if updateErr := gitService.UpdatePullRequestDescription(
		ctx,
		pullRequestRef,
		newDescription,
	); updateErr != nil {
		logger.Warnf("pr description summarize: failed to update description: %v", updateErr)
		return
	}
	logger.Infof("pr description summarize: updated PR #%d description", pullRequestRef.Number)
}

package implementation

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"github.com/miqdadyyy/reviewly/internal/services/git"
	gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"github.com/miqdadyyy/reviewly/internal/services/llm"
	review_methodsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/miqdadyyy/reviewly/internal/util"
	"gopkg.in/guregu/null.v4"
)

type ReviewUsecase struct {
	pubSubClient               pubsub.IPubSub
	providerRepository         providerrp.IProviderRepository
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory
	gitHostServiceFactory      git.IGitFactory
	llmServiceFactory          llm.ILLMFactory
}

func (u *ReviewUsecase) ProcessReview(
	ctx context.Context,
	request reviewucm.ProcessReviewRequest,
) (response reviewucm.ProcessReviewResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepository.First(
		ctx,
		providerrpm.FindByPayload{ID: null.IntFrom(request.ProviderID)},
	)
	if err != nil {
		logger.Errorf("failed to find provider by id: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}
	if provider == nil {
		logger.Errorf("provider not found by id: %d", request.ProviderID)
		return response, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}

	llmProvider, err := u.providerRepository.First(
		ctx,
		providerrpm.FindByPayload{
			Category: null.StringFrom(string(constant.ProviderCategoryAI)),
			Limit:    1,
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

	gitHostService, err := u.gitHostServiceFactory.ForProvider(provider, nil)
	if err != nil {
		logger.Errorf("failed to create git host service: %v", err)
		return response, errors.New(fiber.StatusInternalServerError, err)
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

	if errs = gitHostService.UpdateCheck(ctx, checkRef, gitsvm.UpdateCheckRequest{
		Status:  constant.GitCheckStatusInProgress,
		Title:   null.StringFrom("Review in progress"),
		Summary: null.StringFrom("Reviewly is analyzing this pull request."),
	}); errs != nil {
		logger.Errorf("failed to update check to in progress: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	reviewMethod := u.reviewMethodServiceFactory.ForMethod(constant.ReviewMethodDiffOnly)
	if reviewMethod == nil {
		logger.Errorf("unsupported review method: %s", constant.ReviewMethodDiffOnly)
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

	reviewResult, err := reviewMethod.StartReviewPullRequest(
		ctx,
		reviewsvm.StartReviewPullRequestPayload{
			GitProvider:    provider,
			LLMProvider:    llmProvider,
			PullRequest:    pr,
			PullRequestRef: request.Ref,
			GitService:     gitHostService,
			LLMService:     llmService,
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

	postedInlineComments := 0
	for _, item := range reviewResult.Items {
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

		severityLabel := "Low"
		severityColor := "lightgrey"
		switch item.Level {
		case constant.ReviewIssueLevelCritical:
			severityLabel = "Critical"
			severityColor = "darkred"
		case constant.ReviewIssueLevelHigh:
			severityLabel = "High"
			severityColor = "red"
		case constant.ReviewIssueLevelMedium:
			severityLabel = "Medium"
			severityColor = "orange"
		case constant.ReviewIssueLevelLow:
			severityLabel = "Low"
			severityColor = "yellow"
		}
		if item.Level != "" {
			body = fmt.Sprintf(
				"![](https://img.shields.io/badge/Severity-%s-%s)\n\n%s",
				severityLabel,
				severityColor,
				body,
			)
		}

		if _, errs = gitHostService.PostInlineComment(ctx, gitsvm.InlineCommentRequest{
			Ref:      request.Ref,
			HeadSHA:  util.FirstNonEmpty(pr.HeadSHA, "unknown"),
			FilePath: item.FilePath,
			Line:     line,
			Body:     body,
		}); errs != nil {
			logger.Errorf(
				"failed to post inline review comment for %s:%d: %v",
				item.FilePath,
				line,
				errs,
			)
			return response, errors.New(fiber.StatusInternalServerError, errs)
		}
		postedInlineComments++
	}

	summary := strings.TrimSpace(reviewResult.Summary)
	if summary == "" {
		summary = fmt.Sprintf("Review completed with %d issue(s).", len(reviewResult.Items))
	}
	if _, errs = gitHostService.PostSummaryComment(ctx, gitsvm.SummaryCommentRequest{
		Ref:  request.Ref,
		Body: summary,
	}); errs != nil {
		logger.Errorf("failed to post review summary comment: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	conclusion := constant.GitCheckConclusionSuccess
	for _, item := range reviewResult.Items {
		if item.Level == constant.ReviewIssueLevelHigh ||
			item.Level == constant.ReviewIssueLevelCritical {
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
			len(reviewResult.Items),
			postedInlineComments,
		)),
	}); errs != nil {
		logger.Errorf("failed to complete review check: %v", errs)
		return response, errors.New(fiber.StatusInternalServerError, errs)
	}

	logger.Infof(
		"review completed for provider_id=%d pr=%d items=%d inline_comments=%d conclusion=%s",
		request.ProviderID,
		request.Ref.Number,
		len(reviewResult.Items),
		postedInlineComments,
		conclusion,
	)

	return response, nil
}

func (u *ReviewUsecase) UpdateCheckStatus(
	ctx context.Context,
	request reviewucm.UpdateCheckStatusRequest,
) (response reviewucm.UpdateCheckStatusResponse, err error) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) AnalyzeSourceCode(
	ctx context.Context,
	request reviewucm.AnalyzeSourceCodeRequest,
) (response reviewucm.AnalyzeSourceCodeResponse, errs errors.IError) {
	panic("implement me")
}

func (u *ReviewUsecase) PostAnalyzedSourceCodeResult(
	ctx context.Context,
	request reviewucm.PostAnalyzedSourceCodeResultRequest,
) (response reviewucm.PostAnalyzedSourceCodeResultResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) GetReviewList(
	ctx context.Context,
	request reviewucm.GetReviewListRequest,
) (response reviewucm.GetReviewListResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) GetReviewDetail(
	ctx context.Context,
	request reviewucm.GetReviewDetailRequest,
) (response reviewucm.GetReviewDetailResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func NewReviewUsecase(
	pubSubClient pubsub.IPubSub,
	providerRepository providerrp.IProviderRepository,
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory,
	gitHostServiceFactory git.IGitFactory,
	llmServiceFactory llm.ILLMFactory,
) reviewuc.IReviewUsecase {
	return &ReviewUsecase{
		pubSubClient:               pubSubClient,
		providerRepository:         providerRepository,
		reviewMethodServiceFactory: reviewMethodServiceFactory,
		gitHostServiceFactory:      gitHostServiceFactory,
		llmServiceFactory:          llmServiceFactory,
	}
}

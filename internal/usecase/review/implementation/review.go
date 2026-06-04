package implementation

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	"github.com/miqdadyyy/reviewly/internal/pkg/str"
	aiprompttemplaterp "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate"
	aiprompttemplaterpm "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/models"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

type ReviewUsecase struct {
	providerRepo providerrp.IProviderRepository
	templateRepo aiprompttemplaterp.IPromptTemplateRepository
	llmFactory   llm.ILLMFactory
	pubsubClient pubsub.IPubSub
}

func NewReviewUsecase(
	providerRepo providerrp.IProviderRepository,
	templateRepo aiprompttemplaterp.IPromptTemplateRepository,
	llmFactory llm.ILLMFactory,
	pubsubClient pubsub.IPubSub,
) reviewuc.IReviewUsecase {
	return &ReviewUsecase{
		providerRepo: providerRepo,
		templateRepo: templateRepo,
		llmFactory:   llmFactory,
		pubsubClient: pubsubClient,
	}
}

func (u *ReviewUsecase) EnqueueReviewDiff(
	ctx context.Context,
	req reviewucm.ReviewDiffRequest,
) (*reviewucm.EnqueueReviewResponse, errors.IError) {
	logger := log.WithContext(ctx)

	if _, errs := u.loadConnector(ctx, req.ConnectorID); errs != nil {
		return nil, errs
	}

	jobID := str.RandomString(24)
	if err := u.pubsubClient.Publish(
		ctx,
		constant.PubSubTopicReviewDiff,
		req,
		pubsub.WithKey(jobID),
	); err != nil {
		logger.Errorf("failed to enqueue review job for connector %d: %s", req.ConnectorID, err.Error())
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}

	return &reviewucm.EnqueueReviewResponse{
		JobID:       jobID,
		ConnectorID: req.ConnectorID,
		Status:      constant.ReviewJobStatusQueued,
	}, nil
}

func (u *ReviewUsecase) ReviewDiff(
	ctx context.Context,
	req reviewucm.ReviewDiffRequest,
) (*reviewucm.ReviewDiffResponse, errors.IError) {
	logger := log.WithContext(ctx)

	provider, errs := u.loadConnector(ctx, req.ConnectorID)
	if errs != nil {
		return nil, errs
	}

	service, errs := u.llmFactory.ForProvider(provider)
	if errs != nil {
		logger.Errorf("failed to build llm service for connector %d: %s", req.ConnectorID, errs.Error())
		return nil, errs
	}

	systemPrompt, userPrompt := u.resolvePrompts(ctx, req)
	completionReq := llmsm.CompletionRequest{
		System: systemPrompt,
		Messages: []llmsm.Message{
			{Role: "user", Content: userPrompt},
		},
	}

	result, errs := service.Complete(ctx, completionReq)
	if errs != nil {
		logger.Errorf("llm completion failed for connector %d: %s", req.ConnectorID, errs.Error())
		return nil, errs
	}

	comments, errs := parseReviewComments(ctx, result.Content, req.FilePath)
	if errs != nil {
		return nil, errs
	}

	return &reviewucm.ReviewDiffResponse{
		ConnectorID: req.ConnectorID,
		Model:       result.Model,
		Comments:    comments,
		Usage: reviewucm.TokenUsage{
			PromptTokens:     result.Usage.PromptTokens,
			CompletionTokens: result.Usage.CompletionTokens,
			TotalTokens:      result.Usage.TotalTokens,
		},
		EstimatedUsage: estimateUsage(systemPrompt, userPrompt, result.Content),
	}, nil
}

func (u *ReviewUsecase) loadConnector(
	ctx context.Context,
	id int64,
) (*providerrpm.Provider, errors.IError) {
	logger := log.WithContext(ctx)
	provider, err := u.providerRepo.First(ctx, providerrpm.FindByPayload{
		ID:       null.IntFrom(id),
		Category: null.StringFrom(string(constant.ProviderCategoryAI)),
	})
	if err != nil {
		logger.Errorf("ai connector %d not found: %s", id, err.Error())
		return nil, errors.New(fiber.StatusNotFound, errors.ErrConnectorNotFound)
	}
	return provider, nil
}

func (u *ReviewUsecase) resolvePrompts(
	ctx context.Context,
	req reviewucm.ReviewDiffRequest,
) (system string, user string) {
	logger := log.WithContext(ctx)

	system = constant.ReviewDefaultSystemPrompt
	userHeader := constant.ReviewDefaultUserPromptHeader

	if req.PromptTemplate.Valid && req.PromptTemplate.String != "" {
		tpl, err := u.templateRepo.First(ctx, aiprompttemplaterpm.FindByPayload{
			Name: null.StringFrom(req.PromptTemplate.String),
		})
		if err != nil {
			logger.Errorf("prompt template %q not found, falling back to default: %s", req.PromptTemplate.String, err.Error())
		} else {
			if tpl.SystemPrompt != "" {
				system = tpl.SystemPrompt
			}
			if tpl.UserPrompt != "" {
				userHeader = tpl.UserPrompt
			}
		}
	}

	var b strings.Builder
	b.WriteString(userHeader)
	if req.FilePath.Valid && req.FilePath.String != "" {
		b.WriteString("\n\nFile: ")
		b.WriteString(req.FilePath.String)
	}
	b.WriteString("\n\nDiff:\n")
	b.WriteString(req.Diff)

	return system, b.String()
}

type rawReviewResponse struct {
	Comments []reviewucm.ReviewComment `json:"comments"`
}

func parseReviewComments(
	ctx context.Context,
	content string,
	filePath null.String,
) ([]reviewucm.ReviewComment, errors.IError) {
	logger := log.WithContext(ctx)

	jsonText := extractJSONObject(content)
	if jsonText == "" {
		logger.Errorf("llm review response did not contain json: %s", content)
		return nil, errors.New(fiber.StatusBadGateway, errors.ErrReviewParseFailed)
	}

	var parsed rawReviewResponse
	if err := json.Unmarshal([]byte(jsonText), &parsed); err != nil {
		logger.Errorf("failed to unmarshal llm review response: %s", err.Error())
		return nil, errors.New(fiber.StatusBadGateway, errors.ErrReviewParseFailed)
	}

	comments := make([]reviewucm.ReviewComment, 0, len(parsed.Comments))
	for _, c := range parsed.Comments {
		if c.FilePath == "" && filePath.Valid {
			c.FilePath = filePath.String
		}
		if c.Severity == "" {
			c.Severity = constant.ReviewSeverityInfo
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// extractJSONObject returns the substring spanning the first '{' to the last '}'
// so that JSON embedded in surrounding prose (e.g. markdown fences) is recovered.
func extractJSONObject(content string) string {
	start := strings.IndexByte(content, '{')
	end := strings.LastIndexByte(content, '}')
	if start == -1 || end == -1 || end < start {
		return ""
	}
	return content[start : end+1]
}

func estimateUsage(system, user, completion string) reviewucm.TokenUsage {
	promptTokens := estimateTokens(system) + estimateTokens(user)
	completionTokens := estimateTokens(completion)
	return reviewucm.TokenUsage{
		PromptTokens:     promptTokens,
		CompletionTokens: completionTokens,
		TotalTokens:      promptTokens + completionTokens,
	}
}

func estimateTokens(text string) int {
	if text == "" {
		return 0
	}
	return (len(text) + constant.LLMCharsPerToken - 1) / constant.LLMCharsPerToken
}

package implementation

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
)

type OpenAIService struct {
	http         *client.Client
	apiKey       string
	defaultModel string
}

func NewOpenAIService(baseURL, apiKey, defaultModel string) llm.ILLMService {
	if baseURL == "" {
		baseURL = constant.LLMOpenAIDefaultBaseURL
	}
	if defaultModel == "" {
		defaultModel = constant.LLMOpenAIDefaultModel
	}
	return &OpenAIService{
		http:         newHTTPClient(baseURL),
		apiKey:       apiKey,
		defaultModel: defaultModel,
	}
}

func (s *OpenAIService) Complete(
	ctx context.Context,
	req llmsm.CompletionRequest,
) (result *llmsm.CompletionResult, errs errors.IError) {
	body := s.buildRequest(req, false)

	var out llmsm.OpenAIChatResponse
	call := func() (*client.Response, error) {
		return s.http.R().
			SetContext(ctx).
			SetTimeout(constant.LLMRequestTimeout).
			SetHeader("Authorization", "Bearer "+s.apiKey).
			SetHeader("Content-Type", "application/json").
			SetJSON(body).
			Post("/chat/completions")
	}

	if errs = doJSONWithRetry(ctx, call, &out); errs != nil {
		return nil, errs
	}

	if len(out.Choices) == 0 {
		return nil, errors.New(fiber.StatusBadGateway, errors.ErrLLMEmptyResponse)
	}

	return &llmsm.CompletionResult{
		Content:      out.Choices[0].Message.Content,
		Model:        firstNonEmptyStr(out.Model, body.Model),
		FinishReason: out.Choices[0].FinishReason,
		Usage: llmsm.TokenUsage{
			PromptTokens:     out.Usage.PromptTokens,
			CompletionTokens: out.Usage.CompletionTokens,
			TotalTokens:      out.Usage.TotalTokens,
		},
	}, nil
}

func (s *OpenAIService) StreamComplete(
	ctx context.Context,
	req llmsm.CompletionRequest,
	onChunk llm.StreamHandler,
) (result *llmsm.CompletionResult, errs errors.IError) {
	result, errs = s.Complete(ctx, req)
	if errs != nil {
		return nil, errs
	}

	if errs = emitStream(onChunk, result); errs != nil {
		return nil, errs
	}
	return result, nil
}

func (s *OpenAIService) ListModels(ctx context.Context) (models []string, errs errors.IError) {
	var out llmsm.OpenAIModelsResponse
	call := func() (*client.Response, error) {
		return s.http.R().
			SetContext(ctx).
			SetTimeout(constant.LLMRequestTimeout).
			SetHeader("Authorization", "Bearer "+s.apiKey).
			Get("/models")
	}

	if ierr := doJSONWithRetry(ctx, call, &out); ierr != nil {
		return nil, ierr
	}

	models = make([]string, 0, len(out.Data))
	for _, m := range out.Data {
		if m.ID != "" {
			models = append(models, m.ID)
		}
	}

	if len(models) == 0 {
		return nil, errors.New(fiber.StatusBadGateway, errors.ErrLLMNoModelsAvailable)
	}

	return models, nil
}

func (s *OpenAIService) buildRequest(
	req llmsm.CompletionRequest,
	stream bool,
) llmsm.OpenAIChatRequest {
	messages := make([]llmsm.OpenAIChatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		messages = append(messages, llmsm.OpenAIChatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		messages = append(messages, llmsm.OpenAIChatMessage(m))
	}

	return llmsm.OpenAIChatRequest{
		Model:       req.ResolvedModel(s.defaultModel),
		Messages:    messages,
		MaxTokens:   req.ResolvedMaxTokens(),
		Temperature: req.ResolvedTemperature(),
		Stream:      stream,
	}
}

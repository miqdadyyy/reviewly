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

type AnthropicService struct {
	http         *client.Client
	apiKey       string
	defaultModel string
}

func NewAnthropicService(baseURL, apiKey, defaultModel string) llm.ILLMService {
	if baseURL == "" {
		baseURL = constant.LLMAnthropicDefaultBaseURL
	}
	if defaultModel == "" {
		defaultModel = constant.LLMAnthropicDefaultModel
	}
	return &AnthropicService{
		http:         newHTTPClient(baseURL),
		apiKey:       apiKey,
		defaultModel: defaultModel,
	}
}

func (s *AnthropicService) Complete(
	ctx context.Context,
	req llmsm.CompletionRequest,
) (result *llmsm.CompletionResult, errs errors.IError) {
	body := s.buildRequest(req, false)

	var out llmsm.AnthropicResponse
	call := func() (*client.Response, error) {
		return s.http.R().
			SetContext(ctx).
			SetTimeout(constant.LLMRequestTimeout).
			SetHeader("x-api-key", s.apiKey).
			SetHeader("anthropic-version", constant.LLMAnthropicVersion).
			SetHeader("Content-Type", "application/json").
			SetJSON(body).
			Post("/messages")
	}

	if errs = doJSONWithRetry(ctx, call, &out); errs != nil {
		return nil, errs
	}

	content := firstAnthropicText(out.Content)
	if content == "" {
		return nil, errors.New(fiber.StatusBadGateway, errors.ErrLLMEmptyResponse)
	}

	return &llmsm.CompletionResult{
		Content:      content,
		Model:        firstNonEmptyStr(out.Model, body.Model),
		FinishReason: out.StopReason,
		Usage: llmsm.TokenUsage{
			PromptTokens:     out.Usage.InputTokens,
			CompletionTokens: out.Usage.OutputTokens,
			TotalTokens:      out.Usage.InputTokens + out.Usage.OutputTokens,
		},
	}, nil
}

func (s *AnthropicService) StreamComplete(
	ctx context.Context,
	req llmsm.CompletionRequest,
	onChunk llm.StreamHandler,
) (result *llmsm.CompletionResult, errs errors.IError) {
	result, errs = s.Complete(ctx, req)
	if errs != nil {
		return nil, errs
	}

	if errs := emitStream(onChunk, result); errs != nil {
		return nil, errs
	}
	return result, nil
}

func (s *AnthropicService) ListModels(ctx context.Context) (models []string, errs errors.IError) {
	var out llmsm.AnthropicModelsResponse
	call := func() (*client.Response, error) {
		return s.http.R().
			SetContext(ctx).
			SetTimeout(constant.LLMRequestTimeout).
			SetHeader("x-api-key", s.apiKey).
			SetHeader("anthropic-version", constant.LLMAnthropicVersion).
			Get("/models")
	}

	if errs = doJSONWithRetry(ctx, call, &out); errs != nil {
		return nil, errs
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

func (s *AnthropicService) buildRequest(
	req llmsm.CompletionRequest,
	stream bool,
) llmsm.AnthropicRequest {
	messages := make([]llmsm.AnthropicReqMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		messages = append(messages, llmsm.AnthropicReqMessage(m))
	}

	return llmsm.AnthropicRequest{
		Model:       req.ResolvedModel(s.defaultModel),
		System:      req.System,
		Messages:    messages,
		MaxTokens:   req.ResolvedMaxTokens(),
		Temperature: req.ResolvedTemperature(),
		Stream:      stream,
	}
}

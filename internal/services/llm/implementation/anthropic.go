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

type anthropicRequest struct {
	Model       string                `json:"model"`
	System      string                `json:"system,omitempty"`
	Messages    []anthropicReqMessage `json:"messages"`
	MaxTokens   int                   `json:"max_tokens"`
	Temperature float64               `json:"temperature,omitempty"`
	Stream      bool                  `json:"stream,omitempty"`
}

type anthropicReqMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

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
) (*llmsm.CompletionResult, errors.IError) {
	body := s.buildRequest(req, false)

	var out anthropicResponse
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

	if ierr := doJSONWithRetry(ctx, call, &out); ierr != nil {
		return nil, ierr
	}

	content := firstTextBlock(out.Content)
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
) (*llmsm.CompletionResult, errors.IError) {
	result, ierr := s.Complete(ctx, req)
	if ierr != nil {
		return nil, ierr
	}

	if onChunk != nil {
		if err := onChunk(llmsm.StreamChunk{Content: result.Content, Done: false}); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		if err := onChunk(llmsm.StreamChunk{Done: true, Usage: &result.Usage}); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
	}
	return result, nil
}

func (s *AnthropicService) buildRequest(req llmsm.CompletionRequest, stream bool) anthropicRequest {
	messages := make([]anthropicReqMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		messages = append(messages, anthropicReqMessage{Role: m.Role, Content: m.Content})
	}

	return anthropicRequest{
		Model:       req.ResolvedModel(s.defaultModel),
		System:      req.System,
		Messages:    messages,
		MaxTokens:   req.ResolvedMaxTokens(),
		Temperature: req.ResolvedTemperature(),
		Stream:      stream,
	}
}

func firstTextBlock(blocks []struct {
	Type string `json:"type"`
	Text string `json:"text"`
}) string {
	for _, b := range blocks {
		if b.Text != "" {
			return b.Text
		}
	}
	return ""
}

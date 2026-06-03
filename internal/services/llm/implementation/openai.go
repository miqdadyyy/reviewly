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

type openAIChatRequest struct {
	Model       string              `json:"model"`
	Messages    []openAIChatMessage `json:"messages"`
	MaxTokens   int                 `json:"max_tokens,omitempty"`
	Temperature float64             `json:"temperature,omitempty"`
	Stream      bool                `json:"stream,omitempty"`
}

type openAIChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIChatResponse struct {
	Model   string `json:"model"`
	Choices []struct {
		Message      openAIChatMessage `json:"message"`
		FinishReason string            `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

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
) (*llmsm.CompletionResult, errors.IError) {
	body := s.buildRequest(req, false)

	var out openAIChatResponse
	call := func() (*client.Response, error) {
		return s.http.R().
			SetContext(ctx).
			SetTimeout(constant.LLMRequestTimeout).
			SetHeader("Authorization", "Bearer "+s.apiKey).
			SetHeader("Content-Type", "application/json").
			SetJSON(body).
			Post("/chat/completions")
	}

	if ierr := doJSONWithRetry(ctx, call, &out); ierr != nil {
		return nil, ierr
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

func (s *OpenAIService) buildRequest(req llmsm.CompletionRequest, stream bool) openAIChatRequest {
	messages := make([]openAIChatMessage, 0, len(req.Messages)+1)
	if req.System != "" {
		messages = append(messages, openAIChatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		messages = append(messages, openAIChatMessage{Role: m.Role, Content: m.Content})
	}

	return openAIChatRequest{
		Model:       req.ResolvedModel(s.defaultModel),
		Messages:    messages,
		MaxTokens:   req.ResolvedMaxTokens(),
		Temperature: req.ResolvedTemperature(),
		Stream:      stream,
	}
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

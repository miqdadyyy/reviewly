package models

import "github.com/miqdadyyy/reviewly/internal/constant"

type (
	Message struct {
		Role    string
		Content string
	}

	CompletionRequest struct {
		System      string
		Messages    []Message
		Model       string
		MaxTokens   int
		Temperature float64
	}

	TokenUsage struct {
		PromptTokens     int
		CompletionTokens int
		TotalTokens      int
	}

	CompletionResult struct {
		Content      string
		Model        string
		FinishReason string
		Usage        TokenUsage
	}

	StreamChunk struct {
		Content string
		Done    bool
		Usage   *TokenUsage
	}
)

func (r CompletionRequest) ResolvedModel(fallback string) string {
	if r.Model != "" {
		return r.Model
	}
	return fallback
}

func (r CompletionRequest) ResolvedMaxTokens() int {
	if r.MaxTokens > 0 {
		return r.MaxTokens
	}
	return constant.LLMDefaultMaxTokens
}

func (r CompletionRequest) ResolvedTemperature() float64 {
	if r.Temperature > 0 {
		return r.Temperature
	}
	return constant.LLMDefaultTemperature
}

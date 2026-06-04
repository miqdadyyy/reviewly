package constant

import "time"

const (
	LLMRequestTimeout = 120 * time.Second

	LLMDefaultMaxRetries  = 3
	LLMDefaultBaseBackoff = 500 * time.Millisecond
	LLMDefaultMaxBackoff  = 8 * time.Second

	LLMOpenAIDefaultBaseURL    = "https://api.openai.com/v1"
	LLMOpenAIDefaultModel      = "gpt-4o-mini"
	LLMAnthropicDefaultBaseURL = "https://api.anthropic.com/v1"
	LLMAnthropicDefaultModel   = "claude-3-5-sonnet-latest"
	LLMAnthropicVersion        = "2023-06-01"

	LLMDefaultMaxTokens   = 4096
	LLMDefaultTemperature = 0.2

	// LLMCharsPerToken is a coarse heuristic (~4 chars/token) used for token
	// and cost estimation when an exact tokenizer is unavailable.
	LLMCharsPerToken = 4
)

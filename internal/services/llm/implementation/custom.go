package implementation

import (
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
)

func NewCustomService(baseURL, apiKey, defaultModel string) llm.ILLMService {
	return NewOpenAIService(baseURL, apiKey, defaultModel)
}

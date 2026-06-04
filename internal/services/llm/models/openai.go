package models

type (
	OpenAIChatMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	OpenAIChatRequest struct {
		Model       string              `json:"model"`
		Messages    []OpenAIChatMessage `json:"messages"`
		MaxTokens   int                 `json:"max_tokens,omitempty"`
		Temperature float64             `json:"temperature,omitempty"`
		Stream      bool                `json:"stream,omitempty"`
	}

	OpenAIChatChoice struct {
		Message      OpenAIChatMessage `json:"message"`
		FinishReason string            `json:"finish_reason"`
	}

	OpenAIUsage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	}

	OpenAIChatResponse struct {
		Model   string             `json:"model"`
		Choices []OpenAIChatChoice `json:"choices"`
		Usage   OpenAIUsage        `json:"usage"`
	}

	OpenAIModel struct {
		ID string `json:"id"`
	}

	OpenAIModelsResponse struct {
		Data []OpenAIModel `json:"data"`
	}
)

package models

type (
	AnthropicReqMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}

	AnthropicRequest struct {
		Model       string                `json:"model"`
		System      string                `json:"system,omitempty"`
		Messages    []AnthropicReqMessage `json:"messages"`
		MaxTokens   int                   `json:"max_tokens"`
		Temperature float64               `json:"temperature,omitempty"`
		Stream      bool                  `json:"stream,omitempty"`
	}

	AnthropicContentBlock struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}

	AnthropicUsage struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	}

	AnthropicResponse struct {
		Model      string                  `json:"model"`
		StopReason string                  `json:"stop_reason"`
		Content    []AnthropicContentBlock `json:"content"`
		Usage      AnthropicUsage          `json:"usage"`
	}

	AnthropicModel struct {
		ID string `json:"id"`
	}

	AnthropicModelsResponse struct {
		Data []AnthropicModel `json:"data"`
	}
)

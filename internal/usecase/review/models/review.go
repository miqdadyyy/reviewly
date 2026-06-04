package models

import "gopkg.in/guregu/null.v4"

type (
	ReviewDiffRequest struct {
		ConnectorID    int64       `json:"connector_id" validate:"required"`
		PromptTemplate null.String `json:"prompt_template"`
		FilePath       null.String `json:"file_path"`
		Diff           string      `json:"diff" validate:"required"`
	}

	ReviewComment struct {
		FilePath   string `json:"file_path"`
		Line       int    `json:"line"`
		Severity   string `json:"severity"`
		Title      string `json:"title"`
		Body       string `json:"body"`
		Suggestion string `json:"suggestion,omitempty"`
	}

	TokenUsage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	}

	ReviewDiffResponse struct {
		ConnectorID    int64           `json:"connector_id"`
		Model          string          `json:"model"`
		Comments       []ReviewComment `json:"comments"`
		Usage          TokenUsage      `json:"usage"`
		EstimatedUsage TokenUsage      `json:"estimated_usage"`
	}

	EnqueueReviewResponse struct {
		JobID       string `json:"job_id"`
		ConnectorID int64  `json:"connector_id"`
		Status      string `json:"status"`
	}
)

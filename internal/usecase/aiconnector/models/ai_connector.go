package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
)

type (
	CreateConnectorRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required,oneof=openai anthropic custom"`
		Name         null.String           `json:"name"`
		APIKey       string                `json:"api_key" validate:"required"`
		Model        string                `json:"model" validate:"required"`
		BaseURL      null.String           `json:"base_url"`
	}

	UpdateConnectorRequest struct {
		Name    null.String `json:"name"`
		APIKey  null.String `json:"api_key"`
		Model   null.String `json:"model"`
		BaseURL null.String `json:"base_url"`
	}

	ConnectorResponse struct {
		ID           int64      `json:"id"`
		ProviderType string     `json:"provider_type"`
		Name         string     `json:"name"`
		Model        string     `json:"model"`
		BaseURL      string     `json:"base_url"`
		APIKey       string     `json:"api_key" mask:"end=4"`
		CreatedAt    *time.Time `json:"created_at"`
		UpdatedAt    *time.Time `json:"updated_at"`
	}

	CreateConnectorResponse struct {
		ID           int64  `json:"id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
		Model        string `json:"model"`
	}

	TestConnectorRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required,oneof=openai anthropic custom"`
		APIKey       string                `json:"api_key" validate:"required"`
		BaseURL      null.String           `json:"base_url"`
	}

	TestConnectorResponse struct {
		Models []string `json:"models"`
	}
)

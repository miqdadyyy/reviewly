package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
)

type (
	CreateLLMProviderRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required,oneof=openai anthropic custom"`
		Name         null.String           `json:"name"`
		APIKey       string                `json:"api_key"       validate:"required"`
		Model        string                `json:"model"         validate:"required"`
		BaseURL      null.String           `json:"base_url"`
		IsDefault    null.Bool             `json:"is_default"`
	}

	CreateLLMProviderResponse struct {
		ID           int64  `json:"id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
		Model        string `json:"model"`
	}

	GetLLMProviderListResponse struct {
		Items []LLMProviderListItem `json:"items"`
		Total int64                 `json:"total"`
	}

	GetLLMProviderDetailRequest struct {
		ID int64 `json:"id" validate:"required,gte=1"`
	}

	GetLLMProviderDetailResponse struct {
		Provider LLMProviderListItem `json:"provider"`
	}

	UpdateLLMProviderRequest struct {
		ID        int64       `json:"id"         validate:"required,gte=1"`
		Name      null.String `json:"name"`
		APIKey    null.String `json:"api_key"`
		Model     null.String `json:"model"`
		BaseURL   null.String `json:"base_url"`
		IsDefault null.Bool   `json:"is_default"`
	}

	UpdateLLMProviderResponse struct {
		Provider LLMProviderListItem `json:"provider"`
	}

	DeleteLLMProviderRequest struct {
		ID int64 `json:"id" validate:"required,gte=1"`
	}

	LLMProviderListItem struct {
		ID           int64      `json:"id"`
		ProviderType string     `json:"provider_type"`
		Name         string     `json:"name"`
		Model        string     `json:"model"`
		BaseURL      string     `json:"base_url"`
		APIKey       string     `json:"api_key"       mask:"end=4"`
		IsDefault    bool       `json:"is_default"`
		CreatedAt    *time.Time `json:"created_at"`
		UpdatedAt    *time.Time `json:"updated_at"`
	}

	TestLLMProviderRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required,oneof=openai anthropic custom"`
		APIKey       string                `json:"api_key"       validate:"required"`
		BaseURL      null.String           `json:"base_url"`
	}

	TestLLMProviderResponse struct {
		Models []string `json:"models"`
	}
)

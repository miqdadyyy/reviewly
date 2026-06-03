package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

type (
	RegisterProviderRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required"`
		Name         string                `json:"name"`
		ClientID     string                `json:"client_id" validate:"required"`
		ClientSecret string                `json:"client_secret" validate:"required"`
		RedirectURL  string                `json:"redirect_url" validate:"required"`
		Scopes       []string              `json:"scopes"`
		BaseURL      string                `json:"base_url"`
	}

	RegisterProviderResponse struct {
		ProviderID   int64  `json:"provider_id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
	}

	ConnectResponse struct {
		AuthorizeURL string `json:"authorize_url"`
		State        string `json:"state"`
	}

	CallbackRequest struct {
		Code  string `json:"code"`
		State string `json:"state"`
		Error string `json:"error"`
	}

	CallbackResponse struct {
		ProviderID  int64  `json:"provider_id"`
		RepoCount   int    `json:"repo_count"`
		RedirectURL string `json:"redirect_url"`
	}

	RepoResponse struct {
		ID            int64      `json:"id"`
		ProviderID    int64      `json:"provider_id"`
		ProviderType  string     `json:"provider_type"`
		ProviderName  string     `json:"provider_name"`
		ExternalID    string     `json:"external_id"`
		Name          string     `json:"name"`
		FullName      string     `json:"full_name"`
		Owner         string     `json:"owner"`
		DefaultBranch string     `json:"default_branch"`
		Language      string     `json:"language"`
		Private       bool       `json:"private"`
		HTMLURL       string     `json:"html_url"`
		LastSyncedAt  *time.Time `json:"last_synced_at"`
	}
)

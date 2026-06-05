package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
)

type (
	RegisterGitProviderRequest struct {
		ProviderType constant.ProviderType `json:"provider_type" validate:"required"`
		Name         null.String           `json:"name"`
		ClientID     string                `json:"client_id"     validate:"required"`
		ClientSecret string                `json:"client_secret" validate:"required"`
		RedirectURL  string                `json:"redirect_url"  validate:"required"`
		Scopes       []string              `json:"scopes"`
		BaseURL      null.String           `json:"base_url"`
	}

	RegisterGitProviderResponse struct {
		ProviderID   int64  `json:"provider_id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
	}

	ConnectResponse struct {
		AuthorizeURL string `json:"authorize_url"`
		State        string `json:"state"`
	}

	GithubAppManifestRequest struct {
		Organization     bool        `json:"organization"`
		OrganizationName null.String `json:"organization_name"`
	}

	GithubAppManifestResponse struct {
		ActionURL string `json:"action_url"`
		Manifest  string `json:"manifest"`
		State     string `json:"state"`
	}

	GithubAppInstallURLResponse struct {
		InstallURL string `json:"install_url"`
	}

	CallbackRequest struct {
		Code  string      `json:"code"  validate:"required"`
		State string      `json:"state" validate:"required"`
		Error null.String `json:"error"`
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
		Status        int        `json:"status"`
		HTMLURL       string     `json:"html_url"`
		LastSyncedAt  *time.Time `json:"last_synced_at"`
	}

	UpdateRepoStatusRequest struct {
		Status int `json:"status" validate:"oneof=0 200"`
	}
)

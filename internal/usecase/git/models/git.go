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
		BaseURL      null.String           `json:"base_url"`
	}

	RegisterGitProviderResponse struct {
		ProviderID   int64  `json:"provider_id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
	}

	ConnectGitProviderRequest struct {
		ID int64 `json:"id"`
	}

	ConnectGitProviderResponse struct {
		AuthorizeURL string `json:"authorize_url"`
		State        string `json:"state"`
	}

	ProcessGitCallbackRequest struct {
		Code  string      `json:"code"  validate:"required"`
		State string      `json:"state" validate:"required"`
		Error null.String `json:"error"`
	}

	ProcessGitCallbackResponse struct {
		ProviderID  int64  `json:"provider_id"`
		RepoCount   int    `json:"repo_count"`
		RedirectURL string `json:"redirect_url"`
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

	ProcessGithubAppSetupRequest struct {
		Code  string `json:"code"  validate:"required"`
		State string `json:"state" validate:"required"`
	}

	ProcessGithubAppSetupResponse struct {
		RedirectURL string `json:"redirect_url"`
	}

	GetGithubAppInstallURLRequest struct {
		ProviderID int64 `json:"provider_id" validate:"required"`
	}

	GetGithubAppInstallURLResponse struct {
		InstallationURL string `json:"installation_url"`
	}

	ProcessGithubAppInstallRequest struct {
		InstallationID string `json:"installation_id" validate:"required"`
		SetupAction    string `json:"setup_action"    validate:"required,oneof=install update"`
		State          string `json:"state"           validate:"required"`
	}

	ProcessGithubAppInstallResponse struct {
		RedirectURL string `json:"redirect_url"`
	}

	ListGitRepositoriesResponse struct {
		Repositories       []RepositoryListItem `json:"repositories"`
		DefaultAIConnector *AIConnectorListItem `json:"default_ai_connector"`
	}

	UpdateGitRepositoryStatusRequest struct {
		ID     int64 `json:"id"`
		Status int   `json:"status" validate:"required"`
	}

	UpdateGitRepositoryAIConnectorRequest struct {
		ID            int64    `json:"id"`
		AIConnectorID null.Int `json:"ai_connector_id"`
	}

	DisconnectGitRepositoryRequest struct {
		ID int64 `json:"id"`
	}

	RepositoryListItem struct {
		ID            int64       `json:"id"`
		ProviderID    int64       `json:"provider_id"`
		ProviderType  string      `json:"provider_type"`
		ProviderName  string      `json:"provider_name"`
		AIConnectorID *int64      `json:"ai_connector_id"`
		AIConnector   null.String `json:"ai_connector_name"`
		ExternalID    string      `json:"external_id"`
		Name          string      `json:"name"`
		FullName      string      `json:"full_name"`
		Owner         string      `json:"owner"`
		DefaultBranch string      `json:"default_branch"`
		Language      string      `json:"language"`
		Private       bool        `json:"private"`
		Status        int         `json:"status"`
		HTMLURL       string      `json:"html_url"`
		LastSyncedAt  *time.Time  `json:"last_synced_at"`
	}

	AIConnectorListItem struct {
		ID           int64  `json:"id"`
		ProviderType string `json:"provider_type"`
		Name         string `json:"name"`
	}

	ProcessIncomingWebhookRequest struct {
		Provider string            `json:"provider" validate:"required,oneof=github gitlab bitbucket"`
		Content  []byte            `json:"content"`
		Headers  map[string]string `json:"headers"`
	}

	ProcessIncomingWebhookResponse struct{}
)

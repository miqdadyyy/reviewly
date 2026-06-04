package models

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"gopkg.in/guregu/null.v4"
)

type (
	OAuthTokens struct {
		AccessToken  string     `json:"access_token"`
		RefreshToken string     `json:"refresh_token,omitempty"`
		TokenType    string     `json:"token_type,omitempty"`
		ExpiresAt    *time.Time `json:"expires_at,omitempty"`
		Scope        string     `json:"scope,omitempty"`
	}

	OAuthApp struct {
		ClientID     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		RedirectURL  string   `json:"redirect_url"`
		Scopes       []string `json:"scopes,omitempty"`
	}

	Provider struct {
		ID            int64                                      `gorm:"primaryKey;autoIncrement"   json:"id"`
		Category      constant.ProviderCategory                  `gorm:"type:varchar(32);not null"  json:"category"`
		Type          constant.ProviderType                      `gorm:"type:varchar(32);not null"  json:"type"`
		Name          string                                     `gorm:"type:varchar(255);not null" json:"name"`
		EncryptionKey string                                     `gorm:"type:varchar(255)"          json:"encryption_key"`
		Metadata      repository.EncryptedField[json.RawMessage] `gorm:"type:text;not null"         json:"metadata"`
		CreatedAt     *time.Time                                 `gorm:"autoCreateTime"             json:"created_at"`
		UpdatedAt     *time.Time                                 `gorm:"autoUpdateTime"             json:"updated_at"`
	}

	ProviderGithubMetadata struct {
		AuthMode constant.ProviderAuthMode `json:"auth_mode,omitempty"`

		AppID          string `json:"app_id,omitempty"`
		AppSlug        string `json:"app_slug,omitempty"`
		AppHTMLURL     string `json:"app_html_url,omitempty"`
		PrivateKey     string `json:"private_key,omitempty"`
		InstallationID string `json:"installation_id,omitempty"`
		WebhookSecret  string `json:"webhook_secret,omitempty"`

		OAuthApp     *OAuthApp    `json:"oauth_app,omitempty"`
		OAuth        *OAuthTokens `json:"oauth,omitempty"`
		AccountLogin string       `json:"account_login,omitempty"`

		Repositories []GithubRepository `json:"repositories,omitempty"`
	}

	GithubRepository struct {
		Owner string `json:"owner"`
		Repo  string `json:"repo"`
	}

	ProviderGitlabMetadata struct {
		AuthMode constant.ProviderAuthMode `json:"auth_mode,omitempty"`

		Token   string `json:"token,omitempty"`
		BaseURL string `json:"base_url,omitempty"`

		OAuthApp     *OAuthApp    `json:"oauth_app,omitempty"`
		OAuth        *OAuthTokens `json:"oauth,omitempty"`
		AccountLogin string       `json:"account_login,omitempty"`

		WebhookSecret null.String `json:"webhook_secret"`

		Projects []GitlabProject `json:"projects,omitempty"`
	}

	GitlabProject struct {
		ProjectID string `json:"project_id"`
	}

	ProviderBitbucketMetadata struct {
		AuthMode constant.ProviderAuthMode `json:"auth_mode,omitempty"`

		Token     string `json:"token,omitempty"`
		Workspace string `json:"workspace,omitempty"`

		OAuthApp     *OAuthApp    `json:"oauth_app,omitempty"`
		OAuth        *OAuthTokens `json:"oauth,omitempty"`
		AccountLogin string       `json:"account_login,omitempty"`

		WebhookSecret null.String `json:"webhook_secret"`

		Repositories []BitbucketRepository `json:"repositories,omitempty"`
	}

	BitbucketRepository struct {
		Repo string `json:"repo"`
	}

	ProviderClickupMetadata struct {
		Token         string      `json:"token"`
		WebhookSecret null.String `json:"webhook_secret"`

		ListID   null.String `json:"list_id"`
		SpaceID  null.String `json:"space_id"`
		FolderID null.String `json:"folder_id"`
	}

	ProviderJiraMetadata struct {
		// Email is the username in Jira Basic auth: base64(email:api_token).
		Email    string `json:"email"`
		ApiToken string `json:"api_token"`
		BaseURL  string `json:"base_url"`

		ProjectKey       null.String `json:"project_key"`
		WebhookSecret    null.String `json:"webhook_secret"`
		WebhookJQLFilter null.String `json:"webhook_jql_filter"`
	}

	ProviderLinearMetadata struct {
		ApiKey        string      `json:"api_key"`
		WebhookSecret null.String `json:"webhook_secret"`

		TeamID null.String `json:"team_id"`
	}

	ProviderAIMetadata struct {
		AuthMode constant.ProviderAuthMode `json:"auth_mode,omitempty"`

		APIKey   string `json:"api_key"`
		BaseURL  string `json:"base_url,omitempty"`
		Model    string `json:"model"`
		Endpoint string `json:"endpoint,omitempty"`
	}

	FindByPayload struct {
		ID       null.Int
		Category null.String
		Type     null.String
		Search   null.String
		Limit    int
		Page     int
	}
)

func (p *Provider) GetMetadata(dst any) error {
	if len(p.Metadata.Data) == 0 {
		return errors.ErrProviderMetadataIsEmpty
	}
	return json.Unmarshal(p.Metadata.Data, dst)
}

func (p *Provider) SetMetadata(src any) error {
	want, err := metadataTypeFor(p.Type)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%T", src) != fmt.Sprintf("%T", want) &&
		fmt.Sprintf("%T", src) != fmt.Sprintf("%T", &want) {
		return fmt.Errorf("metadata type mismatch: provider %q expects %T, got %T", p.Type, want, src)
	}

	raw, err := json.Marshal(src)
	if err != nil {
		return fmt.Errorf("marshal provider metadata: %w", err)
	}
	p.Metadata.Data = raw

	return nil
}

// IsExpired reports whether the OAuth access token has passed its expiry.
// A nil ExpiresAt is treated as a non-expiring token.
func (t *OAuthTokens) IsExpired() bool {
	if t == nil || t.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*t.ExpiresAt)
}

// SetOAuthTokens replaces only the OAuth sub-field of the type-specific metadata,
// preserving every other field. This narrow write avoids clobbering unrelated
// metadata (e.g. repository lists) when a token refresh races other updates.
func (p *Provider) SetOAuthTokens(tokens OAuthTokens) error {
	switch p.Type {
	case constant.ProviderTypeGitHub:
		var meta ProviderGithubMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return err
		}
		meta.OAuth = &tokens
		return p.SetMetadata(meta)
	case constant.ProviderTypeGitLab:
		var meta ProviderGitlabMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return err
		}
		meta.OAuth = &tokens
		return p.SetMetadata(meta)
	case constant.ProviderTypeBitbucket:
		var meta ProviderBitbucketMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return err
		}
		meta.OAuth = &tokens
		return p.SetMetadata(meta)
	default:
		return fmt.Errorf("provider type %q does not support oauth tokens", p.Type)
	}
}

// GetOAuthApp returns the OAuth client credentials and the provider base URL
// (empty for providers without a configurable base URL) for the type-specific
// metadata. The base URL is currently only meaningful for GitLab.
func (p *Provider) GetOAuthApp() (app *OAuthApp, baseURL string, err error) {
	switch p.Type {
	case constant.ProviderTypeGitHub:
		var meta ProviderGithubMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return nil, "", err
		}
		return meta.OAuthApp, "", nil
	case constant.ProviderTypeGitLab:
		var meta ProviderGitlabMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return nil, "", err
		}
		return meta.OAuthApp, meta.BaseURL, nil
	case constant.ProviderTypeBitbucket:
		var meta ProviderBitbucketMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return nil, "", err
		}
		return meta.OAuthApp, "", nil
	default:
		return nil, "", fmt.Errorf("provider type %q does not support oauth", p.Type)
	}
}

func (p *Provider) AIMetadata() (*ProviderAIMetadata, error) {
	switch p.Type {
	case constant.ProviderTypeOpenAI, constant.ProviderTypeAnthropic, constant.ProviderTypeCustom:
		var meta ProviderAIMetadata
		if err := p.GetMetadata(&meta); err != nil {
			return nil, err
		}
		return &meta, nil
	default:
		return nil, fmt.Errorf("provider type %q is not an ai provider", p.Type)
	}
}

func metadataTypeFor(t constant.ProviderType) (any, error) {
	switch t {
	case constant.ProviderTypeGitHub:
		return ProviderGithubMetadata{}, nil
	case constant.ProviderTypeGitLab:
		return ProviderGitlabMetadata{}, nil
	case constant.ProviderTypeBitbucket:
		return ProviderBitbucketMetadata{}, nil
	case constant.ProviderTypeClickUp:
		return ProviderClickupMetadata{}, nil
	case constant.ProviderTypeJira:
		return ProviderJiraMetadata{}, nil
	case constant.ProviderTypeLinear:
		return ProviderLinearMetadata{}, nil
	case constant.ProviderTypeOpenAI, constant.ProviderTypeAnthropic, constant.ProviderTypeCustom:
		return ProviderAIMetadata{}, nil
	default:
		return nil, fmt.Errorf("unknown provider type: %q", t)
	}
}

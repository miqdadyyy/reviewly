package constant

type ProviderCategory string
type ProviderType string
type ProviderAuthMode string

const (
	ProviderCategoryVCS               ProviderCategory = "vcs"
	ProviderCategoryProjectManagement ProviderCategory = "project_management"
	ProviderCategoryAI                ProviderCategory = "ai"

	ProviderTypeGitHub    ProviderType = "github"
	ProviderTypeGitLab    ProviderType = "gitlab"
	ProviderTypeBitbucket ProviderType = "bitbucket"

	ProviderTypeJira    ProviderType = "jira"
	ProviderTypeLinear  ProviderType = "linear"
	ProviderTypeClickUp ProviderType = "clickup"

	// ProviderTypeOpenAI targets any OpenAI-compatible endpoint (OpenAI,
	// LiteLLM, vLLM, Ollama, Azure OpenAI) via its base URL. ProviderTypeCustom
	// is a user-supplied OpenAI-compatible proxy requiring an explicit base URL.
	ProviderTypeOpenAI    ProviderType = "openai"
	ProviderTypeAnthropic ProviderType = "anthropic"
	ProviderTypeCustom    ProviderType = "custom"

	ProviderAuthModeGithubApp ProviderAuthMode = "github_app"
	ProviderAuthModeOAuth     ProviderAuthMode = "oauth"
	ProviderAuthModePAT       ProviderAuthMode = "pat"
	ProviderAuthModeAPIKey    ProviderAuthMode = "api_key"
)

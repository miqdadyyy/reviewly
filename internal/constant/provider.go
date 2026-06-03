package constant

type ProviderCategory string
type ProviderType string

const (
	ProviderCategoryVCS               ProviderCategory = "vcs"
	ProviderCategoryProjectManagement ProviderCategory = "project_management"

	ProviderTypeGitHub    ProviderType = "github"
	ProviderTypeGitLab    ProviderType = "gitlab"
	ProviderTypeBitbucket ProviderType = "bitbucket"

	ProviderTypeJira    ProviderType = "jira"
	ProviderTypeLinear  ProviderType = "linear"
	ProviderTypeClickUp ProviderType = "clickup"
)

package models

// Repository is the provider-agnostic representation of a repository the
// authenticated account can access. Populated by ListRepos for caching.
type Repository struct {
	ExternalID    string
	Name          string
	FullName      string
	Owner         string
	DefaultBranch string
	Language      string
	Private       bool
	HTMLURL       string
}

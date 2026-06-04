package constant

import "time"

const (
	RepoOAuthStateTTL = 10 * time.Minute

	RepoStatusInactive = 0
	RepoStatusActive   = 200

	RepoStatePurposeOAuth             = "oauth"
	RepoStatePurposeGithubAppManifest = "github_app_manifest"
	RepoStatePurposeGithubAppInstall  = "github_app_install"
)

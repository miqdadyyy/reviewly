package constant

import "time"

const (
	// PRFetcherCharsPerToken is the coarse chars-per-token heuristic used to
	// estimate chunk token sizes. It over-estimates so chunks stay within model
	// context windows.
	PRFetcherCharsPerToken = 4

	PRFetcherDefaultMaxChunkTokens = 4000
	PRFetcherMinChunkTokens        = 256

	PRFetcherCacheTTL       = 5 * time.Minute
	PRFetcherCacheKeyPrefix = "prfetcher:diff"

	// DiffBinaryGitMarker matches git's "Binary files a/x and b/x differ".
	DiffBinaryGitMarker = "Binary files "
	// DiffBinaryGitLabMarker matches git's "GIT binary patch" hunk header.
	DiffBinaryGitLabMarker = "GIT binary patch"
)

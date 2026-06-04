package models

import (
	"github.com/miqdadyyy/reviewly/internal/constant"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"gopkg.in/guregu/null.v4"
)

type (
	// FetchPRDiffRequest identifies the pull request to fetch and how to chunk
	// it. RepoID points at a connected repository; the provider and ownership
	// details are resolved from it. MaxChunkTokens overrides the default chunk
	// budget when set.
	FetchPRDiffRequest struct {
		RepoID         int64    `json:"repo_id" validate:"required"`
		Number         int64    `json:"number" validate:"required"`
		MaxChunkTokens null.Int `json:"max_chunk_tokens"`
		NoCache        bool     `json:"no_cache"`
	}

	// PullRequestMeta is the normalized pull request metadata returned
	// alongside the chunked diff.
	PullRequestMeta struct {
		Number       int64                     `json:"number"`
		Title        string                    `json:"title"`
		Description  string                    `json:"description"`
		State        constant.PullRequestState `json:"state"`
		Author       string                    `json:"author"`
		URL          string                    `json:"url"`
		SourceBranch string                    `json:"source_branch"`
		TargetBranch string                    `json:"target_branch"`
		HeadSHA      string                    `json:"head_sha"`
		BaseSHA      string                    `json:"base_sha"`
	}

	// DiffChunk is an LLM-review-friendly slice of a pull request diff. Each
	// chunk carries a single file's path and a contiguous run of hunks small
	// enough to fit within the configured token budget. Large files are split
	// into multiple chunks sharing the same FilePath; Part/TotalParts express
	// the ordering.
	DiffChunk struct {
		FilePath     string                  `json:"file_path"`
		PreviousPath null.String             `json:"previous_path,omitempty"`
		ChangeType   constant.FileChangeType `json:"change_type"`
		Patch        string                  `json:"patch"`
		Additions    int                     `json:"additions"`
		Deletions    int                     `json:"deletions"`
		Part         int                     `json:"part"`
		TotalParts   int                     `json:"total_parts"`
		EstTokens    int                     `json:"est_tokens"`
	}

	// SkippedFile records a changed file that was intentionally not chunked,
	// e.g. binary files, together with the reason.
	SkippedFile struct {
		FilePath   string                  `json:"file_path"`
		ChangeType constant.FileChangeType `json:"change_type"`
		Reason     string                  `json:"reason"`
	}

	// FetchPRDiffResponse is the full result of fetching and chunking a PR
	// diff: normalized metadata, the ordered chunks, any skipped files, and
	// whether the result was served from cache.
	FetchPRDiffResponse struct {
		RepoID       int64           `json:"repo_id"`
		ProviderType string          `json:"provider_type"`
		PullRequest  PullRequestMeta `json:"pull_request"`
		Chunks       []DiffChunk     `json:"chunks"`
		SkippedFiles []SkippedFile   `json:"skipped_files"`
		FileCount    int             `json:"file_count"`
		ChunkCount   int             `json:"chunk_count"`
		FromCache    bool            `json:"from_cache"`
	}
)

// NewPullRequestMeta maps a provider-agnostic VCS pull request into the
// usecase-level metadata shape.
func NewPullRequestMeta(pr *vcssm.PullRequest) PullRequestMeta {
	return PullRequestMeta{
		Number:       pr.Number,
		Title:        pr.Title,
		Description:  pr.Description,
		State:        pr.State,
		Author:       pr.Author,
		URL:          pr.URL,
		SourceBranch: pr.SourceBranch,
		TargetBranch: pr.TargetBranch,
		HeadSHA:      pr.HeadSHA,
		BaseSHA:      pr.BaseSHA,
	}
}

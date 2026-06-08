package models

import (
	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmsvc "github.com/miqdadyyy/reviewly/internal/services/llm"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
)

type (
	// StartReviewPullRequestPayload carries pre-resolved review context. The
	// upstream usecase is responsible for resolving providers, constructing
	// the git/llm services, and fetching the PR before invoking any method.
	StartReviewPullRequestPayload struct {
		GitProvider *providerrpm.Provider
		LLMProvider *providerrpm.Provider

		PullRequest    *gitsm.PullRequest
		PullRequestRef gitsm.PullRequestRef

		GitService gitsvc.IGitService
		LLMService llmsvc.ILLMService

		RepositoryRule   string
		Severities       []constant.ReviewIssueLevel
		BlockThreshold   constant.ReviewIssueLevel
		IgnoredFileTypes []string
	}

	StartReviewPullRequestResult struct {
		Summary string                  `json:"summary"`
		Items   []ReviewPullRequestItem `json:"items"`
		Usage   llmsm.TokenUsage        `json:"usage"`
	}

	ReviewPullRequestItem struct {
		FilePath  string                    `json:"file_path"`
		Content   string                    `json:"content"`
		LineStart int                       `json:"line_start"`
		LineEnd   int                       `json:"line_end"`
		Level     constant.ReviewIssueLevel `json:"level"`
	}
)

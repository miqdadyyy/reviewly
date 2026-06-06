package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"
)

type (
	ProcessReviewRequest struct {
		ProviderID int64                 `json:"provider_id"`
		Ref        gitsvm.PullRequestRef `json:"ref"`
	}

	ProcessReviewResponse struct {
		ReviewID int64 `json:"review_id"`
	}

	UpdateCheckStatusRequest struct {
		ProviderID     int64                       `json:"provider_id"`
		PullRequestRef gitsvm.PullRequestRef       `json:"ref"`
		CheckRef       gitsvm.CheckRef             `json:"check_ref"`
		Status         constant.GitCheckStatus     `json:"status"`
		Conclusion     constant.GitCheckConclusion `json:"conclusion"`
	}

	UpdateCheckStatusResponse struct{}

	AnalyzeSourceCodeRequest struct {
		ReviewID int64 `json:"review_id"`
	}

	AnalyzeSourceCodeResponse struct {
	}

	PostAnalyzedSourceCodeResultRequest struct {
		ReviewID int64 `json:"review_id"`
	}

	PostAnalyzedSourceCodeResultResponse struct{}

	GetReviewListRequest struct {
		RepositoryID int64  `json:"repository_id"`
		Status       string `json:"status"`
		Limit        int    `json:"limit"`
		Page         int    `json:"page"`
	}

	GetReviewListResponse struct {
		Items []ReviewListItem `json:"items"`
		Total int              `json:"total"`
	}

	GetReviewDetailRequest struct {
		ID int64 `json:"id" validate:"required"`
	}

	GetReviewDetailResponse struct {
		Review ReviewDetail `json:"review"`
	}

	ReviewRepositoryInfo struct {
		ID           int64  `json:"id"`
		ProviderID   int64  `json:"provider_id"`
		ProviderType string `json:"provider_type"`
		ProviderName string `json:"provider_name"`
		Name         string `json:"name"`
		FullName     string `json:"full_name"`
		Owner        string `json:"owner"`
		HTMLURL      string `json:"html_url"`
	}

	ReviewLLMProviderInfo struct {
		ID    int64  `json:"id"`
		Type  string `json:"type"`
		Name  string `json:"name"`
		Model string `json:"model"`
	}

	ReviewPullRequestInfo struct {
		Number       int64      `json:"number"`
		Title        string     `json:"title"`
		State        string     `json:"state"`
		Author       string     `json:"author"`
		URL          string     `json:"url"`
		SourceBranch string     `json:"source_branch"`
		TargetBranch string     `json:"target_branch"`
		HeadSHA      string     `json:"head_sha"`
		CreatedAt    *time.Time `json:"created_at"`
		UpdatedAt    *time.Time `json:"updated_at"`
	}

	ReviewListItem struct {
		ID             int64                 `json:"id"`
		Repository     ReviewRepositoryInfo  `json:"repository"`
		LLMProvider    ReviewLLMProviderInfo `json:"llm_provider"`
		PullRequest    ReviewPullRequestInfo `json:"pull_request"`
		ReviewMethod   constant.ReviewMethod `json:"review_method"`
		Status         string                `json:"status"`
		Summary        string                `json:"summary"`
		LLMTotalTokens int                   `json:"llm_total_tokens"`
		IssueCount     int                   `json:"issue_count"`
		CreatedAt      *time.Time            `json:"created_at"`
		UpdatedAt      *time.Time            `json:"updated_at"`
		CompletedAt    *time.Time            `json:"completed_at"`
	}

	ReviewResultItem struct {
		ID                 int64                           `json:"id"`
		FilePath           string                          `json:"file_path"`
		Content            string                          `json:"content"`
		LineStart          int                             `json:"line_start"`
		LineEnd            int                             `json:"line_end"`
		Level              constant.ReviewIssueLevel       `json:"level"`
		Status             constant.ReviewResultItemStatus `json:"status"`
		ProviderCommentID  string                          `json:"provider_comment_id"`
		ProviderThreadID   string                          `json:"provider_thread_id"`
		ProviderCommentURL string                          `json:"provider_comment_url"`
		CreatedAt          *time.Time                      `json:"created_at"`
		UpdatedAt          *time.Time                      `json:"updated_at"`
	}

	ReviewDetail struct {
		ReviewListItem
		Items []ReviewResultItem `json:"items"`
	}
)

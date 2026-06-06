package models

import gitsvm "github.com/miqdadyyy/reviewly/internal/services/git/models"

type (
	ProcessReviewRequest struct {
		ProviderID int64                 `json:"provider_id"`
		Ref        gitsvm.PullRequestRef `json:"ref"`
	}

	ProcessReviewResponse struct {
	}

	UpdateCheckStatusRequest struct{}

	UpdateCheckStatusResponse struct{}

	AnalyzeSourceCodeRequest struct {
	}

	AnalyzeSourceCodeResponse struct {
	}

	PostAnalyzedSourceCodeResultRequest struct{}

	PostAnalyzedSourceCodeResultResponse struct{}

	GetReviewListRequest struct{}

	GetReviewListResponse struct{}

	GetReviewDetailRequest struct{}

	GetReviewDetailResponse struct{}
)

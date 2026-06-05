package models

type (
	ProcessReviewRequest struct {
		ProviderID    int64  `json:"provider_id"`
		PullRequestID string `json:"pull_request_id"`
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

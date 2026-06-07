package models

type (
	GetOverviewResponse struct {
		Metrics       OverviewMetrics          `json:"metrics"`
		RecentReviews []OverviewRecentReview   `json:"recent_reviews"`
		AIConnectors  []OverviewAIConnector    `json:"ai_connectors"`
		IssueSeverity []OverviewSeverityCount  `json:"issue_severity"`
		ReviewsPerDay []int                    `json:"reviews_per_day"`
		Repositories  []OverviewRepositoryStat `json:"repositories"`
	}

	OverviewMetrics struct {
		OpenReviews         int64 `json:"open_reviews"`
		AvgReviewSeconds    int   `json:"avg_review_seconds"`
		IssuesFoundThisWeek int64 `json:"issues_found_this_week"`
		TokensUsedThisMonth int64 `json:"tokens_used_this_month"`
	}

	OverviewRecentReview struct {
		ID                int64  `json:"id"`
		PullRequestNumber int64  `json:"pull_request_number"`
		Title             string `json:"title"`
		RepositoryName    string `json:"repository_name"`
		ProviderType      string `json:"provider_type"`
		Status            string `json:"status"`
		IssueCount        int    `json:"issue_count"`
		URL               string `json:"url"`
	}

	OverviewAIConnector struct {
		ID           int64  `json:"id"`
		Name         string `json:"name"`
		ProviderType string `json:"provider_type"`
		Model        string `json:"model"`
		IsDefault    bool   `json:"is_default"`
	}

	OverviewSeverityCount struct {
		Level string `json:"level"`
		Count int64  `json:"count"`
	}

	OverviewRepositoryStat struct {
		ID              int64  `json:"id"`
		Name            string `json:"name"`
		FullName        string `json:"full_name"`
		ProviderType    string `json:"provider_type"`
		AIConnectorName string `json:"ai_connector_name"`
		ReviewCount     int64  `json:"review_count"`
		IssueCount      int64  `json:"issue_count"`
	}
)

package constant

import "time"

var OverviewOpenReviewStatuses = []string{
	ReviewStatusQueued,
	ReviewStatusAnalyzing,
	ReviewStatusPosting,
}

const (
	OverviewIssuesWindow       = 7 * 24 * time.Hour
	OverviewThroughputWindow   = 7 * 24 * time.Hour
	OverviewThroughputDays     = 7
	OverviewRecentActivitySize = 6
	OverviewRepositoryListSize = 8
)

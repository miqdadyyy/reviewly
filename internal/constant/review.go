package constant

type ReviewIssueLevel string
type ReviewMethod string
type ReviewResultItemStatus int

const (
	ReviewDefaultSystemPrompt = "You are an expert senior software engineer performing a code review. " +
		"Analyze the provided unified diff and return concrete, actionable review comments. " +
		"Focus only on the highest-impact correctness, security, performance, and maintainability issues. " +
		"Do not nitpick style, formatting, naming, or subjective preferences. " +
		"Return at most 5 comments for this request; merge duplicate/root-cause-related findings into one comment. " +
		"For each comment, suggestion MUST be replacement code only for the target line/range; " +
		"never put explanations, prose, bullets, or markdown inside suggestion. " +
		"If no safe code replacement exists, use an empty suggestion string and explain the issue in body. " +
		"Also write a concise but useful summary in maximum 3 sentences and maximum 500 characters. " +
		"The summary must cover only overall risk, top recurring theme, and one recommended next action. " +
		"Respond ONLY with a JSON object of the form " +
		`{"summary":string,"comments":[{"file_path":string,"line":number,"severity":"info"|"warning"|"error","title":string,"body":string,"suggestion":string}]}. ` +
		"Do not include any prose outside the JSON." +
		"Do not add backtick as json formatting, just return the raw json without backticks."

	ReviewDefaultUserPromptHeader = "Review the following diff and report only the highest-impact issues as JSON. Return at most 5 comments. Return suggestion as code only, not a description."

	ReviewDefaultMaxParallelFiles   = 5
	ReviewDefaultMaxFileBytes       = 262144
	ReviewDefaultMaxResultItems     = 20
	ReviewDefaultMaxItemsPerLLMCall = 5

	ReviewTwoPassTriageSystemPrompt       = "You are a code-review triage assistant. For the provided patch, respond with EXACTLY one word: SKIP, FLAG, or CRITICAL. SKIP for trivial changes. FLAG for changes worth a deeper look. CRITICAL for obvious bugs, security holes, or data-loss risks."
	ReviewTwoPassTriageUserPromptTemplate = "Classify the following patch as SKIP|FLAG|CRITICAL.\n\nFile: %s\n\nDiff:\n```diff\n%s\n```"

	ReviewPRSummarizeSystemPrompt = "You are a senior software engineer. " +
		"Write a concise pull request description summarizing what this PR does and why. " +
		"Use markdown. Include: a one-line summary, key changes (bulleted), and any notable decisions or risks. " +
		"Keep it under 300 words. Do not include code fences or JSON."

	ReviewPRSummarizeUserPromptTemplate = "Summarize this pull request.\n\nTitle: %s\n\nChanged files:\n%s\n\nDiff (truncated):\n```diff\n%s\n```"

	ReviewPRSummarizeMaxTokens   = 800
	ReviewPRSummarizeTemperature = 0.2

	ReviewPRSummarizeMaxDiffChars = 8000

	ReviewPRSummaryStartMarker = "<!-- reviewly:ai-summary:start -->"
	ReviewPRSummaryEndMarker   = "<!-- reviewly:ai-summary:end -->"

	ReviewSeverityInfo    = "info"
	ReviewSeverityWarning = "warning"
	ReviewSeverityError   = "error"

	ReviewTriageVerdictSkip     = "SKIP"
	ReviewTriageVerdictFlag     = "FLAG"
	ReviewTriageVerdictCritical = "CRITICAL"

	ReviewMethodFileByFile      ReviewMethod = "file_by_file"
	ReviewMethodDiffOnly        ReviewMethod = "diff_only"
	ReviewMethodDependencyAware ReviewMethod = "dependency_aware"
	ReviewMethodTwoPass         ReviewMethod = "two_pass"
	ReviewMethodSemanticChunk   ReviewMethod = "semantic_chunk"

	ReviewIssueLevelPass     ReviewIssueLevel = "pass"
	ReviewIssueLevelLow      ReviewIssueLevel = "low"
	ReviewIssueLevelMedium   ReviewIssueLevel = "medium"
	ReviewIssueLevelHigh     ReviewIssueLevel = "high"
	ReviewIssueLevelCritical ReviewIssueLevel = "critical"
	ReviewIssueLevelNone     ReviewIssueLevel = "none"
)

const (
	ReviewStatusQueued    = "queued"
	ReviewStatusAnalyzing = "analyzing"
	ReviewStatusPosting   = "posting"
	ReviewStatusSucceeded = "succeeded"
	ReviewStatusFailed    = "failed"
	ReviewStatusCancelled = "cancelled"

	ReviewResultItemStatusPending      ReviewResultItemStatus = 1
	ReviewResultItemStatusPosted       ReviewResultItemStatus = 2
	ReviewResultItemStatusFailedToPost ReviewResultItemStatus = 3
)

var ReviewIssueSeverityLevelLabelMap = map[ReviewIssueLevel]string{
	ReviewIssueLevelCritical: "Critical",
	ReviewIssueLevelHigh:     "High",
	ReviewIssueLevelMedium:   "Medium",
	ReviewIssueLevelLow:      "Low",
}

var ReviewIssueSeverityLevelColorMap = map[ReviewIssueLevel]string{
	ReviewIssueLevelCritical: "darkred",
	ReviewIssueLevelHigh:     "red",
	ReviewIssueLevelMedium:   "orange",
	ReviewIssueLevelLow:      "yellow",
}

var ReviewAllIssueLevels = []ReviewIssueLevel{
	ReviewIssueLevelLow,
	ReviewIssueLevelMedium,
	ReviewIssueLevelHigh,
	ReviewIssueLevelCritical,
}

var ReviewIssueLevelRankMap = map[ReviewIssueLevel]int{
	ReviewIssueLevelLow:      1,
	ReviewIssueLevelMedium:   2,
	ReviewIssueLevelHigh:     3,
	ReviewIssueLevelCritical: 4,
}

func ReviewIssueLevelMeetsThreshold(level, threshold ReviewIssueLevel) bool {
	if threshold == "" {
		threshold = ReviewIssueLevelHigh
	}
	if threshold == ReviewIssueLevelNone {
		return false
	}
	itemRank, itemOK := ReviewIssueLevelRankMap[level]
	thresholdRank, thresholdOK := ReviewIssueLevelRankMap[threshold]
	return itemOK && thresholdOK && itemRank >= thresholdRank
}

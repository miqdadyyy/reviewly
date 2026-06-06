package constant

type ReviewIssueLevel string
type ReviewMethod string

const (
	ReviewDefaultSystemPrompt = "You are an expert senior software engineer performing a code review. " +
		"Analyze the provided unified diff and return concrete, actionable review comments. " +
		"Focus on correctness, security, performance, and maintainability. " +
		"For each comment, suggestion MUST be replacement code only for the target line/range; " +
		"never put explanations, prose, bullets, or markdown inside suggestion. " +
		"If no safe code replacement exists, use an empty suggestion string and explain the issue in body. " +
		"Also write a concise but useful summary covering overall risk, recurring themes, " +
		"recommended next actions, and testing focus. " +
		"Respond ONLY with a JSON object of the form " +
		`{"summary":string,"comments":[{"file_path":string,"line":number,"severity":"info"|"warning"|"error","title":string,"body":string,"suggestion":string}]}. ` +
		"Do not include any prose outside the JSON." +
		"Do not add backtick as json formatting, just return the raw json without backticks."

	ReviewDefaultUserPromptHeader = "Review the following diff and report issues as JSON. Return suggestion as code only, not a description."

	ReviewDefaultMaxParallelFiles = 5
	ReviewDefaultMaxFileBytes     = 262144

	ReviewTwoPassTriageSystemPrompt       = "You are a code-review triage assistant. For the provided patch, respond with EXACTLY one word: SKIP, FLAG, or CRITICAL. SKIP for trivial changes. FLAG for changes worth a deeper look. CRITICAL for obvious bugs, security holes, or data-loss risks."
	ReviewTwoPassTriageUserPromptTemplate = "Classify the following patch as SKIP|FLAG|CRITICAL.\n\nFile: %s\n\nDiff:\n```diff\n%s\n```"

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
)

const (
	ReviewStatusQueued    = "queued"
	ReviewStatusAnalyzing = "analyzing"
	ReviewStatusPosting   = "posting"
	ReviewStatusSucceeded = "succeeded"
	ReviewStatusFailed    = "failed"
	ReviewStatusCancelled = "cancelled"

	ReviewResultItemStatusPending      = "pending"
	ReviewResultItemStatusPosted       = "posted"
	ReviewResultItemStatusFailedToPost = "failed_to_post"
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

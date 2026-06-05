package constant

type ReviewIssueLevel string
type ReviewMethod string

const (
	ReviewDefaultSystemPrompt = "You are an expert senior software engineer performing a code review. " +
		"Analyze the provided unified diff and return concrete, actionable review comments. " +
		"Focus on correctness, security, performance, and maintainability. " +
		"Respond ONLY with a JSON object of the form " +
		`{"comments":[{"file_path":string,"line":number,"severity":"info"|"warning"|"error","title":string,"body":string,"suggestion":string}]}. ` +
		"Do not include any prose outside the JSON."

	ReviewDefaultUserPromptHeader = "Review the following diff and report issues as JSON."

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

	ReviewJobStatusQueued = "queued"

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

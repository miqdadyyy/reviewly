package constant

const (
	ReviewDefaultSystemPrompt = "You are an expert senior software engineer performing a code review. " +
		"Analyze the provided unified diff and return concrete, actionable review comments. " +
		"Focus on correctness, security, performance, and maintainability. " +
		"Respond ONLY with a JSON object of the form " +
		`{"comments":[{"file_path":string,"line":number,"severity":"info"|"warning"|"error","title":string,"body":string,"suggestion":string}]}. ` +
		"Do not include any prose outside the JSON."

	ReviewDefaultUserPromptHeader = "Review the following diff and report issues as JSON."

	ReviewSeverityInfo    = "info"
	ReviewSeverityWarning = "warning"
	ReviewSeverityError   = "error"

	ReviewJobStatusQueued = "queued"
)

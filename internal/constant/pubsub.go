package constant

const (
	PubSubTopicTest              = "test_topic"
	PubSubTopicReview            = "review_topic"
	PubSubTopicAnalyzeSourceCode = "analyze_code"
	PubSubTopicGitCheckTopic     = "git_checks_topic"
	PubSubTopicPostAnalyze       = "post_analyze_topic"

	PubSubChannelTest                     = "test_channel"
	PubSubChannelProcessAnalyzeSourceCode = "process_analyze_source_code"
	PubSubChannelUpdateGitCheck           = "process_update_git_check"
	PubSubChannelProcessPostAnalyzeResult = "process_post_analyze_result"
)

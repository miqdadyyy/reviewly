package constant

type SettingType string

const (
	SettingTypeGeneral          SettingType = "general"
	SettingTypeReviewMethod     SettingType = "review_method"
	SettingTypeLLM              SettingType = "llm"
	SettingTypeAIPromptTemplate SettingType = "ai_prompt_template"
	SettingTypeRepositoryRule   SettingType = "repository_rule"

	SettingKeyReviewMethodSelected = "selected_method"
	SettingKeyLLMDefaultConnector  = "default_connector"
)

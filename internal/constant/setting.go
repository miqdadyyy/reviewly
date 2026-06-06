package constant

type SettingType string

const (
	SettingTypeGeneral          SettingType = "general"
	SettingTypeReviewMethod     SettingType = "review_method"
	SettingTypeLLM              SettingType = "llm"
	SettingTypeAIPromptTemplate SettingType = "ai_prompt_template"

	SettingKeyReviewMethodSelected = "selected_method"
)

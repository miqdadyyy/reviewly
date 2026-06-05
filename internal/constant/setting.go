package constant

type SettingType string

const (
	SettingTypeGeneral      SettingType = "general"
	SettingTypeReviewMethod SettingType = "review_method"
	SettingTypeLLM          SettingType = "llm"

	SettingKeyReviewMethodSelected = "selected_method"
)

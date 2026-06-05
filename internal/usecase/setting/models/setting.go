package models

import (
	"encoding/json"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

type (
	ReviewMethodSettingItem struct {
		Method      constant.ReviewMethod `json:"method"`
		Label       string                `json:"label"`
		Description string                `json:"description"`
		Implemented bool                  `json:"implemented"`
		Settings    json.RawMessage       `json:"settings"`
	}

	GetReviewMethodSettingResponse struct {
		SelectedMethod constant.ReviewMethod     `json:"selected_method"`
		Methods        []ReviewMethodSettingItem `json:"methods"`
	}

	UpdateReviewMethodSettingRequest struct {
		SelectedMethod constant.ReviewMethod      `json:"selected_method" validate:"required,oneof=file_by_file diff_only dependency_aware two_pass semantic_chunk"`
		Settings       map[string]json.RawMessage `json:"settings"`
	}

	UpdateReviewMethodSettingResponse struct {
		SelectedMethod constant.ReviewMethod     `json:"selected_method"`
		Methods        []ReviewMethodSettingItem `json:"methods"`
	}
)

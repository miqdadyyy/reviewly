package models

import (
	"encoding/json"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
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

	GetRepositoryRuleRequest struct {
		RepositoryID int64 `json:"repository_id"`
	}

	GetRepositoryRuleResponse struct {
		Rule *RepositoryRuleItem `json:"rule"`
	}

	UpsertRepositoryRuleRequest struct {
		RepositoryID           int64                       `json:"repository_id"            validate:"required"`
		Content                string                      `json:"content"                  validate:"required"`
		IsEnabled              null.Bool                   `json:"is_enabled"`
		Severities             []constant.ReviewIssueLevel `json:"severities"               validate:"omitempty,dive,oneof=low medium high critical"`
		BlockThreshold         constant.ReviewIssueLevel   `json:"block_threshold"          validate:"omitempty,oneof=low medium high critical none"`
		IgnoredFileTypes       []string                    `json:"ignored_file_types"       validate:"omitempty,dive,min=1,max=100"`
		SummarizePRDescription bool                        `json:"summarize_pr_description"`
	}

	UpsertRepositoryRuleResponse struct {
		Rule RepositoryRuleItem `json:"rule"`
	}

	RepositoryRuleItem struct {
		RepositoryID           int64                       `json:"repository_id"`
		Content                string                      `json:"content"`
		IsEnabled              bool                        `json:"is_enabled"`
		Severities             []constant.ReviewIssueLevel `json:"severities"`
		BlockThreshold         constant.ReviewIssueLevel   `json:"block_threshold"`
		IgnoredFileTypes       []string                    `json:"ignored_file_types"`
		SummarizePRDescription bool                        `json:"summarize_pr_description"`
	}

	// RepositoryRuleValue is the JSON shape stored in Setting.Value for a repository review rule.
	RepositoryRuleValue struct {
		Content                string                      `json:"content"`
		IsEnabled              bool                        `json:"is_enabled"`
		Severities             []constant.ReviewIssueLevel `json:"severities"`
		BlockThreshold         constant.ReviewIssueLevel   `json:"block_threshold"`
		IgnoredFileTypes       []string                    `json:"ignored_file_types"`
		SummarizePRDescription bool                        `json:"summarize_pr_description"`
	}
)

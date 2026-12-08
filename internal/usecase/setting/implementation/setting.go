package implementation

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	settinguc "github.com/miqdadyyy/reviewly/internal/usecase/setting"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
	"github.com/miqdadyyy/reviewly/internal/util"
)

var reviewMethodDefinitions = []settingucm.ReviewMethodSettingItem{
	{
		Method:      constant.ReviewMethodDiffOnly,
		Label:       "Diff only",
		Description: "Fast review that sends only changed hunks to the LLM.",
		Implemented: true,
		Settings: util.StructToBuffer(map[string]any{
			"model":              "",
			"max_tokens":         1200,
			"temperature":        0.2,
			"max_parallel_files": constant.ReviewDefaultMaxParallelFiles,
		}),
	},
	{
		Method:      constant.ReviewMethodFileByFile,
		Label:       "File by file",
		Description: "Reviews each changed file with its diff and current file content.",
		Implemented: true,
		Settings: util.StructToBuffer(map[string]any{
			"model":              "",
			"max_tokens":         1600,
			"temperature":        0.2,
			"max_parallel_files": constant.ReviewDefaultMaxParallelFiles,
			"max_file_bytes":     constant.ReviewDefaultMaxFileBytes,
		}),
	},
	{
		Method:      constant.ReviewMethodTwoPass,
		Label:       "Two pass",
		Description: "Triage changed files first, then deep-review only flagged files.",
		Implemented: true,
		Settings: util.StructToBuffer(map[string]any{
			"triage_model":        "",
			"advanced_model":      "",
			"triage_max_tokens":   32,
			"advanced_max_tokens": 1600,
			"temperature":         0.2,
			"max_parallel_files":  constant.ReviewDefaultMaxParallelFiles,
			"max_file_bytes":      constant.ReviewDefaultMaxFileBytes,
		}),
	},
	{
		Method:      constant.ReviewMethodDependencyAware,
		Label:       "Dependency aware",
		Description: "Planned graph-aware review mode. Stored config is available now; execution is not implemented yet.",
		Implemented: false,
		Settings:    util.StructToBuffer(map[string]any{}),
	},
	{
		Method:      constant.ReviewMethodSemanticChunk,
		Label:       "Semantic chunk",
		Description: "Planned semantic chunking/RAG review mode. Stored config is available now; execution is not implemented yet.",
		Implemented: false,
		Settings:    util.StructToBuffer(map[string]any{}),
	},
}

type SettingUsecase struct {
	db                *gorm.DB
	settingRepository settingrp.ISettingRepository
}

func NewSettingUsecase(
	db *gorm.DB,
	settingRepository settingrp.ISettingRepository,
) settinguc.ISettingUsecase {
	return &SettingUsecase{
		db:                db,
		settingRepository: settingRepository,
	}
}

func (u *SettingUsecase) GetReviewMethodSetting(
	ctx context.Context,
) (response settingucm.GetReviewMethodSettingResponse, errs errors.IError) {
	logger := log.WithContext(ctx)
	setting, err := u.settingRepository.First(
		ctx,
		settingrpm.FindByPayload{
			Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
			Key:  null.StringFrom(constant.SettingKeyReviewMethodSelected),
		},
	)
	if err != nil && !stderrors.Is(err, gorm.ErrRecordNotFound) {
		logger.Errorf("failed to load selected review method: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	selected := constant.ReviewMethodDiffOnly
	if setting != nil {
		if err := json.Unmarshal([]byte(setting.Value), &selected); err != nil || selected == "" {
			selected = constant.ReviewMethod(setting.Value)
		}
	}

	methods, errs := u.buildReviewMethodSettingItems(ctx)
	if errs != nil {
		return response, errs
	}

	response.SelectedMethod = selected
	response.Methods = methods
	return response, nil
}

func (u *SettingUsecase) UpdateReviewMethodSetting(
	ctx context.Context,
	request settingucm.UpdateReviewMethodSettingRequest,
) (response settingucm.UpdateReviewMethodSettingResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	if u.selectedMethodNotImplemented(request.SelectedMethod) {
		logger.Errorf("review method %s is not implemented", request.SelectedMethod)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedReviewMethod)
	}

	dbTransaction := u.db.Begin()
	// No-op after Commit; releases the transaction on every early return.
	defer dbTransaction.Rollback()

	setting := &settingrpm.Setting{
		Type:     constant.SettingTypeReviewMethod,
		Key:      constant.SettingKeyReviewMethodSelected,
		Value:    util.StructToString(request.SelectedMethod),
		Metadata: []byte("{}"),
	}
	if err := u.settingRepository.Upsert(
		ctx,
		setting,
		repository.WithTransaction(dbTransaction),
	); err != nil {
		logger.Errorf("failed to update selected method: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	for methodKey, raw := range request.Settings {
		if !json.Valid(raw) {
			logger.Errorf("invalid review method settings json for %s", methodKey)
			return response, errors.New(fiber.StatusBadRequest, errors.ErrReviewParseFailed)
		}
		upsertedSetting := &settingrpm.Setting{
			Type:     constant.SettingTypeReviewMethod,
			Key:      methodKey,
			Value:    util.StructToString(raw),
			Metadata: []byte("{}"),
		}
		if err := u.settingRepository.Upsert(
			ctx,
			upsertedSetting,
			repository.WithTransaction(dbTransaction),
		); err != nil {
			logger.Errorf("failed to update selected method: %s", err.Error())
			return response, errors.New(fiber.StatusInternalServerError, err)
		}
	}

	if err := dbTransaction.Commit().Error; err != nil {
		logger.Errorf("failed to update selected method: %s", err.Error())
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	methods, errs := u.buildReviewMethodSettingItems(ctx)
	if errs != nil {
		return response, errs
	}
	response.SelectedMethod = request.SelectedMethod
	response.Methods = methods
	return response, nil
}

func (u *SettingUsecase) selectedMethodNotImplemented(method constant.ReviewMethod) bool {
	for _, definition := range reviewMethodDefinitions {
		if definition.Method == method {
			return !definition.Implemented
		}
	}
	return true
}

func (u *SettingUsecase) buildReviewMethodSettingItems(
	ctx context.Context,
) ([]settingucm.ReviewMethodSettingItem, errors.IError) {
	items := make([]settingucm.ReviewMethodSettingItem, 0, len(reviewMethodDefinitions))
	for _, definition := range reviewMethodDefinitions {
		settings := definition.Settings
		setting, err := u.settingRepository.First(
			ctx,
			settingrpm.FindByPayload{
				Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
				Key:  null.StringFrom(string(definition.Method)),
			},
		)
		if err != nil && !stderrors.Is(err, gorm.ErrRecordNotFound) {
			log.WithContext(ctx).
				Errorf("failed to load review method setting %s: %s", definition.Method, err.Error())
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}

		if setting != nil && json.Valid([]byte(setting.Value)) {
			settings = json.RawMessage(setting.Value)
		}

		items = append(items, settingucm.ReviewMethodSettingItem{
			Method:      definition.Method,
			Label:       definition.Label,
			Description: definition.Description,
			Implemented: definition.Implemented,
			Settings:    settings,
		})
	}
	return items, nil
}

func repositoryRuleSettingKey(repositoryID int64) string {
	return strconv.FormatInt(repositoryID, 10)
}

func normalizeRepositoryRuleValue(
	value settingucm.RepositoryRuleValue,
) settingucm.RepositoryRuleValue {
	if len(value.Severities) == 0 {
		value.Severities = append(
			[]constant.ReviewIssueLevel(nil),
			constant.ReviewAllIssueLevels...)
	}
	if value.BlockThreshold == "" {
		value.BlockThreshold = constant.ReviewIssueLevelHigh
	}
	if value.IgnoredFileTypes == nil {
		value.IgnoredFileTypes = []string{}
	}
	return value
}

func repositoryRuleItem(
	repositoryID int64,
	value settingucm.RepositoryRuleValue,
) settingucm.RepositoryRuleItem {
	value = normalizeRepositoryRuleValue(value)
	return settingucm.RepositoryRuleItem{
		RepositoryID:           repositoryID,
		Content:                value.Content,
		IsEnabled:              value.IsEnabled,
		Severities:             value.Severities,
		BlockThreshold:         value.BlockThreshold,
		IgnoredFileTypes:       value.IgnoredFileTypes,
		SummarizePRDescription: value.SummarizePRDescription,
	}
}

func (u *SettingUsecase) GetRepositoryRule(
	ctx context.Context,
	request settingucm.GetRepositoryRuleRequest,
) (response settingucm.GetRepositoryRuleResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
		Key:  null.StringFrom(repositoryRuleSettingKey(request.RepositoryID)),
	})
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return response, nil
		}
		logger.Errorf(
			"failed to load repository rule for repository %d: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	value, parseErr := util.ParseStringToStruct[settingucm.RepositoryRuleValue](setting.Value)
	if parseErr != nil {
		logger.Errorf(
			"failed to parse repository rule value for repository %d: %s",
			request.RepositoryID,
			parseErr.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, parseErr)
	}

	item := repositoryRuleItem(request.RepositoryID, value)
	response.Rule = &item
	return response, nil
}

func (u *SettingUsecase) UpsertRepositoryRule(
	ctx context.Context,
	request settingucm.UpsertRepositoryRuleRequest,
) (response settingucm.UpsertRepositoryRuleResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	isEnabled := true
	if request.IsEnabled.Valid {
		isEnabled = request.IsEnabled.Bool
	}

	value := normalizeRepositoryRuleValue(settingucm.RepositoryRuleValue{
		Content:                request.Content,
		IsEnabled:              isEnabled,
		Severities:             request.Severities,
		BlockThreshold:         request.BlockThreshold,
		IgnoredFileTypes:       request.IgnoredFileTypes,
		SummarizePRDescription: request.SummarizePRDescription,
	})
	setting := &settingrpm.Setting{
		Type:     constant.SettingTypeRepositoryRule,
		Key:      repositoryRuleSettingKey(request.RepositoryID),
		Value:    util.StructToString(value),
		Metadata: []byte("{}"),
	}
	if err := u.settingRepository.Upsert(ctx, setting); err != nil {
		logger.Errorf(
			"failed to upsert repository rule for repository %d: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Rule = repositoryRuleItem(request.RepositoryID, value)
	return response, nil
}

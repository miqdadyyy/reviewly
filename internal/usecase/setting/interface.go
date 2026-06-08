package setting

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
)

type ISettingUsecase interface {
	GetReviewMethodSetting(
		ctx context.Context,
	) (response settingucm.GetReviewMethodSettingResponse, errs errors.IError)
	UpdateReviewMethodSetting(
		ctx context.Context,
		request settingucm.UpdateReviewMethodSettingRequest,
	) (response settingucm.UpdateReviewMethodSettingResponse, errs errors.IError)
	GetRepositoryRule(
		ctx context.Context,
		request settingucm.GetRepositoryRuleRequest,
	) (response settingucm.GetRepositoryRuleResponse, errs errors.IError)
	UpsertRepositoryRule(
		ctx context.Context,
		request settingucm.UpsertRepositoryRuleRequest,
	) (response settingucm.UpsertRepositoryRuleResponse, errs errors.IError)
}

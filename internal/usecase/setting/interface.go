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
}

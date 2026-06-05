package implementation

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestSettingUsecase_GetReviewMethodSetting_Defaults(t *testing.T) {
	ctx := context.Background()
	settingRepository := settingmocks.NewMockISettingRepository(t)
	settingRepository.On("First", ctx, mock.AnythingOfType("models.FindByPayload")).
		Return(nil, gorm.ErrRecordNotFound)
	usecase := NewSettingUsecase(settingRepository)

	resp, errs := usecase.GetReviewMethodSetting(ctx)

	require.Nil(t, errs)
	assert.Equal(t, constant.ReviewMethodDiffOnly, resp.SelectedMethod)
	require.Len(t, resp.Methods, 5)
	assert.Equal(t, constant.ReviewMethodDiffOnly, resp.Methods[0].Method)
	assert.True(t, resp.Methods[0].Implemented)
	assert.JSONEq(
		t,
		`{"max_parallel_files":5,"max_tokens":1200,"model":"","temperature":0.2}`,
		string(resp.Methods[0].Settings),
	)
}

func TestSettingUsecase_UpdateReviewMethodSetting_UpsertsSettings(t *testing.T) {
	ctx := context.Background()
	settingRepository := settingmocks.NewMockISettingRepository(t)
	usecase := NewSettingUsecase(settingRepository)
	diffOnlySettings := json.RawMessage(
		`{"model":"gpt-4o","max_tokens":1400,"temperature":0.1,"max_parallel_files":3}`,
	)

	settingRepository.On("Upsert", ctx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
		return setting.Type == constant.SettingTypeReviewMethod &&
			setting.Key == constant.SettingKeyReviewMethodSelected &&
			setting.Value == `"diff_only"`
	})).Return(nil).Once()

	settingRepository.On("Upsert", ctx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
		return setting.Type == constant.SettingTypeReviewMethod &&
			setting.Key == string(constant.ReviewMethodDiffOnly) &&
			setting.Value == string(diffOnlySettings)
	})).Return(nil).Once()

	settingRepository.On("First", ctx, mock.AnythingOfType("models.FindByPayload")).
		Return(nil, gorm.ErrRecordNotFound)

	resp, errs := usecase.UpdateReviewMethodSetting(
		ctx,
		settingucm.UpdateReviewMethodSettingRequest{
			SelectedMethod: constant.ReviewMethodDiffOnly,
			Settings: map[string]json.RawMessage{
				string(constant.ReviewMethodDiffOnly): diffOnlySettings,
			},
		},
	)

	require.Nil(t, errs)
	assert.Equal(t, constant.ReviewMethodDiffOnly, resp.SelectedMethod)
	require.Len(t, resp.Methods, 5)
}

package implementation

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
)

var settingCtx = context.Background()

func newSettingUsecase(
	t *testing.T,
) (*SettingUsecase, *settingmocks.MockISettingRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&settingrpm.Setting{}))

	settingRepository := settingmocks.NewMockISettingRepository(t)
	usecase := &SettingUsecase{
		db:                db,
		settingRepository: settingRepository,
	}
	return usecase, settingRepository, db
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func TestNewSettingUsecase(t *testing.T) {
	settingRepository := settingmocks.NewMockISettingRepository(t)
	db := &gorm.DB{}

	got := NewSettingUsecase(db, settingRepository)

	usecase, ok := got.(*SettingUsecase)
	require.True(t, ok)
	assert.Same(t, db, usecase.db)
	assert.Same(t, settingRepository, usecase.settingRepository)
}

func TestSettingUsecase_GetReviewMethodSetting(t *testing.T) {
	tests := []struct {
		name           string
		mock           func(*settingmocks.MockISettingRepository)
		wantSelected   constant.ReviewMethod
		assertResponse func(*testing.T, settingucm.GetReviewMethodSettingResponse)
		wantErr        apperrors.IError
	}{
		{
			name: "[success-1] defaults when nothing stored",
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, gorm.ErrRecordNotFound)
			},
			wantSelected: constant.ReviewMethodDiffOnly,
			assertResponse: func(t *testing.T, resp settingucm.GetReviewMethodSettingResponse) {
				require.Len(t, resp.Methods, 5)
				assert.Equal(t, constant.ReviewMethodDiffOnly, resp.Methods[0].Method)
				assert.True(t, resp.Methods[0].Implemented)
				assert.JSONEq(
					t,
					`{"max_parallel_files":5,"max_tokens":1200,"model":"","temperature":0.2}`,
					string(resp.Methods[0].Settings),
				)
			},
		},
		{
			name: "[success-2] uses stored selected method and overrides settings",
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.MatchedBy(func(p settingrpm.FindByPayload) bool {
					return p.Key.String == constant.SettingKeyReviewMethodSelected
				})).
					Return(&settingrpm.Setting{
						Type:  constant.SettingTypeReviewMethod,
						Key:   constant.SettingKeyReviewMethodSelected,
						Value: `"file_by_file"`,
					}, nil).
					Once()
				settingRepository.On("First", settingCtx, mock.MatchedBy(func(p settingrpm.FindByPayload) bool {
					return p.Key.String == string(constant.ReviewMethodDiffOnly)
				})).
					Return(&settingrpm.Setting{
						Type:  constant.SettingTypeReviewMethod,
						Key:   string(constant.ReviewMethodDiffOnly),
						Value: `{"model":"gpt-4o","max_tokens":1500,"temperature":0.3,"max_parallel_files":4}`,
					}, nil).
					Once()
				settingRepository.On("First", settingCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, gorm.ErrRecordNotFound)
			},
			wantSelected: constant.ReviewMethodFileByFile,
			assertResponse: func(t *testing.T, resp settingucm.GetReviewMethodSettingResponse) {
				require.Len(t, resp.Methods, 5)
				assert.JSONEq(
					t,
					`{"model":"gpt-4o","max_tokens":1500,"temperature":0.3,"max_parallel_files":4}`,
					string(resp.Methods[0].Settings),
				)
			},
		},
		{
			name: "[failed-1] selected method load error",
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("db down"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("db down")),
		},
		{
			name: "[failed-2] review method definition load error",
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.MatchedBy(func(p settingrpm.FindByPayload) bool {
					return p.Key.String == constant.SettingKeyReviewMethodSelected
				})).
					Return(nil, gorm.ErrRecordNotFound).
					Once()
				settingRepository.On("First", settingCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("read failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("read failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, settingRepository, _ := newSettingUsecase(t)
			tt.mock(settingRepository)

			resp, errs := usecase.GetReviewMethodSetting(settingCtx)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantSelected, resp.SelectedMethod)
			if tt.assertResponse != nil {
				tt.assertResponse(t, resp)
			}
		})
	}
}

func TestSettingUsecase_UpdateReviewMethodSetting(t *testing.T) {
	diffOnlySettings := json.RawMessage(
		`{"model":"gpt-4o","max_tokens":1400,"temperature":0.1,"max_parallel_files":3}`,
	)

	tests := []struct {
		name    string
		request settingucm.UpdateReviewMethodSettingRequest
		mock    func(*settingmocks.MockISettingRepository)
		wantErr apperrors.IError
	}{
		{
			name: "[success-1] upserts selected method and settings",
			request: settingucm.UpdateReviewMethodSettingRequest{
				SelectedMethod: constant.ReviewMethodDiffOnly,
				Settings: map[string]json.RawMessage{
					string(constant.ReviewMethodDiffOnly): diffOnlySettings,
				},
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
					return setting.Type == constant.SettingTypeReviewMethod &&
						setting.Key == constant.SettingKeyReviewMethodSelected &&
						setting.Value == `"diff_only"`
				}), mock.Anything).
					Return(nil).
					Once()
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
					return setting.Type == constant.SettingTypeReviewMethod &&
						setting.Key == string(constant.ReviewMethodDiffOnly) &&
						setting.Value == string(diffOnlySettings)
				}), mock.Anything).
					Return(nil).
					Once()
				settingRepository.On("First", settingCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, gorm.ErrRecordNotFound)
			},
		},
		{
			name: "[failed-1] selected method upsert fails",
			request: settingucm.UpdateReviewMethodSettingRequest{
				SelectedMethod: constant.ReviewMethodDiffOnly,
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.AnythingOfType("*models.Setting"), mock.Anything).
					Return(stderrors.New("upsert failed")).
					Once()
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("upsert failed")),
		},
		{
			name: "[failed-2] invalid settings json rejected",
			request: settingucm.UpdateReviewMethodSettingRequest{
				SelectedMethod: constant.ReviewMethodDiffOnly,
				Settings: map[string]json.RawMessage{
					string(constant.ReviewMethodDiffOnly): json.RawMessage(`{invalid`),
				},
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
					return setting.Key == constant.SettingKeyReviewMethodSelected
				}), mock.Anything).
					Return(nil).
					Once()
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrReviewParseFailed),
		},
		{
			name: "[failed-3] settings upsert fails",
			request: settingucm.UpdateReviewMethodSettingRequest{
				SelectedMethod: constant.ReviewMethodDiffOnly,
				Settings: map[string]json.RawMessage{
					string(constant.ReviewMethodDiffOnly): diffOnlySettings,
				},
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
					return setting.Key == constant.SettingKeyReviewMethodSelected
				}), mock.Anything).
					Return(nil).
					Once()
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(setting *settingrpm.Setting) bool {
					return setting.Key == string(constant.ReviewMethodDiffOnly)
				}), mock.Anything).
					Return(stderrors.New("settings upsert failed")).
					Once()
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("settings upsert failed"),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, settingRepository, _ := newSettingUsecase(t)
			tt.mock(settingRepository)

			resp, errs := usecase.UpdateReviewMethodSetting(settingCtx, tt.request)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.request.SelectedMethod, resp.SelectedMethod)
			require.Len(t, resp.Methods, 5)
		})
	}
}

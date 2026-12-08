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

func TestSettingUsecase_GetRepositoryRule(t *testing.T) {
	tests := []struct {
		name     string
		request  settingucm.GetRepositoryRuleRequest
		mock     func(*settingmocks.MockISettingRepository)
		wantRule *settingucm.RepositoryRuleItem
		wantErr  apperrors.IError
	}{
		{
			name:    "[success-1] returns existing rule",
			request: settingucm.GetRepositoryRuleRequest{RepositoryID: 7},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.MatchedBy(func(p settingrpm.FindByPayload) bool {
					return p.Type.String == string(constant.SettingTypeRepositoryRule) &&
						p.Key.String == "7"
				})).
					Return(&settingrpm.Setting{
						Type:  constant.SettingTypeRepositoryRule,
						Key:   "7",
						Value: `{"content":"no direct sql","is_enabled":true}`,
					}, nil)
			},
			wantRule: &settingucm.RepositoryRuleItem{
				RepositoryID:     7,
				Content:          "no direct sql",
				IsEnabled:        true,
				Severities:       constant.ReviewAllIssueLevels,
				BlockThreshold:   constant.ReviewIssueLevelHigh,
				IgnoredFileTypes: []string{},
			},
		},
		{
			name:    "[success-2] returns nil rule when not found",
			request: settingucm.GetRepositoryRuleRequest{RepositoryID: 8},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound)
			},
			wantRule: nil,
		},
		{
			name:    "[failed-1] repo error is wrapped",
			request: settingucm.GetRepositoryRuleRequest{RepositoryID: 9},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("First", settingCtx, mock.Anything).
					Return(nil, stderrors.New("db down"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("db down")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, settingRepository, _ := newSettingUsecase(t)
			tt.mock(settingRepository)

			resp, errs := usecase.GetRepositoryRule(settingCtx, tt.request)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantRule, resp.Rule)
		})
	}
}

func TestSettingUsecase_UpsertRepositoryRule(t *testing.T) {
	tests := []struct {
		name    string
		request settingucm.UpsertRepositoryRuleRequest
		mock    func(*settingmocks.MockISettingRepository)
		wantErr apperrors.IError
	}{
		{
			name: "[success-1] upserts rule with default enabled",
			request: settingucm.UpsertRepositoryRuleRequest{
				RepositoryID: 7,
				Content:      "no direct sql",
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					var value settingucm.RepositoryRuleValue
					if err := json.Unmarshal([]byte(s.Value), &value); err != nil {
						return false
					}
					return s.Type == constant.SettingTypeRepositoryRule &&
						s.Key == "7" &&
						value.Content == "no direct sql" &&
						value.IsEnabled &&
						assert.ObjectsAreEqual(constant.ReviewAllIssueLevels, value.Severities) &&
						value.BlockThreshold == constant.ReviewIssueLevelHigh &&
						len(value.IgnoredFileTypes) == 0
				})).
					Return(nil)
			},
		},
		{
			name: "[success-2] upserts structured rule fields",
			request: settingucm.UpsertRepositoryRuleRequest{
				RepositoryID: 7,
				Content:      "no direct sql",
				Severities: []constant.ReviewIssueLevel{
					constant.ReviewIssueLevelHigh,
					constant.ReviewIssueLevelCritical,
				},
				BlockThreshold:   constant.ReviewIssueLevelNone,
				IgnoredFileTypes: []string{".md", "vendor/**"},
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					var value settingucm.RepositoryRuleValue
					if err := json.Unmarshal([]byte(s.Value), &value); err != nil {
						return false
					}
					return s.Type == constant.SettingTypeRepositoryRule &&
						s.Key == "7" &&
						value.Content == "no direct sql" &&
						value.IsEnabled &&
						assert.ObjectsAreEqual([]constant.ReviewIssueLevel{
							constant.ReviewIssueLevelHigh,
							constant.ReviewIssueLevelCritical,
						}, value.Severities) &&
						value.BlockThreshold == constant.ReviewIssueLevelNone &&
						assert.ObjectsAreEqual([]string{".md", "vendor/**"}, value.IgnoredFileTypes)
				})).
					Return(nil)
			},
		},
		{
			name: "[success-3] empty content is accepted",
			request: settingucm.UpsertRepositoryRuleRequest{
				RepositoryID: 7,
				Content:      "",
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					var value settingucm.RepositoryRuleValue
					if err := json.Unmarshal([]byte(s.Value), &value); err != nil {
						return false
					}
					return s.Type == constant.SettingTypeRepositoryRule &&
						s.Key == "7" &&
						value.Content == "" &&
						value.IsEnabled
				})).
					Return(nil)
			},
		},
		{
			name: "[failed-2] upsert error is wrapped",
			request: settingucm.UpsertRepositoryRuleRequest{
				RepositoryID: 7,
				Content:      "no direct sql",
			},
			mock: func(settingRepository *settingmocks.MockISettingRepository) {
				settingRepository.On("Upsert", settingCtx, mock.Anything).
					Return(stderrors.New("upsert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("upsert failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, settingRepository, _ := newSettingUsecase(t)
			tt.mock(settingRepository)

			resp, errs := usecase.UpsertRepositoryRule(settingCtx, tt.request)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.request.Content, resp.Rule.Content)
			assert.True(t, resp.Rule.IsEnabled)
		})
	}
}

func TestSettingUsecase_UpdateReviewMethodSettingRejectsUnimplementedMethod(t *testing.T) {
	usecase := &SettingUsecase{}

	_, errs := usecase.UpdateReviewMethodSetting(
		context.Background(),
		settingucm.UpdateReviewMethodSettingRequest{
			SelectedMethod: constant.ReviewMethodSemanticChunk,
		},
	)

	assert.EqualError(
		t,
		errs,
		apperrors.New(fiber.StatusBadRequest, apperrors.ErrUnsupportedReviewMethod).Error(),
	)
}

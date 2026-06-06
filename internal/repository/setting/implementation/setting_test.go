package implementation

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var settingCtx = context.Background()

func newSettingRepository(t *testing.T) (*SettingRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&settingrpm.Setting{}))

	return &SettingRepository{
		BaseRepository: pkgrepository.NewBaseRepository(db, nil),
	}, db
}

func newSetting(settingType constant.SettingType, key string, value string) *settingrpm.Setting {
	return &settingrpm.Setting{
		Type:     settingType,
		Key:      key,
		Value:    value,
		Metadata: json.RawMessage(`{"source":"test"}`),
	}
}

func createSetting(
	t *testing.T,
	repo *SettingRepository,
	setting *settingrpm.Setting,
) *settingrpm.Setting {
	t.Helper()
	require.NoError(t, repo.Create(settingCtx, setting))
	return setting
}

func TestNewSettingRepository(t *testing.T) {
	baseRepository := &pkgrepository.BaseRepository{}

	got := NewSettingRepository(baseRepository)

	repo, ok := got.(*SettingRepository)
	assert.True(t, ok)
	assert.Same(t, baseRepository, repo.BaseRepository)
}

func TestSettingRepository_Create(t *testing.T) {
	repo, db := newSettingRepository(t)
	setting := newSetting(constant.SettingTypeGeneral, "timezone", "Asia/Jakarta")

	err := repo.Create(settingCtx, setting)

	require.NoError(t, err)
	assert.NotZero(t, setting.ID)

	var stored settingrpm.Setting
	require.NoError(t, db.First(&stored, setting.ID).Error)
	assert.Equal(t, constant.SettingTypeGeneral, stored.Type)
	assert.Equal(t, "timezone", stored.Key)
	assert.JSONEq(t, `{"source":"test"}`, string(stored.Metadata))
}

func TestSettingRepository_First(t *testing.T) {
	tests := []struct {
		name    string
		payload settingrpm.FindByPayload
		seed    func(*testing.T, *SettingRepository) *settingrpm.Setting
		wantErr bool
		wantKey string
	}{
		{
			name: "finds by type and key",
			payload: settingrpm.FindByPayload{
				Type: null.StringFrom(string(constant.SettingTypeGeneral)),
				Key:  null.StringFrom("timezone"),
			},
			seed: func(t *testing.T, repo *SettingRepository) *settingrpm.Setting {
				return createSetting(
					t,
					repo,
					newSetting(constant.SettingTypeGeneral, "timezone", "Asia/Jakarta"),
				)
			},
			wantKey: "timezone",
		},
		{
			name:    "missing setting returns error",
			payload: settingrpm.FindByPayload{ID: null.IntFrom(404)},
			seed: func(*testing.T, *SettingRepository) *settingrpm.Setting {
				return nil
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newSettingRepository(t)
			tt.seed(t, repo)

			got, err := repo.First(settingCtx, tt.payload)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantKey, got.Key)
		})
	}
}

func TestSettingRepository_FindByPayloadAndCount(t *testing.T) {
	repo, _ := newSettingRepository(t)
	createSetting(t, repo, newSetting(constant.SettingTypeGeneral, "timezone", "Asia/Jakarta"))
	createSetting(t, repo, newSetting(constant.SettingTypeLLM, "model", "gpt-5.5"))
	createSetting(t, repo, newSetting(constant.SettingTypeReviewMethod, "method", "semantic_chunk"))

	payload := settingrpm.FindByPayload{
		Search: null.StringFrom("time"),
		Limit:  10,
		Page:   1,
	}
	settings, err := repo.FindByPayload(settingCtx, payload)
	count, countErr := repo.CountByPayload(settingCtx, payload)

	require.NoError(t, err)
	require.NoError(t, countErr)
	require.Len(t, settings, 1)
	assert.Equal(t, "timezone", settings[0].Key)
	assert.Equal(t, int64(1), count)
}

func TestSettingRepository_Update(t *testing.T) {
	repo, _ := newSettingRepository(t)
	setting := createSetting(t, repo, newSetting(constant.SettingTypeLLM, "model", "gpt-5.5"))
	setting.Value = "gpt-5.5-mini"

	err := repo.Update(settingCtx, setting)

	require.NoError(t, err)
	got, err := repo.First(settingCtx, settingrpm.FindByPayload{ID: null.IntFrom(setting.ID)})
	require.NoError(t, err)
	assert.Equal(t, "gpt-5.5-mini", got.Value)
}

func TestSettingRepository_Delete(t *testing.T) {
	repo, _ := newSettingRepository(t)
	setting := createSetting(
		t,
		repo,
		newSetting(constant.SettingTypeGeneral, "timezone", "Asia/Jakarta"),
	)

	err := repo.Delete(settingCtx, setting.ID)

	require.NoError(t, err)
	got, err := repo.First(settingCtx, settingrpm.FindByPayload{ID: null.IntFrom(setting.ID)})
	require.Error(t, err)
	assert.Nil(t, got)
}

func TestSettingRepository_Upsert(t *testing.T) {
	tests := []struct {
		name      string
		seed      func(*testing.T, *SettingRepository)
		input     *settingrpm.Setting
		wantValue string
		wantCount int64
	}{
		{
			name:      "[success-1] inserts when no conflict",
			seed:      func(*testing.T, *SettingRepository) {},
			input:     newSetting(constant.SettingTypeReviewMethod, "selected", `"diff_only"`),
			wantValue: `"diff_only"`,
			wantCount: 1,
		},
		{
			name: "[success-2] updates value on conflict",
			seed: func(t *testing.T, repo *SettingRepository) {
				createSetting(
					t,
					repo,
					newSetting(constant.SettingTypeReviewMethod, "selected", `"file_by_file"`),
				)
			},
			input:     newSetting(constant.SettingTypeReviewMethod, "selected", `"two_pass"`),
			wantValue: `"two_pass"`,
			wantCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newSettingRepository(t)
			tt.seed(t, repo)

			err := repo.Upsert(settingCtx, tt.input)
			require.NoError(t, err)

			got, err := repo.First(settingCtx, settingrpm.FindByPayload{
				Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
				Key:  null.StringFrom("selected"),
			})
			require.NoError(t, err)
			assert.Equal(t, tt.wantValue, got.Value)

			count, err := repo.CountByPayload(settingCtx, settingrpm.FindByPayload{
				Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
				Key:  null.StringFrom("selected"),
			})
			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, count)
		})
	}
}

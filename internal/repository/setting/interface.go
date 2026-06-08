package setting

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
)

type ISettingRepository interface {
	First(
		ctx context.Context,
		payload settingrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (setting *settingrpm.Setting, err error)
	FindByPayload(
		ctx context.Context,
		payload settingrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (settings []*settingrpm.Setting, err error)
	CountByPayload(
		ctx context.Context,
		payload settingrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (count int64, err error)
	Create(
		ctx context.Context,
		setting *settingrpm.Setting,
		opts ...pkgrepository.Options,
	) (err error)
	Update(
		ctx context.Context,
		setting *settingrpm.Setting,
		opts ...pkgrepository.Options,
	) (err error)
	Upsert(
		ctx context.Context,
		setting *settingrpm.Setting,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
}

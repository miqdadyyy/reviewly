package repository_rule

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
)

type IRepositoryRuleRepository interface {
	First(
		ctx context.Context,
		payload repositoryrulerpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (rule *repositoryrulerpm.RepositoryRule, err error)
	Upsert(
		ctx context.Context,
		rule *repositoryrulerpm.RepositoryRule,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
}

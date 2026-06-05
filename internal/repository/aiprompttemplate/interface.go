package aiprompttemplate

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	aiprompttemplaterpm "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/models"
)

type IPromptTemplateRepository interface {
	First(
		ctx context.Context,
		payload aiprompttemplaterpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (item *aiprompttemplaterpm.PromptTemplate, err error)
	FindByPayload(
		ctx context.Context,
		payload aiprompttemplaterpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (items []*aiprompttemplaterpm.PromptTemplate, err error)
	Create(
		ctx context.Context,
		data *aiprompttemplaterpm.PromptTemplate,
		opts ...pkgrepository.Options,
	) (err error)
	Update(
		ctx context.Context,
		data *aiprompttemplaterpm.PromptTemplate,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
}

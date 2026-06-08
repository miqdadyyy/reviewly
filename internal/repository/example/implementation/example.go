package implementation

import (
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"github.com/miqdadyyy/reviewly/internal/repository/example"
)

type ExampleRepository struct {
	*pkgrepository.BaseRepository
}

func NewExampleRepository(
	baseRepository *pkgrepository.BaseRepository,
) example.IExampleRepository {
	return &ExampleRepository{
		BaseRepository: baseRepository,
	}
}

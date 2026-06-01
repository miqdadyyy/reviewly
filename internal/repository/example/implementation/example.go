package implementation

import (
	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"github.com/miqdadyyy/reviewly/internal/repository/example"
)

type ExampleRepository struct {
	*repository.BaseRepository
}

func NewExampleRepository(
	baseRepository *repository.BaseRepository,
) example.IExampleRepository {
	return &ExampleRepository{
		BaseRepository: baseRepository,
	}
}

package implementation

import (
	"github.com/Aincrads/go-project-template/internal/pkg/repository"
	"github.com/Aincrads/go-project-template/internal/repository/example"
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

package implementation

import (
	"testing"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	"github.com/stretchr/testify/assert"
)

func TestNewExampleRepository(t *testing.T) {
	tests := []struct {
		name           string
		baseRepository *pkgrepository.BaseRepository
	}{
		{
			name:           "returns concrete repository with base repository",
			baseRepository: &pkgrepository.BaseRepository{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewExampleRepository(tt.baseRepository)

			repo, ok := got.(*ExampleRepository)
			assert.True(t, ok)
			assert.Same(t, tt.baseRepository, repo.BaseRepository)
		})
	}
}

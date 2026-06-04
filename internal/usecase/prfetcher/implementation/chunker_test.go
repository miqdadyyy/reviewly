package implementation

import (
	"strings"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name string
		text string
		want int
	}{
		{name: "empty is zero", text: "", want: 0},
		{name: "rounds up", text: "abcde", want: 2},
		{name: "exact multiple", text: "abcd", want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, estimateTokens(tt.text))
		})
	}
}

func TestNormalizeChunkTokens(t *testing.T) {
	tests := []struct {
		name      string
		requested int64
		want      int
	}{
		{name: "below min falls back to default", requested: 10, want: constant.PRFetcherDefaultMaxChunkTokens},
		{name: "zero falls back to default", requested: 0, want: constant.PRFetcherDefaultMaxChunkTokens},
		{name: "at min is kept", requested: constant.PRFetcherMinChunkTokens, want: constant.PRFetcherMinChunkTokens},
		{name: "above min is kept", requested: 1000, want: 1000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, normalizeChunkTokens(tt.requested))
		})
	}
}

func TestIsBinaryPatch(t *testing.T) {
	tests := []struct {
		name  string
		patch string
		want  bool
	}{
		{name: "git binary files marker", patch: "diff --git a/img.png b/img.png\nBinary files a/img.png and b/img.png differ", want: true},
		{name: "git binary patch marker", patch: "diff --git a/x b/x\nGIT binary patch\nliteral 10", want: true},
		{name: "text patch", patch: "@@ -1 +1 @@\n-old\n+new", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, isBinaryPatch(tt.patch))
		})
	}
}

func TestSplitPatchIntoHunks(t *testing.T) {
	t.Run("separates header from hunks", func(t *testing.T) {
		patch := strings.Join([]string{
			"diff --git a/main.go b/main.go",
			"index 111..222 100644",
			"--- a/main.go",
			"+++ b/main.go",
			"@@ -1,2 +1,2 @@",
			"-old1",
			"+new1",
			"@@ -10,2 +10,2 @@",
			"-old2",
			"+new2",
		}, "\n")

		header, hunks := splitPatchIntoHunks(patch)

		assert.Contains(t, header, "diff --git a/main.go b/main.go")
		assert.Contains(t, header, "+++ b/main.go")
		require.Len(t, hunks, 2)
		assert.True(t, strings.HasPrefix(hunks[0], "@@ -1,2 +1,2 @@"))
		assert.True(t, strings.HasPrefix(hunks[1], "@@ -10,2 +10,2 @@"))
	})

	t.Run("no hunks yields header only", func(t *testing.T) {
		patch := "diff --git a/old b/new\nrename from old\nrename to new"

		header, hunks := splitPatchIntoHunks(patch)

		assert.Equal(t, patch, header)
		assert.Empty(t, hunks)
	})
}

func TestChunkFile(t *testing.T) {
	t.Run("small file becomes single chunk", func(t *testing.T) {
		file := &vcssm.ChangedFile{
			Path:       "main.go",
			ChangeType: constant.FileChangeModified,
			Patch: null.StringFrom(strings.Join([]string{
				"diff --git a/main.go b/main.go",
				"--- a/main.go",
				"+++ b/main.go",
				"@@ -1,1 +1,1 @@",
				"-old",
				"+new",
			}, "\n")),
		}

		chunks := chunkFile(file, constant.PRFetcherDefaultMaxChunkTokens)

		require.Len(t, chunks, 1)
		assert.Equal(t, "main.go", chunks[0].FilePath)
		assert.Equal(t, 1, chunks[0].Part)
		assert.Equal(t, 1, chunks[0].TotalParts)
		assert.Equal(t, 1, chunks[0].Additions)
		assert.Equal(t, 1, chunks[0].Deletions)
		assert.Contains(t, chunks[0].Patch, "diff --git a/main.go b/main.go")
	})

	t.Run("multiple hunks split across chunks under tight budget", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("diff --git a/big.go b/big.go\n--- a/big.go\n+++ b/big.go\n")
		for i := 0; i < 5; i++ {
			b.WriteString("@@ -1,1 +1,1 @@\n")
			b.WriteString("-this is a reasonably long removed line of content\n")
			b.WriteString("+this is a reasonably long added line of content\n")
		}
		file := &vcssm.ChangedFile{
			Path:       "big.go",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom(b.String()),
		}

		chunks := chunkFile(file, 30)

		require.Greater(t, len(chunks), 1)
		for i, c := range chunks {
			assert.Equal(t, "big.go", c.FilePath)
			assert.Equal(t, i+1, c.Part)
			assert.Equal(t, len(chunks), c.TotalParts)
		}
	})

	t.Run("oversized single hunk is line split", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("diff --git a/huge.go b/huge.go\n--- a/huge.go\n+++ b/huge.go\n")
		b.WriteString("@@ -1,200 +1,200 @@\n")
		for i := 0; i < 200; i++ {
			b.WriteString("+a line that adds meaningful textual content to inflate token size\n")
		}
		file := &vcssm.ChangedFile{
			Path:       "huge.go",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom(b.String()),
		}

		chunks := chunkFile(file, constant.PRFetcherMinChunkTokens)

		require.Greater(t, len(chunks), 1)
		for _, c := range chunks {
			assert.Contains(t, c.Patch, "@@ -1,200 +1,200 @@")
		}
	})
}

func TestChunkFiles(t *testing.T) {
	files := []*vcssm.ChangedFile{
		{
			Path:       "main.go",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom("diff --git a/main.go b/main.go\n@@ -1 +1 @@\n-old\n+new"),
		},
		{
			Path:       "logo.png",
			ChangeType: constant.FileChangeModified,
			Patch:      null.StringFrom("diff --git a/logo.png b/logo.png\nBinary files a/logo.png and b/logo.png differ"),
		},
		{
			Path:       "empty.go",
			ChangeType: constant.FileChangeModified,
			Patch:      null.String{},
		},
		nil,
	}

	chunks, skipped := chunkFiles(files, constant.PRFetcherDefaultMaxChunkTokens)

	require.Len(t, chunks, 1)
	assert.Equal(t, "main.go", chunks[0].FilePath)

	require.Len(t, skipped, 2)
	assert.Equal(t, "logo.png", skipped[0].FilePath)
	assert.Equal(t, "binary file", skipped[0].Reason)
	assert.Equal(t, "empty.go", skipped[1].FilePath)
	assert.Equal(t, "empty patch", skipped[1].Reason)
}

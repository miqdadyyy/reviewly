package implementation

import (
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseUnifiedDiff(t *testing.T) {
	tests := []struct {
		name   string
		diff   string
		assert func(*testing.T, int, []*ChangedFileAssertion)
	}{
		{
			name: "empty diff",
			diff: " \n\t",
			assert: func(t *testing.T, _ int, files []*ChangedFileAssertion) {
				t.Helper()
				assert.Empty(t, files)
			},
		},
		{
			name: "modified added deleted and renamed files",
			diff: "diff --git a/README.md b/README.md\n" +
				"--- a/README.md\n" +
				"+++ b/README.md\n" +
				"@@ -1 +1,2 @@\n" +
				"-old\n" +
				"+new\n" +
				"+another\n" +
				"diff --git a/new.go b/new.go\n" +
				"new file mode 100644\n" +
				"+++ b/new.go\n" +
				"@@ -0,0 +1 @@\n" +
				"+package main\n" +
				"diff --git a/old.go b/old.go\n" +
				"deleted file mode 100644\n" +
				"--- a/old.go\n" +
				"@@ -1 +0,0 @@\n" +
				"-package old\n" +
				"diff --git a/before.go b/after.go\n" +
				"rename from before.go\n" +
				"rename to after.go\n",
			assert: func(t *testing.T, _ int, files []*ChangedFileAssertion) {
				t.Helper()
				require.Len(t, files, 4)
				assert.Equal(
					t,
					&ChangedFileAssertion{
						Path:      "README.md",
						Type:      constant.GitFileChangeModified,
						Additions: 2,
						Deletions: 1,
						HasPatch:  true,
					},
					files[0],
				)
				assert.Equal(
					t,
					&ChangedFileAssertion{
						Path:      "new.go",
						Type:      constant.GitFileChangeAdded,
						Additions: 1,
						HasPatch:  true,
					},
					files[1],
				)
				assert.Equal(
					t,
					&ChangedFileAssertion{
						Path:      "old.go",
						Type:      constant.GitFileChangeRemoved,
						Deletions: 1,
						HasPatch:  true,
					},
					files[2],
				)
				assert.Equal(
					t,
					&ChangedFileAssertion{
						Path:         "after.go",
						PreviousPath: "before.go",
						Type:         constant.GitFileChangeRenamed,
						HasPatch:     true,
					},
					files[3],
				)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := parseUnifiedDiff(tt.diff)
			assertions := make([]*ChangedFileAssertion, 0, len(files))
			for _, file := range files {
				assertion := &ChangedFileAssertion{
					Path:      file.Path,
					Type:      file.ChangeType,
					Additions: file.Additions,
					Deletions: file.Deletions,
					HasPatch:  file.Patch.Valid,
				}
				if file.PreviousPath.Valid {
					assertion.PreviousPath = file.PreviousPath.String
				}
				assertions = append(assertions, assertion)
			}
			tt.assert(t, len(files), assertions)
		})
	}
}

func TestParseDiffGitHeader(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantOld string
		wantNew string
	}{
		{
			name:    "valid header",
			line:    "diff --git a/old.go b/new.go",
			wantOld: "old.go",
			wantNew: "new.go",
		},
		{name: "invalid header", line: "diff --git malformed", wantOld: "", wantNew: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			oldPath, newPath := parseDiffGitHeader(tt.line)

			assert.Equal(t, tt.wantOld, oldPath)
			assert.Equal(t, tt.wantNew, newPath)
		})
	}
}

type ChangedFileAssertion struct {
	Path         string
	PreviousPath string
	Type         constant.GitFileChangeType
	Additions    int
	Deletions    int
	HasPatch     bool
}

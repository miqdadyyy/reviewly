package implementation

import (
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"gopkg.in/guregu/null.v4"
)

// parseUnifiedDiff splits a combined git unified diff into per-file changes.
//
// Bitbucket's pull request diff endpoint returns one text blob containing every
// changed file, unlike GitHub/GitLab which return structured per-file JSON. We
// detect file boundaries via "diff --git a/<old> b/<new>" headers, derive the
// change type from the "new file mode" / "deleted file mode" / "rename to"
// markers, and count additions/deletions from hunk body lines.
func parseUnifiedDiff(diff string) []*gitsm.ChangedFile {
	if strings.TrimSpace(diff) == "" {
		return []*gitsm.ChangedFile{}
	}

	var (
		files   []*gitsm.ChangedFile
		current *gitsm.ChangedFile
		patch   strings.Builder
	)

	flush := func() {
		if current == nil {
			return
		}
		if patch.Len() > 0 {
			current.Patch = null.StringFrom(strings.TrimRight(patch.String(), "\n"))
		}
		files = append(files, current)
		patch.Reset()
	}

	for line := range strings.SplitSeq(diff, "\n") {
		switch {
		case strings.HasPrefix(line, "diff --git "):
			flush()
			oldPath, newPath := parseDiffGitHeader(line)
			current = &gitsm.ChangedFile{
				Path:       newPath,
				ChangeType: constant.GitFileChangeModified,
			}
			if oldPath != "" && oldPath != newPath {
				current.PreviousPath = null.StringFrom(oldPath)
			}
			patch.WriteString(line + "\n")
		case current == nil:
			continue
		case strings.HasPrefix(line, "new file mode"):
			current.ChangeType = constant.GitFileChangeAdded
			patch.WriteString(line + "\n")
		case strings.HasPrefix(line, "deleted file mode"):
			current.ChangeType = constant.GitFileChangeRemoved
			patch.WriteString(line + "\n")
		case strings.HasPrefix(line, "rename from") || strings.HasPrefix(line, "rename to"):
			current.ChangeType = constant.GitFileChangeRenamed
			patch.WriteString(line + "\n")
		default:
			if strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++") {
				current.Additions++
			} else if strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---") {
				current.Deletions++
			}
			patch.WriteString(line + "\n")
		}
	}
	flush()
	return files
}

func parseDiffGitHeader(line string) (oldPath, newPath string) {
	fields := strings.Fields(strings.TrimPrefix(line, "diff --git "))
	if len(fields) != 2 {
		return "", ""
	}
	return strings.TrimPrefix(fields[0], "a/"), strings.TrimPrefix(fields[1], "b/")
}

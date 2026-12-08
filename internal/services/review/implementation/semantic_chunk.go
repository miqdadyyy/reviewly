package implementation

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

var hunkHeaderRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// codeChunk is one review unit: a run of nearby hunks and the code around them.
type codeChunk struct {
	File    *gitsm.ChangedFile
	Diff    string
	From    int
	To      int
	Excerpt string
}

// SemanticChunkReviewMethodService splits each file's diff into chunks of
// nearby hunks and reviews every chunk with the code surrounding it instead of
// the whole file, so large files are reviewed rather than skipped.
//
// shortcut: chunks are line windows around hunks, not syntax-aware units, and
// there is no embedding retrieval. Upgrade to function-level chunking with a
// vector store when cross-chunk context matters.
type SemanticChunkReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewSemanticChunkReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &SemanticChunkReviewMethodService{settingRepository: settingRepository}
}

func (r *SemanticChunkReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)
	method := constant.ReviewMethodSemanticChunk

	cfg, err := loadMethodConfig[methodConfig](ctx, r.settingRepository, method)
	if err != nil {
		logger.Errorf("review %s: load config: %s", method, err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	files, err := loadReviewableFiles(ctx, payload)
	if err != nil {
		logger.Errorf("review %s: %s", method, err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	contextLines := cfg.ContextLines
	if contextLines <= 0 {
		contextLines = constant.ReviewDefaultChunkContextLines
	}

	perFile, _ := runBoundedParallel(
		ctx,
		files,
		normalizeParallelLimit(cfg.MaxParallelFiles),
		func(ctx context.Context, f *gitsm.ChangedFile) ([]codeChunk, error) {
			// No size limit: only windows of the file reach the model.
			text, ok, err := loadFileText(ctx, payload, f.Path, 0)
			if err != nil {
				log.WithContext(ctx).
					Warnf("review %s: fetch %s: %s", method, f.Path, err.Error())
			}
			if !ok {
				// Without the file, fall back to reviewing the diff alone.
				return []codeChunk{{File: f, Diff: f.Patch.String}}, nil
			}
			return buildChunks(f, strings.Split(text, "\n"), contextLines), nil
		},
	)
	var chunks []codeChunk
	for _, fileChunks := range perFile {
		chunks = append(chunks, fileChunks...)
	}

	return runReviews(ctx, method, payload, chunks, cfg.MaxParallelFiles,
		func(ctx context.Context, c codeChunk) (reviewChunk, error) {
			prompt := fmt.Sprintf("File: %s\n\nDiff:\n```diff\n%s\n```", c.File.Path, c.Diff)
			if c.Excerpt != "" {
				prompt += "\n\n" + fmt.Sprintf(
					constant.ReviewSemanticChunkExcerptPromptTemplate,
					c.From,
					c.To,
					c.Excerpt,
				)
			}
			chunk, err := requestReview(ctx, payload, cfg.llm(), c.File.Path, prompt)
			if err != nil {
				return chunk, fileError(c.File.Path, err)
			}
			return chunk, nil
		},
	)
}

// buildChunks groups a file's hunks into chunks. Hunks whose context windows
// touch or overlap share one chunk, so related edits are reviewed together.
func buildChunks(f *gitsm.ChangedFile, lines []string, contextLines int) []codeChunk {
	var chunks []codeChunk
	var hunk []string
	start, end := 0, 0

	flush := func() {
		if len(hunk) == 0 {
			return
		}
		diff := strings.Join(hunk, "\n")
		hunk = nil
		from := max(1, start-contextLines)
		to := min(len(lines), end+contextLines)
		if n := len(chunks); n > 0 && from <= chunks[n-1].To+1 {
			chunks[n-1].Diff += "\n" + diff
			chunks[n-1].To = max(chunks[n-1].To, to)
			return
		}
		chunks = append(chunks, codeChunk{File: f, Diff: diff, From: from, To: to})
	}

	for _, line := range strings.Split(f.Patch.String, "\n") {
		if m := hunkHeaderRe.FindStringSubmatch(line); m != nil {
			flush()
			start, _ = strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			end = start + max(count, 1) - 1
		}
		if start > 0 {
			hunk = append(hunk, line)
		}
	}
	flush()

	if len(chunks) == 0 {
		// The patch has no hunk headers; review it as a single unit.
		return []codeChunk{{File: f, Diff: f.Patch.String}}
	}
	for i := range chunks {
		chunks[i].Excerpt = numberedLines(lines, chunks[i].From, chunks[i].To)
	}
	return chunks
}

func numberedLines(lines []string, from, to int) string {
	var sb strings.Builder
	for n := from; n <= to && n <= len(lines); n++ {
		sb.WriteString(strconv.Itoa(n))
		sb.WriteString(": ")
		sb.WriteString(lines[n-1])
		sb.WriteString("\n")
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

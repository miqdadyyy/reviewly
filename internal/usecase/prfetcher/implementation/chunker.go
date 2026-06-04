package implementation

import (
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	prfetcherucm "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/models"
)

func estimateTokens(text string) int {
	if text == "" {
		return 0
	}
	return (len(text) + constant.PRFetcherCharsPerToken - 1) / constant.PRFetcherCharsPerToken
}

func normalizeChunkTokens(requested int64) int {
	if requested < constant.PRFetcherMinChunkTokens {
		return constant.PRFetcherDefaultMaxChunkTokens
	}
	return int(requested)
}

func isBinaryPatch(patch string) bool {
	return strings.Contains(patch, constant.DiffBinaryGitMarker) ||
		strings.Contains(patch, constant.DiffBinaryGitLabMarker)
}

// splitPatchIntoHunks separates the file header (everything before the first
// "@@" hunk header) from the individual hunks. Each returned hunk string starts
// at its own "@@" line. Files with no hunk headers (pure mode/rename changes)
// yield an empty hunk slice and a non-empty header.
func splitPatchIntoHunks(patch string) (header string, hunks []string) {
	lines := strings.Split(patch, "\n")
	var (
		headerLines []string
		current     []string
		seenHunk    bool
	)
	flush := func() {
		if len(current) > 0 {
			hunks = append(hunks, strings.Join(current, "\n"))
			current = nil
		}
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "@@") {
			flush()
			seenHunk = true
			current = []string{line}
			continue
		}
		if seenHunk {
			current = append(current, line)
		} else {
			headerLines = append(headerLines, line)
		}
	}
	flush()
	return strings.Join(headerLines, "\n"), hunks
}

// splitOversizedHunk breaks a single hunk that exceeds the token budget into
// line-bounded pieces. The hunk's "@@" header line is repeated at the top of
// every produced piece so each remains a self-describing diff fragment.
func splitOversizedHunk(hunk string, budgetTokens int) []string {
	lines := strings.Split(hunk, "\n")
	if len(lines) == 0 {
		return []string{hunk}
	}
	hunkHeader := lines[0]
	body := lines[1:]

	var (
		pieces  []string
		current = []string{hunkHeader}
		curTok  = estimateTokens(hunkHeader)
	)
	for _, line := range body {
		lineTok := estimateTokens(line) + 1
		if curTok+lineTok > budgetTokens && len(current) > 1 {
			pieces = append(pieces, strings.Join(current, "\n"))
			current = []string{hunkHeader}
			curTok = estimateTokens(hunkHeader)
		}
		current = append(current, line)
		curTok += lineTok
	}
	if len(current) > 1 {
		pieces = append(pieces, strings.Join(current, "\n"))
	}
	if len(pieces) == 0 {
		return []string{hunk}
	}
	return pieces
}

// chunkFile turns one changed file into one or more DiffChunks bounded by
// budgetTokens. Strategy: keep the file header attached to the first emitted
// chunk, then greedily pack whole hunks together; any hunk larger than the
// budget on its own is line-split. Binary files are not chunked here and must
// be filtered by the caller.
func chunkFile(file *vcssm.ChangedFile, budgetTokens int) []prfetcherucm.DiffChunk {
	patch := file.Patch.String
	header, hunks := splitPatchIntoHunks(patch)

	var pieces []string
	if len(hunks) == 0 {
		if strings.TrimSpace(patch) != "" {
			pieces = []string{patch}
		}
	} else {
		for _, hunk := range hunks {
			if estimateTokens(hunk) > budgetTokens {
				pieces = append(pieces, splitOversizedHunk(hunk, budgetTokens)...)
			} else {
				pieces = append(pieces, hunk)
			}
		}
	}

	if len(pieces) == 0 {
		return []prfetcherucm.DiffChunk{newChunk(file, header, 1, 1)}
	}

	headerTok := estimateTokens(header)
	var (
		packed  []string
		builder []string
		curTok  = headerTok
		first   = true
	)
	for _, piece := range pieces {
		pieceTok := estimateTokens(piece)
		if len(builder) > 0 && curTok+pieceTok > budgetTokens {
			packed = append(packed, strings.Join(builder, "\n"))
			builder = nil
			curTok = 0
			first = false
		}
		if len(builder) == 0 && first && header != "" {
			builder = append(builder, header)
			curTok = headerTok
		}
		builder = append(builder, piece)
		curTok += pieceTok
	}
	if len(builder) > 0 {
		packed = append(packed, strings.Join(builder, "\n"))
	}

	chunks := make([]prfetcherucm.DiffChunk, 0, len(packed))
	total := len(packed)
	for i, body := range packed {
		chunks = append(chunks, newChunk(file, body, i+1, total))
	}
	return chunks
}

func newChunk(file *vcssm.ChangedFile, patch string, part, total int) prfetcherucm.DiffChunk {
	additions, deletions := countChanges(patch)
	chunk := prfetcherucm.DiffChunk{
		FilePath:   file.Path,
		ChangeType: file.ChangeType,
		Patch:      patch,
		Additions:  additions,
		Deletions:  deletions,
		Part:       part,
		TotalParts: total,
		EstTokens:  estimateTokens(patch),
	}
	if file.PreviousPath.Valid {
		chunk.PreviousPath = file.PreviousPath
	}
	return chunk
}

func countChanges(patch string) (additions, deletions int) {
	for line := range strings.SplitSeq(patch, "\n") {
		switch {
		case strings.HasPrefix(line, "+") && !strings.HasPrefix(line, "+++"):
			additions++
		case strings.HasPrefix(line, "-") && !strings.HasPrefix(line, "---"):
			deletions++
		}
	}
	return additions, deletions
}

// chunkFiles converts every changed file into ordered DiffChunks, skipping
// binary files and empty patches. It returns the chunks plus the list of files
// that were intentionally skipped.
func chunkFiles(files []*vcssm.ChangedFile, budgetTokens int) ([]prfetcherucm.DiffChunk, []prfetcherucm.SkippedFile) {
	var (
		chunks  []prfetcherucm.DiffChunk
		skipped []prfetcherucm.SkippedFile
	)
	for _, file := range files {
		if file == nil {
			continue
		}
		patch := file.Patch.String
		if isBinaryPatch(patch) {
			skipped = append(skipped, prfetcherucm.SkippedFile{
				FilePath:   file.Path,
				ChangeType: file.ChangeType,
				Reason:     "binary file",
			})
			continue
		}
		if strings.TrimSpace(patch) == "" {
			skipped = append(skipped, prfetcherucm.SkippedFile{
				FilePath:   file.Path,
				ChangeType: file.ChangeType,
				Reason:     "empty patch",
			})
			continue
		}
		chunks = append(chunks, chunkFile(file, budgetTokens)...)
	}
	return chunks, skipped
}

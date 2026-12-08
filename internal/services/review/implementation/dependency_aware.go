package implementation

import (
	"context"
	"path"
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

// DependencyAwareReviewMethodService reviews each changed file together with
// the diffs of the other changed files it depends on (or that depend on it),
// so cross-file breakage such as a changed signature with a stale caller is
// visible to the model.
//
// shortcut: relations are found by name (same directory, or one diff mentions
// the other file's name or package directory) and only among files changed in
// the PR. Upgrade to a real import graph plus repository search when findings
// need unchanged callers.
type DependencyAwareReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewDependencyAwareReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &DependencyAwareReviewMethodService{settingRepository: settingRepository}
}

func (r *DependencyAwareReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)
	method := constant.ReviewMethodDependencyAware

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
	maxBytes := normalizeMaxFileBytes(cfg.MaxFileBytes)
	contextBudget := cfg.MaxContextBytes
	if contextBudget <= 0 {
		contextBudget = constant.ReviewDefaultMaxRelatedContextBytes
	}

	return runReviews(ctx, method, payload, files, cfg.MaxParallelFiles,
		func(ctx context.Context, f *gitsm.ChangedFile) (reviewChunk, error) {
			prompt := diffPrompt(f)
			// The full file is helpful but optional: a large file is still
			// reviewed from its diff and related changes.
			text, ok, err := loadFileText(ctx, payload, f.Path, maxBytes)
			if err != nil {
				log.WithContext(ctx).
					Warnf("review %s: fetch %s: %s", method, f.Path, err.Error())
			}
			if ok {
				prompt += fullFilePrompt(text)
			}
			if related := relatedDiffs(f, files, contextBudget); related != "" {
				prompt += "\n\n" + constant.ReviewDependencyAwareContextPrompt + "\n\n" + related
			}
			chunk, err := requestReview(ctx, payload, cfg.llm(), f.Path, prompt)
			if err != nil {
				return chunk, fileError(f.Path, err)
			}
			return chunk, nil
		},
	)
}

// relatedDiffs returns the diffs of the changed files related to target,
// truncated to budget bytes in total.
func relatedDiffs(target *gitsm.ChangedFile, files []*gitsm.ChangedFile, budget int) string {
	var sb strings.Builder
	for _, other := range files {
		if other == target || !filesRelated(target, other) {
			continue
		}
		remaining := budget - sb.Len()
		if remaining <= 0 {
			break
		}
		section := diffPrompt(other)
		if len(section) > remaining {
			section = section[:remaining] + "\n… (truncated)\n```"
		}
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString(section)
	}
	return sb.String()
}

func filesRelated(a, b *gitsm.ChangedFile) bool {
	if path.Dir(a.Path) == path.Dir(b.Path) {
		return true
	}
	return mentionsFile(a.Patch.String, b.Path) || mentionsFile(b.Patch.String, a.Path)
}

// mentionsFile reports whether a diff names the file (without extension) or
// the directory holding it, which is how most languages import a module.
func mentionsFile(patch, filePath string) bool {
	stem := strings.TrimSuffix(path.Base(filePath), path.Ext(filePath))
	for _, name := range []string{stem, path.Base(path.Dir(filePath))} {
		if len(name) >= constant.ReviewRelatedMinNameLength && strings.Contains(patch, name) {
			return true
		}
	}
	return false
}

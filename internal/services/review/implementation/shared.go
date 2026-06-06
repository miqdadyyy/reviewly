package implementation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/miqdadyyy/reviewly/internal/constant"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

var jsonObjectRe = regexp.MustCompile(`(?s)\{.*\}`)

type rawReviewComments struct {
	Summary  string             `json:"summary"`
	Comments []rawReviewComment `json:"comments"`
}

type reviewChunk struct {
	Items   []reviewsvm.ReviewPullRequestItem
	Summary string
	Usage   llmsm.TokenUsage
}

type rawReviewComment struct {
	FilePath   string `json:"file_path"`
	Line       int    `json:"line"`
	Severity   string `json:"severity"`
	Title      string `json:"title"`
	Body       string `json:"body"`
	Suggestion string `json:"suggestion"`
}

func loadMethodConfig[T any](
	ctx context.Context,
	repo settingrp.ISettingRepository,
	method constant.ReviewMethod,
) (T, error) {
	var cfg T
	setting, err := repo.First(ctx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeReviewMethod)),
		Key:  null.StringFrom(string(method)),
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("load review method config %s: %w", method, err)
	}
	if setting == nil || strings.TrimSpace(setting.Value) == "" {
		return cfg, nil
	}
	if err := json.Unmarshal([]byte(setting.Value), &cfg); err != nil {
		return cfg, fmt.Errorf("decode review method config %s: %w", method, err)
	}
	return cfg, nil
}

func parseLLMReviewJSON(raw string) (rawReviewComments, error) {
	var out rawReviewComments
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)

	if err := json.Unmarshal([]byte(trimmed), &out); err == nil {
		return out, nil
	}

	match := jsonObjectRe.FindString(trimmed)
	if match == "" {
		return out, fmt.Errorf("parse review json: no JSON object found")
	}
	if err := json.Unmarshal([]byte(match), &out); err != nil {
		return out, fmt.Errorf("parse review json: %w", err)
	}
	return out, nil
}

func mapSeverityToLevel(sev string) constant.ReviewIssueLevel {
	switch strings.ToLower(strings.TrimSpace(sev)) {
	case constant.ReviewSeverityError:
		return constant.ReviewIssueLevelHigh
	case constant.ReviewSeverityWarning:
		return constant.ReviewIssueLevelMedium
	case constant.ReviewSeverityInfo:
		return constant.ReviewIssueLevelLow
	default:
		return constant.ReviewIssueLevelLow
	}
}

func buildItemContent(c rawReviewComment) string {
	var sb strings.Builder
	if c.Title != "" {
		sb.WriteString("**")
		sb.WriteString(c.Title)
		sb.WriteString("**\n\n")
	}
	if c.Body != "" {
		sb.WriteString(c.Body)
	}
	if c.Suggestion != "" {
		if sb.Len() > 0 {
			sb.WriteString("\n\n")
		}
		sb.WriteString("```suggestion\n")
		sb.WriteString(c.Suggestion)
		sb.WriteString("\n```")
	}
	return sb.String()
}

func toReviewItems(raw rawReviewComments) []reviewsvm.ReviewPullRequestItem {
	comments := raw.Comments
	if len(comments) > constant.ReviewDefaultMaxItemsPerLLMCall {
		comments = comments[:constant.ReviewDefaultMaxItemsPerLLMCall]
	}
	out := make([]reviewsvm.ReviewPullRequestItem, 0, len(comments))
	for _, c := range comments {
		out = append(out, reviewsvm.ReviewPullRequestItem{
			FilePath:  c.FilePath,
			Content:   buildItemContent(c),
			LineStart: c.Line,
			LineEnd:   c.Line,
			Level:     mapSeverityToLevel(c.Severity),
		})
	}
	return out
}

func aggregateTokenUsage(usages ...llmsm.TokenUsage) llmsm.TokenUsage {
	var out llmsm.TokenUsage
	for _, usage := range usages {
		out.PromptTokens += usage.PromptTokens
		out.CompletionTokens += usage.CompletionTokens
		out.TotalTokens += usage.TotalTokens
	}
	return out
}

func limitReviewItems(items []reviewsvm.ReviewPullRequestItem) []reviewsvm.ReviewPullRequestItem {
	if len(items) <= constant.ReviewDefaultMaxResultItems {
		return items
	}
	return items[:constant.ReviewDefaultMaxResultItems]
}

func buildSummaryTemplate(items []reviewsvm.ReviewPullRequestItem, summaries ...string) string {
	var summaryParts []string
	for _, summary := range summaries {
		summary = strings.TrimSpace(summary)
		if summary != "" {
			summaryParts = append(summaryParts, summary)
		}
	}

	if len(items) == 0 {
		if len(summaryParts) > 0 {
			return "## Review Summary\n\n" + strings.Join(summaryParts, "\n\n") +
				"\n\n**Finding breakdown:** No issues found."
		}
		return "No issues found."
	}
	var crit, high, med, low int
	for _, it := range items {
		switch it.Level {
		case constant.ReviewIssueLevelCritical:
			crit++
		case constant.ReviewIssueLevelHigh:
			high++
		case constant.ReviewIssueLevelMedium:
			med++
		default:
			low++
		}
	}
	breakdown := fmt.Sprintf(
		"**Finding breakdown:** %d issue(s): %d critical, %d high, %d medium, %d low.",
		len(items),
		crit,
		high,
		med,
		low,
	)
	if len(summaryParts) == 0 {
		return breakdown
	}
	return "## Review Summary\n\n" + strings.Join(summaryParts, "\n\n") + "\n\n" + breakdown
}

func normalizeParallelLimit(limit int) int {
	if limit <= 0 {
		return constant.ReviewDefaultMaxParallelFiles
	}
	return limit
}

func composeSystemPrompt(base, rule string) string {
	if strings.TrimSpace(rule) == "" {
		return base
	}
	return base +
		"\n\n### Repository-Specific Review Rules\n" +
		"Strictly enforce the following custom rules for this repository:\n" +
		rule
}

func normalizeMaxFileBytes(maxBytes int) int {
	if maxBytes <= 0 {
		return constant.ReviewDefaultMaxFileBytes
	}
	return maxBytes
}

func runBoundedParallel[I any, O any](
	ctx context.Context,
	inputs []I,
	limit int,
	work func(ctx context.Context, in I) (O, error),
) (results []O, perInputErrs []error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	var sem chan struct{}
	if limit > 0 {
		sem = make(chan struct{}, limit)
	}

	var (
		mu sync.Mutex
		wg sync.WaitGroup
	)
	results = make([]O, 0, len(inputs))

	for _, in := range inputs {
		in := in
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if sem != nil {
				select {
				case sem <- struct{}{}:
					defer func() { <-sem }()
				case <-ctx.Done():
					return
				}
			}
			if ctx.Err() != nil {
				return
			}
			out, err := work(ctx, in)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				perInputErrs = append(perInputErrs, err)
				return
			}
			results = append(results, out)
		}()
	}
	wg.Wait()
	return results, perInputErrs
}

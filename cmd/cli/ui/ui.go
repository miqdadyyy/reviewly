package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/miqdadyyy/reviewly/cmd/cli/runner"
)

type Field struct {
	Label string
	Value string
}

var (
	colorPrimary         = lipgloss.AdaptiveColor{Light: "#0AA347", Dark: "#0AA347"}
	colorOnAccent        = lipgloss.AdaptiveColor{Light: "#FFFFFF", Dark: "#FFFFFF"}
	colorSecondary       = lipgloss.AdaptiveColor{Light: "#353957", Dark: "#353957"}
	colorForeground      = lipgloss.AdaptiveColor{Light: "#1A1C2E", Dark: "#F8FAFC"}
	colorMutedForeground = lipgloss.AdaptiveColor{Light: "#626784", Dark: "#A1A7C1"}
	colorAccentBlue      = lipgloss.AdaptiveColor{Light: "#71A8F3", Dark: "#71A8F3"}
	colorBorder          = lipgloss.AdaptiveColor{Light: "#E2E4ED", Dark: "#353957"}
	colorDestructive     = lipgloss.AdaptiveColor{Light: "#FC6D77", Dark: "#FC6D77"}
	colorWarning         = lipgloss.AdaptiveColor{Light: "#FAB124", Dark: "#FAB124"}
	colorWarningText     = lipgloss.AdaptiveColor{Light: "#1A1C2E", Dark: "#1A1C2E"}
)

var (
	titleStyle        = lipgloss.NewStyle().Bold(true).Foreground(colorSecondary)
	subtleStyle       = lipgloss.NewStyle().Foreground(colorMutedForeground)
	labelStyle        = lipgloss.NewStyle().Bold(true).Foreground(colorForeground)
	valueStyle        = lipgloss.NewStyle().Foreground(colorMutedForeground)
	sectionTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(colorAccentBlue)
	separatorStyle    = lipgloss.NewStyle().Foreground(colorBorder)
	successBadgeStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorOnAccent).
				Background(colorPrimary).
				Padding(0, 1)
	errorBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorOnAccent).
			Background(colorDestructive).
			Padding(0, 1)
	warnBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWarningText).
			Background(colorWarning).
			Padding(0, 1)
	boxStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(colorPrimary).
			Padding(1, 2)
)

func RenderSuccess(title string, fields ...Field) string {
	return renderBox(successBadgeStyle.Render("OK"), title, fields...)
}

func RenderWarning(title string, fields ...Field) string {
	return renderBox(warnBadgeStyle.Render("WARN"), title, fields...)
}

func RenderError(message string) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		lipgloss.JoinHorizontal(
			lipgloss.Center,
			errorBadgeStyle.Render("ERROR"),
			" ",
			titleStyle.Render("CLI command failed"),
		),
		subtleStyle.Render(message),
	)
	return boxStyle.Render(content)
}

func RenderStatus(status runner.ProcessStatus) string {
	badge := errorBadgeStyle.Render("STOPPED")
	fields := []Field{
		{Label: "PID File", Value: status.PIDFilePath},
		{Label: "Log Path", Value: status.LogPath},
	}

	if status.Running {
		badge = successBadgeStyle.Render("RUNNING")
		fields = append([]Field{
			{Label: "PID", Value: fmt.Sprintf("%d", status.PID)},
			{Label: "Started", Value: status.StartedAt.Format(time.RFC3339)},
			{Label: "Uptime", Value: formatDuration(status.Uptime)},
			{Label: "CPU", Value: fmt.Sprintf("%.2f%%", status.CPUPercent)},
			{Label: "Memory RSS", Value: formatBytes(status.MemoryRSS)},
			{Label: "Executable", Value: status.ExecutablePath},
		}, fields...)
	} else if status.StalePID {
		badge = warnBadgeStyle.Render("STALE PID")
		fields = append(
			[]Field{{Label: "Stale PID", Value: fmt.Sprintf("%d", status.PID)}},
			fields...)
	} else {
		fields = append([]Field{{Label: "State", Value: "not running"}}, fields...)
	}

	rows := make([]string, 0, 24)
	rows = append(
		rows,
		lipgloss.JoinHorizontal(
			lipgloss.Center,
			badge,
			" ",
			titleStyle.Render("Background app status"),
		),
	)
	for _, field := range fields {
		rows = append(rows, renderField(field))
	}

	rows = append(rows, separator())
	rows = append(
		rows,
		lipgloss.JoinHorizontal(
			lipgloss.Center,
			serviceBadge(status.HTTP.State),
			" ",
			sectionTitleStyle.Render("HTTP service"),
		),
	)
	rows = append(rows, renderField(Field{Label: "State", Value: status.HTTP.State}))
	rows = append(
		rows,
		renderField(
			Field{
				Label: "Bind",
				Value: fmt.Sprintf("%s:%d", status.HTTP.BindHost, status.HTTP.Port),
			},
		),
	)

	rows = append(rows, separator())
	rows = append(
		rows,
		lipgloss.JoinHorizontal(
			lipgloss.Center,
			serviceBadge(status.Cron.State),
			" ",
			sectionTitleStyle.Render("Cron service"),
		),
	)
	rows = append(rows, renderField(Field{Label: "State", Value: status.Cron.State}))
	rows = append(
		rows,
		renderField(
			Field{
				Label: "Bind",
				Value: fmt.Sprintf("%s:%d", status.Cron.BindHost, status.Cron.Port),
			},
		),
	)

	rows = append(rows, separator())
	rows = append(
		rows,
		lipgloss.JoinHorizontal(
			lipgloss.Center,
			serviceBadge(status.Worker.State),
			" ",
			sectionTitleStyle.Render("Worker service"),
		),
	)
	rows = append(rows, renderField(Field{Label: "State", Value: status.Worker.State}))
	rows = append(rows, renderField(Field{Label: "Details", Value: status.Worker.Details}))

	return boxStyle.Render(strings.Join(rows, "\n"))
}

func separator() string {
	return separatorStyle.Render(strings.Repeat("─", 36))
}

func renderBox(badge string, title string, fields ...Field) string {
	rows := make([]string, 0, len(fields)+1)
	rows = append(
		rows,
		lipgloss.JoinHorizontal(lipgloss.Center, badge, " ", titleStyle.Render(title)),
	)
	for _, field := range fields {
		rows = append(rows, renderField(field))
	}

	return boxStyle.Render(strings.Join(rows, "\n"))
}

func renderField(field Field) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		labelStyle.Width(12).Render(field.Label),
		valueStyle.Render(field.Value),
	)
}

func serviceBadge(state string) string {
	switch state {
	case "running":
		return successBadgeStyle.Render("RUNNING")
	case "not listening":
		return warnBadgeStyle.Render("DEGRADED")
	case "stopped":
		return errorBadgeStyle.Render("STOPPED")
	default:
		return subtleStyle.Render(strings.ToUpper(state))
	}
}

func formatDuration(duration time.Duration) string {
	if duration < time.Minute {
		return duration.Round(time.Second).String()
	}
	if duration < time.Hour {
		minutes := int(duration.Minutes())
		seconds := int(duration.Seconds()) % 60
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	hours := int(duration.Hours())
	minutes := int(duration.Minutes()) % 60
	seconds := int(duration.Seconds()) % 60
	return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
}

func formatBytes(bytes uint64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := uint64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

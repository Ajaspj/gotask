package ui

import (
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/gotask/gotask/internal/models"
)

// Theme centralizes terminal styling with automatic ANSI fallback support.
type Theme struct {
	colorEnabled bool
	renderer     *lipgloss.Renderer

	bannerStyle   lipgloss.Style
	headingStyle  lipgloss.Style
	mutedStyle    lipgloss.Style
	labelStyle    lipgloss.Style
	successStyle  lipgloss.Style
	errorStyle    lipgloss.Style
	warningStyle  lipgloss.Style
	infoStyle     lipgloss.Style
	highStyle     lipgloss.Style
	mediumStyle   lipgloss.Style
	lowStyle      lipgloss.Style
	pendingStyle  lipgloss.Style
	progressStyle lipgloss.Style
	doneStyle     lipgloss.Style
	overdueStyle  lipgloss.Style
}

// NewTheme creates a Theme bound to out. If noColor is true, NO_COLOR is set,
// TERM=dumb, or out is not a terminal, ANSI escape codes are omitted.
func NewTheme(out io.Writer, noColor bool) *Theme {
	renderer := lipgloss.NewRenderer(out)
	enabled := !noColor && shouldUseColor(out)

	return &Theme{
		colorEnabled: enabled,
		renderer:     renderer,

		bannerStyle:   renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		headingStyle:  renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("75")),
		mutedStyle:    renderer.NewStyle().Foreground(lipgloss.Color("244")),
		labelStyle:    renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("252")),
		successStyle:  renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),
		errorStyle:    renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("196")),
		warningStyle:  renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		infoStyle:     renderer.NewStyle().Foreground(lipgloss.Color("39")),
		highStyle:     renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("196")),
		mediumStyle:   renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("214")),
		lowStyle:      renderer.NewStyle().Foreground(lipgloss.Color("42")),
		pendingStyle:  renderer.NewStyle().Foreground(lipgloss.Color("214")),
		progressStyle: renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		doneStyle:     renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("42")),
		overdueStyle:  renderer.NewStyle().Bold(true).Foreground(lipgloss.Color("196")),
	}
}

// ColorEnabled reports whether ANSI styling is active.
func (t *Theme) ColorEnabled() bool {
	return t.colorEnabled
}

func (t *Theme) render(style lipgloss.Style, text string) string {
	if !t.colorEnabled {
		return text
	}
	return style.Render(text)
}

func (t *Theme) Banner(text string) string  { return t.render(t.bannerStyle, text) }
func (t *Theme) Heading(text string) string { return t.render(t.headingStyle, text) }
func (t *Theme) Muted(text string) string   { return t.render(t.mutedStyle, text) }
func (t *Theme) Label(text string) string   { return t.render(t.labelStyle, text) }
func (t *Theme) Success(text string) string { return t.render(t.successStyle, text) }
func (t *Theme) Error(text string) string   { return t.render(t.errorStyle, text) }
func (t *Theme) Warning(text string) string { return t.render(t.warningStyle, text) }
func (t *Theme) Info(text string) string    { return t.render(t.infoStyle, text) }
func (t *Theme) Overdue(text string) string { return t.render(t.overdueStyle, text) }
func (t *Theme) Priority(p models.Priority) string {
	label := p.Display()
	switch p {
	case models.PriorityHigh:
		return t.render(t.highStyle, label)
	case models.PriorityMedium:
		return t.render(t.mediumStyle, label)
	case models.PriorityLow:
		return t.render(t.lowStyle, label)
	default:
		return label
	}
}

func (t *Theme) Status(s models.Status) string {
	label := s.Display()
	switch s {
	case models.StatusCompleted:
		return t.render(t.doneStyle, label)
	case models.StatusInProgress:
		return t.render(t.progressStyle, label)
	case models.StatusPending:
		return t.render(t.pendingStyle, label)
	default:
		return label
	}
}

func shouldUseColor(out io.Writer) bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	if strings.EqualFold(os.Getenv("TERM"), "dumb") {
		return false
	}
	f, ok := out.(*os.File)
	if !ok {
		return false
	}
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}

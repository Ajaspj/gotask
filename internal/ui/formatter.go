package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/gotask/gotask/internal/models"
)

const (
	displayDateFormat     = "2006-01-02"
	displayDateTimeFormat = "2006-01-02 15:04:05"
	bannerWidth           = 37
)

// FormatBanner returns the branded GoTask CLI header banner.
func (t *Theme) FormatBanner() string {
	line := strings.Repeat("=", bannerWidth)
	lines := []string{
		t.Banner(line),
		t.Banner("          G O T A S K"),
		t.Muted("       CLI TASK MANAGER"),
		t.Banner(line),
	}
	return strings.Join(lines, "\n")
}

// FormatSuccess formats a confirmation message.
func (t *Theme) FormatSuccess(msg string) string {
	return fmt.Sprintf("%s %s", t.Success("[OK]"), msg)
}

// FormatWarning formats a warning message.
func (t *Theme) FormatWarning(msg string) string {
	return fmt.Sprintf("%s %s", t.Warning("[WARN]"), msg)
}

// FormatError formats an error message for user-facing stderr output.
func (t *Theme) FormatError(err error) string {
	return fmt.Sprintf("%s %s", t.Error("Error:"), err.Error())
}

// FormatDueDate formats an optional due date for display, highlighting overdue dates.
func (t *Theme) FormatDueDate(task models.Task, now time.Time) string {
	if task.DueDate == nil {
		return t.Muted("-")
	}
	formatted := task.DueDate.In(now.Location()).Format(displayDateFormat)
	if task.IsOverdue(now) {
		return t.Overdue(formatted + " (OVERDUE)")
	}
	return formatted
}

// FormatTaskDetails renders a detailed single-task view including description and timestamps.
func (t *Theme) FormatTaskDetails(task *models.Task, now time.Time) string {
	var b strings.Builder

	b.WriteString(t.FormatBanner())
	b.WriteString("\n\n")
	b.WriteString(t.Heading(fmt.Sprintf("Task #%d", task.ID)))
	b.WriteString("\n")
	b.WriteString(t.Muted(strings.Repeat("-", bannerWidth)))
	b.WriteString("\n")

	writeField := func(label, value string) {
		fmt.Fprintf(&b, "%-14s %s\n", t.Label(label+":"), value)
	}

	writeField("ID", fmt.Sprintf("%d", task.ID))
	writeField("Title", task.Title)

	desc := task.Description
	if strings.TrimSpace(desc) == "" {
		desc = t.Muted("(none)")
	}
	writeField("Description", desc)
	writeField("Priority", t.Priority(task.Priority))
	writeField("Status", t.Status(task.Status))
	writeField("Due Date", t.FormatDueDate(*task, now))
	writeField("Created At", task.CreatedAt.In(now.Location()).Format(displayDateTimeFormat))
	writeField("Updated At", task.UpdatedAt.In(now.Location()).Format(displayDateTimeFormat))

	return b.String()
}

// FormatStats renders an attractive summary of task statistics.
func (t *Theme) FormatStats(stats *models.TaskStats) string {
	var b strings.Builder

	b.WriteString(t.FormatBanner())
	b.WriteString("\n\n")
	b.WriteString(t.Heading("Task Statistics"))
	b.WriteString("\n")
	b.WriteString(t.Muted(strings.Repeat("-", bannerWidth)))
	b.WriteString("\n")

	writeRow := func(label, value string) {
		fmt.Fprintf(&b, "%-20s %s\n", t.Label(label+":"), value)
	}

	writeRow("Total Tasks", fmt.Sprintf("%d", stats.Total))
	writeRow("Pending", t.Status(models.StatusPending)+fmt.Sprintf(" (%d)", stats.Pending))
	writeRow("In Progress", t.Status(models.StatusInProgress)+fmt.Sprintf(" (%d)", stats.InProgress))
	writeRow("Completed", t.Status(models.StatusCompleted)+fmt.Sprintf(" (%d)", stats.Completed))
	writeRow("High Priority", t.Priority(models.PriorityHigh)+fmt.Sprintf(" (%d)", stats.HighPriority))

	overdueStr := fmt.Sprintf("%d", stats.Overdue)
	if stats.Overdue > 0 {
		overdueStr = t.Overdue(overdueStr)
	}
	writeRow("Overdue", overdueStr)
	writeRow("Completion Rate", fmt.Sprintf("%.1f%%", stats.CompletionRate))

	b.WriteString("\n")
	b.WriteString(t.formatProgressBar(stats.CompletionRate, 24))
	b.WriteString("\n")

	return b.String()
}

func (t *Theme) formatProgressBar(percent float64, width int) string {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	filled := int((percent / 100.0) * float64(width))
	if filled > width {
		filled = width
	}
	empty := width - filled
	bar := t.Success(strings.Repeat("#", filled)) + t.Muted(strings.Repeat("-", empty))
	return fmt.Sprintf("Progress: [%s] %.1f%%", bar, percent)
}

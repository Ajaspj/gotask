package ui

import (
	"fmt"
	"io"
	"time"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"

	"github.com/gotask/gotask/internal/models"
)

// RenderTaskTable writes a formatted terminal table of tasks to out.
// Displays ID, Title, Priority, Status, and Due Date with theme-aware styling.
func (t *Theme) RenderTaskTable(out io.Writer, tasks []models.Task, now time.Time) error {
	headers := []string{"ID", "TITLE", "PRIORITY", "STATUS", "DUE DATE"}

	table := tablewriter.NewTable(
		out,
		tablewriter.WithHeader(headers),
		tablewriter.WithHeaderAlignment(tw.AlignLeft),
		tablewriter.WithRowAlignment(tw.AlignLeft),
		tablewriter.WithHeaderAutoFormat(tw.Off),
		tablewriter.WithRendition(tw.Rendition{
			Borders: tw.Border{
				Left:   tw.Off,
				Right:  tw.Off,
				Top:    tw.On,
				Bottom: tw.On,
			},
			Symbols: tw.NewSymbols(tw.StyleLight),
			Settings: tw.Settings{
				Separators: tw.Separators{
					ShowHeader:     tw.On,
					ShowFooter:     tw.Off,
					BetweenRows:    tw.Off,
					BetweenColumns: tw.Off,
				},
				Lines: tw.Lines{
					ShowTop:        tw.On,
					ShowBottom:     tw.On,
					ShowHeaderLine: tw.On,
					ShowFooterLine: tw.Off,
				},
			},
		}),
	)

	for _, task := range tasks {
		row := []string{
			fmt.Sprintf("%d", task.ID),
			truncateTitle(task.Title, 44),
			t.Priority(task.Priority),
			t.Status(task.Status),
			t.FormatDueDate(task, now),
		}
		if err := table.Append(row); err != nil {
			return fmt.Errorf("append table row for task %d: %w", task.ID, err)
		}
	}

	if err := table.Render(); err != nil {
		return fmt.Errorf("render task table: %w", err)
	}
	return nil
}

func truncateTitle(title string, maxRunes int) string {
	runes := []rune(title)
	if len(runes) <= maxRunes {
		return title
	}
	if maxRunes <= 3 {
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-3]) + "..."
}


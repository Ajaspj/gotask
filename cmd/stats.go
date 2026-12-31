package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newStatsCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "stats",
		Short:   "Display task statistics",
		Long:    "Show aggregated task counts including total, pending, in-progress, completed, high-priority, overdue, and completion rate.",
		Example: "  gotask stats",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			stats, err := app.service.GetStats(app.cmdContext(cmd))
			if err != nil {
				return err
			}

			_, _ = fmt.Fprint(app.out, app.theme.FormatStats(stats))
			return nil
		},
	}
}

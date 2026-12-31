package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newSearchCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "search <query>",
		Short:   "Search tasks by title or description",
		Long:    "Search all tasks using case-insensitive matching against titles and descriptions.",
		Example: `  gotask search "Go"`,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			tasks, err := app.service.SearchTasks(app.cmdContext(cmd), query)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintln(app.out, app.theme.FormatBanner())
			_, _ = fmt.Fprintln(app.out)

			if len(tasks) == 0 {
				_, _ = fmt.Fprintln(app.out, app.theme.Muted(fmt.Sprintf("No tasks found matching %q.", query)))
				return nil
			}

			_, _ = fmt.Fprintf(app.out, "%s %q\n\n", app.theme.Heading("Search results for:"), query)
			if err := app.theme.RenderTaskTable(app.out, tasks, app.clock()); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(app.out, "\n%s %d\n", app.theme.Label("Matched Tasks:"), len(tasks))
			return nil
		},
	}
}

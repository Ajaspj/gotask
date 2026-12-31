package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCmd(app *App) *cobra.Command {
	var (
		statusFilter   string
		priorityFilter string
	)

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks",
		Long:  "Display tasks in a formatted terminal table with optional filtering by status and priority.",
		Example: `  gotask list
  gotask list --status pending
  gotask list --status completed
  gotask list --priority high
  gotask list --status in_progress --priority high`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			tasks, err := app.service.ListTasks(app.cmdContext(cmd), statusFilter, priorityFilter)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprintln(app.out, app.theme.FormatBanner())
			_, _ = fmt.Fprintln(app.out)

			if len(tasks) == 0 {
				if statusFilter != "" || priorityFilter != "" {
					_, _ = fmt.Fprintln(app.out, app.theme.Muted("No tasks match the specified filters."))
				} else {
					_, _ = fmt.Fprintln(app.out, app.theme.Muted(`No tasks found. Add your first task with: gotask add "Your task title"`))
				}
				return nil
			}

			if err := app.theme.RenderTaskTable(app.out, tasks, app.clock()); err != nil {
				return err
			}
			_, _ = fmt.Fprintf(app.out, "\n%s %d\n", app.theme.Label("Total Tasks:"), len(tasks))
			return nil
		},
	}

	cmd.Flags().StringVarP(&statusFilter, "status", "s", "", "Filter by status: pending, in_progress, completed")
	cmd.Flags().StringVarP(&priorityFilter, "priority", "p", "", "Filter by priority: low, medium, high")

	return cmd
}

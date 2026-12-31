package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotask/gotask/internal/service"
)

func newUpdateCmd(app *App) *cobra.Command {
	var (
		title       string
		description string
		priority    string
		status      string
		dueDate     string
	)

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update an existing task",
		Long:  "Update one or more fields of an existing task. Only explicitly provided flags are modified. Pass --due \"\" to clear a due date.",
		Example: `  gotask update 1 --title "Master Go Programming" --priority high
  gotask update 1 --status in_progress
  gotask update 1 --due 2027-02-01 --description "Updated notes"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := service.ParseTaskID(args[0])
			if err != nil {
				return err
			}

			var input service.UpdateTaskInput
			if cmd.Flags().Changed("title") {
				input.Title = &title
			}
			if cmd.Flags().Changed("description") {
				input.Description = &description
			}
			if cmd.Flags().Changed("priority") {
				input.Priority = &priority
			}
			if cmd.Flags().Changed("status") {
				input.Status = &status
			}
			if cmd.Flags().Changed("due") {
				input.DueDate = &dueDate
			}

			task, err := app.service.UpdateTask(app.cmdContext(cmd), id, input)
			if err != nil {
				return err
			}

			msg := fmt.Sprintf("Task #%d updated successfully: %s [%s | %s]",
				task.ID, task.Title, app.theme.Priority(task.Priority), app.theme.Status(task.Status))
			_, _ = fmt.Fprintln(app.out, app.theme.FormatSuccess(msg))
			return nil
		},
	}

	cmd.Flags().StringVarP(&title, "title", "t", "", "New task title")
	cmd.Flags().StringVarP(&description, "description", "d", "", "New task description")
	cmd.Flags().StringVarP(&priority, "priority", "p", "", "New priority: low, medium, high")
	cmd.Flags().StringVarP(&status, "status", "s", "", "New status: pending, in_progress, completed")
	cmd.Flags().StringVar(&dueDate, "due", "", "New due date (YYYY-MM-DD), or empty string to clear")

	return cmd
}

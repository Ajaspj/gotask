package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotask/gotask/internal/service"
)

func newAddCmd(app *App) *cobra.Command {
	var (
		description string
		priority    string
		dueDate     string
	)

	cmd := &cobra.Command{
		Use:   "add <title>",
		Short: "Add a new task",
		Long:  "Create a new task with a required title and optional description, priority, and due date.",
		Example: `  gotask add "Learn Go"
  gotask add "Learn Go" --priority high --description "Study Go concurrency" --due 2027-01-15`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			task, err := app.service.CreateTask(app.cmdContext(cmd), service.CreateTaskInput{
				Title:       args[0],
				Description: description,
				Priority:    priority,
				DueDate:     dueDate,
			})
			if err != nil {
				return err
			}

			msg := fmt.Sprintf("Task added successfully (ID: %d): %s [%s]", task.ID, task.Title, app.theme.Priority(task.Priority))
			_, _ = fmt.Fprintln(app.out, app.theme.FormatSuccess(msg))
			if task.DueDate != nil {
				_, _ = fmt.Fprintf(app.out, "     Due Date: %s\n", app.theme.FormatDueDate(*task, app.clock()))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&description, "description", "d", "", "Optional task description")
	cmd.Flags().StringVarP(&priority, "priority", "p", "medium", "Task priority: low, medium, high")
	cmd.Flags().StringVar(&dueDate, "due", "", "Optional due date in YYYY-MM-DD format")

	return cmd
}

package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotask/gotask/internal/service"
)

func newCompleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "complete <id>",
		Short:   "Mark a task as completed",
		Long:    "Mark the specified task as completed and update its last modified timestamp.",
		Example: "  gotask complete 1",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := service.ParseTaskID(args[0])
			if err != nil {
				return err
			}

			task, err := app.service.CompleteTask(app.cmdContext(cmd), id)
			if err != nil {
				return err
			}

			msg := fmt.Sprintf("Task #%d marked as %s: %s", task.ID, app.theme.Status(task.Status), task.Title)
			_, _ = fmt.Fprintln(app.out, app.theme.FormatSuccess(msg))
			return nil
		},
	}
}

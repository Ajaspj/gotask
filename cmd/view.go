package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/gotask/gotask/internal/service"
)

func newViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "view <id>",
		Short:   "View full details of a task",
		Long:    "Display complete task information including description, priority, status, due date, and timestamps.",
		Example: "  gotask view 1",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := service.ParseTaskID(args[0])
			if err != nil {
				return err
			}

			task, err := app.service.GetTask(app.cmdContext(cmd), id)
			if err != nil {
				return err
			}

			_, _ = fmt.Fprint(app.out, app.theme.FormatTaskDetails(task, app.clock()))
			return nil
		},
	}
}

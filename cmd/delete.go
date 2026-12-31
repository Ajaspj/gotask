package cmd

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/gotask/gotask/internal/service"
)

func newDeleteCmd(app *App) *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a task",
		Long:  "Delete a task by ID. Prompts for confirmation unless --force is supplied.",
		Example: `  gotask delete 1
  gotask delete 1 --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := service.ParseTaskID(args[0])
			if err != nil {
				return err
			}

			ctx := app.cmdContext(cmd)
			task, err := app.service.GetTask(ctx, id)
			if err != nil {
				return err
			}

			if !force {
				_, _ = fmt.Fprintf(app.out, "Are you sure you want to delete task #%d %q? [y/N]: ", task.ID, task.Title)
				reader := bufio.NewReader(app.in)
				answer, readErr := reader.ReadString('\n')
				if readErr != nil && strings.TrimSpace(answer) == "" {
					_, _ = fmt.Fprintln(app.out, app.theme.Muted("Deletion cancelled."))
					return nil
				}
				answer = strings.ToLower(strings.TrimSpace(answer))
				if answer != "y" && answer != "yes" {
					_, _ = fmt.Fprintln(app.out, app.theme.Muted("Deletion cancelled."))
					return nil
				}
			}

			if err := app.service.DeleteTask(ctx, id); err != nil {
				return err
			}

			_, _ = fmt.Fprintln(app.out, app.theme.FormatSuccess(fmt.Sprintf("Task #%d deleted successfully.", id)))
			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "Bypass deletion confirmation prompt")

	return cmd
}

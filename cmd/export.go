package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newExportCmd(app *App) *cobra.Command {
	var (
		format     string
		outputPath string
	)

	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export tasks to a file",
		Long:  "Export all tasks to a formatted, indented JSON file. Supports custom output paths.",
		Example: `  gotask export --format json
  gotask export --format json --output ./exports/my-tasks.json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			target := strings.TrimSpace(outputPath)
			if target == "" {
				target = app.defaultExportPath(format)
			}

			count, resolvedPath, err := app.service.ExportTasks(app.cmdContext(cmd), format, target)
			if err != nil {
				return err
			}

			msg := fmt.Sprintf("Exported %d task(s) to %s", count, resolvedPath)
			_, _ = fmt.Fprintln(app.out, app.theme.FormatSuccess(msg))
			return nil
		},
	}

	cmd.Flags().StringVarP(&format, "format", "f", "json", "Export format (supported: json)")
	cmd.Flags().StringVarP(&outputPath, "output", "o", "", "Custom output file path (defaults to app export directory)")

	return cmd
}

package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/gotask/gotask/internal/config"
	"github.com/gotask/gotask/internal/database"
	"github.com/gotask/gotask/internal/repository"
	"github.com/gotask/gotask/internal/service"
	"github.com/gotask/gotask/internal/ui"
)

const (
	// Version is the semantic version of GoTask.
	Version = "1.0.0"
)

// App holds shared runtime dependencies injected into Cobra commands.
type App struct {
	cfg     *config.Config
	db      *gorm.DB
	service service.TaskService
	theme   *ui.Theme

	in     io.Reader
	out    io.Writer
	errOut io.Writer

	configPath string
	dbPathFlag string
	noColor    bool
	clock      func() time.Time
}

// RootOption customizes the root command runtime (primarily for testing).
type RootOption func(*App)

// WithIO overrides standard input, output, and error streams.
func WithIO(in io.Reader, out, errOut io.Writer) RootOption {
	return func(a *App) {
		if in != nil {
			a.in = in
		}
		if out != nil {
			a.out = out
		}
		if errOut != nil {
			a.errOut = errOut
		}
	}
}

// WithDBPath forces a specific SQLite database path (e.g., temporary DB in tests).
func WithDBPath(path string) RootOption {
	return func(a *App) {
		a.dbPathFlag = path
	}
}

// WithClock overrides the clock used by the service and UI formatters.
func WithClock(clock func() time.Time) RootOption {
	return func(a *App) {
		if clock != nil {
			a.clock = clock
		}
	}
}

// Execute builds the root command, runs it with args, and returns a process exit code.
func Execute(args []string, opts ...RootOption) int {
	app := newDefaultApp()
	for _, opt := range opts {
		opt(app)
	}
	defer func() {
		_ = app.closeDB()
	}()

	rootCmd := newRootCmd(app)
	rootCmd.SetArgs(args)

	if err := rootCmd.Execute(); err != nil {
		theme := app.theme
		if theme == nil {
			theme = ui.NewTheme(app.errOut, app.noColor)
		}
		_, _ = fmt.Fprintln(app.errOut, theme.FormatError(err))
		return 1
	}
	return 0
}

// NewRootCmd constructs a configured Cobra root command with all subcommands attached.
func NewRootCmd(opts ...RootOption) *cobra.Command {
	app := newDefaultApp()
	for _, opt := range opts {
		opt(app)
	}
	return newRootCmd(app)
}

func newDefaultApp() *App {
	return &App{
		in:     os.Stdin,
		out:    os.Stdout,
		errOut: os.Stderr,
		clock:  time.Now,
	}
}

func newRootCmd(app *App) *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "gotask",
		Short: "GoTask is a fast, local CLI task manager backed by SQLite",
		Long: `GoTask is a production-quality command-line task manager built with Go and SQLite.

Manage daily tasks directly from your terminal with priorities, statuses,
due dates, filtering, search, statistics, and JSON export — no server required.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			// Always initialize theme so help/version/error output respects --no-color.
			app.theme = ui.NewTheme(app.out, app.noColor)

			if skipDBInit(cmd) {
				return nil
			}

			cfg, err := config.Load(app.configPath)
			if err != nil {
				return fmt.Errorf("load configuration: %w", err)
			}
			app.cfg = cfg

			noColor := app.noColor || cfg.NoColor
			app.theme = ui.NewTheme(app.out, noColor)

			dbPath := cfg.DBPath
			if strings.TrimSpace(app.dbPathFlag) != "" {
				dbPath = strings.TrimSpace(app.dbPathFlag)
			}

			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}

			db, err := database.Open(ctx, dbPath)
			if err != nil {
				return fmt.Errorf("initialize database: %w", err)
			}
			app.db = db

			repo := repository.NewSQLiteTaskRepository(db)
			app.service = service.NewTaskService(repo, service.WithClock(app.clock))
			return nil
		},
		PersistentPostRunE: func(_ *cobra.Command, _ []string) error {
			return app.closeDB()
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, _ = fmt.Fprintln(app.out, app.theme.FormatBanner())
			_, _ = fmt.Fprintln(app.out)
			return cmd.Help()
		},
	}

	rootCmd.SetIn(app.in)
	rootCmd.SetOut(app.out)
	rootCmd.SetErr(app.errOut)

	rootCmd.PersistentFlags().StringVar(&app.configPath, "config", "", "Path to optional JSON configuration file (env: GOTASK_CONFIG)")
	rootCmd.PersistentFlags().StringVar(&app.dbPathFlag, "db", app.dbPathFlag, "Override SQLite database file path (env: GOTASK_DB_PATH)")
	rootCmd.PersistentFlags().BoolVar(&app.noColor, "no-color", false, "Disable colored terminal output (env: NO_COLOR, GOTASK_NO_COLOR)")

	rootCmd.AddCommand(
		newAddCmd(app),
		newListCmd(app),
		newViewCmd(app),
		newUpdateCmd(app),
		newCompleteCmd(app),
		newDeleteCmd(app),
		newSearchCmd(app),
		newStatsCmd(app),
		newExportCmd(app),
		newVersionCmd(app),
	)

	return rootCmd
}

func skipDBInit(cmd *cobra.Command) bool {
	if cmd == nil {
		return true
	}
	name := cmd.Name()
	switch name {
	case "gotask", "version", "help", "completion":
		return true
	}
	if cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
		return true
	}
	return false
}

func (a *App) defaultExportPath(format string) string {
	ext := strings.ToLower(strings.TrimSpace(format))
	if ext == "" {
		ext = "json"
	}
	dir := "exports"
	if a.cfg != nil && strings.TrimSpace(a.cfg.ExportDir) != "" {
		dir = a.cfg.ExportDir
	}
	filename := fmt.Sprintf("tasks_%s.%s", a.clock().Format("20060102_150405"), ext)
	return filepath.Join(dir, filename)
}

func (a *App) closeDB() error {
	if a.db == nil {
		return nil
	}
	err := database.Close(a.db)
	a.db = nil
	return err
}

func (a *App) cmdContext(cmd *cobra.Command) context.Context {
	if cmd != nil && cmd.Context() != nil {
		return cmd.Context()
	}
	return context.Background()
}

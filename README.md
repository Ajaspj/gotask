# GoTask

A fast, modular, production-quality command-line task manager built with **Go** and **SQLite**. Manage daily tasks directly from your terminal with priorities, statuses, due dates, filtering, search, statistics, and JSON export — no external server required.

```
=====================================
          G O T A S K
       CLI TASK MANAGER
=====================================

────────────────────────────────────────────────────────────────
  ID  TITLE             PRIORITY  STATUS       DUE DATE
────────────────────────────────────────────────────────────────
  1   Learn Go          HIGH      PENDING      2027-01-15
  2   Build REST API    MEDIUM    COMPLETED    -
  3   Study Goroutines  HIGH      IN PROGRESS  2027-01-20
────────────────────────────────────────────────────────────────

Total Tasks: 3
```

## Features

- **Clean Layered Architecture**: Strict separation between CLI commands (`cmd`), business logic (`internal/service`), persistence (`internal/repository`), database lifecycle (`internal/database`), configuration (`internal/config`), models (`internal/models`), and presentation (`internal/ui`).
- **Local SQLite Storage (Pure Go)**: Uses GORM with `glebarez/sqlite` (`CGO_ENABLED=0`), enabling zero-dependency cross-compilation across Windows, Linux, and macOS without a C compiler.
- **Automatic Setup & Migrations**: Creates the OS-appropriate application data directory and runs GORM `AutoMigrate` automatically on startup.
- **Rich Task Lifecycle**: Add, list, filter, view, update (partial updates only), complete, delete (with confirmation or `--force`), and case-insensitive search.
- **Statistics Dashboard**: Tracks total, pending, in-progress, completed, high-priority, overdue tasks, and completion rate with a visual progress bar.
- **JSON Export**: Exports all tasks to readable, indented JSON with customizable output paths.
- **Terminal Styling with Fallback**: Uses Lipgloss and Tablewriter with priority/status colors and clean fallback when ANSI colors are disabled (`--no-color`, `NO_COLOR`, `TERM=dumb`, or non-TTY output).
- **Flexible Configuration**: Supports defaults, optional JSON config file, and environment variable overrides.
- **Unit & Integration Tests**: Separate unit tests (in-memory fake repository) and SQLite/CLI integration tests (isolated temporary databases).

## Architecture & Folder Structure

```text
gotask/
├── cmd/
│   ├── root.go          # Root command, dependency injection, persistent flags
│   ├── add.go           # gotask add
│   ├── list.go          # gotask list
│   ├── view.go          # gotask view
│   ├── update.go        # gotask update
│   ├── delete.go        # gotask delete
│   ├── complete.go      # gotask complete
│   ├── search.go        # gotask search
│   ├── stats.go         # gotask stats
│   ├── export.go        # gotask export
│   └── version.go       # gotask version
├── internal/
│   ├── models/
│   │   ├── task.go      # Task struct, Priority/Status enums, sentinel errors
│   │   └── task_test.go # Model unit tests
│   ├── config/
│   │   └── config.go    # User config directory, JSON config, env overrides
│   ├── database/
│   │   └── sqlite.go    # SQLite connection, pragmas, AutoMigrate
│   ├── repository/
│   │   └── task_repository.go # Repository interface & GORM SQLite impl
│   ├── service/
│   │   ├── task_service.go      # Business logic, validation, stats, export
│   │   └── task_service_test.go # Service unit tests (mock repo)
│   └── ui/
│       ├── colors.go    # Lipgloss theme & TTY/NO_COLOR detection
│       ├── formatter.go # Banner, details, stats, status/error formatting
│       └── table.go     # Tablewriter terminal table renderer
├── exports/             # Local export directory placeholder
├── tests/
│   └── integration_test.go # SQLite, config & end-to-end CLI tests
├── main.go              # Entry point
├── go.mod
├── go.sum
├── README.md
└── .gitignore
```

## Installation & Build

### Prerequisites

- Go 1.22+ (tested with Go 1.27.0)
- No C compiler (`gcc`) required (`CGO_ENABLED=0` pure-Go SQLite)

### Build from Source

**Windows (PowerShell):**
```powershell
go build -o gotask.exe .
```

**Linux:**
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o gotask .
```

**macOS (Apple Silicon / Intel):**
```bash
# Apple Silicon
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o gotask .

# Intel
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -o gotask .
```

### Cross-Compile from Windows PowerShell

```powershell
# Linux (amd64)
$env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -o dist/gotask-linux-amd64 .

# macOS (arm64)
$env:CGO_ENABLED="0"; $env:GOOS="darwin"; $env:GOARCH="arm64"; go build -o dist/gotask-darwin-arm64 .

# Windows (amd64)
$env:CGO_ENABLED="0"; $env:GOOS="windows"; $env:GOARCH="amd64"; go build -o dist/gotask.exe .
```

### Install Globally & Add to PATH

**Using `go install`:**
```bash
go install .
```
Ensure Go's bin directory (`go env GOPATH`\bin) is in your `PATH`.

**Windows PowerShell (adding a custom binary directory to your user `PATH`):**
```powershell
$binDir = "$HOME\bin"
New-Item -ItemType Directory -Force -Path $binDir | Out-Null
Copy-Item .\gotask.exe "$binDir\gotask.exe" -Force
$currentPath = [Environment]::GetEnvironmentVariable("Path", "User")
if ($currentPath -notlike "*$binDir*") {
    [Environment]::SetEnvironmentVariable("Path", "$currentPath;$binDir", "User")
}
```
Restart your terminal and run `gotask version`.

**Linux / macOS:**
```bash
sudo mv gotask /usr/local/bin/gotask
chmod +x /usr/local/bin/gotask
```

## Usage

### Add a Task
```powershell
gotask add "Learn Go" --priority high --description "Study Go concurrency" --due 2027-01-15
gotask add "Write documentation"
```
- `--priority`, `-p`: `low`, `medium` (default), or `high`
- `--description`, `-d`: Optional notes
- `--due`: Optional due date in `YYYY-MM-DD` format

### List Tasks
```powershell
gotask list
gotask list --status pending
gotask list --status completed
gotask list --priority high
gotask list --status in_progress --priority high
```

### View Task Details
```powershell
gotask view 1
```

### Update a Task
Only explicitly provided flags are updated. Pass `--due ""` to clear a due date.
```powershell
gotask update 1 --title "Master Go Programming" --priority high
gotask update 1 --status in_progress
gotask update 1 --description "Updated notes" --due 2027-02-01
gotask update 1 --due ""
```

### Complete a Task
```powershell
gotask complete 1
```

### Delete a Task
Prompts for confirmation unless `--force` (`-f`) is specified:
```powershell
gotask delete 1
gotask delete 1 --force
```

### Search Tasks
Case-insensitive match against task titles and descriptions:
```powershell
gotask search "Go"
```

### View Statistics
```powershell
gotask stats
```

### Export Tasks to JSON
Exports all tasks as readable, indented JSON. If `--output` is omitted, a timestamped file is written inside the configured export directory.
```powershell
gotask export --format json
gotask export --format json --output ./exports/tasks.json
```

### Version & Help
```powershell
gotask version
gotask --help
gotask update --help
```

## Configuration

By default, GoTask stores data inside your OS user configuration directory (never in arbitrary working directories):

| Platform | Default Data Directory |
|----------|------------------------|
| Windows  | `%AppData%\gotask\` |
| macOS    | `~/Library/Application Support/gotask/` |
| Linux    | `~/.config/gotask/` (or `$XDG_CONFIG_HOME/gotask/`) |

Default files:
- Database: `<data-dir>/gotask.db`
- Optional config: `<data-dir>/config.json`
- Default export directory: `<data-dir>/exports/`

### Optional `config.json`

```json
{
  "db_path": "/custom/path/gotask.db",
  "export_dir": "/custom/path/exports",
  "no_color": false
}
```

### Precedence Order

1. CLI flags (`--db`, `--config`, `--no-color`)
2. Environment variables (`GOTASK_DB_PATH`, `GOTASK_CONFIG`, `GOTASK_EXPORT_DIR`, `GOTASK_NO_COLOR`, `NO_COLOR`)
3. Configuration file (`config.json`)
4. Built-in defaults

## Development & Testing

```powershell
# Format code
gofmt -w .

# Vet code
go vet ./...

# Run unit and integration tests
go test -v ./...

# Tidy dependencies
go mod tidy
```

## License

MIT


package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotask/gotask/cmd"
	"github.com/gotask/gotask/internal/config"
	"github.com/gotask/gotask/internal/database"
	"github.com/gotask/gotask/internal/models"
	"github.com/gotask/gotask/internal/repository"
	"github.com/gotask/gotask/internal/service"
)

func runCLI(t *testing.T, dbPath string, stdin string, clock time.Time, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	fullArgs := append([]string{"--no-color"}, args...)
	code := cmd.Execute(
		fullArgs,
		cmd.WithDBPath(dbPath),
		cmd.WithIO(strings.NewReader(stdin), &stdout, &stderr),
		cmd.WithClock(func() time.Time { return clock }),
	)
	return code, stdout.String(), stderr.String()
}

func TestConfigFileAndEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	customDB := filepath.Join(dir, "from-file.db")
	envDB := filepath.Join(dir, "from-env.db")

	raw := `{"db_path": "` + filepath.ToSlash(customDB) + `", "export_dir": "custom_exports", "no_color": true}`
	if err := os.WriteFile(cfgPath, []byte(raw), 0o644); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	t.Setenv(config.EnvDBPath, "")
	t.Setenv(config.EnvNoColor, "")

	cfg, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	if filepath.ToSlash(cfg.DBPath) != filepath.ToSlash(customDB) {
		t.Fatalf("DBPath = %q, want %q", cfg.DBPath, customDB)
	}
	if !cfg.NoColor {
		t.Fatalf("expected NoColor=true from config file")
	}

	t.Setenv(config.EnvDBPath, envDB)
	cfg2, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config.Load with env override failed: %v", err)
	}
	if cfg2.DBPath != envDB {
		t.Fatalf("DBPath env override = %q, want %q", cfg2.DBPath, envDB)
	}
}

func TestRepositoryAndServiceSQLiteLifecycle(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "gotask_test.db")
	fixedNow := time.Date(2026, 8, 10, 9, 0, 0, 0, time.Local)

	db, err := database.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close(db)
	})

	repo := repository.NewSQLiteTaskRepository(db)
	svc := service.NewTaskService(repo, service.WithClock(func() time.Time { return fixedNow }))

	// Create tasks
	t1, err := svc.CreateTask(ctx, service.CreateTaskInput{
		Title:       "Learn Go",
		Description: "Study Go concurrency 100%",
		Priority:    "high",
		DueDate:     "2026-08-01",
	})
	if err != nil {
		t.Fatalf("CreateTask t1: %v", err)
	}
	t2, err := svc.CreateTask(ctx, service.CreateTaskInput{
		Title:       "Build CLI",
		Description: "Use Cobra and SQLite",
		Priority:    "medium",
		DueDate:     "2026-09-01",
	})
	if err != nil {
		t.Fatalf("CreateTask t2: %v", err)
	}

	// Verify literal wildcard search does not match everything
	percentMatches, err := svc.SearchTasks(ctx, "100%")
	if err != nil {
		t.Fatalf("SearchTasks wildcard: %v", err)
	}
	if len(percentMatches) != 1 || percentMatches[0].ID != t1.ID {
		t.Fatalf("expected only t1 for literal '100%%', got %+v", percentMatches)
	}

	// Update only title on t1
	newTitle := "Master Go Programming"
	updated, err := svc.UpdateTask(ctx, t1.ID, service.UpdateTaskInput{Title: &newTitle})
	if err != nil {
		t.Fatalf("UpdateTask: %v", err)
	}
	if updated.Title != newTitle || updated.Priority != models.PriorityHigh || updated.Description != "Study Go concurrency 100%" {
		t.Fatalf("partial update corrupted fields: %+v", updated)
	}

	// Complete t2
	completed, err := svc.CompleteTask(ctx, t2.ID)
	if err != nil {
		t.Fatalf("CompleteTask: %v", err)
	}
	if completed.Status != models.StatusCompleted {
		t.Fatalf("expected completed status, got %s", completed.Status)
	}

	// Filter check
	highTasks, err := svc.ListTasks(ctx, "", "high")
	if err != nil || len(highTasks) != 1 || highTasks[0].ID != t1.ID {
		t.Fatalf("ListTasks high filter mismatch: %+v (err=%v)", highTasks, err)
	}
	doneTasks, err := svc.ListTasks(ctx, "completed", "")
	if err != nil || len(doneTasks) != 1 || doneTasks[0].ID != t2.ID {
		t.Fatalf("ListTasks completed filter mismatch: %+v (err=%v)", doneTasks, err)
	}

	// Stats check
	stats, err := svc.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats: %v", err)
	}
	if stats.Total != 2 || stats.Pending != 1 || stats.Completed != 1 || stats.HighPriority != 1 || stats.Overdue != 1 || stats.CompletionRate != 50.0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// Delete & missing record handling
	if err := svc.DeleteTask(ctx, t2.ID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	if _, err := svc.GetTask(ctx, t2.ID); !errors.Is(err, models.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound after delete, got %v", err)
	}
	if err := svc.DeleteTask(ctx, 999); !errors.Is(err, models.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound for missing delete, got %v", err)
	}
}

func TestCLIEndToEndWorkflow(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "cli_test.db")
	exportPath := filepath.Join(dir, "out", "tasks.json")
	now := time.Date(2026, 8, 10, 12, 0, 0, 0, time.Local)

	// 1. Version command
	code, out, errOut := runCLI(t, dbPath, "", now, "version")
	if code != 0 || errOut != "" || !strings.Contains(out, "GoTask v1.0.0") {
		t.Fatalf("version failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// 2. Empty list
	code, out, errOut = runCLI(t, dbPath, "", now, "list")
	if code != 0 || !strings.Contains(out, "No tasks found") {
		t.Fatalf("empty list failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// 3. Add tasks
	code, out, errOut = runCLI(t, dbPath, "", now,
		"add", "Learn Go", "--priority", "high", "--description", "Study Go concurrency", "--due", "2026-08-05")
	if code != 0 || !strings.Contains(out, "ID: 1") {
		t.Fatalf("add #1 failed: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = runCLI(t, dbPath, "", now,
		"add", "Build REST API", "--priority", "medium", "--due", "2027-01-15")
	if code != 0 || !strings.Contains(out, "ID: 2") {
		t.Fatalf("add #2 failed: code=%d out=%q err=%q", code, out, errOut)
	}

	// 4. Error handling on invalid inputs
	for _, badArgs := range [][]string{
		{"add", ""},
		{"add", "Bad", "--priority", "urgent"},
		{"add", "Bad", "--due", "2027-99-99"},
		{"view", "abc"},
		{"view", "99"},
		{"update", "1", "--status", "done"},
		{"export", "--format", "csv"},
	} {
		code, _, errOut = runCLI(t, dbPath, "", now, badArgs...)
		if code == 0 || !strings.Contains(errOut, "Error:") {
			t.Fatalf("expected failure for %v, got code=%d err=%q", badArgs, code, errOut)
		}
	}

	// 5. List & filter
	code, out, _ = runCLI(t, dbPath, "", now, "list")
	if code != 0 || !strings.Contains(out, "Learn Go") || !strings.Contains(out, "Build REST API") || !strings.Contains(out, "Total Tasks: 2") {
		t.Fatalf("list failed: code=%d out=%q", code, out)
	}
	code, out, _ = runCLI(t, dbPath, "", now, "list", "--priority", "high")
	if code != 0 || !strings.Contains(out, "Learn Go") || strings.Contains(out, "Build REST API") {
		t.Fatalf("list --priority high failed: code=%d out=%q", code, out)
	}

	// 6. View task
	code, out, _ = runCLI(t, dbPath, "", now, "view", "1")
	if code != 0 || !strings.Contains(out, "Study Go concurrency") || !strings.Contains(out, "OVERDUE") {
		t.Fatalf("view #1 failed: code=%d out=%q", code, out)
	}

	// 7. Update task
	code, out, _ = runCLI(t, dbPath, "", now, "update", "1", "--title", "Master Go Programming", "--status", "in_progress")
	if code != 0 || !strings.Contains(out, "Master Go Programming") {
		t.Fatalf("update #1 failed: code=%d out=%q", code, out)
	}

	// 8. Complete task
	code, out, _ = runCLI(t, dbPath, "", now, "complete", "2")
	if code != 0 || !strings.Contains(out, "COMPLETED") {
		t.Fatalf("complete #2 failed: code=%d out=%q", code, out)
	}

	// 9. Search tasks (case-insensitive)
	code, out, _ = runCLI(t, dbPath, "", now, "search", "concurrency")
	if code != 0 || !strings.Contains(out, "Master Go Programming") || strings.Contains(out, "Build REST API") {
		t.Fatalf("search failed: code=%d out=%q", code, out)
	}

	// 10. Stats
	code, out, _ = runCLI(t, dbPath, "", now, "stats")
	if code != 0 || !strings.Contains(out, "50.0%") || !strings.Contains(out, "Overdue:") {
		t.Fatalf("stats failed: code=%d out=%q", code, out)
	}

	// 11. Export JSON
	code, out, errOut = runCLI(t, dbPath, "", now, "export", "--format", "json", "--output", exportPath)
	if code != 0 || !strings.Contains(out, "Exported 2 task(s)") {
		t.Fatalf("export failed: code=%d out=%q err=%q", code, out, errOut)
	}
	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatalf("read exported json: %v", err)
	}
	var payload struct {
		Total int           `json:"total"`
		Tasks []models.Task `json:"tasks"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("parse exported json: %v", err)
	}
	if payload.Total != 2 || len(payload.Tasks) != 2 {
		t.Fatalf("unexpected exported payload: %+v", payload)
	}

	// 12. Delete cancellation
	code, out, _ = runCLI(t, dbPath, "n\n", now, "delete", "1")
	if code != 0 || !strings.Contains(out, "Deletion cancelled") {
		t.Fatalf("delete cancel failed: code=%d out=%q", code, out)
	}

	// 13. Delete confirmed with 'y'
	code, out, _ = runCLI(t, dbPath, "y\n", now, "delete", "1")
	if code != 0 || !strings.Contains(out, "deleted successfully") {
		t.Fatalf("delete confirm failed: code=%d out=%q", code, out)
	}

	// 14. Delete with --force
	code, out, _ = runCLI(t, dbPath, "", now, "delete", "2", "--force")
	if code != 0 || !strings.Contains(out, "deleted successfully") {
		t.Fatalf("delete --force failed: code=%d out=%q", code, out)
	}

	// Verify empty again
	code, out, _ = runCLI(t, dbPath, "", now, "list")
	if code != 0 || !strings.Contains(out, "No tasks found") {
		t.Fatalf("expected empty list after deletes: code=%d out=%q", code, out)
	}
}


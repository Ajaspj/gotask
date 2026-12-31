package service_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gotask/gotask/internal/models"
	"github.com/gotask/gotask/internal/service"
)

// fakeTaskRepo is an in-memory repository used strictly for unit tests.
type fakeTaskRepo struct {
	nextID uint
	tasks  map[uint]models.Task
}

func newFakeTaskRepo() *fakeTaskRepo {
	return &fakeTaskRepo{
		nextID: 1,
		tasks:  make(map[uint]models.Task),
	}
}

func (f *fakeTaskRepo) Create(_ context.Context, task *models.Task) error {
	now := time.Now()
	task.ID = f.nextID
	f.nextID++
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	if task.UpdatedAt.IsZero() {
		task.UpdatedAt = now
	}
	f.tasks[task.ID] = *task
	return nil
}

func (f *fakeTaskRepo) GetByID(_ context.Context, id uint) (*models.Task, error) {
	t, ok := f.tasks[id]
	if !ok {
		return nil, fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, id)
	}
	copied := t
	return &copied, nil
}

func (f *fakeTaskRepo) List(_ context.Context, filter models.TaskFilter) ([]models.Task, error) {
	var result []models.Task
	for id := uint(1); id < f.nextID; id++ {
		t, ok := f.tasks[id]
		if !ok {
			continue
		}
		if filter.Status != nil && t.Status != *filter.Status {
			continue
		}
		if filter.Priority != nil && t.Priority != *filter.Priority {
			continue
		}
		result = append(result, t)
	}
	return result, nil
}

func (f *fakeTaskRepo) ListAll(ctx context.Context) ([]models.Task, error) {
	return f.List(ctx, models.TaskFilter{})
}

func (f *fakeTaskRepo) Update(_ context.Context, task *models.Task) error {
	if _, ok := f.tasks[task.ID]; !ok {
		return fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, task.ID)
	}
	f.tasks[task.ID] = *task
	return nil
}

func (f *fakeTaskRepo) Delete(_ context.Context, id uint) error {
	if _, ok := f.tasks[id]; !ok {
		return fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, id)
	}
	delete(f.tasks, id)
	return nil
}

func (f *fakeTaskRepo) Search(_ context.Context, query string) ([]models.Task, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	var result []models.Task
	for id := uint(1); id < f.nextID; id++ {
		t, ok := f.tasks[id]
		if !ok {
			continue
		}
		if strings.Contains(strings.ToLower(t.Title), q) || strings.Contains(strings.ToLower(t.Description), q) {
			result = append(result, t)
		}
	}
	return result, nil
}

func strPtr(s string) *string { return &s }

func TestParseTaskID(t *testing.T) {
	tests := []struct {
		input   string
		want    uint
		wantErr bool
	}{
		{"1", 1, false},
		{" 42 ", 42, false},
		{"0", 0, true},
		{"-3", 0, true},
		{"abc", 0, true},
		{"", 0, true},
	}

	for _, tc := range tests {
		got, err := service.ParseTaskID(tc.input)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseTaskID(%q) err=%v, wantErr=%v", tc.input, err, tc.wantErr)
		}
		if !tc.wantErr && got != tc.want {
			t.Fatalf("ParseTaskID(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestParseDueDate(t *testing.T) {
	if d, err := service.ParseDueDate(""); err != nil || d != nil {
		t.Fatalf("expected nil date for empty string, got (%v, %v)", d, err)
	}
	d, err := service.ParseDueDate("2027-01-15")
	if err != nil || d == nil {
		t.Fatalf("expected valid date, got (%v, %v)", d, err)
	}
	if d.Format("2006-01-02") != "2027-01-15" {
		t.Fatalf("unexpected formatted date: %s", d.Format("2006-01-02"))
	}
	for _, bad := range []string{"15-01-2027", "2027-02-30", "tomorrow"} {
		if _, err := service.ParseDueDate(bad); !errors.Is(err, models.ErrInvalidDate) {
			t.Fatalf("ParseDueDate(%q) err = %v, want ErrInvalidDate", bad, err)
		}
	}
}

func TestCreateTaskValidationAndDefaults(t *testing.T) {
	repo := newFakeTaskRepo()
	svc := service.NewTaskService(repo)
	ctx := context.Background()

	if _, err := svc.CreateTask(ctx, service.CreateTaskInput{Title: "   "}); !errors.Is(err, models.ErrEmptyTitle) {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}
	if _, err := svc.CreateTask(ctx, service.CreateTaskInput{Title: "Bad", Priority: "critical"}); !errors.Is(err, models.ErrInvalidPriority) {
		t.Fatalf("expected ErrInvalidPriority, got %v", err)
	}
	if _, err := svc.CreateTask(ctx, service.CreateTaskInput{Title: "Bad", DueDate: "not-a-date"}); !errors.Is(err, models.ErrInvalidDate) {
		t.Fatalf("expected ErrInvalidDate, got %v", err)
	}

	task, err := svc.CreateTask(ctx, service.CreateTaskInput{
		Title:       "  Write docs  ",
		Description: "  API guide  ",
		DueDate:     "2027-03-10",
	})
	if err != nil {
		t.Fatalf("CreateTask unexpected error: %v", err)
	}
	if task.ID != 1 || task.Title != "Write docs" || task.Description != "API guide" {
		t.Fatalf("unexpected task values: %+v", task)
	}
	if task.Priority != models.PriorityMedium || task.Status != models.StatusPending {
		t.Fatalf("unexpected defaults: priority=%s status=%s", task.Priority, task.Status)
	}
}

func TestUpdateAndCompleteTask(t *testing.T) {
	fixedNow := time.Date(2026, 6, 15, 12, 0, 0, 0, time.Local)
	repo := newFakeTaskRepo()
	svc := service.NewTaskService(repo, service.WithClock(func() time.Time { return fixedNow }))
	ctx := context.Background()

	created, err := svc.CreateTask(ctx, service.CreateTaskInput{
		Title:       "Learn Go",
		Description: "Concurrency basics",
		Priority:    "low",
		DueDate:     "2026-07-01",
	})
	if err != nil {
		t.Fatalf("CreateTask failed: %v", err)
	}

	if _, err := svc.UpdateTask(ctx, created.ID, service.UpdateTaskInput{}); !errors.Is(err, models.ErrNoFieldsToUpdate) {
		t.Fatalf("expected ErrNoFieldsToUpdate, got %v", err)
	}
	if _, err := svc.UpdateTask(ctx, created.ID, service.UpdateTaskInput{Title: strPtr(" ")}); !errors.Is(err, models.ErrEmptyTitle) {
		t.Fatalf("expected ErrEmptyTitle, got %v", err)
	}
	if _, err := svc.UpdateTask(ctx, created.ID, service.UpdateTaskInput{Status: strPtr("invalid")}); !errors.Is(err, models.ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}

	updated, err := svc.UpdateTask(ctx, created.ID, service.UpdateTaskInput{
		Title:    strPtr("Master Go"),
		Priority: strPtr("high"),
	})
	if err != nil {
		t.Fatalf("UpdateTask failed: %v", err)
	}
	if updated.Title != "Master Go" || updated.Priority != models.PriorityHigh {
		t.Fatalf("expected updated title/priority, got %+v", updated)
	}
	if updated.Description != "Concurrency basics" || updated.DueDate == nil {
		t.Fatalf("untouched fields should remain preserved, got %+v", updated)
	}

	// Clear due date using empty string pointer.
	cleared, err := svc.UpdateTask(ctx, created.ID, service.UpdateTaskInput{DueDate: strPtr("")})
	if err != nil {
		t.Fatalf("clear due date failed: %v", err)
	}
	if cleared.DueDate != nil {
		t.Fatalf("expected DueDate to be cleared, got %v", cleared.DueDate)
	}

	completed, err := svc.CompleteTask(ctx, created.ID)
	if err != nil {
		t.Fatalf("CompleteTask failed: %v", err)
	}
	if completed.Status != models.StatusCompleted || !completed.UpdatedAt.Equal(fixedNow) {
		t.Fatalf("unexpected completed task: %+v", completed)
	}
}

func TestListFilterSearchAndStats(t *testing.T) {
	fixedNow := time.Date(2026, 6, 15, 10, 0, 0, 0, time.Local)
	repo := newFakeTaskRepo()
	svc := service.NewTaskService(repo, service.WithClock(func() time.Time { return fixedNow }))
	ctx := context.Background()

	// Empty stats should report 0% cleanly.
	emptyStats, err := svc.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats on empty failed: %v", err)
	}
	if emptyStats.Total != 0 || emptyStats.CompletionRate != 0 {
		t.Fatalf("unexpected empty stats: %+v", emptyStats)
	}

	t1, _ := svc.CreateTask(ctx, service.CreateTaskInput{Title: "Learn Go", Description: "Study goroutines", Priority: "high", DueDate: "2026-06-10"})
	t2, _ := svc.CreateTask(ctx, service.CreateTaskInput{Title: "Build API", Description: "Use net/http", Priority: "medium", DueDate: "2026-06-20"})
	t3, _ := svc.CreateTask(ctx, service.CreateTaskInput{Title: "Write Tests", Description: "Go testing package", Priority: "high", DueDate: "2026-06-01"})
	_, _ = svc.UpdateTask(ctx, t2.ID, service.UpdateTaskInput{Status: strPtr("in_progress")})
	_, _ = svc.CompleteTask(ctx, t3.ID)
	_ = t1

	if _, err := svc.ListTasks(ctx, "bogus", ""); !errors.Is(err, models.ErrInvalidStatus) {
		t.Fatalf("expected ErrInvalidStatus, got %v", err)
	}
	if _, err := svc.ListTasks(ctx, "", "bogus"); !errors.Is(err, models.ErrInvalidPriority) {
		t.Fatalf("expected ErrInvalidPriority, got %v", err)
	}

	filtered, err := svc.ListTasks(ctx, "pending", "high")
	if err != nil || len(filtered) != 1 || filtered[0].Title != "Learn Go" {
		t.Fatalf("unexpected filtered tasks: %+v (err=%v)", filtered, err)
	}

	if _, err := svc.SearchTasks(ctx, "   "); !errors.Is(err, models.ErrEmptyQuery) {
		t.Fatalf("expected ErrEmptyQuery, got %v", err)
	}

	matches, err := svc.SearchTasks(ctx, "go")
	if err != nil || len(matches) != 2 {
		t.Fatalf("expected 2 matches for 'go', got %d (err=%v)", len(matches), err)
	}

	stats, err := svc.GetStats(ctx)
	if err != nil {
		t.Fatalf("GetStats failed: %v", err)
	}
	if stats.Total != 3 || stats.Pending != 1 || stats.InProgress != 1 || stats.Completed != 1 || stats.HighPriority != 2 || stats.Overdue != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	wantRate := 100.0 / 3.0
	if math.Abs(stats.CompletionRate-wantRate) > 0.01 {
		t.Fatalf("CompletionRate = %.4f, want %.4f", stats.CompletionRate, wantRate)
	}
}

func TestExportTasksJSON(t *testing.T) {
	repo := newFakeTaskRepo()
	svc := service.NewTaskService(repo)
	ctx := context.Background()

	_, _ = svc.CreateTask(ctx, service.CreateTaskInput{Title: "Export me", Priority: "high"})

	outPath := filepath.Join(t.TempDir(), "nested", "tasks.json")
	if _, _, err := svc.ExportTasks(ctx, "xml", outPath); !errors.Is(err, models.ErrInvalidExportFormat) {
		t.Fatalf("expected ErrInvalidExportFormat, got %v", err)
	}

	count, resolved, err := svc.ExportTasks(ctx, "json", outPath)
	if err != nil {
		t.Fatalf("ExportTasks failed: %v", err)
	}
	if count != 1 || resolved == "" {
		t.Fatalf("unexpected export result: count=%d path=%q", count, resolved)
	}

	raw, err := os.ReadFile(resolved)
	if err != nil {
		t.Fatalf("read exported file: %v", err)
	}
	if !strings.Contains(string(raw), "\n  \"tasks\"") {
		t.Fatalf("expected indented JSON output, got:\n%s", string(raw))
	}

	var parsed struct {
		Total int           `json:"total"`
		Tasks []models.Task `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid exported JSON: %v", err)
	}
	if parsed.Total != 1 || len(parsed.Tasks) != 1 || parsed.Tasks[0].Title != "Export me" {
		t.Fatalf("unexpected exported content: %+v", parsed)
	}
}


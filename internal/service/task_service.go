package service

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gotask/gotask/internal/models"
	"github.com/gotask/gotask/internal/repository"
)

const DateLayout = "2006-01-02"

// CreateTaskInput holds user-provided fields for creating a task.
type CreateTaskInput struct {
	Title       string
	Description string
	Priority    string
	DueDate     string
}

// UpdateTaskInput holds optional pointers for fields explicitly supplied by the user.
type UpdateTaskInput struct {
	Title       *string
	Description *string
	Priority    *string
	Status      *string
	DueDate     *string
}

// TaskService defines the business operations for managing tasks.
type TaskService interface {
	CreateTask(ctx context.Context, input CreateTaskInput) (*models.Task, error)
	GetTask(ctx context.Context, id uint) (*models.Task, error)
	ListTasks(ctx context.Context, statusFilter, priorityFilter string) ([]models.Task, error)
	UpdateTask(ctx context.Context, id uint, input UpdateTaskInput) (*models.Task, error)
	CompleteTask(ctx context.Context, id uint) (*models.Task, error)
	DeleteTask(ctx context.Context, id uint) error
	SearchTasks(ctx context.Context, query string) ([]models.Task, error)
	GetStats(ctx context.Context) (*models.TaskStats, error)
	ExportTasks(ctx context.Context, format, outputPath string) (int, string, error)
}

type taskService struct {
	repo  repository.TaskRepository
	clock func() time.Time
}

// Option customizes a TaskService instance.
type Option func(*taskService)

// WithClock overrides the clock used for overdue calculations (useful in tests).
func WithClock(clock func() time.Time) Option {
	return func(s *taskService) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// NewTaskService constructs a TaskService backed by the given TaskRepository.
func NewTaskService(repo repository.TaskRepository, opts ...Option) TaskService {
	s := &taskService{
		repo:  repo,
		clock: time.Now,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ParseTaskID converts a CLI argument string into a valid positive task ID.
func ParseTaskID(raw string) (uint, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, fmt.Errorf("%w (got %q)", models.ErrInvalidID, raw)
	}
	val, err := strconv.ParseUint(trimmed, 10, 64)
	if err != nil || val == 0 {
		return 0, fmt.Errorf("%w (got %q)", models.ErrInvalidID, raw)
	}
	return uint(val), nil
}

// ParseDueDate parses a YYYY-MM-DD date string into a local midnight time.Time pointer.
func ParseDueDate(raw string) (*time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation(DateLayout, trimmed, time.Local)
	if err != nil {
		return nil, fmt.Errorf("%w (got %q)", models.ErrInvalidDate, raw)
	}
	return &parsed, nil
}

// CreateTask validates input and creates a new pending task.
func (s *taskService) CreateTask(ctx context.Context, input CreateTaskInput) (*models.Task, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, models.ErrEmptyTitle
	}

	priority := models.PriorityMedium
	if strings.TrimSpace(input.Priority) != "" {
		parsed, err := models.ParsePriority(input.Priority)
		if err != nil {
			return nil, err
		}
		priority = parsed
	}

	dueDate, err := ParseDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	task := &models.Task{
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Priority:    priority,
		Status:      models.StatusPending,
		DueDate:     dueDate,
	}

	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetTask retrieves a single task by ID.
func (s *taskService) GetTask(ctx context.Context, id uint) (*models.Task, error) {
	if id == 0 {
		return nil, models.ErrInvalidID
	}
	return s.repo.GetByID(ctx, id)
}

// ListTasks returns tasks filtered by optional status and priority strings.
func (s *taskService) ListTasks(ctx context.Context, statusFilter, priorityFilter string) ([]models.Task, error) {
	var filter models.TaskFilter

	if strings.TrimSpace(statusFilter) != "" {
		status, err := models.ParseStatus(statusFilter)
		if err != nil {
			return nil, err
		}
		filter.Status = &status
	}

	if strings.TrimSpace(priorityFilter) != "" {
		priority, err := models.ParsePriority(priorityFilter)
		if err != nil {
			return nil, err
		}
		filter.Priority = &priority
	}

	return s.repo.List(ctx, filter)
}

// UpdateTask applies only explicitly provided fields to an existing task.
func (s *taskService) UpdateTask(ctx context.Context, id uint, input UpdateTaskInput) (*models.Task, error) {
	if id == 0 {
		return nil, models.ErrInvalidID
	}

	if input.Title == nil && input.Description == nil && input.Priority == nil &&
		input.Status == nil && input.DueDate == nil {
		return nil, models.ErrNoFieldsToUpdate
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return nil, models.ErrEmptyTitle
		}
		task.Title = title
	}

	if input.Description != nil {
		task.Description = strings.TrimSpace(*input.Description)
	}

	if input.Priority != nil {
		priority, err := models.ParsePriority(*input.Priority)
		if err != nil {
			return nil, err
		}
		task.Priority = priority
	}

	if input.Status != nil {
		status, err := models.ParseStatus(*input.Status)
		if err != nil {
			return nil, err
		}
		task.Status = status
	}

	if input.DueDate != nil {
		dueDate, err := ParseDueDate(*input.DueDate)
		if err != nil {
			return nil, err
		}
		task.DueDate = dueDate
	}

	task.UpdatedAt = s.clock()
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// CompleteTask marks an existing task as completed and updates its timestamp.
func (s *taskService) CompleteTask(ctx context.Context, id uint) (*models.Task, error) {
	if id == 0 {
		return nil, models.ErrInvalidID
	}

	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Status = models.StatusCompleted
	task.UpdatedAt = s.clock()
	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// DeleteTask deletes an existing task by ID.
func (s *taskService) DeleteTask(ctx context.Context, id uint) error {
	if id == 0 {
		return models.ErrInvalidID
	}
	return s.repo.Delete(ctx, id)
}

// SearchTasks finds tasks matching the given query case-insensitively.
func (s *taskService) SearchTasks(ctx context.Context, query string) ([]models.Task, error) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return nil, models.ErrEmptyQuery
	}
	return s.repo.Search(ctx, trimmed)
}

// GetStats computes aggregated statistics across all tasks.
func (s *taskService) GetStats(ctx context.Context) (*models.TaskStats, error) {
	tasks, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	now := s.clock()
	stats := &models.TaskStats{
		Total: len(tasks),
	}

	for _, t := range tasks {
		switch t.Status {
		case models.StatusPending:
			stats.Pending++
		case models.StatusInProgress:
			stats.InProgress++
		case models.StatusCompleted:
			stats.Completed++
		}

		if t.Priority == models.PriorityHigh {
			stats.HighPriority++
		}

		if t.IsOverdue(now) {
			stats.Overdue++
		}
	}

	if stats.Total > 0 {
		stats.CompletionRate = float64(stats.Completed) / float64(stats.Total) * 100.0
	}

	return stats, nil
}

type exportPayload struct {
	ExportedAt time.Time     `json:"exported_at"`
	Total      int           `json:"total"`
	Tasks      []models.Task `json:"tasks"`
}

// ExportTasks serializes all tasks to the requested format and writes to outputPath.
// Returns the number of exported tasks and the resolved file path.
func (s *taskService) ExportTasks(ctx context.Context, format, outputPath string) (int, string, error) {
	normalizedFormat := strings.ToLower(strings.TrimSpace(format))
	if normalizedFormat == "" {
		normalizedFormat = "json"
	}
	if normalizedFormat != "json" {
		return 0, "", fmt.Errorf("%w (got %q)", models.ErrInvalidExportFormat, format)
	}

	target := strings.TrimSpace(outputPath)
	if target == "" {
		return 0, "", fmt.Errorf("export output path cannot be empty")
	}

	tasks, err := s.repo.ListAll(ctx)
	if err != nil {
		return 0, "", err
	}
	if tasks == nil {
		tasks = []models.Task{}
	}

	payload := exportPayload{
		ExportedAt: s.clock().UTC(),
		Total:      len(tasks),
		Tasks:      tasks,
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return 0, "", fmt.Errorf("marshal tasks to JSON: %w", err)
	}
	data = append(data, '\n')

	absPath, err := filepath.Abs(target)
	if err != nil {
		return 0, "", fmt.Errorf("resolve export path %q: %w", target, err)
	}

	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, "", fmt.Errorf("create export directory %q: %w", dir, err)
	}

	if err := os.WriteFile(absPath, data, 0o644); err != nil {
		return 0, "", fmt.Errorf("write export file %q: %w", absPath, err)
	}

	return len(tasks), absPath, nil
}

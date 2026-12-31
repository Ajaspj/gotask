package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Priority represents the urgency level of a task.
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

// Status represents the lifecycle state of a task.
type Status string

const (
	StatusPending    Status = "pending"
	StatusInProgress Status = "in_progress"
	StatusCompleted  Status = "completed"
)

// Domain sentinel errors used across layers for clean error handling.
var (
	ErrTaskNotFound        = errors.New("task not found")
	ErrInvalidID           = errors.New("invalid task ID: must be a positive integer")
	ErrEmptyTitle          = errors.New("task title cannot be empty")
	ErrInvalidPriority     = errors.New("invalid priority: allowed values are low, medium, high")
	ErrInvalidStatus       = errors.New("invalid status: allowed values are pending, in_progress, completed")
	ErrInvalidDate         = errors.New("invalid date format: expected YYYY-MM-DD")
	ErrInvalidExportFormat = errors.New("invalid export format: supported format is json")
	ErrEmptyQuery          = errors.New("search query cannot be empty")
	ErrNoFieldsToUpdate    = errors.New("no fields provided to update")
)

// Task represents a persisted task record.
type Task struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Title       string     `gorm:"type:text;not null" json:"title"`
	Description string     `gorm:"type:text;default:''" json:"description,omitempty"`
	Priority    Priority   `gorm:"type:varchar(20);not null;default:'medium';index" json:"priority"`
	Status      Status     `gorm:"type:varchar(20);not null;default:'pending';index" json:"status"`
	DueDate     *time.Time `gorm:"type:datetime;index" json:"due_date,omitempty"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName returns the database table name for Task.
func (Task) TableName() string {
	return "tasks"
}

// IsOverdue reports whether the task is past its due date and not yet completed.
// Comparisons use calendar dates in local time so a task due today is not overdue.
func (t Task) IsOverdue(now time.Time) bool {
	if t.DueDate == nil || t.Status == StatusCompleted {
		return false
	}
	dueLocal := t.DueDate.In(now.Location())
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	dueDay := time.Date(dueLocal.Year(), dueLocal.Month(), dueLocal.Day(), 0, 0, 0, 0, now.Location())
	return dueDay.Before(today)
}

// TaskFilter defines optional filtering criteria for listing tasks.
type TaskFilter struct {
	Status   *Status
	Priority *Priority
}

// TaskStats holds aggregated task metrics.
type TaskStats struct {
	Total          int     `json:"total"`
	Pending        int     `json:"pending"`
	InProgress     int     `json:"in_progress"`
	Completed      int     `json:"completed"`
	HighPriority   int     `json:"high_priority"`
	Overdue        int     `json:"overdue"`
	CompletionRate float64 `json:"completion_rate"`
}

// ParsePriority validates and normalizes a priority string.
func ParsePriority(raw string) (Priority, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case string(PriorityLow):
		return PriorityLow, nil
	case string(PriorityMedium):
		return PriorityMedium, nil
	case string(PriorityHigh):
		return PriorityHigh, nil
	default:
		return "", fmt.Errorf("%w (got %q)", ErrInvalidPriority, raw)
	}
}

// ParseStatus validates and normalizes a status string.
func ParseStatus(raw string) (Status, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	normalized = strings.ReplaceAll(normalized, "-", "_")
	normalized = strings.ReplaceAll(normalized, " ", "_")
	switch normalized {
	case string(StatusPending):
		return StatusPending, nil
	case string(StatusInProgress):
		return StatusInProgress, nil
	case string(StatusCompleted):
		return StatusCompleted, nil
	default:
		return "", fmt.Errorf("%w (got %q)", ErrInvalidStatus, raw)
	}
}

// Display returns a human-friendly uppercase label for the priority.
func (p Priority) Display() string {
	return strings.ToUpper(string(p))
}

// Display returns a human-friendly uppercase label for the status.
func (s Status) Display() string {
	switch s {
	case StatusInProgress:
		return "IN PROGRESS"
	default:
		return strings.ToUpper(string(s))
	}
}

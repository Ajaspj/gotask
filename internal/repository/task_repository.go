package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/gotask/gotask/internal/models"
)

// TaskRepository defines persistence operations for tasks.
type TaskRepository interface {
	Create(ctx context.Context, task *models.Task) error
	GetByID(ctx context.Context, id uint) (*models.Task, error)
	List(ctx context.Context, filter models.TaskFilter) ([]models.Task, error)
	ListAll(ctx context.Context) ([]models.Task, error)
	Update(ctx context.Context, task *models.Task) error
	Delete(ctx context.Context, id uint) error
	Search(ctx context.Context, query string) ([]models.Task, error)
}

// SQLiteTaskRepository implements TaskRepository using GORM and SQLite.
type SQLiteTaskRepository struct {
	db *gorm.DB
}

// NewSQLiteTaskRepository constructs a new SQLiteTaskRepository.
func NewSQLiteTaskRepository(db *gorm.DB) *SQLiteTaskRepository {
	return &SQLiteTaskRepository{db: db}
}

// Create persists a new task record.
func (r *SQLiteTaskRepository) Create(ctx context.Context, task *models.Task) error {
	if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

// GetByID retrieves a task by its primary key.
func (r *SQLiteTaskRepository) GetByID(ctx context.Context, id uint) (*models.Task, error) {
	var task models.Task
	err := r.db.WithContext(ctx).First(&task, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, id)
		}
		return nil, fmt.Errorf("get task %d: %w", id, err)
	}
	return &task, nil
}

// List returns tasks matching the optional filter criteria ordered by ID ascending.
func (r *SQLiteTaskRepository) List(ctx context.Context, filter models.TaskFilter) ([]models.Task, error) {
	tx := r.db.WithContext(ctx).Model(&models.Task{})

	if filter.Status != nil {
		tx = tx.Where("status = ?", *filter.Status)
	}
	if filter.Priority != nil {
		tx = tx.Where("priority = ?", *filter.Priority)
	}

	var tasks []models.Task
	if err := tx.Order("id ASC").Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

// ListAll retrieves all tasks ordered by ID ascending.
func (r *SQLiteTaskRepository) ListAll(ctx context.Context) ([]models.Task, error) {
	return r.List(ctx, models.TaskFilter{})
}

// Update saves changes to an existing task record.
func (r *SQLiteTaskRepository) Update(ctx context.Context, task *models.Task) error {
	res := r.db.WithContext(ctx).Save(task)
	if res.Error != nil {
		return fmt.Errorf("update task %d: %w", task.ID, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, task.ID)
	}
	return nil
}

// Delete removes a task by ID.
func (r *SQLiteTaskRepository) Delete(ctx context.Context, id uint) error {
	res := r.db.WithContext(ctx).Delete(&models.Task{}, id)
	if res.Error != nil {
		return fmt.Errorf("delete task %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: ID %d", models.ErrTaskNotFound, id)
	}
	return nil
}

// Search performs a case-insensitive substring match against title and description.
func (r *SQLiteTaskRepository) Search(ctx context.Context, query string) ([]models.Task, error) {
	escaped := escapeLike(strings.ToLower(strings.TrimSpace(query)))
	pattern := "%" + escaped + "%"

	var tasks []models.Task
	err := r.db.WithContext(ctx).
		Where("LOWER(title) LIKE ? ESCAPE '\\' OR LOWER(description) LIKE ? ESCAPE '\\'", pattern, pattern).
		Order("id ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, fmt.Errorf("search tasks: %w", err)
	}
	return tasks, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return r.Replace(s)
}

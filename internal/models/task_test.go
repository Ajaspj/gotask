package models_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gotask/gotask/internal/models"
)

func TestParsePriority(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    models.Priority
		wantErr error
	}{
		{name: "low lowercase", input: "low", want: models.PriorityLow},
		{name: "medium uppercase", input: "MEDIUM", want: models.PriorityMedium},
		{name: "high trimmed mixed", input: "  High  ", want: models.PriorityHigh},
		{name: "empty rejected", input: "", wantErr: models.ErrInvalidPriority},
		{name: "unknown rejected", input: "urgent", wantErr: models.ErrInvalidPriority},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := models.ParsePriority(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ParsePriority(%q) error = %v, want %v", tc.input, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsePriority(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParsePriority(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    models.Status
		wantErr error
	}{
		{name: "pending", input: "pending", want: models.StatusPending},
		{name: "in_progress", input: "in_progress", want: models.StatusInProgress},
		{name: "in progress space", input: "in progress", want: models.StatusInProgress},
		{name: "in-progress hyphen", input: "IN-PROGRESS", want: models.StatusInProgress},
		{name: "completed trimmed", input: " Completed ", want: models.StatusCompleted},
		{name: "empty rejected", input: "", wantErr: models.ErrInvalidStatus},
		{name: "unknown rejected", input: "archived", wantErr: models.ErrInvalidStatus},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := models.ParseStatus(tc.input)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("ParseStatus(%q) error = %v, want %v", tc.input, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseStatus(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParseStatus(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestTaskIsOverdue(t *testing.T) {
	now := time.Date(2026, 6, 15, 14, 30, 0, 0, time.Local)
	yesterday := time.Date(2026, 6, 14, 0, 0, 0, 0, time.Local)
	today := time.Date(2026, 6, 15, 0, 0, 0, 0, time.Local)
	tomorrow := time.Date(2026, 6, 16, 0, 0, 0, 0, time.Local)

	tests := []struct {
		name string
		task models.Task
		want bool
	}{
		{name: "no due date", task: models.Task{Status: models.StatusPending}, want: false},
		{name: "past due pending", task: models.Task{Status: models.StatusPending, DueDate: &yesterday}, want: true},
		{name: "past due in progress", task: models.Task{Status: models.StatusInProgress, DueDate: &yesterday}, want: true},
		{name: "past due completed", task: models.Task{Status: models.StatusCompleted, DueDate: &yesterday}, want: false},
		{name: "due today pending", task: models.Task{Status: models.StatusPending, DueDate: &today}, want: false},
		{name: "due tomorrow pending", task: models.Task{Status: models.StatusPending, DueDate: &tomorrow}, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.task.IsOverdue(now); got != tc.want {
				t.Fatalf("IsOverdue() = %v, want %v", got, tc.want)
			}
		})
	}
}


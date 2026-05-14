package domain_test

import (
	"testing"
	"time"

	"github.com/andre-0303/fiap-gs/internal/domain"
)

func TestTaskStatusIsValid(t *testing.T) {
	valid := []domain.TaskStatus{domain.StatusPending, domain.StatusInProgress, domain.StatusDone}
	for _, s := range valid {
		if !s.IsValid() {
			t.Errorf("IsValid(%q) = false, want true", s)
		}
	}
	if domain.TaskStatus("invalid").IsValid() {
		t.Error(`IsValid("invalid") = true, want false`)
	}
	if domain.TaskStatus("").IsValid() {
		t.Error(`IsValid("") = true, want false`)
	}
}

func TestTaskStatusLabel(t *testing.T) {
	tests := []struct {
		status domain.TaskStatus
		want   string
	}{
		{domain.StatusPending, "Pendente"},
		{domain.StatusInProgress, "Em andamento"},
		{domain.StatusDone, "Concluída"},
	}
	for _, tc := range tests {
		if got := tc.status.Label(); got != tc.want {
			t.Errorf("Label(%q) = %q, want %q", tc.status, got, tc.want)
		}
	}
}

func TestNewTaskID(t *testing.T) {
	if id := domain.NewTaskID(nil); id != "task-001" {
		t.Errorf("NewTaskID(nil) = %q, want task-001", id)
	}

	existing := make([]domain.Task, 9)
	if id := domain.NewTaskID(existing); id != "task-010" {
		t.Errorf("NewTaskID(9 tasks) = %q, want task-010", id)
	}
}

func TestIsOverdue(t *testing.T) {
	tests := []struct {
		name    string
		task    domain.Task
		want    bool
	}{
		{
			name:    "past due pending",
			task:    domain.Task{DueDate: time.Now().Add(-24 * time.Hour), Status: domain.StatusPending},
			want:    true,
		},
		{
			name:    "past due in_progress",
			task:    domain.Task{DueDate: time.Now().Add(-24 * time.Hour), Status: domain.StatusInProgress},
			want:    true,
		},
		{
			name:    "past due done — not overdue",
			task:    domain.Task{DueDate: time.Now().Add(-24 * time.Hour), Status: domain.StatusDone},
			want:    false,
		},
		{
			name:    "future due",
			task:    domain.Task{DueDate: time.Now().Add(24 * time.Hour), Status: domain.StatusPending},
			want:    false,
		},
		{
			name:    "zero due date",
			task:    domain.Task{Status: domain.StatusPending},
			want:    false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.task.IsOverdue(); got != tc.want {
				t.Errorf("IsOverdue() = %v, want %v", got, tc.want)
			}
		})
	}
}

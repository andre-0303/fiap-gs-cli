package domain

import (
	"fmt"
	"time"
)

type TaskStatus string

const (
	StatusPending    TaskStatus = "pending"
	StatusInProgress TaskStatus = "in_progress"
	StatusDone       TaskStatus = "done"
)

func (s TaskStatus) IsValid() bool {
	switch s {
	case StatusPending, StatusInProgress, StatusDone:
		return true
	}
	return false
}

func (s TaskStatus) Label() string {
	switch s {
	case StatusPending:
		return "Pendente"
	case StatusInProgress:
		return "Em andamento"
	case StatusDone:
		return "Concluída"
	}
	return string(s)
}

type Task struct {
	ID       string     `json:"id"`
	Title    string     `json:"title"`
	Assignee string     `json:"assignee"`
	DueDate  time.Time  `json:"due_date"`
	Status   TaskStatus `json:"status"`
}

// NewTaskID generates a sequential ID based on existing tasks.
func NewTaskID(existing []Task) string {
	return fmt.Sprintf("task-%03d", len(existing)+1)
}

func (t *Task) IsOverdue() bool {
	return !t.DueDate.IsZero() && time.Now().After(t.DueDate) && t.Status != StatusDone
}

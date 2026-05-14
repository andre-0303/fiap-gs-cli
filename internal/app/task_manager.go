package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
)

var ErrTaskNotFound = errors.New("tarefa não encontrada")

type AddTaskParams struct {
	Title    string
	Assignee string
	DueDate  time.Time
}

func AddTask(p AddTaskParams) (domain.Task, error) {
	if p.Title == "" {
		return domain.Task{}, fmt.Errorf("título da tarefa não pode ser vazio")
	}
	if p.Assignee == "" {
		return domain.Task{}, fmt.Errorf("responsável não pode ser vazio")
	}

	state, err := storage.Load()
	if err != nil {
		return domain.Task{}, err
	}

	task := domain.Task{
		ID:       domain.NewTaskID(state.Tasks),
		Title:    p.Title,
		Assignee: p.Assignee,
		DueDate:  p.DueDate,
		Status:   domain.StatusPending,
	}

	state.Tasks = append(state.Tasks, task)
	if err := storage.Save(state); err != nil {
		return domain.Task{}, err
	}

	return task, nil
}

func ListTasks(statusFilter domain.TaskStatus, assigneeFilter string) ([]domain.Task, error) {
	state, err := storage.Load()
	if err != nil {
		return nil, err
	}

	if statusFilter == "" && assigneeFilter == "" {
		return state.Tasks, nil
	}

	var result []domain.Task
	for _, t := range state.Tasks {
		if statusFilter != "" && t.Status != statusFilter {
			continue
		}
		if assigneeFilter != "" && t.Assignee != assigneeFilter {
			continue
		}
		result = append(result, t)
	}

	return result, nil
}

func UpdateTaskStatus(id string, status domain.TaskStatus) error {
	if !status.IsValid() {
		return fmt.Errorf("status inválido. Use: pending, in_progress, done")
	}

	state, err := storage.Load()
	if err != nil {
		return err
	}

	for i, t := range state.Tasks {
		if t.ID == id {
			state.Tasks[i].Status = status
			return storage.Save(state)
		}
	}

	return ErrTaskNotFound
}

func RemoveTask(id string) error {
	state, err := storage.Load()
	if err != nil {
		return err
	}

	for i, t := range state.Tasks {
		if t.ID == id {
			state.Tasks = append(state.Tasks[:i], state.Tasks[i+1:]...)
			return storage.Save(state)
		}
	}

	return ErrTaskNotFound
}

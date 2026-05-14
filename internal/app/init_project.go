package app

import (
	"errors"
	"fmt"
	"time"

	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
)

var ErrProjectExists = errors.New("projeto já inicializado neste diretório. Use 'fiap-gs start' para abrir")

type InitParams struct {
	Name     string
	Deadline time.Time
	Type     domain.ProjectType
	Semester string
}

func InitProject(p InitParams) error {
	if p.Name == "" {
		return fmt.Errorf("nome do projeto não pode ser vazio")
	}
	if len(p.Name) > 100 {
		return fmt.Errorf("nome muito longo. Máximo: 100 caracteres")
	}
	if p.Deadline.IsZero() {
		return fmt.Errorf("deadline inválida")
	}
	if p.Type == "" {
		p.Type = domain.TypeGS1
	}

	if storage.Exists() {
		return ErrProjectExists
	}

	state := &domain.State{
		Project: domain.Project{
			Name:      p.Name,
			Type:      p.Type,
			Semester:  p.Semester,
			Deadline:  p.Deadline,
			CreatedAt: time.Now(),
		},
		Deliveries: domain.DefaultDeliveries(),
		Tasks:      []domain.Task{},
	}

	return storage.Save(state)
}

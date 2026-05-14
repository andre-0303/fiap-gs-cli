package app

import (
	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/andre-0303/fiap-gs/internal/storage"
)

type ValidationResult struct {
	ProjectName     string
	Critical        []domain.DeliveryItem
	Pending         []domain.DeliveryItem
	OverallProgress int
	HoursRemaining  float64
	IsExpired       bool
}

func Validate() (*ValidationResult, error) {
	state, err := storage.Load()
	if err != nil {
		return nil, err
	}

	return &ValidationResult{
		ProjectName:     state.Project.Name,
		Critical:        state.CriticalPending(),
		Pending:         state.NonCriticalPending(),
		OverallProgress: state.OverallProgress(),
		HoursRemaining:  state.Project.HoursRemaining(),
		IsExpired:       state.Project.IsExpired(),
	}, nil
}

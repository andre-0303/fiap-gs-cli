package app

import (
	"errors"

	"github.com/andre-0303/fiap-gs/internal/storage"
)

var ErrDeliveryNotFound = errors.New("item de entrega não encontrado")

// ToggleDelivery flips the completed state of a delivery item and returns the new state.
func ToggleDelivery(id string) (completed bool, err error) {
	state, err := storage.Load()
	if err != nil {
		return false, err
	}

	for i, d := range state.Deliveries {
		if d.ID == id {
			state.Deliveries[i].Completed = !d.Completed
			if err := storage.Save(state); err != nil {
				return false, err
			}
			return state.Deliveries[i].Completed, nil
		}
	}

	return false, ErrDeliveryNotFound
}

// SetDelivery sets the completed state of a delivery item explicitly.
func SetDelivery(id string, completed bool) error {
	state, err := storage.Load()
	if err != nil {
		return err
	}

	for i, d := range state.Deliveries {
		if d.ID == id {
			state.Deliveries[i].Completed = completed
			return storage.Save(state)
		}
	}

	return ErrDeliveryNotFound
}

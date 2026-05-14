package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/andre-0303/fiap-gs/internal/domain"
)

const Filename = "gs-project.json"

func Load() (*domain.State, error) {
	data, err := os.ReadFile(Filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		if errors.Is(err, os.ErrPermission) {
			return nil, ErrPermission
		}
		return nil, fmt.Errorf("leitura de %s: %w", Filename, err)
	}

	var state domain.State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, ErrCorrupted
	}

	return &state, nil
}

func Exists() bool {
	_, err := os.Stat(Filename)
	return err == nil
}

package storage

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/andre-0303/fiap-gs/internal/domain"
)

func Save(state *domain.State) error {
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("serialização falhou: %w", err)
	}

	// Atomic write: write to temp, then rename — prevents partial writes on crash.
	tmp := Filename + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		if os.IsPermission(err) {
			return ErrPermission
		}
		return fmt.Errorf("escrita em arquivo temporário: %w", err)
	}

	if err := os.Rename(tmp, Filename); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("não foi possível salvar o projeto. Verifique permissões do diretório: %w", err)
	}

	return nil
}

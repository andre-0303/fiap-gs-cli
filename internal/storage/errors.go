package storage

import "errors"

var (
	ErrNotFound  = errors.New("gs-project.json não encontrado. Execute 'fiap-gs init' para começar")
	ErrCorrupted = errors.New("gs-project.json corrompido. Execute 'fiap-gs init' para recriar")
	ErrPermission = errors.New("sem permissão para escrever no diretório")
)

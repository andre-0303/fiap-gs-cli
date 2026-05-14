package cmd

import (
	"fmt"

	"github.com/andre-0303/fiap-gs/internal/storage"
	"github.com/andre-0303/fiap-gs/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Abre o painel interativo do projeto",
	RunE: func(cmd *cobra.Command, args []string) error {
		if !storage.Exists() {
			return fmt.Errorf("nenhum projeto encontrado neste diretório.\n  Execute 'fiap-gs init \"Nome\"' para começar")
		}

		state, err := storage.Load()
		if err != nil {
			return err
		}

		p := tea.NewProgram(tui.NewModel(state, Version), tea.WithAltScreen())
		_, err = p.Run()
		return err
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}

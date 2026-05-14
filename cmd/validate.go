package cmd

import (
	"fmt"
	"math"

	"github.com/andre-0303/fiap-gs/internal/app"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Valida pendências críticas e exibe countdown do deadline",
	RunE: func(cmd *cobra.Command, args []string) error {
		result, err := app.Validate()
		if err != nil {
			return err
		}

		fmt.Printf("Projeto: %s\n", result.ProjectName)

		switch {
		case result.IsExpired:
			fmt.Printf("✗ Deadline encerrado há %.0f horas.\n", math.Abs(result.HoursRemaining))
		case result.HoursRemaining <= 48:
			fmt.Printf("⚠ Menos de 48h! %.0f horas restantes.\n", result.HoursRemaining)
		default:
			days := int(result.HoursRemaining / 24)
			hours := int(result.HoursRemaining) % 24
			fmt.Printf("Deadline: %d dias, %d horas restantes\n", days, hours)
		}

		fmt.Println()

		if len(result.Critical) > 0 {
			fmt.Printf("⚠ CRÍTICOS (%d itens):\n", len(result.Critical))
			for _, item := range result.Critical {
				fmt.Printf("  • %s  [%s]\n", item.Title, item.Category)
			}
			fmt.Println()
		}

		if len(result.Pending) > 0 {
			fmt.Printf("ℹ PENDENTES (%d itens):\n", len(result.Pending))
			for _, item := range result.Pending {
				fmt.Printf("  • %s  [%s]\n", item.Title, item.Category)
			}
			fmt.Println()
		}

		if len(result.Critical) == 0 {
			fmt.Println("✓ Nenhum bloqueador encontrado.")
		}

		fmt.Printf("Progresso geral: %d%%\n", result.OverallProgress)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}

package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/andre-0303/fiap-gs/internal/app"
	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init <nome>",
	Short: "Cria novo projeto GS no diretório atual",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Deadline do GS (YYYY-MM-DD): ")
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("erro ao ler deadline: %w", err)
		}

		input = strings.TrimSpace(input)
		deadline, err := time.Parse("2006-01-02", input)
		if err != nil {
			return fmt.Errorf("formato de data inválido. Use YYYY-MM-DD")
		}

		if deadline.Before(time.Now()) {
			fmt.Print("⚠ Deadline informada já passou. Continuar mesmo assim? (s/N): ")
			confirm, _ := reader.ReadString('\n')
			if strings.ToLower(strings.TrimSpace(confirm)) != "s" {
				fmt.Println("Operação cancelada.")
				return nil
			}
		}

		semester := fmt.Sprintf("%s.1", deadline.Format("2006"))

		err = app.InitProject(app.InitParams{
			Name:     name,
			Deadline: deadline,
			Type:     domain.TypeGS1,
			Semester: semester,
		})
		if err != nil {
			return err
		}

		days := int(time.Until(deadline).Hours() / 24)
		fmt.Printf("✓ Projeto \"%s\" criado com sucesso.\n", name)
		fmt.Printf("  Deadline: %s (%d dias restantes)\n", deadline.Format("02/01/2006"), days)
		fmt.Println("  Execute 'fiap-gs start' para abrir o painel.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}

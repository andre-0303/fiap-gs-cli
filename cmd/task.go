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

var taskCmd = &cobra.Command{
	Use:   "task",
	Short: "Gerencia tarefas da equipe",
}

var taskAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Adiciona nova tarefa",
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print("Título da tarefa: ")
		title, _ := reader.ReadString('\n')
		title = strings.TrimSpace(title)

		fmt.Print("Responsável: ")
		assignee, _ := reader.ReadString('\n')
		assignee = strings.TrimSpace(assignee)

		fmt.Print("Prazo (YYYY-MM-DD, Enter para pular): ")
		dateStr, _ := reader.ReadString('\n')
		dateStr = strings.TrimSpace(dateStr)

		var dueDate time.Time
		if dateStr != "" {
			var err error
			dueDate, err = time.Parse("2006-01-02", dateStr)
			if err != nil {
				return fmt.Errorf("formato de data inválido. Use YYYY-MM-DD")
			}
		}

		task, err := app.AddTask(app.AddTaskParams{
			Title:    title,
			Assignee: assignee,
			DueDate:  dueDate,
		})
		if err != nil {
			return err
		}

		fmt.Printf("✓ Tarefa \"%s\" adicionada. ID: %s\n", task.Title, task.ID)
		return nil
	},
}

var taskListCmd = &cobra.Command{
	Use:   "list",
	Short: "Lista tarefas (com filtros opcionais)",
	RunE: func(cmd *cobra.Command, args []string) error {
		statusStr, _ := cmd.Flags().GetString("status")
		assignee, _ := cmd.Flags().GetString("assignee")

		var statusFilter domain.TaskStatus
		if statusStr != "" {
			statusFilter = domain.TaskStatus(statusStr)
			if !statusFilter.IsValid() {
				return fmt.Errorf("status inválido. Use: pending, in_progress, done")
			}
		}

		tasks, err := app.ListTasks(statusFilter, assignee)
		if err != nil {
			return err
		}

		if len(tasks) == 0 {
			fmt.Println("Nenhuma tarefa encontrada.")
			return nil
		}

		for _, t := range tasks {
			var marker string
			switch t.Status {
			case domain.StatusPending:
				marker = "[ ]"
			case domain.StatusInProgress:
				marker = "[→]"
			case domain.StatusDone:
				marker = "[✓]"
			}

			due := ""
			if !t.DueDate.IsZero() {
				due = "  " + t.DueDate.Format("02/01/2006")
				if t.IsOverdue() {
					due += " ⚠ ATRASADO"
				}
			}

			fmt.Printf("%s %-10s  %-15s  %s%s\n", marker, t.ID, t.Assignee, t.Title, due)
		}

		return nil
	},
}

var taskUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Atualiza status de tarefa",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		fmt.Print("Novo status [pending|in_progress|done]: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		status := domain.TaskStatus(strings.TrimSpace(input))

		if err := app.UpdateTaskStatus(id, status); err != nil {
			return err
		}

		fmt.Printf("✓ Tarefa %s atualizada para \"%s\".\n", id, status.Label())
		return nil
	},
}

var taskRemoveCmd = &cobra.Command{
	Use:   "remove <id>",
	Short: "Remove tarefa pelo ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := args[0]

		tasks, err := app.ListTasks("", "")
		if err != nil {
			return err
		}

		var taskTitle string
		for _, t := range tasks {
			if t.ID == id {
				taskTitle = t.Title
				break
			}
		}

		if taskTitle == "" {
			return fmt.Errorf("tarefa \"%s\" não encontrada", id)
		}

		fmt.Printf("Remover \"%s\"? (s/N): ", taskTitle)
		reader := bufio.NewReader(os.Stdin)
		confirm, _ := reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) != "s" {
			fmt.Println("Operação cancelada.")
			return nil
		}

		if err := app.RemoveTask(id); err != nil {
			return err
		}

		fmt.Println("✓ Tarefa removida.")
		return nil
	},
}

func init() {
	taskListCmd.Flags().String("status", "", "Filtrar por status: pending, in_progress, done")
	taskListCmd.Flags().String("assignee", "", "Filtrar por responsável")

	taskCmd.AddCommand(taskAddCmd, taskListCmd, taskUpdateCmd, taskRemoveCmd)
	rootCmd.AddCommand(taskCmd)
}

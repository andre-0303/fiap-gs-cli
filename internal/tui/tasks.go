package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/andre-0303/fiap-gs/internal/app"
	"github.com/andre-0303/fiap-gs/internal/domain"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var statusOptions = []domain.TaskStatus{
	domain.StatusPending,
	domain.StatusInProgress,
	domain.StatusDone,
}

func (m Model) updateTasks(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	tasks := m.state.Tasks

	// Form de adição de tarefa
	if m.addingTask {
		return m.updateTaskForm(msg)
	}

	// Menu de atualização de status
	if m.updatingStatus {
		switch msg.String() {
		case "esc":
			m.updatingStatus = false
		case "up", "k":
			if m.statusCursor > 0 {
				m.statusCursor--
			}
		case "down", "j":
			if m.statusCursor < len(statusOptions)-1 {
				m.statusCursor++
			}
		case "enter", " ":
			if len(tasks) > 0 {
				task := tasks[m.taskIndex]
				err := app.UpdateTaskStatus(task.ID, statusOptions[m.statusCursor])
				if err != nil {
					m.err = err
				} else {
					m.reloadState()
				}
			}
			m.updatingStatus = false
		}
		return m, nil
	}

	switch msg.String() {
	case "esc", "q":
		m.screen = screenDashboard
	case "up", "k":
		if m.taskIndex > 0 {
			m.taskIndex--
		}
	case "down", "j":
		if m.taskIndex < len(tasks)-1 {
			m.taskIndex++
		}
	case "a":
		m.addingTask = true
		m.formField = 0
		m.formErr = ""
		m.titleInput.SetValue("")
		m.assigneeInput.SetValue("")
		m.dueDateInput.SetValue("")
		m.titleInput.Focus()
		m.assigneeInput.Blur()
		m.dueDateInput.Blur()
		return m, textinput.Blink
	case "u", "enter":
		if len(tasks) > 0 {
			current := tasks[m.taskIndex].Status
			for i, s := range statusOptions {
				if s == current {
					m.statusCursor = i
					break
				}
			}
			m.updatingStatus = true
		}
	case "d":
		if len(tasks) > 0 {
			err := app.RemoveTask(tasks[m.taskIndex].ID)
			if err != nil {
				m.err = err
			} else {
				m.reloadState()
				if m.taskIndex >= len(m.state.Tasks) && m.taskIndex > 0 {
					m.taskIndex--
				}
			}
		}
	}
	return m, nil
}

func (m Model) updateTaskForm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.addingTask = false
		m.formErr = ""
		return m, nil

	case "tab", "shift+tab":
		// Avança ou recua entre os 3 campos
		if msg.String() == "tab" {
			m.formField = (m.formField + 1) % 3
		} else {
			m.formField = (m.formField + 2) % 3
		}
		switch m.formField {
		case 0:
			m.titleInput.Focus()
			m.assigneeInput.Blur()
			m.dueDateInput.Blur()
		case 1:
			m.titleInput.Blur()
			m.assigneeInput.Focus()
			m.dueDateInput.Blur()
		case 2:
			m.titleInput.Blur()
			m.assigneeInput.Blur()
			m.dueDateInput.Focus()
		}
		return m, nil

	case "enter":
		// Valida e submete apenas quando no último campo ou se todos preenchidos
		title := strings.TrimSpace(m.titleInput.Value())
		assignee := strings.TrimSpace(m.assigneeInput.Value())
		dateStr := strings.TrimSpace(m.dueDateInput.Value())

		if title == "" {
			m.formErr = "Título obrigatório"
			m.formField = 0
			m.titleInput.Focus()
			m.assigneeInput.Blur()
			m.dueDateInput.Blur()
			return m, nil
		}
		if assignee == "" {
			m.formErr = "Responsável obrigatório"
			m.formField = 1
			m.titleInput.Blur()
			m.assigneeInput.Focus()
			m.dueDateInput.Blur()
			return m, nil
		}

		var dueDate time.Time
		if dateStr != "" {
			var err error
			dueDate, err = time.Parse("2006-01-02", dateStr)
			if err != nil {
				m.formErr = "Formato de data inválido. Use YYYY-MM-DD"
				m.formField = 2
				m.titleInput.Blur()
				m.assigneeInput.Blur()
				m.dueDateInput.Focus()
				return m, nil
			}
		}

		_, err := app.AddTask(app.AddTaskParams{
			Title:    title,
			Assignee: assignee,
			DueDate:  dueDate,
		})
		if err != nil {
			m.formErr = err.Error()
			return m, nil
		}

		m.reloadState()
		m.addingTask = false
		m.formErr = ""
		m.taskIndex = len(m.state.Tasks) - 1
		return m, nil
	}

	// Passa teclas para o input ativo
	var cmd tea.Cmd
	switch m.formField {
	case 0:
		m.titleInput, cmd = m.titleInput.Update(msg)
	case 1:
		m.assigneeInput, cmd = m.assigneeInput.Update(msg)
	case 2:
		m.dueDateInput, cmd = m.dueDateInput.Update(msg)
	}
	return m, cmd
}

func (m Model) viewTasks() string {
	if m.addingTask {
		return m.viewTaskForm()
	}

	tasks := m.state.Tasks

	var taskList string
	if len(tasks) == 0 {
		taskList = dimStyle.Render("  Nenhuma tarefa. Pressione 'a' para adicionar.") + "\n"
	} else {
		for i, t := range tasks {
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
				due = "  " + t.DueDate.Format("02/01")
				if t.IsOverdue() {
					due = criticalStyle.Render(due + " ⚠")
				}
			}

			line := fmt.Sprintf("  %s %-12s  %-15s  %s%s", marker, t.ID, t.Assignee, t.Title, due)

			if i == m.taskIndex {
				taskList += selectedStyle.Render(line) + "\n"
			} else if t.Status == domain.StatusDone {
				taskList += dimStyle.Render(line) + "\n"
			} else {
				taskList += normalItemStyle.Render(line) + "\n"
			}
		}
	}

	var statusMenu string
	if m.updatingStatus && len(tasks) > 0 {
		statusMenu = "\n  " + sectionStyle.Render("Atualizar status:") + "\n"
		for i, s := range statusOptions {
			line := fmt.Sprintf("    %s", s.Label())
			if i == m.statusCursor {
				statusMenu += selectedStyle.Render(line) + "\n"
			} else {
				statusMenu += normalItemStyle.Render(line) + "\n"
			}
		}
		statusMenu += helpStyle.Render("  ↑↓ selecionar  Enter confirmar  Esc cancelar") + "\n"
	}

	help := ""
	if !m.updatingStatus {
		help = helpStyle.Render("  ↑↓/jk navegar  a adicionar  u/Enter status  d deletar  Esc voltar")
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		"\n",
		"  "+headerStyle.Render("Tarefas da Equipe"),
		"\n",
		taskList,
		statusMenu,
		"\n",
		help,
	)
}

func (m Model) viewTaskForm() string {
	labelStyle := lipgloss.NewStyle().Foreground(colorWhite).Width(14)
	activeInputStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorRed).
		Padding(0, 1).
		Width(36)
	inactiveInputStyle := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).
		BorderForeground(colorDimGray).
		Padding(0, 1).
		Width(36)

	renderField := func(label string, input string, active bool) string {
		style := inactiveInputStyle
		if active {
			style = activeInputStyle
		}
		return lipgloss.JoinHorizontal(lipgloss.Top, labelStyle.Render(label), style.Render(input))
	}

	fields := lipgloss.JoinVertical(lipgloss.Left,
		renderField("Título:", m.titleInput.View(), m.formField == 0),
		"",
		renderField("Responsável:", m.assigneeInput.View(), m.formField == 1),
		"",
		renderField("Prazo:", m.dueDateInput.View(), m.formField == 2),
	)

	var errLine string
	if m.formErr != "" {
		errLine = "\n  " + errorStyle.Render("✗ "+m.formErr)
	}

	help := helpStyle.Render("Tab avançar campo  Enter confirmar  Esc cancelar")

	return lipgloss.JoinVertical(lipgloss.Left,
		"\n",
		"  "+headerStyle.Render("Nova Tarefa"),
		"\n",
		lipgloss.NewStyle().MarginLeft(2).Render(fields),
		errLine,
		"\n",
		"  "+help,
	)
}

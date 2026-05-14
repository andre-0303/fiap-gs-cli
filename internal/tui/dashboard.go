package tui

import (
	"fmt"
	"math"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var dashMenuItems = []struct{ key, label string }{
	{"1", "Checklist de Entregas"},
	{"2", "Tarefas da Equipe"},
	{"3", "Validar Pendências"},
	{"q", "Sair"},
}

func (m Model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.menuCursor > 0 {
			m.menuCursor--
		}
	case "down", "j":
		if m.menuCursor < len(dashMenuItems)-1 {
			m.menuCursor++
		}
	case "1":
		m.screen = screenChecklist
		m.catIndex = 0
		m.itemIndex = 0
	case "2":
		m.screen = screenTasks
		m.taskIndex = 0
		m.updatingStatus = false
	case "3":
		m.screen = screenValidate
	case "enter":
		switch m.menuCursor {
		case 0:
			m.screen = screenChecklist
			m.catIndex = 0
			m.itemIndex = 0
		case 1:
			m.screen = screenTasks
			m.taskIndex = 0
			m.updatingStatus = false
		case 2:
			m.screen = screenValidate
		case 3:
			return m, tea.Quit
		}
	case "q":
		return m, tea.Quit
	}
	return m, nil
}

func (m Model) viewDashboard() string {
	p := m.state.Project

	var deadlineStr string
	switch {
	case p.IsExpired():
		deadlineStr = criticalStyle.Render(fmt.Sprintf("✗ Deadline encerrado há %.0fh", math.Abs(p.HoursRemaining())))
	case p.HoursRemaining() <= 48:
		deadlineStr = criticalStyle.Render(fmt.Sprintf("⚠ %.0fh restantes — URGENTE!", p.HoursRemaining()))
	default:
		deadlineStr = fmt.Sprintf("⏳ %d dias, %dh restantes  (%s)",
			p.DaysRemaining(),
			int(p.HoursRemaining())%24,
			p.Deadline.Format("02/01/2006"),
		)
	}

	progress := m.state.OverallProgress()
	progressLine := "Progresso: " + renderProgressBar(progress, 28)

	critical := m.state.CriticalPending()
	var alertLine string
	if len(critical) > 0 {
		alertLine = criticalStyle.Render(fmt.Sprintf("⚠ %d bloqueador(es) crítico(s) pendente(s)!", len(critical)))
	} else {
		alertLine = completedStyle.Render("✓ Nenhum bloqueador crítico")
	}

	header := lipgloss.JoinVertical(lipgloss.Left,
		headerStyle.Render(p.Name),
		deadlineStr,
		progressLine,
		alertLine,
	)

	var menu string
	for i, item := range dashMenuItems {
		line := fmt.Sprintf("  [%s] %s", item.key, item.label)
		if i == m.menuCursor {
			menu += selectedStyle.Render(line) + "\n"
		} else {
			menu += normalItemStyle.Render(line) + "\n"
		}
	}

	help := helpStyle.Render("↑↓/jk navegar  Enter/número selecionar  q sair")

	return lipgloss.JoinVertical(lipgloss.Left,
		RenderLogo(m.version),
		"\n",
		"  "+header,
		"\n",
		menu,
		"\n",
		"  "+help,
	)
}

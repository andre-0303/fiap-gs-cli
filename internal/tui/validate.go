package tui

import (
	"fmt"
	"math"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) updateValidate(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.screen = screenDashboard
	}
	return m, nil
}

func (m Model) viewValidate() string {
	p := m.state.Project
	critical := m.state.CriticalPending()
	pending := m.state.NonCriticalPending()
	progress := m.state.OverallProgress()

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

	var criticalSection string
	if len(critical) > 0 {
		criticalSection = criticalStyle.Render(fmt.Sprintf("⚠ CRÍTICOS (%d itens):", len(critical))) + "\n"
		for _, item := range critical {
			criticalSection += fmt.Sprintf("  • %s  [%s]\n", item.Title, item.Category)
		}
		criticalSection += "\n"
	} else {
		criticalSection = completedStyle.Render("✓ Nenhum bloqueador crítico encontrado.") + "\n\n"
	}

	var pendingSection string
	if len(pending) > 0 {
		pendingSection = dimStyle.Render(fmt.Sprintf("ℹ PENDENTES (%d itens):", len(pending))) + "\n"
		for _, item := range pending {
			pendingSection += dimStyle.Render(fmt.Sprintf("  • %s  [%s]", item.Title, item.Category)) + "\n"
		}
		pendingSection += "\n"
	}

	progressLine := "Progresso geral: " + renderProgressBar(progress, 24)
	help := helpStyle.Render("Esc/q voltar")

	return lipgloss.JoinVertical(lipgloss.Left,
		"\n",
		"  "+headerStyle.Render("Validação de Pendências — "+p.Name),
		"  "+deadlineStr,
		"\n",
		"  "+criticalSection,
		"  "+pendingSection,
		"  "+progressLine,
		"\n",
		"  "+help,
	)
}

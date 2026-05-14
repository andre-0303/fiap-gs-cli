package tui

import (
	"fmt"
	"math"
	"strings"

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

func (m Model) contentWidth() int {
	w := m.width
	if w < 64 {
		w = 80 // default before WindowSizeMsg fires
	}
	// Leave left margin (2) + right margin (2)
	return w - 4
}

func (m Model) viewDashboard() string {
	p := m.state.Project
	cw := m.contentWidth()

	// ── Deadline ──────────────────────────────────────────────────
	var deadlineStr string
	switch {
	case p.IsExpired():
		deadlineStr = criticalStyle.Render(
			fmt.Sprintf("✗  deadline encerrado há %.0fh", math.Abs(p.HoursRemaining())),
		)
	case p.HoursRemaining() <= 48:
		deadlineStr = criticalStyle.Render(
			fmt.Sprintf("⚠  %.0fh restantes — URGENTE!", p.HoursRemaining()),
		)
	default:
		days := p.DaysRemaining()
		hours := int(p.HoursRemaining()) % 24
		date := p.Deadline.Format("02/01/2006")
		deadlineStr = dimStyle.Render("⏳ ") +
			accentStyle.Render(fmt.Sprintf("%dd %dh", days, hours)) +
			dimStyle.Render(fmt.Sprintf("  até %s", date))
	}

	// ── Progresso ─────────────────────────────────────────────────
	progress := m.state.OverallProgress()
	barWidth := cw - 14 // card left-border(2) + label space(4) + "NN%"(4) + margin
	if barWidth < 20 {
		barWidth = 20
	}
	progressLine := renderProgressBar(progress, barWidth)

	// ── Alerta crítico ─────────────────m───────────────────────────
	critical := m.state.CriticalPending()
	var alertLine string
	if len(critical) > 0 {
		count := pluralize(len(critical), "bloqueador crítico", "bloqueadores críticos")
		alertLine = criticalStyle.Render("⚠  " + count + " pendente")
	} else {
		alertLine = completedStyle.Render("✓  sem bloqueadores críticos")
	}

	// ── Status card ───────────────────────────────────────────────
	statusCard := cardStyle.Render(lipgloss.JoinVertical(lipgloss.Left,
		headerStyle.Render(p.Name),
		deadlineStr,
		progressLine,
		"",
		alertLine,
	))

	// ── Separator ─────────────────────────────────────────────────
	sep := renderSeparator(cw)

	// ── Menu ──────────────────────────────────────────────────────
	// Use lipgloss.Width() to measure ANSI strings and compute gap manually.
	// lipgloss.NewStyle().Width().Render(ansiStr) double-wraps ANSI → miscounts → line overflow.
	var menu string
	for i, item := range dashMenuItems {
		isSelected := i == m.menuCursor

		arrowRendered := "  "
		if isSelected {
			arrowRendered = menuArrowStyle.Render("❯ ")
		}

		labelRendered := dimStyle.Render(item.label)
		if isSelected {
			labelRendered = selectedStyle.Render(item.label)
		}

		keyRendered := menuKeyStyle.Render(item.key)

		// Build left portion and measure with lipgloss.Width (strips ANSI correctly)
		leftPart := "  " + arrowRendered + labelRendered
		gap := cw - lipgloss.Width(leftPart) - lipgloss.Width(keyRendered)
		if gap < 2 {
			gap = 2
		}

		line := leftPart + strings.Repeat(" ", gap) + keyRendered
		menu += line + "\n"
	}

	// ── Help ──────────────────────────────────────────────────────
	helpText := strings.Join([]string{
		helpStyle.Render("↑↓") + helpKeyStyle.Render("/jk"),
		helpKeyStyle.Render(" navegar  "),
		helpStyle.Render("Enter") + helpKeyStyle.Render(" ou número selecionar  "),
		helpStyle.Render("q") + helpKeyStyle.Render(" sair"),
	}, "")

	indent := lipgloss.NewStyle().MarginLeft(2)
	return lipgloss.JoinVertical(lipgloss.Left,
		indent.Render(RenderLogo(m.version, cw)),
		"",
		indent.Render(statusCard),
		"",
		"  "+sep,
		"",
		menu,
		"",
		"  "+helpText,
	)
}

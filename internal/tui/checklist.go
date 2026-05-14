package tui

import (
	"fmt"

	"github.com/andre-0303/fiap-gs/internal/app"
	"github.com/andre-0303/fiap-gs/internal/domain"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) updateChecklist(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	cats := domain.Categories()
	items := m.itemsForCategory(cats[m.catIndex])

	switch msg.String() {
	case "esc", "q":
		m.screen = screenDashboard
	case "left", "h":
		if m.catIndex > 0 {
			m.catIndex--
			m.itemIndex = 0
		}
	case "right", "l":
		if m.catIndex < len(cats)-1 {
			m.catIndex++
			m.itemIndex = 0
		}
	case "up", "k":
		if m.itemIndex > 0 {
			m.itemIndex--
		}
	case "down", "j":
		if m.itemIndex < len(items)-1 {
			m.itemIndex++
		}
	case " ", "enter":
		if len(items) > 0 {
			_, err := app.ToggleDelivery(items[m.itemIndex].ID)
			if err != nil {
				m.err = err
			} else {
				m.reloadState()
			}
		}
	}
	return m, nil
}

func (m Model) itemsForCategory(category string) []domain.DeliveryItem {
	var result []domain.DeliveryItem
	for _, d := range m.state.Deliveries {
		if d.Category == category {
			result = append(result, d)
		}
	}
	return result
}

func (m Model) viewChecklist() string {
	cats := domain.Categories()
	currentCat := cats[m.catIndex]
	items := m.itemsForCategory(currentCat)

	// Category tabs
	var tabs string
	for i, cat := range cats {
		progress := m.state.ProgressByCategory(cat)
		label := fmt.Sprintf(" %s %d%% ", cat, progress)
		if i == m.catIndex {
			tabs += selectedStyle.Render(label)
		} else {
			tabs += dimStyle.Render(label)
		}
		tabs += "  "
	}

	// Items
	var itemList string
	for i, item := range items {
		var marker, style string
		if item.Completed {
			marker = "[✓]"
			style = "completed"
		} else if item.Critical {
			marker = "[ ]"
			style = "critical"
		} else {
			marker = "[ ]"
			style = "normal"
		}

		line := fmt.Sprintf("  %s %s", marker, item.Title)
		if i == m.itemIndex {
			itemList += selectedStyle.Render(line) + "\n"
		} else {
			switch style {
			case "completed":
				itemList += completedStyle.Render(line) + "\n"
			case "critical":
				itemList += criticalStyle.Render(line) + "\n"
			default:
				itemList += normalItemStyle.Render(line) + "\n"
			}
		}
	}

	// Progress bar for current category
	progress := m.state.ProgressByCategory(currentCat)
	progressLine := renderProgressBar(progress, 28)

	help := helpStyle.Render("←→/hl categoria  ↑↓/jk item  Espaço/Enter toggle  Esc voltar")

	return lipgloss.JoinVertical(lipgloss.Left,
		"\n",
		"  "+headerStyle.Render("Checklist de Entregas"),
		"\n",
		"  "+tabs,
		"\n",
		"  "+progressLine,
		"\n",
		itemList,
		"\n",
		"  "+help,
	)
}

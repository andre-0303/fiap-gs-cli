package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorRed     = lipgloss.Color("#ef135b")
	colorGreen   = lipgloss.Color("#069b38")
	colorYellow  = lipgloss.Color("#FF8800")
	colorWhite   = lipgloss.Color("#FFFFFF")
	colorGray    = lipgloss.Color("#888888")
	colorDimGray = lipgloss.Color("#444444")

	headerStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	selectedStyle = lipgloss.NewStyle().
			Background(colorRed).
			Foreground(colorWhite).
			Bold(true).
			Padding(0, 1)

	normalItemStyle = lipgloss.NewStyle().
			Padding(0, 1)

	completedStyle = lipgloss.NewStyle().
			Foreground(colorGreen)

	criticalStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(colorGray)

	sectionStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Bold(true).
			MarginTop(1)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorDimGray).
			MarginTop(1)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorYellow).
			Bold(true)
)

func renderProgressBar(percent, width int) string {
	filled := width * percent / 100
	bar := lipgloss.NewStyle().Foreground(colorGreen).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(colorDimGray).Render(strings.Repeat("░", width-filled))
	return fmt.Sprintf("%s %d%%", bar, percent)
}

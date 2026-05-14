package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

var (
	colorRed      = lipgloss.Color("#ef135b")
	colorGreen    = lipgloss.Color("#00C851")
	colorAmber    = lipgloss.Color("#FFB800")
	colorWhite    = lipgloss.Color("#FFFFFF")
	colorGray     = lipgloss.Color("#888888")
	colorDimGray  = lipgloss.Color("#444444")
	colorBorder   = lipgloss.Color("#2a2a2a")
	colorSubtle   = lipgloss.Color("#333333")

	// Project header
	headerStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	accentStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Bold(true)

	// Menu
	selectedStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	normalItemStyle = lipgloss.NewStyle().
			Foreground(colorGray)

	menuArrowStyle = lipgloss.NewStyle().
			Foreground(colorRed).
			Bold(true)

	menuKeyStyle = lipgloss.NewStyle().
			Foreground(colorDimGray)

	// Status badges
	completedStyle = lipgloss.NewStyle().
			Foreground(colorGreen)

	criticalStyle = lipgloss.NewStyle().
			Foreground(colorAmber).
			Bold(true)

	dimStyle = lipgloss.NewStyle().
			Foreground(colorGray)

	sectionStyle = lipgloss.NewStyle().
			Foreground(colorWhite).
			Bold(true).
			MarginTop(1)

	// Card container
	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.Border{
			Left: "▌",
		}, false, false, false, true).
			BorderForeground(colorRed).
			PaddingLeft(1)

	// Separator line
	separatorStyle = lipgloss.NewStyle().
			Foreground(colorSubtle)

	helpStyle = lipgloss.NewStyle().
			Foreground(colorDimGray)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(colorGray)

	errorStyle = lipgloss.NewStyle().
			Foreground(colorAmber).
			Bold(true)
)

func renderProgressBar(percent, width int) string {
	filled := width * percent / 100

	var fillColor lipgloss.Color
	switch {
	case percent >= 80:
		fillColor = colorGreen
	case percent >= 40:
		fillColor = lipgloss.Color("#FFB800")
	default:
		fillColor = colorRed
	}

	bar := lipgloss.NewStyle().Foreground(fillColor).Render(strings.Repeat("█", filled)) +
		lipgloss.NewStyle().Foreground(colorDimGray).Render(strings.Repeat("░", width-filled))
	return fmt.Sprintf("%s %d%%", bar, percent)
}

func renderSeparator(width int) string {
	return separatorStyle.Render(strings.Repeat("─", width))
}

func pluralize(n int, singular, plural string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, singular)
	}
	return fmt.Sprintf("%d %s", n, plural)
}

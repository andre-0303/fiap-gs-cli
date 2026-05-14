package tui

import "github.com/charmbracelet/lipgloss"

const fiapAscii = `
███████╗██╗  █████╗ ██████╗
██╔════╝██║ ██╔══██╗██╔══██╗
█████╗  ██║ ███████║██████╔╝
██╔══╝  ██║ ██╔══██║██╔═══╝
██║     ██║ ██║  ██║██║
╚═╝     ╚═╝ ╚═╝  ╚═╝╚═╝     `

var (
	logoAsciiStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ef135b")).Bold(true)
	logoTitleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFFFFF")).Bold(true)
	logoTagStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#888888"))
)

func RenderLogo(version string, _ int) string {
	row2 := lipgloss.JoinHorizontal(lipgloss.Left,
		logoTitleStyle.Render("GS HELPER"),
		logoTagStyle.Render("   Global Solution CLI  ·  "+version),
	)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		logoAsciiStyle.Render(fiapAscii),
		"",
		row2,
	)
}

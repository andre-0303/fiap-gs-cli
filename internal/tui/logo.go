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
	logoBoxStyle   = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#ef135b")).
			Padding(1, 3)
)

func RenderLogo(version string) string {
	content := lipgloss.JoinVertical(
		lipgloss.Left,
		logoAsciiStyle.Render(fiapAscii),
		"",
		logoTitleStyle.Render("GS HELPER"),
		logoTagStyle.Render("Global Solution CLI  ·  "+version),
	)
	return logoBoxStyle.Render(content)
}

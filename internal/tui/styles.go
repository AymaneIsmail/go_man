package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorBorder  = lipgloss.Color("5")
	colorFocused = lipgloss.Color("69")
	colorTitle   = lipgloss.Color("15")

	// Panel
	PanelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorBorder).
			Padding(0, 1)

	// Focused Panel
	FocusedPanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colorFocused).
				Padding(0, 1)

	// Title Style
	TitleStyle = lipgloss.NewStyle().
			Foreground(colorTitle).
			Bold(true)
)

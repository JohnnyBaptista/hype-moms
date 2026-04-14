package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12")).
			Padding(0, 1)

	activeIconStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")) // verde

	partialIconStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("11")) // amarelo

	inactiveIconStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("8")) // cinza

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15"))

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("7"))

	statusStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))
)

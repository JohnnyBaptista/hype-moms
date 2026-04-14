package tui

import tea "github.com/charmbracelet/bubbletea"

type keyAction int

const (
	keyUp keyAction = iota
	keyDown
	keyToggle
	keyReload
	keyQuit
	keyUnknown
)

func parseKey(msg tea.KeyMsg) keyAction {
	switch msg.String() {
	case "up", "k":
		return keyUp
	case "down", "j":
		return keyDown
	case "enter", " ":
		return keyToggle
	case "r", "R":
		return keyReload
	case "q", "Q", "esc", "ctrl+c":
		return keyQuit
	}
	return keyUnknown
}

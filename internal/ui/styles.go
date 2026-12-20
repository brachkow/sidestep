// Package ui holds the terminal UI: Bubble Tea models, huh forms and the copy progress bar.
// Models receive data and callbacks, so tests drive them without a terminal.
package ui

import (
	"charm.land/lipgloss/v2"
)

const dateLayout = "2006-01-02 15:04"

var (
	cursorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	dimStyle     = lipgloss.NewStyle().Faint(true)
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Yellow)
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Green)
	actionStyle  = lipgloss.NewStyle().Padding(0, 1)
	activeStyle  = actionStyle.Reverse(true)
)

func plural(count int, singular, pluralForm string) string {
	if count == 1 {
		return singular
	}
	return pluralForm
}

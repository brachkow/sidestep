package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/brachkow/sidestep/internal/sidestep"
)

// RemoveFunc removes an instance; it is sidestep.RemoveInstance outside tests.
type RemoveFunc func(instance sidestep.Instance, force bool) (sidestep.RemoveOutcome, error)

type listMode int

const (
	browseMode listMode = iota
	actionsMode
	confirmForceMode
)

var listActions = []string{"open", "remove"}

type removedMsg struct {
	instance sidestep.Instance
	outcome  sidestep.RemoveOutcome
	err      error
}

// InstanceList browses instances and opens or removes the selected one.
type InstanceList struct {
	instances   []sidestep.Instance
	remove      RemoveFunc
	index       int
	actionIndex int
	mode        listMode
	message     string
	failure     string
	// OpenPath is set when the user picked "open"; the caller opens a shell there after exit.
	OpenPath string
}

// NewInstanceList starts on the first instance in browse mode.
func NewInstanceList(instances []sidestep.Instance, remove RemoveFunc) InstanceList {
	return InstanceList{instances: instances, remove: remove}
}

func (m InstanceList) Init() tea.Cmd { return nil }

func (m InstanceList) current() (sidestep.Instance, bool) {
	if m.index >= len(m.instances) {
		return sidestep.Instance{}, false
	}
	return m.instances[m.index], true
}

func (m InstanceList) removeCurrent(force bool) tea.Cmd {
	current, ok := m.current()
	if !ok {
		return nil
	}
	return func() tea.Msg {
		outcome, err := m.remove(current, force)
		return removedMsg{instance: current, outcome: outcome, err: err}
	}
}

func (m InstanceList) handleRemoved(msg removedMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil {
		m.failure = msg.err.Error()
		m.mode = browseMode
		return m, nil
	}
	if msg.outcome == sidestep.Dirty {
		m.mode = confirmForceMode
		return m, nil
	}
	remaining := make([]sidestep.Instance, 0, len(m.instances))
	for _, instance := range m.instances {
		if instance.Name != msg.instance.Name {
			remaining = append(remaining, instance)
		}
	}
	m.instances = remaining
	m.index = min(m.index, max(0, len(remaining)-1))
	m.message = fmt.Sprintf("Moved %q to Trash.", msg.instance.Name)
	m.failure = ""
	m.mode = browseMode
	if len(remaining) == 0 {
		return m, tea.Quit
	}
	return m, nil
}

func (m InstanceList) handleBrowse(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		m.index = max(0, m.index-1)
	case "down", "j":
		m.index = min(len(m.instances)-1, m.index+1)
	case "enter":
		m.actionIndex = 0
		m.message = ""
		m.failure = ""
		m.mode = actionsMode
	case "esc":
		return m, tea.Quit
	}
	return m, nil
}

func (m InstanceList) handleActions(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.mode = browseMode
	case "left", "h":
		m.actionIndex = max(0, m.actionIndex-1)
	case "right", "l":
		m.actionIndex = min(len(listActions)-1, m.actionIndex+1)
	case "enter":
		run := map[string]func() (tea.Model, tea.Cmd){
			"open": func() (tea.Model, tea.Cmd) {
				current, _ := m.current()
				m.OpenPath = current.Path
				return m, tea.Quit
			},
			"remove": func() (tea.Model, tea.Cmd) { return m, m.removeCurrent(false) },
		}
		return run[listActions[m.actionIndex]]()
	}
	return m, nil
}

func (m InstanceList) handleConfirmForce(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "y":
		return m, m.removeCurrent(true)
	case "n", "esc":
		m.mode = browseMode
	}
	return m, nil
}

func (m InstanceList) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case removedMsg:
		return m.handleRemoved(msg)
	case tea.KeyPressMsg:
		key := msg.String()
		if key == "q" || key == "ctrl+c" {
			return m, tea.Quit
		}
		handlers := map[listMode]func(string) (tea.Model, tea.Cmd){
			browseMode:       m.handleBrowse,
			actionsMode:      m.handleActions,
			confirmForceMode: m.handleConfirmForce,
		}
		return handlers[m.mode](key)
	}
	return m, nil
}

func (m InstanceList) row(index int, instance sidestep.Instance, nameWidth int) string {
	name := lipgloss.NewStyle().Width(nameWidth + 2).Render("  " + instance.Name)
	if index == m.index {
		name = cursorStyle.Width(nameWidth + 2).Render("❯ " + instance.Name)
	}
	return strings.Join([]string{
		name,
		dimStyle.Render(instance.CreatedAt.Format(dateLayout)),
		dimStyle.Render(instance.Path),
	}, "  ")
}

func (m InstanceList) footer() string {
	current, ok := m.current()
	footers := map[listMode]func() string{
		browseMode: func() string { return dimStyle.Render("↑/↓ select · enter actions · q quit") },
		actionsMode: func() string {
			buttons := make([]string, 0, len(listActions))
			for index, action := range listActions {
				style := actionStyle
				if index == m.actionIndex {
					style = activeStyle
				}
				buttons = append(buttons, style.Render(action))
			}
			return strings.Join(buttons, "  ") + "  " + dimStyle.Render("←/→ · enter run · esc back")
		},
		confirmForceMode: func() string {
			return warningStyle.Render(fmt.Sprintf("%q has uncommitted changes — force remove? (y/n)", current.Name))
		},
	}
	if !ok {
		return ""
	}
	return footers[m.mode]()
}

func (m InstanceList) View() tea.View {
	nameWidth := 0
	for _, instance := range m.instances {
		nameWidth = max(nameWidth, lipgloss.Width(instance.Name))
	}
	var lines []string
	for index, instance := range m.instances {
		lines = append(lines, m.row(index, instance, nameWidth))
	}
	lines = append(lines, "", m.footer())
	if m.message != "" {
		lines = append(lines, "", successStyle.Render(m.message))
	}
	if m.failure != "" {
		lines = append(lines, "", warningStyle.Render(m.failure))
	}
	return tea.NewView(strings.Join(lines, "\n") + "\n")
}

// RunInstanceList runs the list until the user quits and returns the path to open, if any.
func RunInstanceList(instances []sidestep.Instance, remove RemoveFunc) (string, error) {
	final, err := tea.NewProgram(NewInstanceList(instances, remove)).Run()
	if err != nil {
		return "", err
	}
	return final.(InstanceList).OpenPath, nil
}

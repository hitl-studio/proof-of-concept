package app

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		cmd = handleWindowSizeMsg(msg, &m)

	case tea.KeyPressMsg:
		cmd = handleKeyPressMsg(msg, &m)
	}

	return m, cmd
}

func handleKeyPressMsg(msg tea.KeyPressMsg, m *Model) tea.Cmd {
	switch {
	case key.Matches(msg, m.keys.Focus):
		m.switchPanelFocus()

	case key.Matches(msg, m.keys.Quit):
		return tea.Quit
	}

	return nil
}

func handleWindowSizeMsg(msg tea.WindowSizeMsg, m *Model) tea.Cmd {
	m.width = msg.Width
	m.height = msg.Height
	m.updatePanelLayout()
	return nil
}

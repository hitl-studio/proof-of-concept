package app

import (
	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

const (
	explorerMinWidth   = 20
	workspaceMinWidth  = 20
	containerMinHeight = 10
)

func (m Model) View() tea.View {
	helpView := m.help.View(m.keys)

	panels := lip.JoinHorizontal(
		lip.Top,
		m.explorer.View(),
		m.workspace.View(),
	)
	body := lip.JoinVertical(lip.Left, panels, helpView)

	view := tea.NewView(body)
	view.AltScreen = true
	view.WindowTitle = "HITL Studio"
	return view
}

func (m *Model) switchPanelFocus() {
	m.focus = func() focusArea {
		switch m.focus {
		case focusExplorer:
			return focusWorkspace
		case focusWorkspace:
			return focusExplorer
		default:
			return focusExplorer
		}
	}()

	m.updatePanelFocus()
}

func (m *Model) updatePanelFocus() {
	m.explorer.SetFocused(m.focus == focusExplorer)
	m.workspace.SetFocused(m.focus == focusWorkspace)
}

func (m *Model) updatePanelLayout() {
	m.help.SetWidth(m.width)

	explorerWidth := m.width / 4
	explorerWidth = max(explorerWidth, explorerMinWidth)

	workspaceWidth := m.width - explorerWidth
	workspaceWidth = max(workspaceWidth, workspaceMinWidth)

	helpHeight := lip.Height(m.help.View(m.keys))

	panelHeight := m.height - helpHeight
	panelHeight = max(panelHeight, containerMinHeight)

	m.explorer.SetSize(explorerWidth, panelHeight)
	m.workspace.SetSize(workspaceWidth, panelHeight)
}

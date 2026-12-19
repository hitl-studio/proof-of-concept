package app

import tea "charm.land/bubbletea/v2"

func (m *Model) View() tea.View {
	view := tea.NewView("")

	if current, exists := m.container.
		MakeNavigationRouter().Current(); exists {
		view = current.View()
	}

	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.WindowTitle = "HITL Studio"
	return view
}

package panel

import (
	lip "charm.land/lipgloss/v2"
)

func (m Model) View() string {
	panelStyle := m.Styles.panel

	if m.Focused {
		panelStyle = m.Styles.focusedPanel
	}

	body := lip.JoinVertical(
		lip.Left,
		m.Title,
		"",
		m.Content,
	)

	return panelStyle.
		Width(m.Width).
		Height(m.Height).
		Padding(0, 1).
		Render(body)
}

package app

import tea "charm.land/bubbletea/v2"

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, cmd := m.container.MakeNavigationRouter().Send(msg)
	return m, cmd
}

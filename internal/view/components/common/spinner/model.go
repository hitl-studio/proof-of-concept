package spinner

import (
	"poc/internal/view/styles"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	spinner.Model
}

func New(themes *styles.Provider) Model {
	model := spinner.New(
		spinner.WithSpinner(spinner.MiniDot),
		spinner.WithStyle(defaultStyle(themes.Current())),
	)

	return Model{Model: model}
}

func (m Model) Start() tea.Cmd {
	return m.Tick
}

func (m *Model) Update(msg tea.Msg) tea.Cmd {
	updated, command := m.Model.Update(msg)
	m.Model = updated
	return command
}

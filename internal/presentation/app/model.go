package app

import (
	"poc/internal/navigation"

	tea "charm.land/bubbletea/v2"
)

type Container interface {
	MakeNavigationRouter() *navigation.Router
}

type Model struct {
	container Container
}

func New(container Container) *Model {
	return &Model{
		container: container,
	}
}

func (m *Model) Init() tea.Cmd {
	if current, exists := m.container.
		MakeNavigationRouter().Current(); exists {
		return current.Init()
	}

	return nil
}

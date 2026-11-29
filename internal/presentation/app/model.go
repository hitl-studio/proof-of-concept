package app

import (
	"poc/internal/domain/usecases"
	"poc/internal/view/help"
	"poc/internal/view/panel"

	tea "charm.land/bubbletea/v2"
)

type Container interface {
	MakeInitProjectUseCase() usecases.InitProject
}

type focusArea int

const (
	focusExplorer focusArea = iota
	focusWorkspace
)

type Model struct {
	container Container
	width     int
	height    int
	focus     focusArea
	keys      keyMap
	help      help.Model
	explorer  panel.Model
	workspace panel.Model
}

func New(container Container) Model {
	helpModel := help.New()
	helpModel.SetWidth(80)

	model := Model{
		container: container,
		width:     80,
		height:    24,
		focus:     focusExplorer,
		keys:      newKeyMap(),
		help:      helpModel,
		explorer:  panel.New("Explorer"),
		workspace: panel.New("Workspace"),
	}
	model.updatePanelLayout()
	model.updatePanelFocus()

	return model
}

func (m Model) Init() tea.Cmd {
	return nil
}

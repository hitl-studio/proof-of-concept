package help

import (
	bubbleshelp "charm.land/bubbles/v2/help"
)

type Model struct {
	bubbleshelp.Model
}

func New() Model {
	model := bubbleshelp.New()
	model.Styles = defaultStyles()

	return Model{Model: model}
}

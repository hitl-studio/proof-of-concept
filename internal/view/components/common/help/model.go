package help

import (
	"poc/internal/view/styles"

	bubbleshelp "charm.land/bubbles/v2/help"
)

type Model struct {
	bubbleshelp.Model
}

func New(themes *styles.Provider) Model {
	model := bubbleshelp.New()
	model.Styles = defaultStyles(themes.Current())

	return Model{Model: model}
}

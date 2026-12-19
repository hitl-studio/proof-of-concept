package themes

import (
	"poc/internal/core"
	"poc/internal/view/styles"

	"charm.land/huh/v2"
)

const (
	titleKey       = "splash.themePicker.title"
	descriptionKey = "splash.themePicker.description"
)

type Option struct {
	ID   string
	Name string
}

type Model struct {
	*huh.Form
	ThemeID string
}

func New(
	width int,
	l10n *core.L10n,
	themes *styles.Provider,
	options []Option,
	currentID string,
) *Model {
	model := &Model{ThemeID: currentID}
	selectOptions := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		name := option.Name
		if name == "" {
			name = option.ID
		}
		selectOptions = append(selectOptions, huh.NewOption(name, option.ID))
	}

	selector := huh.NewSelect[string]().
		Key("theme").
		Options(selectOptions...).
		Value(&model.ThemeID)

	model.Form = huh.NewForm(
		huh.NewGroup(selector).
			Title(l10n.Text(titleKey)).
			Description(l10n.Text(descriptionKey)),
	).
		WithShowHelp(false).
		WithTheme(formTheme(themes.Current()))
	model.SetWidth(width)

	return model
}

func (m *Model) SetWidth(width int) {
	m.Form.WithWidth(max(width-2, 1))
}

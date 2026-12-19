package reasoning

import (
	"poc/internal/core"
	"poc/internal/view/styles"

	"charm.land/huh/v2"
)

const (
	titleKey       = "splash.reasoningPicker.title"
	descriptionKey = "splash.reasoningPicker.description"
	emptyKey       = "splash.reasoningPicker.empty"
	visibleOptions = 4
)

type Option struct {
	ID   string
	Name string
}

type Model struct {
	*huh.Form
	ReasoningID string
	optionIDs   []string
	group       *huh.Group
	title       string
	width       int
}

func New(
	width int,
	l10n *core.L10n,
	themes *styles.Provider,
	options []Option,
	currentID string,
) *Model {
	model := &Model{
		ReasoningID: currentID,
		optionIDs:   make([]string, 0, len(options)),
		title:       l10n.Text(titleKey),
	}
	selectOptions := make([]huh.Option[string], 0, len(options))
	for _, option := range options {
		model.optionIDs = append(model.optionIDs, option.ID)
		name := option.Name
		if name == "" {
			name = option.ID
		}
		selectOptions = append(selectOptions, huh.NewOption(name, option.ID))
	}

	selector := huh.NewSelect[string]().
		Key("reasoning").
		Options(selectOptions...).
		Value(&model.ReasoningID)
	if len(selectOptions) > visibleOptions {
		selector.Height(visibleOptions)
	}
	if len(selectOptions) == 0 {
		selector.Title(l10n.Text(emptyKey))
	}

	model.group = huh.NewGroup(selector).
		Title(model.title).
		Description(l10n.Text(descriptionKey))
	model.Form = huh.NewForm(model.group).
		WithShowHelp(false).
		WithTheme(formTheme(themes.Current()))
	model.SetWidth(width)

	return model
}

func (m *Model) SetWidth(width int) {
	m.width = width
	m.Form.WithWidth(max(width-2, 1))
}

func (m *Model) position() int {
	for index, id := range m.optionIDs {
		if id == m.ReasoningID {
			return index + 1
		}
	}
	return 0
}

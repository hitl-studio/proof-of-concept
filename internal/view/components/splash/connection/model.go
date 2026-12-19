package connection

import (
	"errors"
	"fmt"
	"strings"

	"poc/internal/core"
	"poc/internal/view/styles"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	titleKey        = "splash.connection.title"
	descriptionKey  = "splash.connection.description"
	linkKey         = "splash.connection.commandLink"
	placeholderKey  = "splash.connection.commandPlaceholder"
	urlKey          = "splash.connection.supportedAgentsURL"
	emptyCommandKey = "splash.connection.emptyCommand"
)

type Model struct {
	*huh.Form
	Command string
}

func New(
	width int,
	l10n *core.L10n,
	themes *styles.Provider,
	command string,
) *Model {

	model := &Model{Command: command}
	commandLink := ansi.SetHyperlink(
		l10n.Text(urlKey),
	) +
		l10n.Text(linkKey) +
		ansi.ResetHyperlink()
	commandInput := huh.NewInput().
		Key("command").
		Placeholder(l10n.Text(placeholderKey)).
		Prompt("› ").
		Value(&model.Command).
		Validate(func(value string) error {
			if strings.TrimSpace(value) == "" {
				return errors.New(l10n.Text(emptyCommandKey))
			}
			return nil
		})

	model.Form = huh.NewForm(
		huh.NewGroup(commandInput).
			Title(l10n.Text(titleKey)).
			Description(fmt.Sprintf(
				l10n.Text(descriptionKey),
				commandLink,
			)),
	).
		WithShowHelp(false).
		WithShowErrors(true).
		WithTheme(formTheme(themes.Current()))
	model.SetWidth(width)

	return model
}

func (m *Model) SetWidth(width int) {
	m.Form.WithWidth(max(width-2, 1))
}

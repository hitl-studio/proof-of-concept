package connection

import (
	"errors"
	"fmt"
	"strings"

	"poc/internal/core"
	keys "poc/internal/resources/generated/l10n"
	"poc/internal/view/styles"

	"charm.land/huh/v2"
	"github.com/charmbracelet/x/ansi"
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
		l10n.Text(keys.SplashConnectionSupportedAgentsURLKey),
	) +
		l10n.Text(keys.SplashConnectionCommandLinkKey) +
		ansi.ResetHyperlink()
	commandInput := huh.NewInput().
		Key("command").
		Placeholder(l10n.Text(keys.SplashConnectionCommandPlaceholderKey)).
		Prompt("› ").
		Value(&model.Command).
		Validate(func(value string) error {
			if strings.TrimSpace(value) == "" {
				return errors.New(l10n.Text(keys.SplashConnectionEmptyCommandKey))
			}
			return nil
		})

	model.Form = huh.NewForm(
		huh.NewGroup(commandInput).
			Title(l10n.Text(keys.SplashConnectionTitleKey)).
			Description(fmt.Sprintf(
				l10n.Text(keys.SplashConnectionDescriptionKey),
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

package splash

import (
	"context"

	"poc/internal/core"
	"poc/internal/domain/models"
	"poc/internal/domain/repositories"
	"poc/internal/domain/usecases"
	"poc/internal/view/components/common/spinner"
	"poc/internal/view/components/splash/connection"
	"poc/internal/view/components/splash/llm"
	"poc/internal/view/components/splash/reasoning"
	"poc/internal/view/components/splash/themes"
	"poc/internal/view/styles"

	tea "charm.land/bubbletea/v2"
)

type Container interface {
	MakeL10n() *core.L10n
	MakeManageACPUseCase() usecases.ManageACP
	MakeSettingsRepository() repositories.Settings
	MakeStylesProvider() *styles.Provider
}

type Config struct {
	Version string
}

type menuItem struct {
	action action
	label  string
}

type Model struct {
	container Container
	context   context.Context
	config    Config

	// Layout
	width  int
	height int

	// Styles and localization
	l10n   *core.L10n
	themes *styles.Provider

	// Key maps
	keys      keyMap
	modalKeys modalKeyMap

	// Subviews
	modelForm      *llm.Model
	connectionForm *connection.Model
	reasoningForm  *reasoning.Model
	themeForm      *themes.Model
	progress       *spinner.Model

	// ACP state
	modelOptions       models.ACPModelOptions
	acpConfiguration   models.ACPConfiguration
	modelConfiguration models.ACPModelConfiguration

	// Misc
	cursor          int
	operation       operation
	connectionState connectionState
}

func New(ctx context.Context, container Container, config Config) *Model {
	return &Model{
		container: container,
		context:   ctx,
		config:    config,
		width:     80,
		height:    24,
		keys:      newKeyMap(),
		l10n:      container.MakeL10n(),
		themes:    container.MakeStylesProvider(),
		modalKeys: newModalKeyMap(),
	}
}

func (m *Model) Init() tea.Cmd {
	return m.loadACPConfiguration()
}

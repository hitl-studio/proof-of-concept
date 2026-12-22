package splash

import (
	"context"

	"poc/internal/core"
	"poc/internal/core/fs"
	"poc/internal/core/git"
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
	MakeApplicationConfig() *core.Config
	MakeFileManager() *fs.Manager
	MakeGitManager() *git.Manager
	MakeL10n() *core.L10n
	MakeManageACPUseCase() usecases.ManageACP
	MakeSettingsRepository() repositories.Settings
	MakeStylesProvider() *styles.Provider
}

type menuItem struct {
	action action
	label  string
}

type Model struct {
	container Container
	context   context.Context

	// Layout
	width  int
	height int

	// Project
	projectPath string
	gitBranch   string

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
	appVersion      string
	cursor          int
	operation       operation
	connectionState connectionState
}

func New(ctx context.Context, container Container) *Model {
	return &Model{
		container: container,
		context:   ctx,
		width:     80,
		height:    24,
		keys:      newKeyMap(),
		l10n:      container.MakeL10n(),
		themes:    container.MakeStylesProvider(),
		modalKeys: newModalKeyMap(),
	}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadACPConfiguration(),
		m.loadProjectConfiguration(),
	)
}

package splash

import (
	"fmt"

	"poc/internal/domain/models"
	keys "poc/internal/resources/generated/config"

	tea "charm.land/bubbletea/v2"
)

type acpConfigurationLoaded struct {
	configuration      models.ACPConfiguration
	modelConfiguration models.ACPModelConfiguration
	err                error
}

type projectConfigurationLoaded struct {
	appVersion  string
	projectPath string
	gitBranch   string
	err         error
}

type acpConfigured struct {
	configuration      models.ACPConfiguration
	modelConfiguration models.ACPModelConfiguration
	err                error
}

type acpConfigurationRemoved struct {
	err error
}

type acpModelOptionsLoaded struct {
	destination action
	options     models.ACPModelOptions
	connected   bool
	err         error
}

type acpModelSelectionApplied struct {
	options models.ACPModelOptions
	err     error
}

type acpReasoningSelectionApplied struct {
	options models.ACPModelOptions
	err     error
}

type themeConfigurationSaved struct {
	err error
}

func (m *Model) loadProjectConfiguration() tea.Cmd {
	return func() tea.Msg {
		config := m.container.MakeApplicationConfig()
		appVersion, err := config.String(keys.ApplicationVersionKey)
		if err != nil {
			return projectConfigurationLoaded{
				err: fmt.Errorf("get application version: %w", err),
			}
		}

		fileManager := m.container.MakeFileManager()
		projectPath, err := fileManager.CurrentDirectory()
		if err != nil {
			return projectConfigurationLoaded{
				err: fmt.Errorf("get project path: %w", err),
			}
		}

		return projectConfigurationLoaded{
			appVersion:  appVersion,
			projectPath: fileManager.AbbreviateHomePath(projectPath),
			gitBranch:   m.container.MakeGitManager().CurrentBranch(projectPath),
		}
	}
}

func (m *Model) loadACPConfiguration() tea.Cmd {
	return func() tea.Msg {
		repository := m.container.MakeSettingsRepository()
		configuration, err := repository.GetACPConfiguration(m.context)
		if err != nil {
			err = fmt.Errorf("load ACP configuration: %w", err)
		}
		var modelConfiguration models.ACPModelConfiguration
		if err == nil {
			modelConfiguration, err = repository.GetACPModelConfiguration(m.context)
			if err != nil {
				err = fmt.Errorf("load ACP model configuration: %w", err)
			}
		}

		return acpConfigurationLoaded{
			configuration:      configuration,
			modelConfiguration: modelConfiguration,
			err:                err,
		}
	}
}

func (m *Model) configureACP(command string) tea.Cmd {
	return func() tea.Msg {
		configuration, err := m.container.
			MakeManageACPUseCase().
			Configure(m.context, command)
		if err != nil {
			err = fmt.Errorf("configure ACP: %w", err)
		}
		var modelConfiguration models.ACPModelConfiguration
		if err == nil {
			modelConfiguration, err = m.container.
				MakeSettingsRepository().
				GetACPModelConfiguration(m.context)
			if err != nil {
				err = fmt.Errorf("load configured ACP model: %w", err)
			}
		}

		return acpConfigured{
			configuration:      configuration,
			modelConfiguration: modelConfiguration,
			err:                err,
		}
	}
}

func (m *Model) removeACPConfiguration() tea.Cmd {
	return func() tea.Msg {
		if err := m.container.MakeManageACPUseCase().Remove(m.context); err != nil {
			return acpConfigurationRemoved{
				err: fmt.Errorf("remove ACP: %w", err),
			}
		}

		return acpConfigurationRemoved{}
	}
}

func (m *Model) loadACPModelOptions(destination action) tea.Cmd {
	return func() tea.Msg {
		useCase := m.container.MakeManageACPUseCase()
		if err := useCase.Connect(m.context); err != nil {
			return acpModelOptionsLoaded{
				destination: destination,
				err:         fmt.Errorf("connect to ACP: %w", err),
			}
		}

		options, err := useCase.ModelOptions()
		if err != nil {
			err = fmt.Errorf("load ACP model options: %w", err)
		}

		return acpModelOptionsLoaded{
			destination: destination,
			options:     options,
			connected:   true,
			err:         err,
		}
	}
}

func (m *Model) applyACPReasoningSelection(reasoningID string) tea.Cmd {
	return func() tea.Msg {
		options, err := m.container.
			MakeManageACPUseCase().
			SelectReasoning(m.context, reasoningID)
		if err != nil {
			return acpReasoningSelectionApplied{
				err: fmt.Errorf("select ACP reasoning: %w", err),
			}
		}

		return acpReasoningSelectionApplied{options: options}
	}
}

func (m *Model) applyACPModelSelection(modelID string) tea.Cmd {
	return func() tea.Msg {
		useCase := m.container.MakeManageACPUseCase()
		options, err := useCase.SelectModel(m.context, modelID)
		if err != nil {
			return acpModelSelectionApplied{
				err: fmt.Errorf("select ACP model: %w", err),
			}
		}

		return acpModelSelectionApplied{options: options}
	}
}

func (m *Model) saveThemeConfiguration(themeID string) tea.Cmd {
	return func() tea.Msg {
		if err := m.container.MakeSettingsRepository().SaveThemeConfiguration(
			m.context,
			models.ThemeConfiguration{ThemeID: themeID},
		); err != nil {
			return themeConfigurationSaved{
				err: fmt.Errorf("save theme configuration: %w", err),
			}
		}

		return themeConfigurationSaved{}
	}
}

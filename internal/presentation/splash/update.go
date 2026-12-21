package splash

import (
	"poc/internal/domain/models"
	"poc/internal/view/components/common/spinner"
	"poc/internal/view/components/splash/connection"
	"poc/internal/view/components/splash/llm"
	"poc/internal/view/components/splash/reasoning"
	"poc/internal/view/components/splash/themes"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case projectConfigurationLoaded:
		m.handleProjectConfigurationLoaded(msg)

	case acpConfigurationLoaded:
		m.handleACPConfigurationLoaded(msg)

	case acpConfigured:
		m.handleACPConfigured(msg)

	case acpConfigurationRemoved:
		m.handleACPConfigurationRemoved(msg)

	case acpModelOptionsLoaded:
		return m, m.handleACPModelOptionsLoaded(msg)

	case acpModelSelectionApplied:
		m.handleACPModelSelectionApplied(msg)

	case acpReasoningSelectionApplied:
		m.handleACPReasoningSelectionApplied(msg)

	case themeConfigurationSaved:
		return m, nil

	case tea.WindowSizeMsg:
		m.handleWindowSize(msg)

	case tea.KeyPressMsg:
		return m.handleKeyPress(msg)

	case tea.MouseWheelMsg:
		return m.handleMouseWheel(msg)
	}

	return m.updateActiveComponent(msg)
}

func (m *Model) handleProjectConfigurationLoaded(msg projectConfigurationLoaded) {
	if msg.err != nil {
		return
	}

	m.appVersion = msg.appVersion
	m.projectPath = msg.projectPath
	m.gitBranch = msg.gitBranch
}

func (m *Model) handleACPConfigurationLoaded(msg acpConfigurationLoaded) {
	if msg.err != nil {
		return
	}

	m.acpConfiguration = msg.configuration
	m.modelConfiguration = msg.modelConfiguration
}

func (m *Model) handleACPConfigured(msg acpConfigured) {
	m.operation = operationNone
	m.connectionForm = nil
	if msg.err == nil {
		m.acpConfiguration = msg.configuration
		m.modelConfiguration = msg.modelConfiguration
		m.connectionState = connectionConnected
		m.cursor = 0
	}
}

func (m *Model) handleACPConfigurationRemoved(msg acpConfigurationRemoved) {
	m.operation = operationNone
	if msg.err == nil {
		m.acpConfiguration = models.ACPConfiguration{}
		m.modelConfiguration = models.ACPModelConfiguration{}
		m.connectionState = connectionDisconnected
		m.cursor = 0
	}
}

func (m *Model) handleACPModelOptionsLoaded(msg acpModelOptionsLoaded) tea.Cmd {
	m.operation = operationNone
	m.connectionState = connectionDisconnected
	if !msg.connected {
		m.acpConfiguration = models.ACPConfiguration{}
		m.modelConfiguration = models.ACPModelConfiguration{}
		m.modelOptions = models.ACPModelOptions{}
		m.modelForm = nil
		m.reasoningForm = nil
		m.cursor = 0
		return nil
	}

	m.connectionState = connectionConnected
	if msg.err != nil {
		return nil
	}

	m.modelOptions = msg.options
	m.modelConfiguration = modelConfiguration(msg.options)
	if msg.destination == actionSwitchReasoning {
		return m.openReasoningForm()
	}
	return m.openModelForm()
}

func (m *Model) handleACPModelSelectionApplied(msg acpModelSelectionApplied) {
	m.operation = operationNone
	if msg.err != nil {
		return
	}

	m.modelOptions = msg.options
	m.modelConfiguration = modelConfiguration(msg.options)
	m.modelForm = nil
}

func (m *Model) handleACPReasoningSelectionApplied(msg acpReasoningSelectionApplied) {
	m.operation = operationNone
	if msg.err != nil {
		return
	}

	m.modelOptions = msg.options
	m.modelConfiguration = modelConfiguration(msg.options)
	m.reasoningForm = nil
}

func modelConfiguration(options models.ACPModelOptions) models.ACPModelConfiguration {
	return models.ACPModelConfiguration{
		ModelID:     options.Models.CurrentID,
		ReasoningID: options.Reasoning.CurrentID,
	}
}

func (m *Model) handleWindowSize(msg tea.WindowSizeMsg) {
	m.width = msg.Width
	m.height = msg.Height
	if m.connectionForm != nil {
		m.connectionForm.SetWidth(min(max(msg.Width-4, 1), contentWidth))
	}
	if m.modelForm != nil {
		m.modelForm.SetWidth(min(max(msg.Width-4, 1), contentWidth))
	}
	if m.reasoningForm != nil {
		m.reasoningForm.SetWidth(min(max(msg.Width-4, 1), contentWidth))
	}
	if m.themeForm != nil {
		m.themeForm.SetWidth(min(max(msg.Width-4, 1), contentWidth))
	}
}

func (m *Model) handleKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Interrupt) {
		return m, tea.Quit
	}
	if m.connectionForm != nil {
		return m.handleConnectionFormKeyPress(msg)
	}
	if m.reasoningForm != nil {
		return m.handleReasoningFormKeyPress(msg)
	}
	if m.modelForm != nil {
		return m.handleModelFormKeyPress(msg)
	}
	if m.themeForm != nil {
		return m.handleThemeFormKeyPress(msg)
	}
	if m.operation != operationNone {
		return m, nil
	}
	if key.Matches(msg, m.keys.Quit) {
		return m, tea.Quit
	}
	return m.handleMenuKeyPress(msg)
}

func (m *Model) handleModelFormKeyPress(
	msg tea.KeyPressMsg,
) (tea.Model, tea.Cmd) {
	if m.operation == operationSelectingModel {
		return m, nil
	}
	if key.Matches(msg, m.modalKeys.Close) {
		m.modelForm = nil
		return m, nil
	}

	return m.updateModelForm(msg)
}

func (m *Model) handleConnectionFormKeyPress(
	msg tea.KeyPressMsg,
) (tea.Model, tea.Cmd) {
	if m.operation == operationConfiguringACP {
		return m, nil
	}
	if key.Matches(msg, m.modalKeys.Close) {
		m.connectionForm = nil
		return m, nil
	}

	return m.updateConnectionForm(msg)
}

func (m *Model) handleReasoningFormKeyPress(
	msg tea.KeyPressMsg,
) (tea.Model, tea.Cmd) {
	if m.operation == operationSelectingReasoning {
		return m, nil
	}
	if key.Matches(msg, m.modalKeys.Close) {
		m.reasoningForm = nil
		return m, nil
	}

	return m.updateReasoningForm(msg)
}

func (m *Model) handleThemeFormKeyPress(
	msg tea.KeyPressMsg,
) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.modalKeys.Close) {
		m.themeForm = nil
		return m, nil
	}

	return m.updateThemeForm(msg)
}

func (m *Model) handleMenuKeyPress(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Navigate):
		if msg.String() == "up" || msg.String() == "k" {
			m.moveMenuCursor(-1)
		} else {
			m.moveMenuCursor(1)
		}

	case key.Matches(msg, m.keys.Select):
		return m.selectMenuItem()
	}

	return m, nil
}

func (m *Model) selectMenuItem() (tea.Model, tea.Cmd) {
	items := m.menuItems()
	if len(items) == 0 {
		return m, nil
	}

	return m.handleMenuAction(items[m.cursor].action)
}

func (m *Model) handleMenuAction(action action) (tea.Model, tea.Cmd) {
	switch action {
	case actionSwitchModel:
		return m.startLoadingModelOptions(actionSwitchModel)

	case actionSwitchReasoning:
		return m.startLoadingModelOptions(actionSwitchReasoning)

	case actionAddACP:
		return m.openConnectionForm()

	case actionRemoveACP:
		return m.startRemovingACP()

	case actionThemes:
		return m.openThemeForm()

	case actionQuit:
		return m, tea.Quit
	}

	return m, nil
}

func (m *Model) openConnectionForm() (tea.Model, tea.Cmd) {
	if m.l10n == nil {
		return m, nil
	}

	m.connectionForm = connection.New(
		min(max(m.width-4, 1), contentWidth),
		m.l10n,
		m.themes,
		"",
	)
	return m, m.connectionForm.Init()
}

func (m *Model) openModelForm() tea.Cmd {
	if m.l10n == nil {
		return nil
	}

	m.modelForm = m.newModelForm(m.modelOptions.Models.CurrentID)
	return m.modelForm.Init()
}

func (m *Model) newModelForm(currentID string) *llm.Model {
	options := make([]llm.Option, 0, len(m.modelOptions.Models.Options))
	for _, option := range m.modelOptions.Models.Options {
		options = append(options, llm.Option{
			ID:   option.ID,
			Name: option.Name,
		})
	}

	return llm.New(
		min(max(m.width-4, 1), contentWidth),
		m.l10n,
		m.themes,
		options,
		currentID,
	)
}

func (m *Model) openReasoningForm() tea.Cmd {
	if m.l10n == nil {
		return nil
	}

	m.reasoningForm = m.newReasoningForm(m.modelOptions.Reasoning.CurrentID)
	return m.reasoningForm.Init()
}

func (m *Model) newReasoningForm(currentID string) *reasoning.Model {
	options := make([]reasoning.Option, 0, len(m.modelOptions.Reasoning.Options))
	for _, option := range m.modelOptions.Reasoning.Options {
		options = append(options, reasoning.Option{
			ID:   option.ID,
			Name: option.Name,
		})
	}

	return reasoning.New(
		min(max(m.width-4, 1), contentWidth),
		m.l10n,
		m.themes,
		options,
		currentID,
	)
}

func (m *Model) openThemeForm() (tea.Model, tea.Cmd) {
	if m.l10n == nil {
		return m, nil
	}

	m.themeForm = themes.New(
		min(max(m.width-4, 1), contentWidth),
		m.l10n,
		m.themes,
		m.themeOptions(),
		m.themes.Current().ID,
	)
	return m, m.themeForm.Init()
}

func (m *Model) startRemovingACP() (tea.Model, tea.Cmd) {
	m.operation = operationRemovingACP
	return m, tea.Batch(
		m.startLoadingSpinner(),
		m.removeACPConfiguration(),
	)
}

func (m *Model) startLoadingModelOptions(destination action) (tea.Model, tea.Cmd) {
	m.operation = operationLoadingModelOptions
	return m, tea.Batch(
		m.startLoadingSpinner(),
		m.loadACPModelOptions(destination),
	)
}

func (m *Model) updateActiveComponent(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.operation != operationNone {
		return m, m.progress.Update(msg)
	}
	if m.connectionForm != nil {
		return m.updateConnectionForm(msg)
	}
	if m.modelForm != nil {
		return m.updateModelForm(msg)
	}
	if m.reasoningForm != nil {
		return m.updateReasoningForm(msg)
	}
	if m.themeForm != nil {
		return m.updateThemeForm(msg)
	}

	return m, nil
}

func (m *Model) handleMouseWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	if m.connectionForm != nil || m.operation != operationNone {
		return m, nil
	}

	var offset int
	var keyCode rune
	switch msg.Button {
	case tea.MouseWheelUp:
		offset = -1
		keyCode = tea.KeyUp
	case tea.MouseWheelDown:
		offset = 1
		keyCode = tea.KeyDown
	default:
		return m, nil
	}

	if m.modelForm != nil {
		return m.updateModelForm(tea.KeyPressMsg{Code: keyCode})
	}
	if m.reasoningForm != nil {
		return m.updateReasoningForm(tea.KeyPressMsg{Code: keyCode})
	}
	if m.themeForm != nil {
		return m.updateThemeForm(tea.KeyPressMsg{Code: keyCode})
	}

	m.moveMenuCursor(offset)

	return m, nil
}

func (m *Model) updateConnectionForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, command := m.connectionForm.Update(msg)

	switch m.connectionForm.State {
	case huh.StateCompleted:
		configurationCommand := m.connectionForm.Command
		m.connectionForm = connection.New(
			min(max(m.width-4, 1), contentWidth),
			m.l10n,
			m.themes,
			configurationCommand,
		)
		formCommand := m.connectionForm.Init()
		m.operation = operationConfiguringACP
		return m, tea.Batch(
			command,
			formCommand,
			m.startLoadingSpinner(),
			m.configureACP(configurationCommand),
		)

	case huh.StateAborted:
		m.connectionForm = nil
	}

	return m, command
}

func (m *Model) updateModelForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, command := m.modelForm.Update(msg)

	switch m.modelForm.State {
	case huh.StateCompleted:
		if len(m.modelOptions.Models.Options) == 0 {
			m.modelForm = nil
			return m, command
		}

		modelID := m.modelForm.ModelID
		m.modelForm = m.newModelForm(modelID)
		formCommand := m.modelForm.Init()
		m.operation = operationSelectingModel
		return m, tea.Batch(
			command,
			formCommand,
			m.startLoadingSpinner(),
			m.applyACPModelSelection(modelID),
		)

	case huh.StateAborted:
		m.modelForm = nil
	}

	return m, command
}

func (m *Model) updateReasoningForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, command := m.reasoningForm.Update(msg)

	switch m.reasoningForm.State {
	case huh.StateCompleted:
		reasoningID := m.reasoningForm.ReasoningID
		if len(m.modelOptions.Reasoning.Options) == 0 ||
			reasoningID == m.modelOptions.Reasoning.CurrentID {
			m.reasoningForm = nil
			return m, command
		}

		m.reasoningForm = m.newReasoningForm(reasoningID)
		formCommand := m.reasoningForm.Init()
		m.operation = operationSelectingReasoning
		return m, tea.Batch(
			command,
			formCommand,
			m.startLoadingSpinner(),
			m.applyACPReasoningSelection(reasoningID),
		)

	case huh.StateAborted:
		m.reasoningForm = nil
	}

	return m, command
}

func (m *Model) updateThemeForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	_, command := m.themeForm.Update(msg)

	switch m.themeForm.State {
	case huh.StateCompleted:
		themeID := m.themeForm.ThemeID
		m.themeForm = nil
		if themeID == m.themes.Current().ID {
			return m, command
		}

		m.themes.ApplyThemeByID(themeID)
		return m, tea.Batch(command, m.saveThemeConfiguration(themeID))

	case huh.StateAborted:
		m.themeForm = nil
	}

	return m, command
}

func (m *Model) moveMenuCursor(offset int) {
	itemCount := len(m.menuItems())
	if itemCount == 0 {
		m.cursor = 0
		return
	}

	m.cursor = min(max(m.cursor+offset, 0), itemCount-1)
}

func (m *Model) startLoadingSpinner() tea.Cmd {
	if m.progress == nil {
		progress := spinner.New(m.themes)
		m.progress = &progress
	}

	return m.progress.Start()
}

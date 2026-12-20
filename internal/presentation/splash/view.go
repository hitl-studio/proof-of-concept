package splash

import (
	"fmt"
	"path/filepath"

	"poc/internal/view/components/splash/header"
	"poc/internal/view/components/splash/menu"
	"poc/internal/view/components/splash/status"
	"poc/internal/view/components/splash/themes"
	"poc/internal/view/styles"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

const (
	contentWidth          = 64
	maximumMenuItems      = 6
	modalAreaHeight       = 10
	logoKey               = "splash.header.logo"
	compactLogoKey        = "splash.header.compactLogo"
	taglineKey            = "splash.header.tagline"
	switchingModelKey     = "splash.modelPicker.switching"
	switchingReasoningKey = "splash.reasoningPicker.switching"
	connectingAgentKey    = "splash.connection.connecting"
	statusNotAddedKey     = "splash.status.notAdded"
	statusAgentKey        = "splash.status.agent"
	statusModelKey        = "splash.status.model"
	statusNotSelectedKey  = "splash.status.notSelected"
	statusLabelKey        = "splash.status.status"
	statusConnectedKey    = "splash.status.connected"
	statusDisconnectedKey = "splash.status.disconnected"
	removingAgentKey      = "splash.status.removingAgent"
	newSessionKey         = "splash.menu.newSession"
	switchModelKey        = "splash.menu.switchModel"
	switchReasoningKey    = "splash.menu.switchReasoning"
	addACPKey             = "splash.menu.addACP"
	removeACPKey          = "splash.menu.removeACP"
	themesKey             = "splash.menu.themes"
	quitKey               = "splash.menu.quit"
	darkThemeKey          = "splash.themePicker.dark"
	lightThemeKey         = "splash.themePicker.light"
)

func (m *Model) View() tea.View {
	screenWidth := max(m.width, 1)
	screenHeight := max(m.height, 1)
	bottomAreaHeight := min(screenHeight, 2)
	content := m.mainView(screenWidth, screenHeight-bottomAreaHeight)
	statusBar := m.statusBarView(screenWidth, bottomAreaHeight)
	screen := statusBar
	if content != "" {
		screen = lip.JoinVertical(lip.Left, content, statusBar)
	}

	return tea.NewView(screen)
}

func (m *Model) mainView(width, height int) string {
	if height <= 0 {
		return ""
	}

	return lip.Place(
		width,
		height,
		lip.Center,
		lip.Center,
		m.stageView(),
	)
}

func (m *Model) stageView() string {
	mainWidth := min(max(m.width-4, 1), contentWidth)
	stageWidth := mainWidth

	content := lip.PlaceHorizontal(
		stageWidth,
		lip.Center,
		m.contentView(mainWidth),
	)
	modal := lip.Place(
		stageWidth,
		modalAreaHeight,
		lip.Center,
		lip.Top,
		m.modalView(),
	)
	stage := lip.JoinVertical(lip.Left, content, "", modal)
	height := lip.Height(stage) + max(maximumMenuItems-len(m.menuItems()), 0)

	return lip.Place(stageWidth, height, lip.Center, lip.Top, stage)
}

func (m *Model) modalView() string {
	switch {
	case m.connectionForm != nil:
		return m.connectionForm.View()

	case m.modelForm != nil:
		return m.modelForm.View()

	case m.reasoningForm != nil:
		return m.reasoningForm.View()

	case m.themeForm != nil:
		return m.themeForm.View()

	default:
		return ""
	}
}

func (m *Model) contentView(width int) string {
	headerModel := header.Model{
		Width:       width,
		Logo:        m.l10n.Text(logoKey),
		CompactLogo: m.l10n.Text(compactLogoKey),
		Version:     m.config.Version,
		Tagline:     m.l10n.Text(taglineKey),
		Styles:      m.themes,
	}
	headerView := headerModel.View()

	items := m.menuItems()
	menuItems := make([]menu.Item, 0, len(items))
	for index, item := range items {
		menuItems = append(menuItems, menu.Item{
			Label:    item.label,
			Selected: index == m.cursor,
		})
	}
	menuModel := menu.Model{
		Width: width,
		Active: m.modelForm == nil &&
			m.connectionForm == nil &&
			m.reasoningForm == nil &&
			m.themeForm == nil &&
			m.operation == operationNone,
		Items:  menuItems,
		Styles: m.themes,
	}
	menuView := menuModel.View()
	return lip.JoinVertical(
		lip.Left,
		headerView,
		"",
		menuView,
	)
}

func (m *Model) statusBarView(width, height int) string {
	statusWidth := max(width-2, 1)
	content := lip.PlaceHorizontal(
		width,
		lip.Center,
		lip.NewStyle().
			Width(statusWidth).
			Render(m.statusView(statusWidth)),
	)

	return lip.Place(
		width,
		height,
		lip.Left,
		lip.Top,
		content,
	)
}

func (m *Model) statusView(width int) string {
	model := status.Model{
		Width: width,
		Items: []status.Item{
			{
				Label: m.l10n.Text(statusAgentKey),
				Value: m.l10n.Text(statusNotAddedKey),
			},
		},
		Styles: m.themes,
	}
	if m.acpConfiguration.Executable != "" {
		modelValue := m.modelConfiguration.ModelID
		if modelValue == "" {
			modelValue = m.l10n.Text(statusNotSelectedKey)
		} else if m.modelConfiguration.ReasoningID != "" {
			modelValue += fmt.Sprintf(" (%s)", m.modelConfiguration.ReasoningID)
		}
		model.Status = status.Status{
			Label:     m.l10n.Text(statusLabelKey),
			Value:     m.l10n.Text(statusDisconnectedKey),
			Connected: m.connectionState == connectionConnected,
		}
		if model.Status.Connected {
			model.Status.Value = m.l10n.Text(statusConnectedKey)
		}
		model.Items = []status.Item{
			{
				Label: m.l10n.Text(statusAgentKey),
				Value: filepath.Base(m.acpConfiguration.Executable),
			},
			{
				Label: m.l10n.Text(statusModelKey),
				Value: modelValue,
			},
		}
	}
	switch m.operation {
	case operationConfiguringACP, operationLoadingModelOptions:
		model.Indicator = m.progress.View()
		model.Message = m.l10n.Text(connectingAgentKey)
		model.Status = status.Status{}
		model.Items = nil

	case operationRemovingACP:
		model.Indicator = m.progress.View()
		model.Message = m.l10n.Text(removingAgentKey)
		model.Status = status.Status{}
		model.Items = nil

	case operationSelectingModel:
		model.Indicator = m.progress.View()
		model.Message = m.l10n.Text(switchingModelKey)
		model.Status = status.Status{}
		model.Items = nil

	case operationSelectingReasoning:
		model.Indicator = m.progress.View()
		model.Message = m.l10n.Text(switchingReasoningKey)
		model.Status = status.Status{}
		model.Items = nil
	}

	return model.View()
}

func (m *Model) menuItems() []menuItem {
	if m.acpConfiguration.Executable == "" {
		return []menuItem{
			{action: actionAddACP, label: m.l10n.Text(addACPKey)},
			{action: actionThemes, label: m.l10n.Text(themesKey)},
			{action: actionQuit, label: m.l10n.Text(quitKey)},
		}
	}

	return []menuItem{
		{action: actionNewSession, label: m.l10n.Text(newSessionKey)},
		{action: actionSwitchModel, label: m.l10n.Text(switchModelKey)},
		{action: actionSwitchReasoning, label: m.l10n.Text(switchReasoningKey)},
		{action: actionRemoveACP, label: m.l10n.Text(removeACPKey)},
		{action: actionThemes, label: m.l10n.Text(themesKey)},
		{action: actionQuit, label: m.l10n.Text(quitKey)},
	}
}

func (m *Model) themeOptions() []themes.Option {
	return []themes.Option{
		{ID: styles.DarkThemeID, Name: m.l10n.Text(darkThemeKey)},
		{ID: styles.LightThemeID, Name: m.l10n.Text(lightThemeKey)},
	}
}

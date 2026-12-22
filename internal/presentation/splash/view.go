package splash

import (
	"fmt"
	"path/filepath"
	"strings"

	keys "poc/internal/resources/generated/l10n"
	"poc/internal/view/components/common/help"
	"poc/internal/view/components/common/path"
	"poc/internal/view/components/common/status"
	"poc/internal/view/components/splash/header"
	"poc/internal/view/components/splash/menu"
	"poc/internal/view/components/splash/themes"
	"poc/internal/view/styles"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

const (
	contentWidth         = 64
	maximumMenuItems     = 6
	modalAreaHeight      = 10
	panelHorizontalInset = 2
	statusPanelHeight    = 3
	footerHeight         = 7
)

func (m *Model) View() tea.View {
	screenWidth := max(m.width, 1)
	screenHeight := max(m.height, 1)
	footerAreaHeight := min(screenHeight, footerHeight)
	bodyAreaHeight := screenHeight - footerAreaHeight
	content := m.mainView(screenWidth, bodyAreaHeight, screenHeight)
	footer := m.footerView(screenWidth, footerAreaHeight)
	screen := footer
	if content != "" {
		screen = lip.JoinVertical(lip.Left, content, footer)
	}

	return tea.NewView(screen)
}

func (m *Model) footerView(width, height int) string {
	statusBar := m.statusBarView(width, min(height, statusPanelHeight))
	if height < footerHeight {
		return lip.Place(width, height, lip.Left, lip.Bottom, statusBar)
	}

	blank := strings.Repeat(" ", width)
	return lip.JoinVertical(
		lip.Left,
		statusBar,
		blank,
		m.pathView(width),
		m.helpView(width),
		blank,
	)
}

func (m *Model) mainView(width, height, screenHeight int) string {
	if height <= 0 {
		return ""
	}

	stage := lip.NewStyle().MaxHeight(height).Render(m.stageView())
	stageHeight := lip.Height(stage)
	centeredTop := max((screenHeight-stageHeight)/2, 0)
	availableTop := max(height-stageHeight, 0)
	topPadding := min(centeredTop, availableTop)

	return lip.Place(
		width,
		height,
		lip.Center,
		lip.Top,
		lip.NewStyle().PaddingTop(topPadding).Render(stage),
	)
}

func (m *Model) stageView() string {
	mainWidth := min(max(m.width-2*panelHorizontalInset, 1), contentWidth)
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
		Logo:        m.l10n.Text(keys.SplashHeaderLogoKey),
		CompactLogo: m.l10n.Text(keys.SplashHeaderCompactLogoKey),
		Version:     m.appVersion,
		Tagline:     m.l10n.Text(keys.SplashHeaderTaglineKey),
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

func (m *Model) pathView(width int) string {
	pathWidth := max(width-2*panelHorizontalInset, 1)
	model := path.Model{
		Width:  pathWidth,
		Path:   m.projectPath,
		Branch: m.gitBranch,
		Styles: m.themes,
	}
	content := lip.NewStyle().Width(pathWidth).Render(model.View())

	return lip.PlaceHorizontal(width, lip.Center, content)
}

func (m *Model) helpView(width int) string {
	helpWidth := max(width-2*panelHorizontalInset, 1)
	model := help.New(m.themes)
	model.SetWidth(helpWidth)
	content := lip.NewStyle().
		Width(helpWidth).
		Align(lip.Right).
		Render(model.ShortHelpView(m.helpBindings()))

	return lip.PlaceHorizontal(width, lip.Center, content)
}

func (m *Model) helpBindings() []key.Binding {
	switch {
	case m.connectionForm != nil:
		connect := m.modalKeys.Select
		connect.SetHelp("enter", "connect")
		return []key.Binding{connect, m.modalKeys.Close}
	case m.modelForm != nil || m.reasoningForm != nil || m.themeForm != nil:
		return []key.Binding{
			m.modalKeys.Navigate,
			m.modalKeys.Select,
			m.modalKeys.Close,
		}
	default:
		return m.keys.ShortHelp()
	}
}

func (m *Model) statusBarView(width, height int) string {
	statusWidth := max(width-2*panelHorizontalInset, 1)
	content := lip.PlaceHorizontal(
		width,
		lip.Center,
		m.statusView(statusWidth),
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
				Label: m.l10n.Text(keys.SplashStatusAgentKey),
				Value: m.l10n.Text(keys.SplashStatusNotAddedKey),
			},
		},
		Styles: m.themes,
	}
	if m.acpConfiguration.Executable != "" {
		modelValue := m.modelConfiguration.ModelID
		if modelValue == "" {
			modelValue = m.l10n.Text(keys.SplashStatusNotSelectedKey)
		} else if m.modelConfiguration.ReasoningID != "" {
			modelValue += fmt.Sprintf(" (%s)", m.modelConfiguration.ReasoningID)
		}
		model.Status = status.Item{
			Label: m.l10n.Text(keys.SplashStatusStatusKey),
			Value: m.l10n.Text(keys.SplashStatusDisconnectedKey),
		}
		if m.connectionState == connectionConnected {
			model.Status.Value = m.l10n.Text(keys.SplashStatusConnectedKey)
		}
		model.Items = []status.Item{
			{
				Label: m.l10n.Text(keys.SplashStatusAgentKey),
				Value: filepath.Base(m.acpConfiguration.Executable),
			},
			{
				Label: m.l10n.Text(keys.SplashStatusModelKey),
				Value: modelValue,
			},
		}
	}

	showProgress := func(message string) {
		model.Indicator = m.progress.View()
		model.Message = message
		model.Status = status.Item{}
		model.Items = nil
	}
	switch m.operation {
	case operationConfiguringACP, operationLoadingModelOptions:
		showProgress(m.l10n.Text(keys.SplashConnectionConnectingKey))

	case operationRemovingACP:
		showProgress(m.l10n.Text(keys.SplashStatusRemovingAgentKey))

	case operationSelectingModel:
		showProgress(m.l10n.Text(keys.SplashModelPickerSwitchingKey))

	case operationSelectingReasoning:
		showProgress(m.l10n.Text(keys.SplashReasoningPickerSwitchingKey))
	}

	return model.View()
}

func (m *Model) menuItems() []menuItem {
	if m.acpConfiguration.Executable == "" {
		return []menuItem{
			{action: actionAddACP, label: m.l10n.Text(keys.SplashMenuAddACPKey)},
			{action: actionThemes, label: m.l10n.Text(keys.SplashMenuThemesKey)},
			{action: actionQuit, label: m.l10n.Text(keys.SplashMenuQuitKey)},
		}
	}

	return []menuItem{
		{action: actionNewSession, label: m.l10n.Text(keys.SplashMenuNewSessionKey)},
		{action: actionSwitchModel, label: m.l10n.Text(keys.SplashMenuSwitchModelKey)},
		{action: actionSwitchReasoning, label: m.l10n.Text(keys.SplashMenuSwitchReasoningKey)},
		{action: actionRemoveACP, label: m.l10n.Text(keys.SplashMenuRemoveACPKey)},
		{action: actionThemes, label: m.l10n.Text(keys.SplashMenuThemesKey)},
		{action: actionQuit, label: m.l10n.Text(keys.SplashMenuQuitKey)},
	}
}

func (m *Model) themeOptions() []themes.Option {
	return []themes.Option{
		{ID: styles.DarkThemeID, Name: m.l10n.Text(keys.SplashThemePickerDarkKey)},
		{ID: styles.LightThemeID, Name: m.l10n.Text(keys.SplashThemePickerLightKey)},
	}
}

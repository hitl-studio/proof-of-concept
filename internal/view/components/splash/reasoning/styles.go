package reasoning

import (
	"poc/internal/view/styles"

	"charm.land/huh/v2"
	lip "charm.land/lipgloss/v2"
)

func formTheme(theme styles.Theme) huh.Theme {
	return huh.ThemeFunc(func(bool) *huh.Styles {
		formStyles := huh.ThemeBase(false)
		foregroundStrong := lip.Color(theme.Colors.ForegroundStrong)
		foreground := lip.Color(theme.Colors.Foreground)
		foregroundMuted := lip.Color(theme.Colors.ForegroundMuted)
		accent := lip.Color(theme.Colors.Accent)

		formStyles.Form.Base = lip.NewStyle().
			BorderStyle(lip.ThickBorder()).
			BorderLeft(true).
			BorderForeground(accent).
			PaddingLeft(1)
		formStyles.Group.Title = lip.NewStyle().
			Foreground(foregroundStrong).
			Bold(true)
		formStyles.Group.Description = lip.NewStyle().
			Foreground(foregroundMuted).
			MarginBottom(1)

		formStyles.Focused.Base = lip.NewStyle()
		formStyles.Focused.Title = lip.NewStyle()
		formStyles.Focused.SelectSelector = lip.NewStyle().
			Foreground(foregroundStrong).
			SetString("› ")
		formStyles.Focused.SelectedOption = lip.NewStyle().
			Foreground(foregroundStrong).
			Bold(true)
		formStyles.Focused.UnselectedOption = lip.NewStyle().
			Foreground(foreground)
		formStyles.Focused.ErrorMessage = lip.NewStyle().
			Foreground(foregroundStrong)

		formStyles.Blurred = formStyles.Focused

		return formStyles
	})
}

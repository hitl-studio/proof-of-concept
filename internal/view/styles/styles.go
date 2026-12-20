package styles

import "poc/internal/view/tokens"

const (
	DarkThemeID  = "dark"
	LightThemeID = "light"
)

func Default() Theme {
	return Dark()
}

func Dark() Theme {
	return Theme{
		ID: DarkThemeID,
		Colors: Colors{
			ForegroundStrong:             tokens.BrightGray,
			Foreground:                   tokens.AmericanSilver,
			ForegroundMuted:              tokens.PhilippineGray,
			Border:                       tokens.DavysGrey,
			Accent:                       tokens.CornflowerBlue,
			SelectionForeground:          tokens.BrightGray,
			SelectionInactive:            tokens.OuterSpace,
			SelectionInactiveForeground:  tokens.AmericanSilver,
			StatusForeground:             tokens.VampireBlack,
			StatusConnectedBackground:    tokens.GuppieGreen,
			StatusDisconnectedBackground: tokens.LightOrange,
		},
	}
}

func Light() Theme {
	return Theme{
		ID: LightThemeID,
		Colors: Colors{
			ForegroundStrong:             tokens.VampireBlack,
			Foreground:                   tokens.RaisinBlack,
			ForegroundMuted:              tokens.DavysGrey,
			Border:                       tokens.PhilippineGray,
			Accent:                       tokens.Endeavour,
			SelectionForeground:          tokens.BrightGray,
			SelectionInactive:            tokens.BrightGray,
			SelectionInactiveForeground:  tokens.RaisinBlack,
			StatusForeground:             tokens.VampireBlack,
			StatusConnectedBackground:    tokens.GuppieGreen,
			StatusDisconnectedBackground: tokens.LightOrange,
		},
	}
}

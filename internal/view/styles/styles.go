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
			ForegroundStrong:            tokens.Neutral100,
			Foreground:                  tokens.Neutral200,
			ForegroundMuted:             tokens.Neutral500,
			Border:                      tokens.Neutral700,
			Accent:                      tokens.Indigo500,
			SelectionForeground:         tokens.Neutral100,
			SelectionInactive:           tokens.Neutral800,
			SelectionInactiveForeground: tokens.Neutral200,
		},
	}
}

func Light() Theme {
	return Theme{
		ID: LightThemeID,
		Colors: Colors{
			ForegroundStrong:            tokens.Neutral950,
			Foreground:                  tokens.Neutral900,
			ForegroundMuted:             tokens.Neutral700,
			Border:                      tokens.Neutral500,
			Accent:                      tokens.Indigo700,
			SelectionForeground:         tokens.Neutral100,
			SelectionInactive:           tokens.Neutral100,
			SelectionInactiveForeground: tokens.Neutral900,
		},
	}
}

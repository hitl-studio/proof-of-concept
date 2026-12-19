package styles

type Provider struct {
	theme Theme
}

func (p *Provider) ApplyTheme(theme Theme) {
	if p.theme.ID != theme.ID {
		p.theme = theme
	}
}

func (p *Provider) ApplyThemeByID(id string) {
	if p.theme.ID != id {
		p.theme = ThemeByID(id)
	}
}

func (p *Provider) Current() Theme {
	return p.theme
}

func ThemeByID(id string) Theme {
	switch id {
	case DarkThemeID:
		return Dark()
	case LightThemeID:
		return Light()
	default:
		return Default()
	}
}

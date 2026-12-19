package boot

import (
	"context"
	"poc/internal/domain/repositories"
	"poc/internal/view/styles"
)

type Containter interface {
	MakeSettingsRepository() repositories.Settings
	MakeStylesProvider() *styles.Provider
}

type Configurator struct {
	Container Containter
}

func (c *Configurator) ConfigureStyleProvider(ctx context.Context) {
	provider := c.Container.MakeStylesProvider()

	config, err := c.Container.MakeSettingsRepository().GetThemeConfiguration(ctx)
	if err != nil {
		provider.ApplyTheme(styles.Default())
		return
	}

	if config.ThemeID == "" {
		provider.ApplyTheme(styles.Default())
		return
	}

	provider.ApplyThemeByID(config.ThemeID)
}

package settings

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (r Repository) GetACPConfiguration(
	ctx context.Context,
) (models.ACPConfiguration, error) {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("make settings storage: %w", err)
	}

	settings, found, err := storage.Get(ctx, models.SettingKeyACPConfiguration)
	if err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("get ACP configuration: %w", err)
	}
	if !found {
		return models.ACPConfiguration{}, nil
	}

	configuration, err := r.Container.MakeSettingsCoder().DecodeACPConfiguration(settings)
	if err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("decode ACP configuration: %w", err)
	}

	return configuration, nil
}

func (r Repository) GetACPModelConfiguration(
	ctx context.Context,
) (models.ACPModelConfiguration, error) {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return models.ACPModelConfiguration{}, fmt.Errorf("make settings storage: %w", err)
	}

	settings, found, err := storage.Get(ctx, models.SettingKeyACPModelConfiguration)
	if err != nil {
		return models.ACPModelConfiguration{}, fmt.Errorf(
			"get ACP model configuration: %w",
			err,
		)
	}
	if !found {
		return models.ACPModelConfiguration{}, nil
	}

	configuration, err := r.Container.
		MakeSettingsCoder().
		DecodeACPModelConfiguration(settings)
	if err != nil {
		return models.ACPModelConfiguration{}, fmt.Errorf(
			"decode ACP model configuration: %w",
			err,
		)
	}

	return configuration, nil
}

func (r Repository) GetThemeConfiguration(
	ctx context.Context,
) (models.ThemeConfiguration, error) {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return models.ThemeConfiguration{}, fmt.Errorf("make settings storage: %w", err)
	}

	settings, found, err := storage.Get(ctx, models.SettingKeyThemeConfiguration)
	if err != nil {
		return models.ThemeConfiguration{}, fmt.Errorf("get theme configuration: %w", err)
	}
	if !found {
		return models.ThemeConfiguration{}, nil
	}

	configuration, err := r.Container.
		MakeSettingsCoder().
		DecodeThemeConfiguration(settings)
	if err != nil {
		return models.ThemeConfiguration{}, fmt.Errorf(
			"decode theme configuration: %w",
			err,
		)
	}

	return configuration, nil
}

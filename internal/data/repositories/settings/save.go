package settings

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (r Repository) SaveACPConfiguration(
	ctx context.Context,
	configuration models.ACPConfiguration,
) error {
	settings, err := r.Container.
		MakeSettingsCoder().
		EncodeACPConfiguration(configuration)
	if err != nil {
		return fmt.Errorf("encode ACP configuration: %w", err)
	}

	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Set(ctx, settings); err != nil {
		return fmt.Errorf("save ACP configuration: %w", err)
	}

	return nil
}

func (r Repository) SaveACPModelConfiguration(
	ctx context.Context,
	configuration models.ACPModelConfiguration,
) error {
	settings, err := r.Container.
		MakeSettingsCoder().
		EncodeACPModelConfiguration(configuration)
	if err != nil {
		return fmt.Errorf("encode ACP model configuration: %w", err)
	}

	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Set(ctx, settings); err != nil {
		return fmt.Errorf("save ACP model configuration: %w", err)
	}

	return nil
}

func (r Repository) SaveThemeConfiguration(
	ctx context.Context,
	configuration models.ThemeConfiguration,
) error {
	settings, err := r.Container.
		MakeSettingsCoder().
		EncodeThemeConfiguration(configuration)
	if err != nil {
		return fmt.Errorf("encode theme configuration: %w", err)
	}

	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Set(ctx, settings); err != nil {
		return fmt.Errorf("save theme configuration: %w", err)
	}

	return nil
}

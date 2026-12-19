package settings

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (r Repository) DeleteACPConfiguration(ctx context.Context) error {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Delete(ctx, models.SettingKeyACPConfiguration); err != nil {
		return fmt.Errorf("delete ACP configuration: %w", err)
	}

	return nil
}

func (r Repository) DeleteACPModelConfiguration(ctx context.Context) error {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Delete(ctx, models.SettingKeyACPModelConfiguration); err != nil {
		return fmt.Errorf("delete ACP model configuration: %w", err)
	}

	return nil
}

func (r Repository) DeleteThemeConfiguration(ctx context.Context) error {
	storage, err := r.Container.MakeSettingsStorage(ctx)
	if err != nil {
		return fmt.Errorf("make settings storage: %w", err)
	}

	if err := storage.Delete(ctx, models.SettingKeyThemeConfiguration); err != nil {
		return fmt.Errorf("delete theme configuration: %w", err)
	}

	return nil
}

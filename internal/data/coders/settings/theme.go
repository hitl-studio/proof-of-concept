package settings

import (
	"encoding/json"
	"fmt"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (Coder) EncodeThemeConfiguration(
	configuration models.ThemeConfiguration,
) (entities.Settings, error) {
	value, err := json.Marshal(configuration)
	if err != nil {
		return entities.Settings{}, fmt.Errorf("encode theme configuration: %w", err)
	}

	return entities.Settings{
		Key:   models.SettingKeyThemeConfiguration,
		Value: value,
	}, nil
}

func (Coder) DecodeThemeConfiguration(
	settings entities.Settings,
) (models.ThemeConfiguration, error) {
	if settings.Key != models.SettingKeyThemeConfiguration {
		return models.ThemeConfiguration{}, fmt.Errorf(
			"decode theme configuration: unexpected settings key %q",
			settings.Key,
		)
	}

	var configuration models.ThemeConfiguration
	if err := json.Unmarshal(settings.Value, &configuration); err != nil {
		return models.ThemeConfiguration{}, fmt.Errorf(
			"decode theme configuration: %w",
			err,
		)
	}

	return configuration, nil
}

package settings

import (
	"encoding/json"
	"fmt"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (Coder) EncodeACPConfiguration(
	configuration models.ACPConfiguration,
) (entities.Settings, error) {
	value, err := json.Marshal(configuration)
	if err != nil {
		return entities.Settings{}, fmt.Errorf("encode ACP configuration: %w", err)
	}

	return entities.Settings{
		Key:   models.SettingKeyACPConfiguration,
		Value: value,
	}, nil
}

func (Coder) DecodeACPConfiguration(
	settings entities.Settings,
) (models.ACPConfiguration, error) {
	if settings.Key != models.SettingKeyACPConfiguration {
		return models.ACPConfiguration{}, fmt.Errorf(
			"decode ACP configuration: unexpected settings key %q",
			settings.Key,
		)
	}

	var configuration models.ACPConfiguration
	if err := json.Unmarshal(settings.Value, &configuration); err != nil {
		return models.ACPConfiguration{}, fmt.Errorf(
			"decode ACP configuration: %w",
			err,
		)
	}

	return configuration, nil
}

func (Coder) EncodeACPModelConfiguration(
	configuration models.ACPModelConfiguration,
) (entities.Settings, error) {
	value, err := json.Marshal(configuration)
	if err != nil {
		return entities.Settings{}, fmt.Errorf("encode ACP model configuration: %w", err)
	}

	return entities.Settings{
		Key:   models.SettingKeyACPModelConfiguration,
		Value: value,
	}, nil
}

func (Coder) DecodeACPModelConfiguration(
	settings entities.Settings,
) (models.ACPModelConfiguration, error) {
	if settings.Key != models.SettingKeyACPModelConfiguration {
		return models.ACPModelConfiguration{}, fmt.Errorf(
			"decode ACP model configuration: unexpected settings key %q",
			settings.Key,
		)
	}

	var configuration models.ACPModelConfiguration
	if err := json.Unmarshal(settings.Value, &configuration); err != nil {
		return models.ACPModelConfiguration{}, fmt.Errorf(
			"decode ACP model configuration: %w",
			err,
		)
	}

	return configuration, nil
}

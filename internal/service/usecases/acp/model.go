package acp

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (uc UseCase) ModelOptions() (models.ACPModelOptions, error) {
	options, err := uc.Container.MakeACPService().ModelOptions()
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf("get ACP model options: %w", err)
	}

	return options, nil
}

func (uc UseCase) SelectModel(
	ctx context.Context,
	modelID string,
) (models.ACPModelOptions, error) {
	options, err := uc.Container.MakeACPService().SelectModel(ctx, modelID)
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf("select ACP model: %w", err)
	}
	if err := uc.saveModelConfiguration(ctx, options); err != nil {
		return models.ACPModelOptions{}, err
	}

	return options, nil
}

func (uc UseCase) SelectReasoning(
	ctx context.Context,
	reasoningID string,
) (models.ACPModelOptions, error) {
	options, err := uc.Container.MakeACPService().SelectReasoning(ctx, reasoningID)
	if err != nil {
		return models.ACPModelOptions{}, fmt.Errorf("select ACP reasoning: %w", err)
	}
	if err := uc.saveModelConfiguration(ctx, options); err != nil {
		return models.ACPModelOptions{}, err
	}

	return options, nil
}

func (uc UseCase) saveModelConfiguration(
	ctx context.Context,
	options models.ACPModelOptions,
) error {
	configuration := models.ACPModelConfiguration{
		ModelID:     options.Models.CurrentID,
		ReasoningID: options.Reasoning.CurrentID,
	}
	if err := uc.Container.
		MakeSettingsRepository().
		SaveACPModelConfiguration(ctx, configuration); err != nil {
		return fmt.Errorf("save ACP model configuration: %w", err)
	}

	return nil
}

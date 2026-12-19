package acp

import (
	"context"
	"errors"
	"fmt"

	"poc/internal/domain/models"
	"poc/internal/domain/repositories"
)

func (uc UseCase) Connect(ctx context.Context) error {
	service := uc.Container.MakeACPService()
	if _, connected := service.Client(); connected {
		return nil
	}

	if err := service.Start(); err != nil {
		return uc.resetAfterConnectFailure(
			ctx,
			fmt.Errorf("start ACP service: %w", err),
		)
	}
	if err := uc.ensureModelConfiguration(ctx); err != nil {
		return uc.resetAfterConnectFailure(
			ctx,
			fmt.Errorf("ensure ACP model configuration: %w", err),
		)
	}

	return nil
}

func (uc UseCase) ensureModelConfiguration(ctx context.Context) error {
	repository := uc.Container.MakeSettingsRepository()
	configuration, err := repository.GetACPModelConfiguration(ctx)
	if err != nil {
		return fmt.Errorf("get ACP model configuration: %w", err)
	}

	service := uc.Container.MakeACPService()
	options, err := service.ModelOptions()
	if err != nil {
		return fmt.Errorf("get ACP model options: %w", err)
	}

	if len(options.Models.Options) == 0 {
		return deleteModelConfiguration(ctx, repository)
	}

	modelID := configuration.ModelID
	if modelID == "" || !containsOption(options.Models.Options, modelID) {
		modelID = options.Models.Options[0].ID
	}

	// Model-specific options such as reasoning may not be exposed
	// until the selection has been applied to the session.
	options, err = service.SelectModel(ctx, modelID)
	if err != nil {
		return fmt.Errorf("select ACP model %q: %w", modelID, err)
	}

	if configuration.ReasoningID != "" {
		if containsOption(options.Reasoning.Options, configuration.ReasoningID) &&
			options.Reasoning.CurrentID != configuration.ReasoningID {
			if _, err := service.SelectReasoning(ctx, configuration.ReasoningID); err != nil {
				return fmt.Errorf("select saved ACP reasoning: %w", err)
			}
			options, err = service.ModelOptions()
			if err != nil {
				return fmt.Errorf("get selected ACP model options: %w", err)
			}
		}
	}

	return uc.saveModelConfiguration(ctx, options)
}

func (uc UseCase) resetAfterConnectFailure(ctx context.Context, cause error) error {
	resetErr := uc.Remove(ctx)
	if resetErr != nil {
		resetErr = fmt.Errorf("reset ACP configuration: %w", resetErr)
	}

	return errors.Join(cause, resetErr)
}

func containsOption(options []models.ACPOption, optionID string) bool {
	for _, option := range options {
		if option.ID == optionID {
			return true
		}
	}

	return false
}

func deleteModelConfiguration(
	ctx context.Context,
	repository repositories.Settings,
) error {
	if err := repository.DeleteACPModelConfiguration(ctx); err != nil {
		return fmt.Errorf("delete stale ACP model configuration: %w", err)
	}

	return nil
}

package acp

import (
	"context"
	"errors"
	"fmt"

	"poc/internal/domain/models"
)

func (uc UseCase) Configure(
	ctx context.Context,
	command string,
) (models.ACPConfiguration, error) {

	configuration, err := uc.Container.MakeSettingsMapper().ToDomain(command)
	if err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("map ACP configuration: %w", err)
	}

	repository := uc.Container.MakeSettingsRepository()
	if err := repository.SaveACPConfiguration(ctx, configuration); err != nil {
		return models.ACPConfiguration{}, fmt.Errorf("save ACP configuration: %w", err)
	}

	if err := uc.Container.MakeACPService().Start(); err != nil {
		startErr := fmt.Errorf("start ACP service: %w", err)
		rollbackErr := repository.DeleteACPConfiguration(ctx)
		if rollbackErr != nil {
			rollbackErr = fmt.Errorf("rollback ACP configuration: %w", rollbackErr)
		}

		return models.ACPConfiguration{}, errors.Join(startErr, rollbackErr)
	}
	if err := uc.ensureModelConfiguration(ctx); err != nil {
		return models.ACPConfiguration{}, uc.resetAfterConnectFailure(
			ctx,
			fmt.Errorf("ensure ACP model configuration: %w", err),
		)
	}

	return configuration, nil
}

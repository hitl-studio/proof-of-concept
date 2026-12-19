package acp

import (
	"context"
	"fmt"
)

func (uc UseCase) Remove(ctx context.Context) error {
	if err := uc.Container.MakeACPService().Stop(ctx); err != nil {
		return fmt.Errorf("stop ACP service: %w", err)
	}

	repository := uc.Container.MakeSettingsRepository()
	if err := repository.DeleteACPModelConfiguration(ctx); err != nil {
		return fmt.Errorf("delete ACP model configuration: %w", err)
	}
	if err := repository.DeleteACPConfiguration(ctx); err != nil {
		return fmt.Errorf("delete ACP configuration: %w", err)
	}

	return nil
}

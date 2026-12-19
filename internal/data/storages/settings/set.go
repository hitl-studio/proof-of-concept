package settings

import (
	"context"
	"fmt"

	"poc/internal/data/entities"
)

func (s Storage) Set(ctx context.Context, settings entities.Settings) error {
	if err := s.Storage.Set(ctx, string(settings.Key), settings.Value); err != nil {
		return fmt.Errorf("set settings %q: %w", settings.Key, err)
	}

	return nil
}

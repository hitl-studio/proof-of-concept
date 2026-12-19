package settings

import (
	"context"
	"fmt"

	"poc/internal/domain/models"
)

func (s Storage) Delete(ctx context.Context, key models.SettingKeyType) error {
	if err := s.Storage.Delete(ctx, string(key)); err != nil {
		return fmt.Errorf("delete settings %q: %w", key, err)
	}

	return nil
}

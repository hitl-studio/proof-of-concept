package settings

import (
	"context"
	"fmt"

	"poc/internal/data/entities"
	"poc/internal/domain/models"
)

func (s Storage) Get(
	ctx context.Context,
	key models.SettingKeyType,
) (entities.Settings, bool, error) {
	value, found, err := s.Storage.Get(ctx, string(key))
	if err != nil {
		return entities.Settings{}, false, fmt.Errorf("get settings %q: %w", key, err)
	}
	if !found {
		return entities.Settings{}, false, nil
	}

	return entities.Settings{Key: key, Value: value}, true, nil
}

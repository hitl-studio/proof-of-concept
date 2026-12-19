package settings

import (
	"context"

	"poc/internal/data/coders"
	"poc/internal/data/storages"
)

type Container interface {
	MakeSettingsStorage(ctx context.Context) (*storages.Settings, error)
	MakeSettingsCoder() coders.Settings
}

type Repository struct {
	Container Container
}

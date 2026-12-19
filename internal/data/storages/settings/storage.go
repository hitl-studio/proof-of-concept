package settings

import "poc/internal/core/storages/kv"

type Storage struct {
	*kv.Storage
}

package registry

import "poc/internal/core/storages/file"

type Storage struct {
	*file.Storage
}

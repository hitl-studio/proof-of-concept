package kv

import "poc/internal/core/storages/sqlite"

type Storage struct {
	*sqlite.DB
}

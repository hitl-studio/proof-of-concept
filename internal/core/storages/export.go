package storages

import (
	"poc/internal/core/storages/file"
	"poc/internal/core/storages/kv"
	"poc/internal/core/storages/sqlite"
)

type SQLite = sqlite.DB
type File = file.Storage
type KV = kv.Storage

package graph

import (
	"context"
	"fmt"

	"poc/internal/core/storages/sqlite"
)

type DB struct {
	*sqlite.DB
}

func Open(ctx context.Context, path string) (*DB, error) {
	database, err := sqlite.Open(ctx, path)

	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}

	return &DB{DB: database}, nil
}

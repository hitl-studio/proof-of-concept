package kv

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Storage) Get(ctx context.Context, key string) ([]byte, bool, error) {
	var value []byte
	if err := s.QueryRowContext(
		ctx,
		"SELECT value FROM key_value WHERE key = ?",
		key,
	).Scan(&value); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}

		return nil, false, fmt.Errorf("get key %q: %w", key, err)
	}

	return value, true, nil
}

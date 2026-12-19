package kv

import (
	"context"
	"fmt"
)

func (s *Storage) Set(ctx context.Context, key string, value []byte) error {
	if _, err := s.ExecContext(
		ctx,
		`INSERT INTO key_value (key, value)
		 VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key,
		value,
	); err != nil {
		return fmt.Errorf("set key %q: %w", key, err)
	}

	return nil
}

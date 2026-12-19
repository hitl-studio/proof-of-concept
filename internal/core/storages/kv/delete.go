package kv

import (
	"context"
	"fmt"
)

func (s *Storage) Delete(ctx context.Context, key string) error {
	if _, err := s.ExecContext(
		ctx,
		"DELETE FROM key_value WHERE key = ?",
		key,
	); err != nil {
		return fmt.Errorf("delete key %q: %w", key, err)
	}

	return nil
}

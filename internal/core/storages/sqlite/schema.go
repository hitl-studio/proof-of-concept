package sqlite

import (
	"context"
	"fmt"

	"poc/internal/resources"
)

func (s *DB) ApplySchema(ctx context.Context, path string) error {
	schema, err := resources.Bundle.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read sqlite schema: %w", err)
	}

	if _, err := s.ExecContext(ctx, string(schema)); err != nil {
		return fmt.Errorf("apply sqlite schema: %w", err)
	}

	return nil
}

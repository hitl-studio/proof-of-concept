package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

func (s *DB) WithinTransaction(ctx context.Context, action func(*sql.Tx) error) error {
	transaction, err := s.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin sqlite transaction: %w", err)
	}
	defer transaction.Rollback()

	if err := action(transaction); err != nil {
		return err
	}

	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("commit sqlite transaction: %w", err)
	}

	return nil
}

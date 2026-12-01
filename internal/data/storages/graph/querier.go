package graph

import (
	"context"
	"database/sql"
)

// Querier defines the read operations shared by database handles and transactions.
type Querier interface {
	// QueryContext executes a query that returns multiple rows.
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)

	// QueryRowContext executes a query that returns at most one row.
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

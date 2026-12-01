package graph

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"poc/internal/data/entities"
)

func (DB) GetAttributes(
	ctx context.Context,
	querier Querier,
	nodeIDs []string,
) ([]entities.Attribute, error) {
	query := "SELECT id, node_id, key, value, position FROM attributes"
	var arguments []any

	if nodeIDs != nil {
		if len(nodeIDs) == 0 {
			return nil, nil
		}

		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(nodeIDs)), ",")
		query += fmt.Sprintf(" WHERE node_id IN (%s)", placeholders)
		arguments = make([]any, 0, len(nodeIDs))
		for _, nodeID := range nodeIDs {
			arguments = append(arguments, nodeID)
		}
	}

	query += " ORDER BY node_id, key, position, id"
	rows, err := querier.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("query attributes: %w", err)
	}
	defer rows.Close()

	var attributes []entities.Attribute
	for rows.Next() {
		var attribute entities.Attribute
		if err := rows.Scan(
			&attribute.ID,
			&attribute.NodeID,
			&attribute.Key,
			&attribute.Value,
			&attribute.Position,
		); err != nil {
			return nil, fmt.Errorf("scan attribute: %w", err)
		}
		attributes = append(attributes, attribute)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate attributes: %w", err)
	}

	return attributes, nil
}

func (DB) InsertAttributes(
	ctx context.Context,
	transaction *sql.Tx,
	attributes []entities.Attribute,
) error {
	for _, attribute := range attributes {
		if _, err := transaction.ExecContext(
			ctx,
			`INSERT INTO attributes (id, node_id, key, value, position)
			 VALUES (?, ?, ?, ?, ?)`,
			attribute.ID,
			attribute.NodeID,
			attribute.Key,
			attribute.Value,
			attribute.Position,
		); err != nil {
			return fmt.Errorf("insert attribute %q: %w", attribute.ID, err)
		}
	}

	return nil
}

func (DB) DeleteAttributes(
	ctx context.Context,
	transaction *sql.Tx,
	nodeIDs []string,
) error {
	for _, nodeID := range nodeIDs {
		if _, err := transaction.ExecContext(
			ctx,
			"DELETE FROM attributes WHERE node_id = ?",
			nodeID,
		); err != nil {
			return fmt.Errorf("delete node %q attributes: %w", nodeID, err)
		}
	}

	return nil
}

func (DB) DeleteAllAttributes(
	ctx context.Context,
	transaction *sql.Tx,
) error {
	if _, err := transaction.ExecContext(ctx, "DELETE FROM attributes"); err != nil {
		return fmt.Errorf("delete all attributes: %w", err)
	}

	return nil
}

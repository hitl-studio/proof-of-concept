package graph

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"poc/internal/data/entities"
)

func (DB) GetNodes(
	ctx context.Context,
	querier Querier,
	nodeIDs []string,
) ([]entities.Node, error) {
	query := "SELECT id, kind FROM nodes"
	var arguments []any

	if nodeIDs != nil {
		if len(nodeIDs) == 0 {
			return nil, nil
		}

		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(nodeIDs)), ",")
		query += fmt.Sprintf(" WHERE id IN (%s)", placeholders)
		arguments = make([]any, 0, len(nodeIDs))
		for _, nodeID := range nodeIDs {
			arguments = append(arguments, nodeID)
		}
	}

	query += " ORDER BY id"
	rows, err := querier.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("query nodes: %w", err)
	}
	defer rows.Close()

	var nodes []entities.Node
	for rows.Next() {
		var node entities.Node
		if err := rows.Scan(&node.ID, &node.Kind); err != nil {
			return nil, fmt.Errorf("scan node: %w", err)
		}
		nodes = append(nodes, node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nodes: %w", err)
	}

	return nodes, nil
}

func (DB) NodeExists(
	ctx context.Context,
	transaction *sql.Tx,
	nodeID string,
) (bool, error) {
	var exists int
	if err := transaction.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM nodes WHERE id = ?)",
		nodeID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("check node %q existence: %w", nodeID, err)
	}

	return exists != 0, nil
}

func (DB) InsertNodes(
	ctx context.Context,
	transaction *sql.Tx,
	nodes []entities.Node,
) error {
	for _, node := range nodes {
		if _, err := transaction.ExecContext(
			ctx,
			"INSERT INTO nodes (id, kind) VALUES (?, ?)",
			node.ID,
			node.Kind,
		); err != nil {
			return fmt.Errorf("insert node %q: %w", node.ID, err)
		}
	}

	return nil
}

func (DB) SetNodeKind(
	ctx context.Context,
	transaction *sql.Tx,
	nodeID string,
	kind string,
) error {
	if _, err := transaction.ExecContext(
		ctx,
		"UPDATE nodes SET kind = ? WHERE id = ?",
		kind,
		nodeID,
	); err != nil {
		return fmt.Errorf("set node %q kind: %w", nodeID, err)
	}

	return nil
}

func (DB) DeleteNodes(
	ctx context.Context,
	transaction *sql.Tx,
	nodeIDs []string,
) error {
	for _, nodeID := range nodeIDs {
		if _, err := transaction.ExecContext(
			ctx,
			"DELETE FROM nodes WHERE id = ?",
			nodeID,
		); err != nil {
			return fmt.Errorf("delete node %q: %w", nodeID, err)
		}
	}

	return nil
}

func (DB) DeleteAllNodes(
	ctx context.Context,
	transaction *sql.Tx,
) error {
	if _, err := transaction.ExecContext(ctx, "DELETE FROM nodes"); err != nil {
		return fmt.Errorf("delete all nodes: %w", err)
	}

	return nil
}

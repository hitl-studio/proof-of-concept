package graph

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"poc/internal/data/entities"
)

func (DB) GetRelations(
	ctx context.Context,
	querier Querier,
	originIDs []string,
) ([]entities.Relation, error) {
	query := "SELECT id, kind, origin_id, destination_id, position FROM relations"
	var arguments []any

	if originIDs != nil {
		if len(originIDs) == 0 {
			return nil, nil
		}

		placeholders := strings.TrimSuffix(strings.Repeat("?,", len(originIDs)), ",")
		query += fmt.Sprintf(" WHERE origin_id IN (%s)", placeholders)
		arguments = make([]any, 0, len(originIDs))
		for _, originID := range originIDs {
			arguments = append(arguments, originID)
		}
	}

	query += " ORDER BY origin_id, kind, position, id"
	rows, err := querier.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, fmt.Errorf("query relations: %w", err)
	}
	defer rows.Close()

	var relations []entities.Relation
	for rows.Next() {
		var relation entities.Relation
		if err := rows.Scan(
			&relation.ID,
			&relation.Kind,
			&relation.OriginID,
			&relation.DestinationID,
			&relation.Position,
		); err != nil {
			return nil, fmt.Errorf("scan relation: %w", err)
		}
		relations = append(relations, relation)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate relations: %w", err)
	}

	return relations, nil
}

func (DB) GetRelationDestinationIDs(
	ctx context.Context,
	transaction *sql.Tx,
	originIDs []string,
	kind string,
) ([]string, error) {
	if len(originIDs) == 0 {
		return nil, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(originIDs)), ",")
	arguments := make([]any, 0, len(originIDs)+1)
	for _, originID := range originIDs {
		arguments = append(arguments, originID)
	}
	arguments = append(arguments, kind)

	rows, err := transaction.QueryContext(
		ctx,
		fmt.Sprintf(
			`SELECT destination_id
			 FROM relations
			 WHERE origin_id IN (%s) AND kind = ?
			 ORDER BY origin_id, position`,
			placeholders,
		),
		arguments...,
	)
	if err != nil {
		return nil, fmt.Errorf("query %q relation destinations: %w", kind, err)
	}
	defer rows.Close()

	var destinationIDs []string
	for rows.Next() {
		var destinationID string
		if err := rows.Scan(&destinationID); err != nil {
			return nil, fmt.Errorf("scan %q relation destination: %w", kind, err)
		}
		destinationIDs = append(destinationIDs, destinationID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate %q relation destinations: %w", kind, err)
	}

	return destinationIDs, nil
}

func (DB) InsertRelations(
	ctx context.Context,
	transaction *sql.Tx,
	relations []entities.Relation,
) error {
	for _, relation := range relations {
		if _, err := transaction.ExecContext(
			ctx,
			`INSERT INTO relations (id, kind, origin_id, destination_id, position)
			 VALUES (?, ?, ?, ?, ?)`,
			relation.ID,
			relation.Kind,
			relation.OriginID,
			relation.DestinationID,
			relation.Position,
		); err != nil {
			return fmt.Errorf("insert relation %q: %w", relation.ID, err)
		}
	}

	return nil
}

func (DB) DeleteRelations(
	ctx context.Context,
	transaction *sql.Tx,
	originIDs []string,
) error {
	for _, originID := range originIDs {
		if _, err := transaction.ExecContext(
			ctx,
			"DELETE FROM relations WHERE origin_id = ?",
			originID,
		); err != nil {
			return fmt.Errorf("delete node %q relations: %w", originID, err)
		}
	}

	return nil
}

func (DB) DeleteAllRelations(
	ctx context.Context,
	transaction *sql.Tx,
) error {
	if _, err := transaction.ExecContext(ctx, "DELETE FROM relations"); err != nil {
		return fmt.Errorf("delete all relations: %w", err)
	}

	return nil
}

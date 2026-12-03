package conversation

import (
	"context"
	"fmt"

	"poc/internal/data/entities"
)

func (d DB) GetMessages(ctx context.Context) ([]entities.Message, error) {
	rows, err := d.QueryContext(
		ctx,
		"SELECT id, author, content, state, position FROM messages ORDER BY position",
	)
	if err != nil {
		return nil, fmt.Errorf("query conversation messages: %w", err)
	}
	defer rows.Close()

	var messages []entities.Message
	for rows.Next() {
		var message entities.Message
		if err := rows.Scan(
			&message.ID,
			&message.Author,
			&message.Content,
			&message.State,
			&message.Position,
		); err != nil {
			return nil, fmt.Errorf("scan conversation message: %w", err)
		}

		messages = append(messages, message)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate conversation messages: %w", err)
	}

	return messages, nil
}

func (d DB) UpsertMessage(ctx context.Context, message entities.Message) error {
	if _, err := d.ExecContext(
		ctx,
		`INSERT INTO messages (id, position, author, content, state)
		 VALUES (?, (SELECT COALESCE(MAX(position), -1) + 1 FROM messages), ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		     author = excluded.author,
		     content = excluded.content,
		     state = excluded.state`,
		message.ID,
		message.Author,
		message.Content,
		message.State,
	); err != nil {
		return fmt.Errorf("upsert conversation message %q: %w", message.ID, err)
	}

	return nil
}

func (d DB) DeleteAllMessages(ctx context.Context) error {
	if _, err := d.ExecContext(ctx, "DELETE FROM messages"); err != nil {
		return fmt.Errorf("delete all conversation messages: %w", err)
	}

	return nil
}

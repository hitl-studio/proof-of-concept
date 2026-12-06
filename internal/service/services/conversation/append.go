package conversation

import (
	"context"
	"fmt"
)

func (s *Service) AppendContent(ctx context.Context, content string) error {
	turn, err := s.currentTurn()
	if err != nil {
		return err
	}

	if err := turn.append(ctx, content); err != nil {
		return fmt.Errorf("append agent message: %w", err)
	}

	return nil
}

func (s *Service) currentTurn() (*turn, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.turn == nil {
		return nil, ErrNoActiveTurn
	}

	return s.turn, nil
}

package conversation

import (
	"context"
	"errors"
	"fmt"
	"poc/internal/core/acp"
	"poc/internal/domain/models"

	"github.com/google/uuid"
)

func (s *Service) Send(ctx context.Context, content string) (<-chan models.Message, error) {

	turn := &turn{
		container: s.Container,
		output:    make(chan models.Message, 1),
		message: models.Message{
			ID:     uuid.NewString(),
			Author: models.MessageAuthorAgent,
			State:  models.MessageStatePending,
		},
	}

	if err := s.activate(turn); err != nil {
		return nil, err
	}

	client, exists := s.Container.MakeACPService().Client()
	if !exists {
		turn.closeChannel()
		s.deactivate(turn)
		return nil, errors.New("ACP client is not active")
	}

	userMessage := models.Message{
		ID:      uuid.NewString(),
		Author:  models.MessageAuthorUser,
		Content: content,
		State:   models.MessageStateCompleted,
	}
	if err := s.Container.
		MakeConversationRepository().
		SaveMessage(ctx, userMessage); err != nil {
		turn.closeChannel()
		s.deactivate(turn)
		return nil, fmt.Errorf("save user message: %w", err)
	}

	go s.runPrompt(ctx, client, turn, content)

	return turn.output, nil
}

func (s *Service) runPrompt(
	ctx context.Context,
	client *acp.Client,
	turn *turn,
	content string,
) {
	err := client.Prompt(ctx, content)
	state := models.MessageStateCompleted

	if errors.Is(err, context.Canceled) {
		state = models.MessageStateCancelled
	} else if err != nil {
		state = models.MessageStateFailed
	}

	turn.finish(context.WithoutCancel(ctx), state)
	s.deactivate(turn)
}

func (s *Service) activate(current *turn) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.turn != nil {
		return ErrTurnInProgress
	}

	s.turn = current
	return nil
}

func (s *Service) deactivate(current *turn) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.turn == current {
		s.turn = nil
	}
}

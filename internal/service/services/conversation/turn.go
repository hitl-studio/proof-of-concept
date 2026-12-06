package conversation

import (
	"context"
	"fmt"
	"poc/internal/domain/models"
	"sync"
)

type turn struct {
	mutex     sync.Mutex
	container Container
	output    chan models.Message
	message   models.Message
	closed    bool
}

func (t *turn) append(ctx context.Context, content string) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.closed {
		return ErrTurnClosed
	}

	message := t.message
	message.Content += content
	message.State = models.MessageStateStreaming

	if err := t.container.
		MakeConversationRepository().
		SaveMessage(ctx, message); err != nil {
		return fmt.Errorf("save streaming agent message: %w", err)
	}

	t.message = message
	t.publish(message)
	return nil
}

func (t *turn) finish(ctx context.Context, state models.MessageState) {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.closed {
		return
	}

	message := t.message
	message.State = state
	if err := t.container.
		MakeConversationRepository().
		SaveMessage(ctx, message); err != nil {
		message.State = models.MessageStateFailed
	}

	t.message = message
	t.publish(message)
	t.closed = true
	close(t.output)
}

func (t *turn) closeChannel() {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if t.closed {
		return
	}

	t.closed = true
	close(t.output)
}

func (t *turn) publish(message models.Message) {
	select {
	case t.output <- message:
		return
	default:
	}

	select {
	case <-t.output:
	default:
	}

	t.output <- message
}

package conversation

import "errors"

var (
	ErrTurnInProgress = errors.New("conversation turn is already in progress")
	ErrNoActiveTurn   = errors.New("conversation has no active turn")
	ErrTurnClosed     = errors.New("conversation turn is closed")
)

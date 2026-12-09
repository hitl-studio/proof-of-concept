package mcp

import (
	"context"
	"fmt"
)

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down mcp server: %w", err)
	}

	if err := s.wait(ctx); err != nil {
		return fmt.Errorf("wait for mcp server shutdown: %w", err)
	}

	return nil
}

func (s *Server) wait(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.done:
		return s.serveErr
	}
}

func (s *Server) shutdownOnContext(ctx context.Context) {
	select {
	case <-ctx.Done():
		_ = s.httpServer.Shutdown(context.Background())
	case <-s.done:
	}
}

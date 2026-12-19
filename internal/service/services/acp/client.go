package acp

import (
	"context"
	"fmt"
	"poc/internal/core/acp"
)

func (s *Service) Start() error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client != nil {
		return ErrClientAlreadyStarted
	}

	client, err := s.Container.MakeAcpClient()
	if err != nil {
		return fmt.Errorf("make ACP client: %w", err)
	}

	s.client = client
	return nil
}

func (s *Service) Stop(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		return nil
	}

	if err := s.client.Shutdown(ctx); err != nil {
		return fmt.Errorf("shut down ACP client: %w", err)
	}

	s.client = nil
	return nil
}

func (s *Service) Client() (*acp.Client, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.client == nil {
		return nil, false
	}

	return s.client, true
}

package graph

import (
	"fmt"

	"poc/internal/domain/models"
)

func (s *Service) Output() <-chan models.SemanticGraph {
	return s.output
}

func (s *Service) publishWorkspace() error {
	if s.closed {
		return nil
	}

	workspace, err := s.Container.
		MakeSemanticGraphRepository().
		GetGraph(s.applicationContext)
	if err != nil {
		return fmt.Errorf("get semantic workspace for publication: %w", err)
	}

	s.publish(workspace)
	return nil
}

func (s *Service) publish(workspace models.SemanticGraph) {
	select {
	case s.output <- workspace:
		return
	default:
	}

	select {
	case <-s.output:
	default:
	}

	s.output <- workspace
}

func (s *Service) closeOnContext() {
	<-s.applicationContext.Done()

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.closed {
		return
	}

	s.closed = true
	close(s.output)
}

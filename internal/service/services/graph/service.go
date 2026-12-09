package graph

import (
	"context"
	"sync"

	"poc/internal/domain/models"
	"poc/internal/domain/repositories"
)

type Container interface {
	MakeSemanticGraphRepository() repositories.SemanticGraph
}

type Service struct {
	Container Container

	applicationContext context.Context
	mutex              sync.Mutex
	output             chan models.SemanticGraph
	closed             bool
}

func New(ctx context.Context, container Container) *Service {
	service := &Service{
		Container:          container,
		applicationContext: ctx,
		output:             make(chan models.SemanticGraph, 1),
	}

	go service.closeOnContext()
	return service
}

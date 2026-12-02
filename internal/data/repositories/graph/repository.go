package graph

import (
	"context"

	"poc/internal/data/coders/semantic"
	"poc/internal/data/storages/graph"
)

type Container interface {
	MakeGraphStorage(ctx context.Context) (*graph.DB, error)
	MakeSemanticGraphCoder() semantic.Coder
}

type Repository struct {
	Container Container
}

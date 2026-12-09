package graph

import (
	"poc/internal/data/formatters"
	"poc/internal/data/mappers"
	"poc/internal/service/services"
)

type Container interface {
	MakeSemanticGraphService() *services.SemanticGraph
	MakeSemanticGraphMapper() mappers.SemanticGraph
	MakeSemanticGraphFormatter() formatters.SemanticGraph
}

type Controller struct {
	Container Container
}

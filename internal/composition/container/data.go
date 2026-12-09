package container

import (
	"context"
	"fmt"
	"poc/internal/data/coders"
	"poc/internal/data/formatters"
	"poc/internal/data/mappers"
	"poc/internal/data/repositories"
	"poc/internal/data/storages"
	domain "poc/internal/domain/repositories"
)

const (
	stateDirectoryName      = ".hitl"
	conversationStorageName = "conversation.db"
	conversationSchemaPath  = "schemas/conversation.sql"
	graphStorageName        = "graph.db"
	graphStorageSchemaPath  = "schemas/semantic_graph.sql"
	registryStorageName     = "registry.yaml"
)

// Scope

func (c *Composition) MakeConversationStorage(ctx context.Context) (*storages.Conversation, error) {
	if c.conversationStorage != nil {
		return c.conversationStorage, nil
	}

	sqlite, err := c.MakeSQLiteStorage(
		ctx,
		stateDirectoryName,
		conversationStorageName,
		conversationSchemaPath,
	)

	if err != nil {
		return nil, fmt.Errorf("make sqlite storage: %w", err)
	}

	c.conversationStorage = &storages.Conversation{DB: sqlite}
	return c.conversationStorage, nil
}

func (c *Composition) MakeGraphStorage(ctx context.Context) (*storages.SematicGraph, error) {
	if c.graphStorage != nil {
		return c.graphStorage, nil
	}

	sqlite, err := c.MakeSQLiteStorage(
		ctx,
		stateDirectoryName,
		graphStorageName,
		graphStorageSchemaPath,
	)

	if err != nil {
		return nil, fmt.Errorf("make sqlite storage: %w", err)
	}

	c.graphStorage = &storages.SematicGraph{DB: sqlite}
	return c.graphStorage, nil
}

func (c *Composition) MakeRegistryStorage() (*storages.SemanticRegistry, error) {
	if c.registryStorage != nil {
		return c.registryStorage, nil
	}

	fileStorage, err := c.MakeFileStorage(stateDirectoryName, registryStorageName)
	if err != nil {
		return nil, fmt.Errorf("make file storage: %w", err)
	}

	c.registryStorage = &storages.SemanticRegistry{Storage: fileStorage}
	return c.registryStorage, nil
}

// Transient

func (c *Composition) MakeSemanticRegistryRepository() domain.SemanticRegistry {
	return repositories.SemanticRegistry{
		Container: c,
	}
}

func (c *Composition) MakeSemanticGraphRepository() domain.SemanticGraph {
	return repositories.SemanticGraph{
		Container: c,
	}
}

func (c *Composition) MakeConversationRepository() domain.Conversation {
	return repositories.Conversation{
		Container: c,
	}
}

func (c *Composition) MakeSemanticGraphCoder() coders.SemanticGraph {
	return coders.SemanticGraph{}
}

func (c *Composition) MakeSemanticRegistryFormatter() formatters.SemanticRegistry {
	return formatters.SemanticRegistry{}
}

func (c *Composition) MakeProjectFormatter() formatters.Project {
	return formatters.Project{}
}

func (c *Composition) MakeSemanticGraphFormatter() formatters.SemanticGraph {
	return formatters.SemanticGraph{}
}

func (c *Composition) MakeConversationMapper() mappers.Conversation {
	return mappers.Conversation{}
}

func (c *Composition) MakeSemanticRegistryMapper() mappers.SemanticRegistry {
	return mappers.SemanticRegistry{}
}

func (c *Composition) MakeSemanticGraphMapper() mappers.SemanticGraph {
	return mappers.SemanticGraph{}
}

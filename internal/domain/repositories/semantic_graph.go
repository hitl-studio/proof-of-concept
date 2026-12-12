package repositories

import (
	"context"

	"poc/internal/domain/models"
)

// SemanticGraph persists and retrieves the current semantic graph.
type SemanticGraph interface {
	// GetGraph returns the complete current graph or an empty graph when none is stored.
	GetGraph(ctx context.Context) (models.SemanticGraph, error)

	// SaveGraph atomically replaces the complete graph, including its root and structure.
	// An empty graph removes the previously stored graph.
	SaveGraph(ctx context.Context, graph models.SemanticGraph) error

	// DeleteGraph atomically removes the complete graph.
	DeleteGraph(ctx context.Context) error

	// GetNode returns one semantic node with its changes and child identifiers without
	// loading the contents of its children. It returns an error when the node is absent.
	GetNode(ctx context.Context, nodeID string) (models.SemanticNode, error)

	// UpdateNode replaces an existing node's type, states, changes, and outgoing child
	// relations while preserving its incoming parent or root relation. It returns an
	// error when the node is absent and never creates a new semantic node.
	UpdateNode(ctx context.Context, node models.SemanticNode) error

	// SaveNodeState idempotently adds a state to an existing semantic node.
	// It returns an error when the node is absent.
	SaveNodeState(
		ctx context.Context,
		nodeID string,
		state models.SemanticNodeStateType,
	) error

	// DeleteNodeState idempotently removes a state from an existing semantic node.
	// It returns an error when the node is absent.
	DeleteNodeState(
		ctx context.Context,
		nodeID string,
		state models.SemanticNodeStateType,
	) error

	// SaveNodes atomically replaces existing nodes and creates new nodes. New nodes must
	// be connected through child relations supplied by nodes in the same collection.
	// The operation does not create or replace the graph root.
	SaveNodes(ctx context.Context, nodes []models.SemanticNode) error

	// DeleteChange deletes one change and its chunks, then prunes invalid nodes.
	// Deleting an absent change has no effect.
	DeleteChange(ctx context.Context, changeID string) error

	// DeleteChanges atomically deletes the requested changes and their chunks, then
	// removes every node that neither contains changes nor leads to a node containing
	// them. Absent identifiers are ignored; an empty result removes the graph root.
	DeleteChanges(ctx context.Context, changeIDs []string) error

	// DeleteNode deletes a node with its complete semantic subtree, then removes every
	// remaining node that neither contains changes nor leads to a node containing them.
	// Deleting an absent node has no effect.
	DeleteNode(ctx context.Context, nodeID string) error

	// DeleteNodes atomically deletes the complete semantic subtrees rooted at nodeIDs,
	// then removes every remaining node that neither contains changes nor leads to a node
	// containing them. Absent identifiers are ignored; an empty result removes the root.
	DeleteNodes(ctx context.Context, nodeIDs []string) error
}

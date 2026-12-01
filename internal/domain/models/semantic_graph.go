package models

// SemanticGraph represents the shared semantic structure of a project change.
type SemanticGraph struct {
	RootID string
	Nodes  []SemanticNode
}

// SemanticNode represents one typed part of a semantic graph.
type SemanticNode struct {
	ID          string
	Type        string
	Changes     []Change
	ChildrenIDs []string
	States      []SemanticNodeStateType
}

// Change represents one project change associated with a semantic node.
type Change struct {
	ID        string
	Revision  uint64
	Operation FileOperation
	Error     string
}

// SemanticNodeStateType identifies a state associated with a semantic node.
type SemanticNodeStateType string

const (
	SemanticNodeStateSelected   SemanticNodeStateType = "selected"
	SemanticNodeStateCheckedOut SemanticNodeStateType = "checked_out"
	SemanticNodeStateDetached   SemanticNodeStateType = "detached"
	SemanticNodeStateFrozen     SemanticNodeStateType = "frozen"
	SemanticNodeStateFocused    SemanticNodeStateType = "focused"
	SemanticNodeStateExpanded   SemanticNodeStateType = "expanded"
)

// SemanticAttributeKeyType identifies an attribute in the persisted semantic graph.
type SemanticAttributeKeyType string

const (
	SemanticAttributeKeyState           SemanticAttributeKeyType = "state"
	SemanticAttributeKeyRevision        SemanticAttributeKeyType = "revision"
	SemanticAttributeKeyError           SemanticAttributeKeyType = "error"
	SemanticAttributeKeyPath            SemanticAttributeKeyType = "path"
	SemanticAttributeKeyContent         SemanticAttributeKeyType = "content"
	SemanticAttributeKeySourcePath      SemanticAttributeKeyType = "source_path"
	SemanticAttributeKeyDestinationPath SemanticAttributeKeyType = "destination_path"
	SemanticAttributeKeyAnchor          SemanticAttributeKeyType = "anchor"
	SemanticAttributeKeyAtEndOfFile     SemanticAttributeKeyType = "at_end_of_file"
	SemanticAttributeKeyOldLine         SemanticAttributeKeyType = "old_line"
	SemanticAttributeKeyNewLine         SemanticAttributeKeyType = "new_line"
)

// SemanticNodeKindType identifies a technical node in the persisted semantic graph.
type SemanticNodeKindType string

const (
	SemanticNodeKindRoot        SemanticNodeKindType = "root"
	SemanticNodeKindUpdateChunk SemanticNodeKindType = "update_chunk"
)

// SemanticRelationKindType identifies a relation in the persisted semantic graph.
type SemanticRelationKindType string

const (
	SemanticRelationKindRoot   SemanticRelationKindType = "root"
	SemanticRelationKindChild  SemanticRelationKindType = "child"
	SemanticRelationKindChange SemanticRelationKindType = "change"
	SemanticRelationKindChunk  SemanticRelationKindType = "chunk"
)

package models

type GetSemanticChangesInput struct {
	ChangeIDs []string `json:"change_ids" jsonschema:"Identifiers of semantic changes to return."`
}

type CreateSemanticWorkspaceInput struct {
	Root SemanticSubtree `json:"root" jsonschema:"Root of the new semantic workspace."`
}

type AppendSemanticSubtreesInput struct {
	ParentID string            `json:"parent_id" jsonschema:"Identifier of the existing semantic parent node."`
	Subtrees []SemanticSubtree `json:"subtrees" jsonschema:"Semantic subtrees to append to the parent node."`
}

type ReplaceSemanticNodeContentsInput struct {
	Nodes []SemanticNodeContent `json:"nodes" jsonschema:"Replacement contents for existing semantic nodes."`
}

type DeleteSemanticSubtreesInput struct {
	NodeIDs []string `json:"node_ids" jsonschema:"Identifiers of semantic subtree roots to delete."`
}

type SemanticSubtree struct {
	Nodes []SemanticSubtreeNode `json:"nodes" jsonschema:"Flat list of nodes forming one semantic subtree."`
}

type SemanticSubtreeNode struct {
	Reference       string           `json:"ref" jsonschema:"Request-local node reference used only to connect this subtree."`
	ParentReference string           `json:"parent_ref,omitempty" jsonschema:"Request-local parent reference. Omit it for the single subtree root."`
	Type            string           `json:"type" jsonschema:"Semantic type of the node."`
	Changes         []SemanticChange `json:"changes,omitempty" jsonschema:"File changes directly owned by the node."`
}

type SemanticNodeContent struct {
	NodeID  string           `json:"node_id" jsonschema:"Identifier of the existing semantic node."`
	Type    string           `json:"type" jsonschema:"Replacement semantic type of the node."`
	Changes []SemanticChange `json:"changes,omitempty" jsonschema:"Replacement file changes directly owned by the node."`
}

type SemanticChange struct {
	Kind            string            `json:"kind" jsonschema:"File operation kind: add, update, delete, or move."`
	Path            string            `json:"path,omitempty" jsonschema:"Project-relative path used by add, update, and delete operations."`
	Content         string            `json:"content,omitempty" jsonschema:"Complete file content used by an add operation."`
	SourcePath      string            `json:"source_path,omitempty" jsonschema:"Project-relative source path used by a move operation."`
	DestinationPath string            `json:"destination_path,omitempty" jsonschema:"Project-relative destination path used by a move operation."`
	Chunks          []FileUpdateChunk `json:"chunks,omitempty" jsonschema:"Ordered update chunks applied sequentially to the current file content."`
}

type FileUpdateChunk struct {
	Anchor      string   `json:"anchor,omitempty" jsonschema:"Optional existing line after which the search for old_lines starts. Do not include this line in old_lines."`
	OldLines    []string `json:"old_lines,omitempty" jsonschema:"Contiguous existing lines replaced by the chunk. When anchor is provided, these lines must occur after it."`
	NewLines    []string `json:"new_lines,omitempty" jsonschema:"Replacement lines inserted by the chunk."`
	AtEndOfFile bool     `json:"at_end_of_file,omitempty" jsonschema:"Require the matched old lines to end at the end of the file."`
}

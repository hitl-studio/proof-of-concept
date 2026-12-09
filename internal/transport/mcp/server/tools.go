package server

import "github.com/modelcontextprotocol/go-sdk/mcp"

func (r Router) RegisterTools(server *mcp.Server) {
	readOnly := true
	nonDestructive := false

	registryController := r.Container.MakeMcpRegistryController()

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_semantic_registry",
			Description: "Return the semantic registry that defines the semantic " +
				"paths available when constructing the semantic workspace.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		registryController.Get,
	)

	projectController := r.Container.MakeMcpProjectController()

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "list_files",
			Description: "List the direct children of a project directory. " +
				"Paths are relative to the project root; omit path to list the root.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		projectController.List,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "search",
			Description: "Search project text files for literal case-sensitive text. " +
				"The search path is relative to the project root and defaults to the root.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		projectController.Search,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name:        "read_file",
			Description: "Read a UTF-8 text file using a path relative to the project root.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		projectController.Read,
	)

	graphController := r.Container.MakeMcpGraphController()

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_semantic_workspace",
			Description: "Return a compact view of the current semantic workspace. " +
				"The response includes semantic node and change identifiers but omits " +
				"file contents and update chunk lines.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		graphController.GetWorkspace,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_semantic_changes",
			Description: "Return complete semantic changes for the requested change " +
				"identifiers, including file contents and update chunks.",
			Annotations: &mcp.ToolAnnotations{ReadOnlyHint: readOnly},
		},
		graphController.GetChanges,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "create_semantic_workspace",
			Description: "Create the initial semantic workspace when it is empty. " +
				"The server assigns node and change identifiers and returns the created tree.",
			Annotations: &mcp.ToolAnnotations{DestructiveHint: &nonDestructive},
		},
		graphController.CreateWorkspace,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "append_semantic_subtrees",
			Description: "Append new semantic subtrees to an existing parent node. " +
				"The server assigns identifiers and returns only the appended fragments.",
			Annotations: &mcp.ToolAnnotations{DestructiveHint: &nonDestructive},
		},
		graphController.AppendSubtrees,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "replace_semantic_node_contents",
			Description: "Replace the type and direct changes of existing semantic " +
				"nodes while preserving their states and child relationships.",
		},
		graphController.ReplaceNodeContents,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "delete_semantic_subtrees",
			Description: "Delete complete semantic subtrees rooted at the requested " +
				"nodes. Empty remaining branches are pruned automatically.",
		},
		graphController.DeleteSubtrees,
	)
}

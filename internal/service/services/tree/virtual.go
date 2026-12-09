package tree

import (
	"context"
	"fmt"
	"poc/internal/domain/models"
	"sort"
)

func (s Service) build(
	ctx context.Context,
	nodes []models.SemanticNode,
) (models.VirtualTree, error) {

	rootPath, err := s.Container.MakeFileManager().CurrentDirectory()
	if err != nil {
		return models.VirtualTree{}, fmt.Errorf("get project root path: %w", err)
	}

	overlay := newOverlay()
	updatedNodes := make([]models.SemanticNode, 0)

	for nodeIndex := range nodes {
		nodeUpdated := false

		for changeIndex := range nodes[nodeIndex].Changes {
			change := &nodes[nodeIndex].Changes[changeIndex]
			changeError := ""

			if err := s.applyChange(rootPath, overlay, *change); err != nil {
				changeError = err.Error()
			}

			if change.Error != changeError {
				change.Error = changeError
				nodeUpdated = true
			}
		}

		if nodeUpdated {
			updatedNodes = append(updatedNodes, nodes[nodeIndex])
		}
	}

	if len(updatedNodes) > 0 {
		if err := s.Container.
			MakeSemanticGraphService().
			ReplaceNodeContents(ctx, updatedNodes); err != nil {
			return models.VirtualTree{}, fmt.Errorf("save semantic node errors: %w", err)
		}
	}

	return makeVirtualTree(overlay), nil
}

func makeVirtualTree(overlay *overlay) models.VirtualTree {
	files := make([]models.VirtualFile, 0, len(overlay.files))
	seenStates := make(map[*fileState]struct{}, len(overlay.files))

	for _, state := range overlay.files {
		if state == nil {
			continue
		}
		if _, seen := seenStates[state]; seen {
			continue
		}
		seenStates[state] = struct{}{}

		file, changed := makeVirtualFile(*state)
		if changed {
			files = append(files, file)
		}
	}

	sort.Slice(files, func(left int, right int) bool {
		if files[left].Path == files[right].Path {
			return files[left].PreviousPath < files[right].PreviousPath
		}
		return files[left].Path < files[right].Path
	})

	return models.VirtualTree{Files: files}
}

func makeVirtualFile(state fileState) (models.VirtualFile, bool) {
	base := state.base
	current := state.current

	switch {
	case !base.exists && !current.exists:
		return models.VirtualFile{}, false

	case !base.exists && current.exists:
		return models.VirtualFile{
			Path:    current.path,
			Content: current.content,
			Status:  models.VirtualFileStatusAdded,
			Diff:    makeDiff("", current.content),
		}, true

	case base.exists && !current.exists:
		return models.VirtualFile{
			Path:    base.path,
			Content: "",
			Status:  models.VirtualFileStatusDeleted,
			Diff:    makeDiff(base.content, ""),
		}, true

	case base.path != current.path:
		return models.VirtualFile{
			Path:         current.path,
			PreviousPath: base.path,
			Content:      current.content,
			Status:       models.VirtualFileStatusMoved,
			Diff:         makeDiff(base.content, current.content),
		}, true

	case base.content != current.content:
		return models.VirtualFile{
			Path:    current.path,
			Content: current.content,
			Status:  models.VirtualFileStatusModified,
			Diff:    makeDiff(base.content, current.content),
		}, true

	default:
		return models.VirtualFile{}, false
	}
}

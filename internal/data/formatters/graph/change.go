package graph

import (
	"fmt"
	"strconv"

	"poc/internal/domain/models"
)

func (Formatter) FormatChanges(changes []models.Change) (string, error) {
	if len(changes) == 0 {
		return "semantic changes: empty", nil
	}

	var result writer
	result.line(0, "semantic changes:")
	for _, change := range changes {
		if err := writeDetailedChange(&result, change, 1); err != nil {
			return "", err
		}
	}

	return result.String(), nil
}

func writeCompactChange(result *writer, change models.Change, indent int) error {
	if change.ID == "" {
		return fmt.Errorf("semantic change ID is empty")
	}
	if change.Operation == nil {
		return fmt.Errorf("semantic change %q has no file operation", change.ID)
	}

	result.line(indent, "- change_id: "+change.ID)
	result.line(indent+1, "revision: "+strconv.FormatUint(change.Revision, 10))
	result.line(indent+1, "operation: "+string(change.Operation.Kind()))

	switch operation := change.Operation.(type) {
	case models.AddFileOperation:
		result.line(indent+1, "path: "+strconv.Quote(operation.Path))
	case models.UpdateFileOperation:
		result.line(indent+1, "path: "+strconv.Quote(operation.Path))
		result.line(indent+1, "chunks: "+strconv.Itoa(len(operation.Chunks)))
	case models.DeleteFileOperation:
		result.line(indent+1, "path: "+strconv.Quote(operation.Path))
	case models.MoveFileOperation:
		result.line(indent+1, "source_path: "+strconv.Quote(operation.SourcePath))
		result.line(indent+1, "destination_path: "+strconv.Quote(operation.DestinationPath))
	default:
		return fmt.Errorf(
			"semantic change %q has unsupported file operation %T",
			change.ID,
			change.Operation,
		)
	}

	if change.Error != "" {
		result.line(indent+1, "error: "+strconv.Quote(change.Error))
	}

	return nil
}

func writeDetailedChange(result *writer, change models.Change, indent int) error {
	if err := writeCompactChange(result, change, indent); err != nil {
		return err
	}

	switch operation := change.Operation.(type) {
	case models.AddFileOperation:
		result.block(indent+1, "content", operation.Content)

	case models.UpdateFileOperation:
		if len(operation.Chunks) == 0 {
			return nil
		}

		result.line(indent+1, "update_chunks:")
		for _, chunk := range operation.Chunks {
			result.line(indent+2, "- anchor: "+strconv.Quote(chunk.Anchor))
			result.line(
				indent+3,
				"at_end_of_file: "+strconv.FormatBool(chunk.AtEndOfFile),
			)
			writeLines(result, indent+3, "old_lines", chunk.OldLines)
			writeLines(result, indent+3, "new_lines", chunk.NewLines)
		}
	}

	return nil
}

func writeLines(result *writer, indent int, key string, lines []string) {
	if len(lines) == 0 {
		result.line(indent, key+": []")
		return
	}

	result.line(indent, key+":")
	for _, line := range lines {
		result.line(indent+1, "- "+strconv.Quote(line))
	}
}

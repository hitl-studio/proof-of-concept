package tree

import (
	"fmt"
	"poc/internal/domain/models"
	"strings"
)

func applyChunks(
	content string,
	chunks []models.FileUpdateChunk,
) (string, error) {

	lines, trailingNewline := splitContent(content)
	cursor := 0

	for index, chunk := range chunks {
		updatedLines, updatedCursor, err := applyChunk(lines, chunk, cursor)
		if err != nil {
			return "", fmt.Errorf("apply chunk %d: %w", index, err)
		}

		lines = updatedLines
		cursor = updatedCursor
	}

	return joinContent(lines, trailingNewline), nil
}

func applyChunk(
	lines []string,
	chunk models.FileUpdateChunk,
	cursor int,
) ([]string, int, error) {

	searchStart := cursor
	if chunk.Anchor != "" {
		anchorIndex, found := findSequence(
			lines,
			[]string{chunk.Anchor},
			cursor,
			false,
		)
		if !found {
			return nil, cursor, fmt.Errorf("anchor %q not found", chunk.Anchor)
		}
		searchStart = anchorIndex + 1
	}

	oldLinesIndex, found := findSequence(
		lines,
		chunk.OldLines,
		searchStart,
		chunk.AtEndOfFile,
	)
	if !found {
		if chunk.AtEndOfFile {
			return nil, cursor, fmt.Errorf("old lines not found at end of file")
		}
		return nil, cursor, fmt.Errorf("old lines not found")
	}

	updatedLines := make(
		[]string,
		0,
		len(lines)-len(chunk.OldLines)+len(chunk.NewLines),
	)
	updatedLines = append(updatedLines, lines[:oldLinesIndex]...)
	updatedLines = append(updatedLines, chunk.NewLines...)
	updatedLines = append(updatedLines, lines[oldLinesIndex+len(chunk.OldLines):]...)

	return updatedLines, oldLinesIndex + len(chunk.NewLines), nil
}

func findSequence(
	lines []string,
	sequence []string,
	start int,
	atEndOfFile bool,
) (int, bool) {

	if start < 0 || start > len(lines) {
		return 0, false
	}
	if len(sequence) == 0 {
		if atEndOfFile {
			return len(lines), true
		}
		return start, true
	}
	if len(sequence) > len(lines) {
		return 0, false
	}

	for matchMode := 0; matchMode < 3; matchMode++ {
		firstCandidate := start
		lastCandidate := len(lines) - len(sequence)
		if atEndOfFile {
			firstCandidate = lastCandidate
		}

		for candidate := firstCandidate; candidate <= lastCandidate; candidate++ {
			if candidate < start {
				continue
			}
			if sequenceMatches(lines[candidate:candidate+len(sequence)], sequence, matchMode) {
				return candidate, true
			}
		}
	}

	return 0, false
}

func sequenceMatches(lines []string, sequence []string, matchMode int) bool {
	for index := range sequence {
		line := lines[index]
		expected := sequence[index]

		switch matchMode {
		case 1:
			line = strings.TrimRight(line, " \t\r")
			expected = strings.TrimRight(expected, " \t\r")
		case 2:
			line = strings.TrimSpace(line)
			expected = strings.TrimSpace(expected)
		}

		if line != expected {
			return false
		}
	}

	return true
}

func splitContent(content string) ([]string, bool) {
	if content == "" {
		return nil, false
	}

	trailingNewline := strings.HasSuffix(content, "\n")
	lines := strings.Split(content, "\n")
	if trailingNewline {
		lines = lines[:len(lines)-1]
	}

	return lines, trailingNewline
}

func joinContent(lines []string, trailingNewline bool) string {
	if len(lines) == 0 {
		return ""
	}

	content := strings.Join(lines, "\n")
	if trailingNewline {
		content += "\n"
	}

	return content
}

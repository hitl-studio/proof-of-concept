package tree

import (
	"poc/internal/domain/models"
	"poc/internal/pkg/lcs"
	"strings"
)

func makeDiff(baseContent string, currentContent string) models.VirtualFileDiff {
	baseLines := diffLines(baseContent)
	currentLines := diffLines(currentContent)
	lcs := lcs.CreateTable(baseLines, currentLines)
	lines := make([]models.VirtualFileDiffLine, 0, len(baseLines)+len(currentLines))

	baseIndex := 0
	currentIndex := 0
	for baseIndex < len(baseLines) && currentIndex < len(currentLines) {
		if baseLines[baseIndex] == currentLines[currentIndex] {
			lines = append(lines, models.VirtualFileDiffLine{
				Kind:               models.VirtualFileDiffLineUnchanged,
				Content:            baseLines[baseIndex],
				PreviousLineNumber: baseIndex + 1,
				ResultLineNumber:   currentIndex + 1,
			})
			baseIndex++
			currentIndex++
			continue
		}

		if lcs[baseIndex+1][currentIndex] >= lcs[baseIndex][currentIndex+1] {
			lines = append(lines, models.VirtualFileDiffLine{
				Kind:               models.VirtualFileDiffLineRemoved,
				Content:            baseLines[baseIndex],
				PreviousLineNumber: baseIndex + 1,
			})
			baseIndex++
			continue
		}

		lines = append(lines, models.VirtualFileDiffLine{
			Kind:             models.VirtualFileDiffLineAdded,
			Content:          currentLines[currentIndex],
			ResultLineNumber: currentIndex + 1,
		})
		currentIndex++
	}

	for baseIndex < len(baseLines) {
		lines = append(lines, models.VirtualFileDiffLine{
			Kind:               models.VirtualFileDiffLineRemoved,
			Content:            baseLines[baseIndex],
			PreviousLineNumber: baseIndex + 1,
		})
		baseIndex++
	}

	for currentIndex < len(currentLines) {
		lines = append(lines, models.VirtualFileDiffLine{
			Kind:             models.VirtualFileDiffLineAdded,
			Content:          currentLines[currentIndex],
			ResultLineNumber: currentIndex + 1,
		})
		currentIndex++
	}

	return models.VirtualFileDiff{Lines: lines}
}

func diffLines(content string) []string {
	if content == "" {
		return nil
	}

	return strings.Split(content, "\n")
}

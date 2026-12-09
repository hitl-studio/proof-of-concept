package list

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"poc/internal/domain/models"
	"sort"
)

func (t Tool) Execute(
	ctx context.Context,
	absolutePath string,
	relativePath string,
) (models.Directory, error) {

	if err := ctx.Err(); err != nil {
		return models.Directory{}, err
	}

	fileManager := t.container.MakeFileManager()
	info, err := fileManager.Info(absolutePath)
	if err != nil {
		return models.Directory{}, fmt.Errorf("get directory info: %w", err)
	}
	if !info.IsDir() {
		return models.Directory{}, fmt.Errorf("path %q is not a directory", relativePath)
	}

	items, err := fileManager.ListDirectory(absolutePath)
	if err != nil {
		return models.Directory{}, fmt.Errorf("list directory %q: %w", relativePath, err)
	}

	entries := make([]models.FileEntry, 0, len(items))
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return models.Directory{}, err
		}
		if fileManager.ContainsAnyPathSegment(item.Name(), t.config.ExcludedPaths...) {
			continue
		}

		entry, include, err := makeFileEntry(relativePath, item)
		if err != nil {
			return models.Directory{}, fmt.Errorf("read entry %q: %w", item.Name(), err)
		}
		if include {
			entries = append(entries, entry)
		}
	}

	sort.Slice(entries, func(i int, j int) bool {
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind < entries[j].Kind
		}
		return entries[i].Path < entries[j].Path
	})

	return models.Directory{
		Path:    filepath.ToSlash(relativePath),
		Entries: entries,
	}, nil
}

func makeFileEntry(
	directory string,
	entry fs.DirEntry,
) (models.FileEntry, bool, error) {

	result := models.FileEntry{
		Path: filepath.ToSlash(filepath.Join(directory, entry.Name())),
	}

	switch {
	case entry.Type()&fs.ModeSymlink != 0:
		result.Kind = models.FileKindSymlink
		return result, true, nil

	case entry.IsDir():
		result.Kind = models.FileKindDirectory
		return result, true, nil
	}

	info, err := entry.Info()
	if err != nil {
		return models.FileEntry{}, false, err
	}
	if !info.Mode().IsRegular() {
		return models.FileEntry{}, false, nil
	}

	result.Kind = models.FileKindFile
	result.Size = info.Size()
	return result, true, nil
}

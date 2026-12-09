package read

import (
	"context"
	"fmt"
	"poc/internal/domain/models"
	"unicode/utf8"
)

func (t Tool) Execute(
	ctx context.Context,
	absolutePath string,
	relativePath string,
) (models.TextFile, error) {

	if err := ctx.Err(); err != nil {
		return models.TextFile{}, err
	}

	fileManager := t.container.MakeFileManager()
	info, err := fileManager.Info(absolutePath)
	if err != nil {
		return models.TextFile{}, fmt.Errorf("get file info: %w", err)
	}
	if !info.Mode().IsRegular() {
		return models.TextFile{}, fmt.Errorf("path is not a regular file")
	}
	if info.Size() > int64(t.config.MaxFileSize) {
		return models.TextFile{}, fmt.Errorf(
			"file exceeds the %d byte text-file limit",
			t.config.MaxFileSize,
		)
	}

	content, err := fileManager.ReadFile(absolutePath)
	if err != nil {
		return models.TextFile{}, fmt.Errorf("read file: %w", err)
	}
	if len(content) > t.config.MaxFileSize {
		return models.TextFile{}, fmt.Errorf(
			"file exceeds the %d byte text-file limit",
			t.config.MaxFileSize,
		)
	}
	if !utf8.Valid(content) {
		return models.TextFile{}, fmt.Errorf("file is not valid UTF-8 text")
	}

	return models.TextFile{
		Path:    relativePath,
		Content: string(content),
	}, nil
}

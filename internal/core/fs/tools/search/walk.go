package search

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"poc/internal/domain/models"
)

func (t Tool) walkDirectory(
	ctx context.Context,
	directory string,
	relativeDirectory string,
	query string,
	maxResults int,
	result *models.SearchResult,
) error {

	if err := ctx.Err(); err != nil {
		return err
	}

	fileManager := t.container.MakeFileManager()
	entries, err := fileManager.ListDirectory(directory)
	if err != nil {
		return fmt.Errorf("list search directory: %w", err)
	}

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if fileManager.ContainsAnyPathSegment(
			entry.Name(),
			t.config.ExcludedPaths...,
		) || entry.Type()&fs.ModeSymlink != 0 {
			continue
		}

		path := filepath.Join(directory, entry.Name())
		relativePath := filepath.Join(relativeDirectory, entry.Name())
		if entry.IsDir() {
			if err := t.walkDirectory(
				ctx,
				path,
				relativePath,
				query,
				maxResults,
				result,
			); err != nil {
				return err
			}
			continue
		}

		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("get search file info: %w", err)
		}
		if !info.Mode().IsRegular() {
			continue
		}

		if err := t.appendFileMatches(
			ctx,
			path,
			relativePath,
			query,
			maxResults,
			result,
		); err != nil {
			return err
		}
	}

	return nil
}

func (t Tool) appendFileMatches(
	ctx context.Context,
	path string,
	relativePath string,
	query string,
	maxResults int,
	result *models.SearchResult,
) error {

	fileManager := t.container.MakeFileManager()
	info, err := fileManager.Info(path)
	if err != nil {
		return fmt.Errorf("get search file info: %w", err)
	}
	if info.Size() > int64(t.config.MaxFileSize) {
		return nil
	}

	content, err := fileManager.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read search file: %w", err)
	}
	if len(content) > t.config.MaxFileSize || !utf8.Valid(content) {
		return nil
	}

	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(make([]byte, 64*1024), t.config.MaxFileSize)
	lineNumber := 0
	for scanner.Scan() {
		if err := ctx.Err(); err != nil {
			return err
		}

		lineNumber++
		line := scanner.Text()
		column := strings.Index(line, query)
		if column < 0 {
			continue
		}

		if len(result.Matches) >= maxResults {
			result.Truncated = true
			return errLimitReached
		}

		result.Matches = append(result.Matches, models.SearchMatch{
			Path:    filepath.ToSlash(relativePath),
			Line:    lineNumber,
			Column:  utf8.RuneCountInString(line[:column]) + 1,
			Preview: strings.TrimSpace(line),
		})
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scan search file: %w", err)
	}

	return nil
}

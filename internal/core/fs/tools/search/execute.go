package search

import (
	"context"
	"errors"
	"fmt"
	"poc/internal/domain/models"
)

func (t Tool) Execute(
	ctx context.Context,
	absolutePath string,
	relativePath string,
	query string,
	maxResults int,
) (models.SearchResult, error) {

	if err := ctx.Err(); err != nil {
		return models.SearchResult{}, err
	}
	if query == "" {
		return models.SearchResult{}, fmt.Errorf("search query is empty")
	}
	if maxResults <= 0 {
		maxResults = t.config.DefaultSearchResults
	}
	if maxResults > t.config.MaximumSearchResults {
		maxResults = t.config.MaximumSearchResults
	}

	result := models.SearchResult{
		Matches: make([]models.SearchMatch, 0),
	}
	info, err := t.container.MakeFileManager().Info(absolutePath)
	if err != nil {
		return models.SearchResult{}, fmt.Errorf("get search path info: %w", err)
	}

	if !info.IsDir() {
		if !info.Mode().IsRegular() {
			return models.SearchResult{}, fmt.Errorf("search path is not a regular file")
		}
		if err := t.appendFileMatches(
			ctx,
			absolutePath,
			relativePath,
			query,
			maxResults,
			&result,
		); err != nil && !errors.Is(err, errLimitReached) {
			return models.SearchResult{}, err
		}
		return result, nil
	}

	err = t.walkDirectory(
		ctx,
		absolutePath,
		relativePath,
		query,
		maxResults,
		&result,
	)
	if err != nil && !errors.Is(err, errLimitReached) {
		return models.SearchResult{}, err
	}

	return result, nil
}

package search

import (
	"errors"

	"poc/internal/core/fs"
)

var errLimitReached = errors.New("search result limit reached")

type Container interface {
	MakeFileManager() *fs.Manager
}

type Config struct {
	ExcludedPaths        []string
	MaxFileSize          int
	DefaultSearchResults int
	MaximumSearchResults int
}

type Tool struct {
	container Container
	config    Config
}

func New(container Container, config Config) Tool {
	return Tool{
		container: container,
		config:    config,
	}
}

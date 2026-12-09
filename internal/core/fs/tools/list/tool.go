package list

import (
	"poc/internal/core/fs"
)

type Container interface {
	MakeFileManager() *fs.Manager
}

type Config struct {
	ExcludedPaths []string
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

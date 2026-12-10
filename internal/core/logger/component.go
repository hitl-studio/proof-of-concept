package logger

import (
	"context"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sync"
)

type Config struct {
	Path        string
	Permissions fs.FileMode
}

type Component struct {
	file      *os.File
	logger    *slog.Logger
	closeOnce sync.Once
	closeErr  error
}

func New(ctx context.Context, config Config) (*Component, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if config.Path == "" {
		return nil, fmt.Errorf("logger path is empty")
	}

	file, err := os.OpenFile(
		config.Path,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		config.Permissions,
	)
	if err != nil {
		return nil, fmt.Errorf("open logger file %q: %w", config.Path, err)
	}

	component := &Component{
		file:   file,
		logger: slog.New(slog.NewTextHandler(file, nil)),
	}

	go component.closeOnContext(ctx)

	return component, nil
}

func (c *Component) WithComponent(name string) *slog.Logger {
	return c.logger.With("component", name)
}

func (c *Component) closeOnContext(ctx context.Context) {
	<-ctx.Done()

	c.closeOnce.Do(func() {
		c.closeErr = c.file.Close()
	})
}

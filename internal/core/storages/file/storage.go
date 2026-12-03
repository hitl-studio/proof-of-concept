package file

import (
	io "io/fs"
	"poc/internal/core/fs"
)

type Container interface {
	MakeFileManager() *fs.Manager
}

type Storage struct {
	Container   Container
	Permissions io.FileMode
	Path        string
}

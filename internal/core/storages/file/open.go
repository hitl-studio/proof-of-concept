package file

import (
	"errors"
	"fmt"
	"io/fs"
)

func Open(
	Container Container,
	Path string,
	Permissions fs.FileMode,
) (*Storage, error) {

	manager := Container.MakeFileManager()
	info, err := manager.Info(Path)

	switch {
	case err == nil && info.IsDir():
		return nil, fmt.Errorf("open file storage %q: path is a directory", Path)

	case err == nil:
		break

	case errors.Is(err, fs.ErrNotExist):
		if err := manager.WriteFile(Path, nil, Permissions); err != nil {
			return nil, fmt.Errorf("create file storage %q: %w", Path, err)
		}

	default:
		return nil, fmt.Errorf("inspect file storage %q: %w", Path, err)
	}

	return &Storage{
		Container:   Container,
		Permissions: Permissions,
		Path:        Path,
	}, nil
}

package file

import (
	"fmt"
)

func (s *Storage) Read() ([]byte, error) {
	content, err := s.Container.MakeFileManager().ReadFile(s.Path)
	if err != nil {
		return nil, fmt.Errorf("read file %q: %w", s.Path, err)
	}

	return content, nil
}

func (s *Storage) Write(content []byte) error {
	manager := s.Container.MakeFileManager()

	if err := manager.WriteFile(s.Path, content, s.Permissions); err != nil {
		return fmt.Errorf("write file %q: %w", s.Path, err)
	}

	return nil
}

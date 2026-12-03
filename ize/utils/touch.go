package utils

import (
	"fmt"
	"os"
	"path/filepath"
)

// TouchFile creates an empty file at path, creating parent folders as
// needed. An existing file is left unchanged.
func TouchFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create folder %s: %w", filepath.Dir(path), err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("create file %s: %w", path, err)
	}
	return f.Close()
}

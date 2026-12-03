package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// TemplateDirName is the folder in the user's home directory that holds
// templates.
const TemplateDirName = "ize_templates"

// TemplateDir returns the absolute path of the user's template folder.
func TemplateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, TemplateDirName), nil
}

// GetTemplateFilePath returns the path of the named template and an error if
// it does not exist.
func GetTemplateFilePath(name string) (string, error) {
	dir, err := TemplateDir()
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name+".json")
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("template %q not found at %s (run `ize init` to create the template folder)", name, path)
		}
		return "", fmt.Errorf("check template %q: %w", name, err)
	}
	return path, nil
}

// LoadTemplate reads and decodes the named template.
func LoadTemplate(name string) (any, error) {
	path, err := GetTemplateFilePath(name)
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read template %s: %w", path, err)
	}
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("parse template %s: %w", path, err)
	}
	return data, nil
}

package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CreateFromTemplate creates the folders and files described by template
// under root.
//
// A template is a JSON object whose keys are folder paths and whose values
// are arrays of child names. A child whose name contains a "." is created as
// an empty file (existing files are left untouched); any other child is
// created as a folder. Every "{{key}}" placeholder in a key or child name is
// replaced with vars[key].
func CreateFromTemplate(template any, vars map[string]string, root string) error {
	entries, ok := template.(map[string]any)
	if !ok {
		return errors.New("invalid template: top level must be a JSON object")
	}

	// Sorted so parents are created before children and output is stable.
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, key := range keys {
		dir := filepath.Join(root, ReplacePlaceholders(key, vars))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create folder %s: %w", dir, err)
		}

		children, ok := entries[key].([]any)
		if !ok {
			return fmt.Errorf("invalid template: value of %q must be an array of names", key)
		}

		for _, c := range children {
			name, ok := c.(string)
			if !ok {
				return fmt.Errorf("invalid template: %q contains a non-string entry %v", key, c)
			}
			name = ReplacePlaceholders(name, vars)
			path := filepath.Join(dir, name)

			if IsFileName(name) {
				if err := TouchFile(path); err != nil {
					return err
				}
			} else if err := os.MkdirAll(path, 0o755); err != nil {
				return fmt.Errorf("create folder %s: %w", path, err)
			}
		}
	}
	return nil
}

// IsFileName reports whether the last element of name looks like a file
// (contains a "."). Dots in parent folders are ignored.
func IsFileName(name string) bool {
	return strings.Contains(filepath.Base(name), ".")
}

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

// ReplacePlaceholders replaces every "{{key}}" in s with vars[key].
func ReplacePlaceholders(s string, vars map[string]string) string {
	for key, val := range vars {
		s = strings.ReplaceAll(s, "{{"+key+"}}", val)
	}
	return s
}

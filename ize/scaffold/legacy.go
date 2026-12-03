package scaffold

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// legacyActions turns a JSON template into actions. The template is an
// object whose keys are folder paths and whose values are arrays of child
// names; children containing a "." are empty files, others are folders.
// "{{key}}" placeholders are replaced with vars[key].
func legacyActions(data []byte, vars map[string]string) ([]Action, error) {
	var tmpl any
	if err := json.Unmarshal(data, &tmpl); err != nil {
		return nil, fmt.Errorf("parse JSON template: %w", err)
	}
	entries, ok := tmpl.(map[string]any)
	if !ok {
		return nil, errors.New("invalid template: top level must be a JSON object")
	}

	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var actions []Action
	add := func(p string, dir bool) error {
		p = filepath.Clean(filepath.FromSlash(p))
		if !filepath.IsLocal(p) {
			return fmt.Errorf("invalid template: %q is outside the destination folder", p)
		}
		a := Action{Path: p, Dir: dir}
		if !dir {
			a.Touch, a.Mode = true, 0o644
		}
		actions = append(actions, a)
		return nil
	}

	for _, key := range keys {
		dir := replacePlaceholders(key, vars)
		if err := add(dir, true); err != nil {
			return nil, err
		}
		children, ok := entries[key].([]any)
		if !ok {
			return nil, fmt.Errorf("invalid template: value of %q must be an array of names", key)
		}
		for _, c := range children {
			name, ok := c.(string)
			if !ok {
				return nil, fmt.Errorf("invalid template: %q contains a non-string entry %v", key, c)
			}
			name = replacePlaceholders(name, vars)
			if err := add(path.Join(dir, name), !isFileName(name)); err != nil {
				return nil, err
			}
		}
	}
	return actions, nil
}

func isFileName(name string) bool {
	return strings.Contains(path.Base(name), ".")
}

func replacePlaceholders(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

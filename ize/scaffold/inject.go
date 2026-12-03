package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// applyInjections renders the manifest's injections and folds them into
// actions. Text is inserted into the file on disk when it exists, so a
// file the template also generates (an index or barrel file) is only
// created when missing; otherwise into the file generated in this run.
// Files changed on disk are marked Insert, which Plan never treats as a
// conflict.
func applyInjections(m *Manifest, values map[string]any, actions []Action, dest string) ([]Action, error) {
	byPath := map[string]int{}
	for i, a := range actions {
		if !a.Dir {
			byPath[a.Path] = i
		}
	}
	current := map[string]string{} // content after earlier injections

	for n, in := range m.Inject {
		label := fmt.Sprintf("inject %d", n+1)
		if in.When != "" {
			w, err := renderString(label+" when", in.When, values)
			if err != nil {
				return nil, err
			}
			if !truthy(w) {
				continue
			}
		}
		p, err := renderString(label+" path", in.Path, values)
		if err != nil {
			return nil, err
		}
		rel := filepath.Clean(filepath.FromSlash(p))
		if !filepath.IsLocal(rel) {
			return nil, fmt.Errorf("%s: %q is outside the destination folder", label, p)
		}
		text, err := renderString(label+" content", in.Content, values)
		if err != nil {
			return nil, err
		}
		skipIf := ""
		if in.SkipIf != "" {
			if skipIf, err = renderString(label+" skip_if", in.SkipIf, values); err != nil {
				return nil, err
			}
		}

		idx, generated := byPath[rel]
		base, seen := current[rel]
		onDisk := false
		if !seen {
			data, err := os.ReadFile(filepath.Join(dest, rel))
			switch {
			case err == nil:
				base, onDisk = string(data), true
			case !errors.Is(err, fs.ErrNotExist):
				return nil, fmt.Errorf("%s: %w", label, err)
			case generated:
				base = string(actions[idx].Content)
			default:
				return nil, fmt.Errorf("%s: %s does not exist in %s", label, rel, dest)
			}
		}

		updated, err := insertText(base, in, text, skipIf)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", label, rel, err)
		}
		current[rel] = updated

		switch {
		case generated:
			actions[idx].Content = []byte(updated)
			if onDisk {
				actions[idx].Insert = true
			}
		default:
			actions = append(actions, Action{Path: rel, Content: []byte(updated), Insert: true})
			byPath[rel] = len(actions) - 1
		}
	}
	return actions, nil
}

// insertText inserts text into content as in describes. It returns content
// unchanged when it already contains skipIf (or, if skipIf is empty, the
// inserted text).
func insertText(content string, in Inject, text, skipIf string) (string, error) {
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}

	if in.At != "" {
		if skip(content, text, skipIf) {
			return content, nil
		}
		if in.At == "start" {
			return text + content, nil
		}
		if content != "" && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		return content + text, nil
	}

	marker := in.After
	if marker == "" {
		marker = in.Before
	}
	lines := strings.SplitAfter(content, "\n")
	at := -1
	for i, l := range lines {
		if strings.Contains(l, marker) {
			at = i
			break
		}
	}
	if at < 0 {
		return "", fmt.Errorf("marker %q not found", marker)
	}

	line := lines[at]
	indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
	var b strings.Builder
	for _, l := range strings.SplitAfter(text, "\n") {
		if strings.TrimSpace(l) != "" {
			b.WriteString(indent)
		}
		b.WriteString(l)
	}
	text = b.String()
	if skip(content, text, skipIf) {
		return content, nil
	}

	if in.After != "" {
		if !strings.HasSuffix(line, "\n") {
			lines[at] += "\n"
		}
		at++
	}
	return strings.Join(lines[:at], "") + text + strings.Join(lines[at:], ""), nil
}

func skip(content, text, skipIf string) bool {
	if skipIf == "" {
		skipIf = strings.TrimSpace(text)
	}
	return skipIf != "" && strings.Contains(content, skipIf)
}

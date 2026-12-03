package scaffold

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// TemplateSuffix marks files whose contents are rendered.
const TemplateSuffix = ".tmpl"

// Action is one folder or file to create, relative to the destination.
type Action struct {
	Path    string
	Dir     bool
	Content []byte
	Mode    fs.FileMode
	// Touch keeps an existing file as it is (legacy templates create
	// empty files and never overwrite).
	Touch bool
	// Insert marks an existing file changed by an injection: it is
	// written whatever the policy, since the change is intended.
	Insert bool
}

func renderDir(root string, m *Manifest, values map[string]any) ([]Action, error) {
	var actions []Action
	files := map[string]string{}

	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)

		skip := func() error {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if ((rel == ManifestFile || rel == OriginFile) && !d.IsDir()) || (d.IsDir() && d.Name() == ".git") || excluded(m.Exclude, rel) {
			return skip()
		}

		target, empty, err := renderPath(rel, values, !d.IsDir())
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if empty {
			return skip()
		}

		if d.IsDir() {
			actions = append(actions, Action{Path: target, Dir: true})
			return nil
		}
		if !d.Type().IsRegular() {
			return nil // symlinks and other special files are not copied
		}
		if prev, ok := files[target]; ok {
			return fmt.Errorf("%s and %s both render to %s", prev, rel, target)
		}
		files[target] = rel

		info, err := d.Info()
		if err != nil {
			return err
		}
		content, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(d.Name(), TemplateSuffix) {
			s, err := renderString(rel, string(content), values)
			if err != nil {
				return err
			}
			content = []byte(s)
		}
		actions = append(actions, Action{Path: target, Content: content, Mode: info.Mode().Perm()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return actions, nil
}

// renderPath renders each segment of a slash-separated template path. empty
// is true when a segment renders to "", meaning the path is skipped.
func renderPath(rel string, values map[string]any, isFile bool) (target string, empty bool, err error) {
	segs := strings.Split(rel, "/")
	out := make([]string, 0, len(segs))
	for i, s := range segs {
		if isFile && i == len(segs)-1 {
			s = strings.TrimSuffix(s, TemplateSuffix)
		}
		if strings.Contains(s, "{{") {
			if s, err = renderString(rel, s, values); err != nil {
				return "", false, err
			}
		}
		if strings.TrimSpace(s) == "" {
			return "", true, nil
		}
		out = append(out, s)
	}
	target = filepath.Clean(filepath.FromSlash(strings.Join(out, "/")))
	if !filepath.IsLocal(target) {
		return "", false, fmt.Errorf("renders to %q, which is outside the destination folder", target)
	}
	return target, false, nil
}

func excluded(patterns []string, rel string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, rel); ok {
			return true
		}
	}
	return false
}

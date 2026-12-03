package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Template sources, in lookup order.
const (
	SourcePath    = "path"
	SourceProject = "project"
	SourceUser    = "user"
	SourceLegacy  = "legacy"
)

// Template is a template found on disk.
type Template struct {
	Name        string
	Source      string
	Path        string
	Legacy      bool
	Description string
	Manifest    *Manifest
	// Origin is where the template was installed from, if known.
	Origin string
	// Shadowed is set by List when a source searched earlier has a
	// template with the same name.
	Shadowed bool
}

// Source is a folder that holds templates.
type Source struct {
	Name string
	Dir  string
}

// UserTemplateDir returns the user's template folder:
// $XDG_CONFIG_HOME/ize/templates or ~/.config/ize/templates (the user
// config folder on Windows).
func UserTemplateDir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "ize", "templates"), nil
	}
	if runtime.GOOS == "windows" {
		d, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(d, "ize", "templates"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	return filepath.Join(home, ".config", "ize", "templates"), nil
}

// ProjectTemplateDir returns the nearest .ize/templates folder in cwd or
// one of its parents, or "" if there is none.
func ProjectTemplateDir(cwd string) string {
	dir := cwd
	for {
		p := filepath.Join(dir, ".ize", "templates")
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Sources returns the template folders searched from cwd, in order:
// the project's .ize/templates, the user folder, then ~/ize_templates.
func Sources(cwd string) []Source {
	var out []Source
	if d := ProjectTemplateDir(cwd); d != "" {
		out = append(out, Source{SourceProject, d})
	}
	if d, err := UserTemplateDir(); err == nil {
		out = append(out, Source{SourceUser, d})
	}
	if home, err := os.UserHomeDir(); err == nil {
		out = append(out, Source{SourceLegacy, filepath.Join(home, "ize_templates")})
	}
	return out
}

func isPathLike(name string) bool {
	return filepath.IsAbs(name) || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`)
}

// Find looks a template up: a git reference (see ParseRemote) is fetched,
// a name containing a path separator or starting with "." is a path, and
// anything else is searched for in Sources.
func Find(name, cwd string) (*Template, error) {
	if IsRemote(name) {
		return findRemote(name)
	}
	if isPathLike(name) {
		p := name
		if !filepath.IsAbs(p) {
			p = filepath.Join(cwd, p)
		}
		return templateAt(p, SourcePath)
	}

	srcs := Sources(cwd)
	searched := make([]string, 0, len(srcs))
	for _, s := range srcs {
		searched = append(searched, s.Dir)
		for _, candidate := range []string{name, name + ".json"} {
			t, err := templateAt(filepath.Join(s.Dir, candidate), s.Name)
			if err == nil {
				return t, nil
			}
			if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}
	return nil, fmt.Errorf("template %q not found in:\n  %s\nrun `ize list` to see your templates or `ize init` to install the starters",
		name, strings.Join(searched, "\n  "))
}

func templateAt(p, source string) (*Template, error) {
	info, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	t := &Template{Name: strings.TrimSuffix(filepath.Base(p), ".json"), Source: source, Path: p}
	switch {
	case info.IsDir():
		m, err := LoadManifest(p)
		if err != nil {
			return nil, err
		}
		t.Manifest, t.Description = m, m.Description
		if o, err := os.ReadFile(filepath.Join(p, OriginFile)); err == nil {
			t.Origin = strings.TrimSpace(string(o))
		}
	case filepath.Ext(p) == ".json":
		t.Legacy, t.Description = true, "JSON template"
	default:
		return nil, fmt.Errorf("%s is not a template folder or .json template", p)
	}
	return t, nil
}

// List returns every template in the sources searched from cwd. A
// template that cannot be loaded is listed with the error as description.
func List(cwd string) ([]Template, error) {
	var out []Template
	seen := map[string]bool{}
	for _, s := range Sources(cwd) {
		entries, err := os.ReadDir(s.Dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", s.Dir, err)
		}
		for _, e := range entries {
			name := e.Name()
			if strings.HasPrefix(name, ".") || (!e.IsDir() && filepath.Ext(name) != ".json") {
				continue
			}
			p := filepath.Join(s.Dir, name)
			t, err := templateAt(p, s.Name)
			if err != nil {
				t = &Template{Name: strings.TrimSuffix(name, ".json"), Source: s.Name, Path: p, Description: "invalid: " + err.Error()}
			}
			t.Shadowed = seen[t.Name]
			seen[t.Name] = true
			out = append(out, *t)
		}
	}
	return out, nil
}

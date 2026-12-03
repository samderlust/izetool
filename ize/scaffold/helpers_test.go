package scaffold

import (
	"os"
	"path/filepath"
	"testing"
)

// writeTree creates files under root; keys are slash paths, a trailing "/"
// makes a folder.
func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if rel[len(rel)-1] == '/' {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// isolate points HOME and XDG_CONFIG_HOME at temp folders.
func isolate(t *testing.T) (home string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	return home
}

type fakePrompter struct {
	answers []string
	asked   []string
	warned  int
}

func (f *fakePrompter) Ask(v Variable, def string) (string, error) {
	f.asked = append(f.asked, v.Name+"="+def)
	if len(f.answers) == 0 {
		return def, nil
	}
	a := f.answers[0]
	f.answers = f.answers[1:]
	if a == "" {
		return def, nil // like LinePrompter: enter keeps the default
	}
	return a, nil
}

func (f *fakePrompter) Warn(error) { f.warned++ }

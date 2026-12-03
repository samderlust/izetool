package scaffold

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func paths(actions []Action) []string {
	var out []string
	for _, a := range actions {
		p := filepath.ToSlash(a.Path)
		if a.Dir {
			p += "/"
		}
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func TestRenderDir(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"ize.yaml":               "exclude: [README.md, docs]",
		"README.md":              "excluded",
		"docs/x.md":              "excluded",
		".git/HEAD":              "skipped",
		"{{.name}}/main.go.tmpl": "package {{ .name | snake }}\n",
		"{{.name}}/ci.yml":       "run: ${{ github.sha }}\n",
		"{{.name}}/{{if .tests}}test{{end}}/a_test.go": "x",
		"{{.name}}/{{if .docs}}doc.md{{end}}.tmpl":     "{{ .name }}",
		"{{.pkg}}/App.java":                            "class App {}",
	})
	m, err := LoadManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]any{"name": "myApp", "tests": true, "docs": false, "pkg": "com/example"}

	actions, err := renderDir(root, m, values)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(paths(actions), " ")
	want := "com/ com/example/App.java myApp/ myApp/ci.yml myApp/main.go myApp/test/ myApp/test/a_test.go"
	// "com/" is not a separate action: the segment renders to com/example.
	want = strings.Replace(want, "com/ ", "com/example/ ", 1)
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	for _, a := range actions {
		switch filepath.ToSlash(a.Path) {
		case "myApp/main.go":
			if string(a.Content) != "package my_app\n" {
				t.Errorf(".tmpl not rendered: %q", a.Content)
			}
		case "myApp/ci.yml":
			if string(a.Content) != "run: ${{ github.sha }}\n" {
				t.Errorf("plain file changed: %q", a.Content)
			}
		}
	}
}

func TestRenderDirErrors(t *testing.T) {
	for name, tc := range map[string]struct {
		files  map[string]string
		values map[string]any
		want   string
	}{
		"missing variable": {map[string]string{"{{.nope}}/a": ""}, map[string]any{}, "nope"},
		"escape":           {map[string]string{"{{.p}}/a": ""}, map[string]any{"p": "../x"}, "outside the destination"},
		"bad content":      {map[string]string{"a.tmpl": "{{ .x "}, map[string]any{}, "parse"},
		"collision":        {map[string]string{"a.txt": "", "a.txt.tmpl": ""}, map[string]any{}, "both render to"},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeTree(t, root, tc.files)
			_, err := renderDir(root, &Manifest{}, tc.values)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

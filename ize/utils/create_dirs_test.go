package utils

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func decode(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func assertFile(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected file %s: %v", path, err)
	}
	if info.IsDir() {
		t.Fatalf("expected %s to be a file, got a folder", path)
	}
}

func assertDir(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("expected folder %s: %v", path, err)
	}
	if !info.IsDir() {
		t.Fatalf("expected %s to be a folder, got a file", path)
	}
}

func TestCreateFromTemplate(t *testing.T) {
	// A dot in the root folder must not turn folders into files.
	root := filepath.Join(t.TempDir(), "my.projects")
	tmpl := decode(t, `{
		"{{s1}}": ["{{s1}}_screen.dart", "widgets"],
		"{{s1}}/widgets": ["{{s2}}.dart", ".gitkeep"]
	}`)

	err := CreateFromTemplate(tmpl, map[string]string{"s1": "profile", "s2": "avatar"}, root)
	if err != nil {
		t.Fatal(err)
	}

	assertDir(t, filepath.Join(root, "profile"))
	assertDir(t, filepath.Join(root, "profile", "widgets"))
	assertFile(t, filepath.Join(root, "profile", "profile_screen.dart"))
	assertFile(t, filepath.Join(root, "profile", "widgets", "avatar.dart"))
	assertFile(t, filepath.Join(root, "profile", "widgets", ".gitkeep"))
}

func TestCreateFromTemplateKeepsExistingFiles(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a", "main.dart")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := CreateFromTemplate(decode(t, `{"a": ["main.dart"]}`), nil, root); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "keep me" {
		t.Fatalf("existing file was changed: %q", got)
	}
}

func TestCreateFromTemplateInvalid(t *testing.T) {
	for name, tc := range map[string]struct{ tmpl, want string }{
		"not an object":   {`["a"]`, "top level must be a JSON object"},
		"value not array": {`{"a": "b"}`, `value of "a" must be an array`},
		"non-string item": {`{"a": [1]}`, "non-string entry"},
	} {
		t.Run(name, func(t *testing.T) {
			err := CreateFromTemplate(decode(t, tc.tmpl), nil, t.TempDir())
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want it to contain %q", err, tc.want)
			}
		})
	}
}

func TestIsFileName(t *testing.T) {
	for name, want := range map[string]bool{
		"main.dart":       true,
		".gitignore":      true,
		"widgets":         false,
		"my.dir/widgets":  false,
		"my.dir/a.dart":   true,
		"lib/core/consts": false,
	} {
		if got := IsFileName(name); got != want {
			t.Errorf("IsFileName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestReplacePlaceholders(t *testing.T) {
	got := ReplacePlaceholders("{{s1}}/{{s2}}_{{s1}}.{{s3}}", map[string]string{"s1": "a", "s2": "b"})
	if want := "a/b_a.{{s3}}"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestLoadTemplate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	if _, err := LoadTemplate("missing"); err == nil || !strings.Contains(err.Error(), "ize init") {
		t.Fatalf("want not-found error pointing at ize init, got %v", err)
	}

	dir := filepath.Join(home, TemplateDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTemplate("bad"); err == nil || !strings.Contains(err.Error(), "parse template") {
		t.Fatalf("want parse error, got %v", err)
	}

	if err := os.WriteFile(filepath.Join(dir, "ok.json"), []byte(`{"a": []}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTemplate("ok"); err != nil {
		t.Fatal(err)
	}
}

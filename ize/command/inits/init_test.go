package inits

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samderlust/izetool/ize/scaffold"
)

func TestInstallTemplates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "templates")
	if err := InstallTemplates(dir, false); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"example.json", "make_example.json", "hello/ize.yaml", "hello/{{.name}}/README.md.tmpl", "hello/{{.name}}/.editorconfig"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			t.Error(err)
		}
	}

	custom := filepath.Join(dir, "example.json")
	if err := os.WriteFile(custom, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := InstallTemplates(dir, false); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(custom); string(got) != "{}" {
		t.Fatal("init without --force overwrote a user template")
	}
	if err := InstallTemplates(dir, true); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(custom); string(got) == "{}" {
		t.Fatal("init --force did not overwrite the template")
	}
}

// The hello starter must render: it is the first thing new users try.
func TestHelloStarterRenders(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir, err := scaffold.UserTemplateDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := InstallTemplates(dir, false); err != nil {
		t.Fatal(err)
	}

	dest := t.TempDir()
	err = scaffold.Run(scaffold.Options{
		Template: "hello",
		Vars:     map[string]string{"name": "my-app", "author": "Sam", "with_tests": "yes"},
		Cwd:      dest,
		Out:      io.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile(filepath.Join(dest, "my-app", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# MyApp", "By Sam.", "Licensed under MIT", "`my_app`"} {
		if !strings.Contains(string(readme), want) {
			t.Errorf("README missing %q:\n%s", want, readme)
		}
	}
	for _, rel := range []string{"LICENSE", ".editorconfig", "tests/.gitkeep"} {
		if _, err := os.Stat(filepath.Join(dest, "my-app", rel)); err != nil {
			t.Error(err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "README.md")); !os.IsNotExist(err) {
		t.Error("excluded template README was generated")
	}
}

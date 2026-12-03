package update

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samderlust/izetool/ize/scaffold"
)

func TestUpdate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Chdir(t.TempDir())

	src := filepath.Join(t.TempDir(), "greet")
	write := func(content string) {
		t.Helper()
		if err := os.MkdirAll(src, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "hello.txt"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "ize.yaml"), []byte("description: greet\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("v1")
	dir, err := scaffold.UserTemplateDir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Install(src, dir, "", false, ""); err != nil {
		t.Fatal(err)
	}
	// A hand-written template has no origin and is left alone.
	if err := os.MkdirAll(filepath.Join(dir, "mine"), 0o755); err != nil {
		t.Fatal(err)
	}

	write("v2")
	run := func(args ...string) (string, error) {
		cmd := Update()
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "updated greet") {
		t.Errorf("output: %s", out)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "greet", "hello.txt")); string(got) != "v2" {
		t.Errorf("hello.txt = %q, want v2", got)
	}

	if _, err := run("mine"); err == nil || !strings.Contains(err.Error(), "no recorded origin") {
		t.Errorf("want origin error, got %v", err)
	}
	if _, err := run("missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("want not found error, got %v", err)
	}
}

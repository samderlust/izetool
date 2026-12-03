package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMatchGlob(t *testing.T) {
	for _, tc := range []struct {
		pattern, name string
		want          bool
	}{
		{"README.md", "README.md", true},
		{"*.md", "docs/a.md", false},
		{"docs/*.md", "docs/a.md", true},
		{"**/*.md", "a.md", true},
		{"**/*.md", "x/y/a.md", true},
		{"**/*.md", "x/y/a.go", false},
		{"src/**", "src", true},
		{"src/**", "src/a/b.go", true},
		{"src/**/test", "src/test", true},
		{"src/**/test", "src/a/b/test", true},
		{"src/**/test", "lib/a/test", false},
		{"**", "anything/at/all", true},
	} {
		if got := matchGlob(tc.pattern, tc.name); got != tc.want {
			t.Errorf("matchGlob(%q, %q) = %v, want %v", tc.pattern, tc.name, got, tc.want)
		}
	}
	if err := validGlob("a/[/**"); err == nil {
		t.Error("bad pattern accepted")
	}
	if err := validGlob("**/*.orig"); err != nil {
		t.Error(err)
	}
}

func TestExcludeDoubleStar(t *testing.T) {
	home := isolate(t)
	userTemplate(t, home, "ex", map[string]string{
		"ize.yaml":          "exclude: ['**/*.orig']",
		"keep.txt":          "k",
		"a.orig":            "x",
		"deep/down/b.orig":  "x",
		"deep/down/keep.go": "k",
	})
	dest := t.TempDir()
	if err := Run(Options{Template: "ex", Cwd: dest, Out: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"a.orig", "deep/down/b.orig"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s was not excluded", rel)
		}
	}
	readFile(t, filepath.Join(dest, "deep", "down", "keep.go"))
}

func TestHelpers(t *testing.T) {
	for tmpl, want := range map[string]string{
		`{{ "github.com/acme/tool" | base }}`:     "tool",
		`{{ "lib/screens" | trimPrefix "lib/" }}`: "screens",
		`{{ "app.ts" | trimSuffix ".ts" }}`:       "app",
		`{{ "a.b.c" | replace "." "/" }}`:         "a/b/c",
	} {
		got, err := renderString("t", tmpl, nil)
		if err != nil || got != want {
			t.Errorf("%s = %q, %v; want %q", tmpl, got, err, want)
		}
	}
}

func conflictSetup(t *testing.T) (dest string) {
	t.Helper()
	home := isolate(t)
	userTemplate(t, home, "c", map[string]string{"a.txt": "new", "b.txt": "new", "c.txt": "new", "same.txt": "same"})
	dest = t.TempDir()
	writeTree(t, dest, map[string]string{"a.txt": "old", "b.txt": "old", "c.txt": "old", "same.txt": "same"})
	return dest
}

func TestConflictPrompts(t *testing.T) {
	dest := conflictSetup(t)
	p := &fakePrompter{answers: []string{"skip", "overwrite-all"}}
	if err := Run(Options{Template: "c", Cwd: dest, Prompter: p, Out: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	if len(p.asked) != 2 {
		t.Errorf("asked %v, want two questions (the rest follow overwrite-all)", p.asked)
	}
	for f, want := range map[string]string{"a.txt": "old", "b.txt": "new", "c.txt": "new", "same.txt": "same"} {
		if got := readFile(t, filepath.Join(dest, f)); got != want {
			t.Errorf("%s = %q, want %q", f, got, want)
		}
	}
}

func TestConflictPromptAbort(t *testing.T) {
	dest := conflictSetup(t)
	p := &fakePrompter{answers: []string{"overwrite", "abort"}}
	err := Run(Options{Template: "c", Cwd: dest, Prompter: p, Out: &bytes.Buffer{}})
	if err == nil || !strings.Contains(err.Error(), "aborted") {
		t.Fatalf("want abort error, got %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "a.txt")); got != "old" {
		t.Error("abort wrote files")
	}
}

func TestConflictNotAskedOnDryRun(t *testing.T) {
	dest := conflictSetup(t)
	p := &fakePrompter{}
	_ = Run(Options{Template: "c", Cwd: dest, Prompter: p, DryRun: true, Out: &bytes.Buffer{}})
	if len(p.asked) != 0 {
		t.Errorf("dry run asked %v", p.asked)
	}
}

package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPlanStatuses(t *testing.T) {
	dest := t.TempDir()
	writeTree(t, dest, map[string]string{
		"same.txt":  "same",
		"diff.txt":  "old",
		"touch.txt": "keep",
		"dir/":      "",
		"file":      "x",
	})
	actions := []Action{
		{Path: "new.txt", Content: []byte("n")},
		{Path: "same.txt", Content: []byte("same")},
		{Path: "diff.txt", Content: []byte("new")},
		{Path: "touch.txt", Touch: true},
		{Path: "dir", Dir: true},
		{Path: "file", Dir: true},
		{Path: filepath.Join("file", "child.txt"), Content: []byte("c")},
	}
	want := map[Policy][]Status{
		PolicyFail:      {Create, Identical, Conflict, Identical, Identical, Conflict, Conflict},
		PolicyOverwrite: {Create, Identical, Overwrite, Identical, Identical, Conflict, Conflict},
		PolicySkip:      {Create, Identical, Skip, Identical, Identical, Conflict, Conflict},
	}
	for policy, statuses := range want {
		steps, err := Plan(actions, dest, policy)
		if err != nil {
			t.Fatal(err)
		}
		for i, s := range steps {
			if s.Status != statuses[i] {
				t.Errorf("policy %d, %s: got %s, want %s", policy, s.Path, s.Status, statuses[i])
			}
		}
	}
}

func TestApply(t *testing.T) {
	dest := t.TempDir()
	writeTree(t, dest, map[string]string{"diff.txt": "old"})
	steps, err := Plan([]Action{
		{Path: "a", Dir: true},
		{Path: filepath.Join("a", "run.sh"), Content: []byte("#!/bin/sh"), Mode: 0o755},
		{Path: "diff.txt", Content: []byte("new")},
	}, dest, PolicyOverwrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(steps, dest); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dest, "a", "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 {
		t.Errorf("executable bit lost: %v", info.Mode())
	}
	if got := readFile(t, filepath.Join(dest, "diff.txt")); got != "new" {
		t.Errorf("overwrite failed: %q", got)
	}
}

func userTemplate(t *testing.T, home, name string, files map[string]string) {
	t.Helper()
	writeTree(t, filepath.Join(home, ".config", "ize", "templates", name), files)
}

func TestRun(t *testing.T) {
	home := isolate(t)
	userTemplate(t, home, "greet", map[string]string{
		"ize.yaml":       "variables: [{name: who, required: true}]",
		"hello.txt.tmpl": "hi {{ .who }}",
	})
	dest := t.TempDir()
	var out bytes.Buffer
	opts := Options{Template: "greet", Vars: map[string]string{"who": "sam"}, Cwd: dest, Out: &out, DryRun: true}

	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "hello.txt")); !os.IsNotExist(err) {
		t.Fatal("dry run wrote a file")
	}
	if !strings.Contains(out.String(), "create    hello.txt") {
		t.Errorf("plan missing from output:\n%s", out.String())
	}

	opts.DryRun = false
	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "hello.txt")); got != "hi sam" {
		t.Fatalf("got %q", got)
	}

	opts.Vars = map[string]string{"who": "alex"}
	if err := Run(opts); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want conflict error, got %v", err)
	}
	if got := readFile(t, filepath.Join(dest, "hello.txt")); got != "hi sam" {
		t.Fatal("conflicting run changed the file")
	}

	opts.Policy = PolicyOverwrite
	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "hello.txt")); got != "hi alex" {
		t.Fatalf("got %q", got)
	}
}

func TestLinePrompter(t *testing.T) {
	var out bytes.Buffer
	p := NewLinePrompter(strings.NewReader("\nyes\n"), &out)
	v := Variable{Name: "a", Prompt: "Pick", Type: TypeChoice, Choices: []string{"x", "y"}}
	if got, err := p.Ask(v, "x"); err != nil || got != "x" {
		t.Fatalf("empty answer should give default, got %q %v", got, err)
	}
	if got, _ := p.Ask(v, "x"); got != "yes" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(out.String(), "Pick (x, y) [x]: ") {
		t.Errorf("prompt format: %q", out.String())
	}
	if _, err := p.Ask(v, "x"); err == nil {
		t.Fatal("want error at end of input")
	}
}

func TestLinePrompterBoolDefault(t *testing.T) {
	var out bytes.Buffer
	p := NewLinePrompter(strings.NewReader("\n"), &out)
	got, err := p.Ask(Variable{Name: "b", Prompt: "Tests?", Type: TypeBool}, "true")
	if err != nil || got != "y" {
		t.Fatalf("got %q %v", got, err)
	}
	if !strings.Contains(out.String(), "Tests? (y/n) [y]: ") {
		t.Errorf("prompt: %q", out.String())
	}
}

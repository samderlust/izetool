package scaffold

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseRemote(t *testing.T) {
	for in, want := range map[string]Remote{
		"gh:u/r":                         {URL: "https://github.com/u/r.git"},
		"gh:u/r.git":                     {URL: "https://github.com/u/r.git"},
		"gh:u/r/a/b@v1":                  {URL: "https://github.com/u/r.git", Subdir: "a/b", Ref: "v1"},
		"gh:u/r@feature/x":               {URL: "https://github.com/u/r.git", Ref: "feature/x"},
		"gl:g/p/t":                       {URL: "https://gitlab.com/g/p.git", Subdir: "t"},
		"https://h.io/u/r.git":           {URL: "https://h.io/u/r.git"},
		"https://h.io/u/r.git//sub@main": {URL: "https://h.io/u/r.git", Subdir: "sub", Ref: "main"},
		"ssh://git@h.io/u/r.git@v2":      {URL: "ssh://git@h.io/u/r.git", Ref: "v2"},
		"git@github.com:u/r.git":         {URL: "git@github.com:u/r.git"},
		"git@github.com:u/r.git//t@v3":   {URL: "git@github.com:u/r.git", Subdir: "t", Ref: "v3"},
		"file:///tmp/r//pack/a":          {URL: "file:///tmp/r", Subdir: "pack/a"},
	} {
		got, err := ParseRemote(in)
		if err != nil {
			t.Errorf("%s: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("%s: got %+v, want %+v", in, got, want)
		}
	}
}

func TestParseRemoteErrors(t *testing.T) {
	for _, in := range []string{"gh:u", "gh:/r", "gh:u/r/../../x", "gh:u/r@-x", "hello", "./x"} {
		if _, err := ParseRemote(in); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

func TestRemoteNameAndString(t *testing.T) {
	for in, name := range map[string]string{
		"gh:u/repo":                 "repo",
		"gh:u/repo/a/comp@v1":       "comp",
		"git@host:team/tpl.git":     "tpl",
		"https://h.io/x/y.git//z@m": "z",
	} {
		r, err := ParseRemote(in)
		if err != nil {
			t.Fatal(err)
		}
		if r.Name() != name {
			t.Errorf("%s: name %q, want %q", in, r.Name(), name)
		}
		back, err := ParseRemote(r.String())
		if err != nil || back != r {
			t.Errorf("%s: round trip via %q gave %+v, %v", in, r.String(), back, err)
		}
	}
}

// gitRepo creates a git repository with files committed on main and
// returns its file:// URL and a function that commits more files.
func gitRepo(t *testing.T, files map[string]string) (url string, commit func(files map[string]string, tag string)) {
	url, commit, _ = gitRepoDir(t, files)
	return url, commit
}

// gitRepoDir is gitRepo that also returns the repository folder.
func gitRepoDir(t *testing.T, files map[string]string) (url string, commit func(files map[string]string, tag string), dir string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir = t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	commit = func(files map[string]string, tag string) {
		writeTree(t, dir, files)
		run("add", "-A")
		run("commit", "-q", "--allow-empty", "-m", "c")
		if tag != "" {
			run("tag", tag)
		}
	}
	commit(files, "")
	return fileURL(dir), commit, dir
}

// fileURL turns a local path into a file URL: file:///C:/x on Windows.
func fileURL(dir string) string {
	p := filepath.ToSlash(dir)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + p
}

func quiet(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := Log
	Log = &buf
	t.Cleanup(func() { Log = old })
	return &buf
}

func TestFetch(t *testing.T) {
	quiet(t)
	url, commit := gitRepo(t, map[string]string{"tpl/a.txt": "v1"})
	commit(nil, "v1")
	commit(map[string]string{"tpl/a.txt": "v2"}, "")
	cache := t.TempDir()

	dir, err := Fetch(Remote{URL: url, Subdir: "tpl"}, cache)
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "a.txt")); got != "v2" {
		t.Fatalf("default branch: got %q", got)
	}

	dir, err = Fetch(Remote{URL: url, Subdir: "tpl", Ref: "v1"}, cache)
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "a.txt")); got != "v1" {
		t.Fatalf("tag v1: got %q", got)
	}

	if _, err := Fetch(Remote{URL: url, Subdir: "nope"}, cache); err == nil {
		t.Fatal("want error for a missing subdir")
	}
}

func TestFetchUsesCacheWhenOffline(t *testing.T) {
	log := quiet(t)
	url, _, repo := gitRepoDir(t, map[string]string{"a.txt": "hi"})
	cache := t.TempDir()
	r := Remote{URL: url}
	if _, err := Fetch(r, cache); err != nil {
		t.Fatal(err)
	}

	// Make the repository unreachable.
	if err := os.RemoveAll(repo); err != nil {
		t.Fatal(err)
	}
	dir, err := Fetch(r, cache)
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dir, "a.txt")); got != "hi" {
		t.Fatalf("got %q", got)
	}
	if !strings.Contains(log.String(), "using the cached copy") {
		t.Errorf("no warning logged: %q", log.String())
	}
}

func TestFetchBadRefLeavesNoCache(t *testing.T) {
	quiet(t)
	url, _ := gitRepo(t, map[string]string{"a.txt": "hi"})
	cache := t.TempDir()
	if _, err := Fetch(Remote{URL: url, Ref: "no-such-ref"}, cache); err == nil {
		t.Fatal("want error")
	}
	entries, _ := os.ReadDir(cache)
	if len(entries) != 0 {
		t.Fatalf("failed fetch left %d cache entries", len(entries))
	}
}

func TestRunRemote(t *testing.T) {
	quiet(t)
	isolate(t)
	t.Setenv("IZE_CACHE_DIR", t.TempDir())
	url, _ := gitRepo(t, map[string]string{
		"templates/greet/ize.yaml":      "variables: [{name: who, required: true}]",
		"templates/greet/hi.txt.tmpl":   "hi {{ .who }}",
		"templates/greet/" + OriginFile: "should not be copied",
	})
	dest := t.TempDir()
	err := Run(Options{Template: url + "//templates/greet", Vars: map[string]string{"who": "sam"}, Cwd: dest, Out: io.Discard})
	if err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "hi.txt")); got != "hi sam" {
		t.Fatalf("got %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, OriginFile)); !os.IsNotExist(err) {
		t.Fatal("origin file was rendered")
	}
}

func TestInstall(t *testing.T) {
	quiet(t)
	t.Setenv("IZE_CACHE_DIR", t.TempDir())
	url, _ := gitRepo(t, map[string]string{
		"README.md":       "pack",
		"a/ize.yaml":      "description: A",
		"a/x.txt":         "a",
		"b/ize.yaml":      "description: B",
		"notes/plain.txt": "not a template",
		"single/ize.yaml": "description: S",
		"single/run.sh":   "#!/bin/sh",
	})
	dest := t.TempDir()

	got, err := Install(url, dest, "", false, "")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, i := range got {
		names = append(names, i.Name)
	}
	if strings.Join(names, ",") != "a,b,single" {
		t.Fatalf("pack installed %v", names)
	}
	if o := readFile(t, filepath.Join(dest, "a", OriginFile)); strings.TrimSpace(o) != url+"//a" {
		t.Errorf("origin of a: %q", o)
	}

	if _, err := Install(url+"//a", dest, "", false, ""); err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("want already-exists error, got %v", err)
	}

	if _, err := Install(url+"//single", dest, "renamed", false, ""); err != nil {
		t.Fatal(err)
	}
	tpl, err := templateAt(filepath.Join(dest, "renamed"), SourceUser)
	if err != nil || tpl.Description != "S" || tpl.Origin != url+"//single" {
		t.Fatalf("renamed template: %+v %v", tpl, err)
	}

	// Local folder, replacing an existing template with --force.
	local := t.TempDir()
	writeTree(t, local, map[string]string{"ize.yaml": "description: local", ".git/HEAD": "x"})
	if _, err := Install(local, dest, "a", true, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "a", "x.txt")); !os.IsNotExist(err) {
		t.Error("--force did not replace the old template")
	}
	if _, err := os.Stat(filepath.Join(dest, "a", ".git")); !os.IsNotExist(err) {
		t.Error(".git was copied")
	}

	if _, err := Install(local, dest, "../evil", true, ""); err == nil {
		t.Error("invalid name accepted")
	}
}

func TestAccessHint(t *testing.T) {
	if accessHint(errors.New("fatal: could not read Username for 'https://github.com': terminal prompts disabled")) == "" {
		t.Error("no hint for a missing or private repository")
	}
	if accessHint(errors.New("fatal: couldn't find remote ref nope")) != "" {
		t.Error("hint for an unrelated error")
	}
}

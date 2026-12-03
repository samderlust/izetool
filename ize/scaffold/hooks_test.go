package scaffold

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const hookManifest = `
variables:
  - name: name
    default: "it's here"
hooks:
  post:
    - run: echo {{ .name | quote }} > made.txt
      dir: sub
    - run: echo skipped > never.txt
      when: "false"
`

func hookFiles() map[string]string {
	return map[string]string{"ize.yaml": hookManifest, "sub/keep.txt": "x"}
}

func TestHooksLocalTemplateRuns(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hooks run through sh in this test")
	}
	home := isolate(t)
	userTemplate(t, home, "h", hookFiles())
	dest := t.TempDir()
	var out bytes.Buffer

	if err := Run(Options{Template: "h", Cwd: dest, Out: &out, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "sub", "made.txt")); !os.IsNotExist(err) {
		t.Fatal("dry run ran a hook")
	}
	if !strings.Contains(out.String(), "run       echo 'it'\\''s here' > made.txt  (in sub)") {
		t.Errorf("dry run does not list the command:\n%s", out.String())
	}

	if err := Run(Options{Template: "h", Cwd: dest, Out: &out}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "sub", "made.txt")); got != "it's here\n" {
		t.Fatalf("hook output: %q", got)
	}
	if _, err := os.Stat(filepath.Join(dest, "sub", "never.txt")); !os.IsNotExist(err) {
		t.Fatal("hook with when: false ran")
	}
}

func TestHooksSkipAndFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hooks run through sh in this test")
	}
	home := isolate(t)
	userTemplate(t, home, "h", hookFiles())
	userTemplate(t, home, "bad", map[string]string{"ize.yaml": "hooks: {post: [{run: exit 3}, {run: touch after.txt}]}"})
	dest := t.TempDir()
	var out bytes.Buffer

	if err := Run(Options{Template: "h", Cwd: dest, Out: &out, Hooks: HooksSkip}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "sub", "made.txt")); !os.IsNotExist(err) {
		t.Fatal("--no-hooks ran a hook")
	}

	err := Run(Options{Template: "bad", Cwd: dest, Out: &out})
	if err == nil || !strings.Contains(err.Error(), "already written") {
		t.Fatalf("want hook failure, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "after.txt")); !os.IsNotExist(err) {
		t.Fatal("commands after a failure still ran")
	}
}

func TestHooksFromGitNeedConfirmation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hooks run through sh in this test")
	}
	quiet(t)
	isolate(t)
	t.Setenv("IZE_CACHE_DIR", t.TempDir())
	url, _ := gitRepo(t, hookFiles())

	made := func(dest string) bool {
		_, err := os.Stat(filepath.Join(dest, "sub", "made.txt"))
		return err == nil
	}

	for name, tc := range map[string]struct {
		opts Options
		ran  bool
		say  string
	}{
		"no terminal":    {Options{}, false, "rerun with --run-hooks"},
		"run-hooks flag": {Options{Hooks: HooksRun}, true, ""},
		"user says no":   {Options{Prompter: &fakePrompter{answers: []string{"", "n"}}}, false, "commands not run"},
		"user says yes":  {Options{Prompter: &fakePrompter{answers: []string{"", "y"}}}, true, "wants to run"},
	} {
		t.Run(name, func(t *testing.T) {
			dest := t.TempDir()
			var out bytes.Buffer
			o := tc.opts
			o.Template, o.Cwd, o.Out = url, dest, &out
			if err := Run(o); err != nil {
				t.Fatal(err)
			}
			if made(dest) != tc.ran {
				t.Fatalf("hook ran = %v, want %v\n%s", made(dest), tc.ran, out.String())
			}
			if tc.say != "" && !strings.Contains(out.String(), tc.say) {
				t.Errorf("output missing %q:\n%s", tc.say, out.String())
			}
		})
	}

	// A template installed from git keeps its origin and still asks.
	userDir, err := UserTemplateDir()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Install(url, userDir, "fromgit", false, ""); err != nil {
		t.Fatal(err)
	}
	dest := t.TempDir()
	if err := Run(Options{Template: "fromgit", Cwd: dest, Out: &bytes.Buffer{}}); err != nil {
		t.Fatal(err)
	}
	if made(dest) {
		t.Fatal("installed git template ran hooks without confirmation")
	}
}

func TestShellQuoteAndTruthy(t *testing.T) {
	if got := shellQuote(`a'b c`); got != `'a'\''b c'` {
		t.Errorf("shellQuote: %s", got)
	}
	if truthy("  false\n") {
		t.Error("surrounding whitespace is not ignored")
	}
	for s, want := range map[string]bool{"": false, "false": false, "no": false, "0": false, "true": true, "yes": true, "x": true} {
		if truthy(s) != want {
			t.Errorf("truthy(%q) = %v", s, !want)
		}
	}
}

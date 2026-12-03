package scaffold

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestFindOrder(t *testing.T) {
	home := isolate(t)
	repo := t.TempDir()
	sub := filepath.Join(repo, "pkg", "deep")
	writeTree(t, repo, map[string]string{
		".ize/templates/shared/ize.yaml": "description: from project",
		"pkg/deep/":                      "",
	})
	userTemplate(t, home, "shared", map[string]string{"ize.yaml": "description: from user"})
	userTemplate(t, home, "mine", map[string]string{"a.txt": ""})
	writeTree(t, filepath.Join(home, "ize_templates"), map[string]string{"old.json": `{}`})

	for name, wantSource := range map[string]string{"shared": SourceProject, "mine": SourceUser, "old": SourceLegacy} {
		tpl, err := Find(name, sub)
		if err != nil {
			t.Fatal(err)
		}
		if tpl.Source != wantSource {
			t.Errorf("%s: source %s, want %s", name, tpl.Source, wantSource)
		}
	}

	if _, err := Find("missing", sub); err == nil || !strings.Contains(err.Error(), "ize list") {
		t.Fatalf("want not-found error, got %v", err)
	}

	tpl, err := Find("./"+filepath.Join(".ize", "templates", "shared"), repo)
	if err != nil || tpl.Source != SourcePath {
		t.Fatalf("path lookup: %v %+v", err, tpl)
	}
}

func TestList(t *testing.T) {
	home := isolate(t)
	repo := t.TempDir()
	writeTree(t, repo, map[string]string{".ize/templates/a/ize.yaml": "description: project a"})
	userTemplate(t, home, "a", map[string]string{"ize.yaml": "description: user a"})
	userTemplate(t, home, "broken", map[string]string{"ize.yaml": "nope: 1"})
	writeTree(t, filepath.Join(home, ".config", "ize", "templates"), map[string]string{"j.json": "{}", "notes.txt": ""})

	got, err := List(repo)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, tp := range got {
		lines = append(lines, tp.Name+":"+tp.Source+":"+strings.SplitN(tp.Description, ":", 2)[0])
		if tp.Name == "a" && tp.Source == SourceUser && !tp.Shadowed {
			t.Error("user template a should be shadowed by the project one")
		}
	}
	want := "a:project:project a,a:user:user a,broken:user:invalid,j:user:JSON template"
	if strings.Join(lines, ",") != want {
		t.Fatalf("got  %s\nwant %s", strings.Join(lines, ","), want)
	}
}

func TestUserTemplateDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x")
	if d, _ := UserTemplateDir(); d != filepath.Join("/x", "ize", "templates") {
		t.Fatalf("got %s", d)
	}
	if runtime.GOOS == "windows" {
		return // uses %AppData%, not ~/.config
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	if d, _ := UserTemplateDir(); d != filepath.Join(home, ".config", "ize", "templates") {
		t.Fatalf("got %s", d)
	}
}

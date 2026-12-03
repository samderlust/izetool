package flutter

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBuildDName(t *testing.T) {
	got, err := buildDName([]string{"Jane, Jr.", "", "Acme+Co", "Paris", "", "FR"})
	if err != nil {
		t.Fatal(err)
	}
	want := `CN=Jane\, Jr., O=Acme\+Co, L=Paris, C=FR`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if _, err := buildDName([]string{"", "x"}); err == nil {
		t.Fatal("want error when the name is empty")
	}
}

func TestPromptDName(t *testing.T) {
	in := bufio.NewReader(strings.NewReader("Jane\nDev\nAcme\nHanoi\nHN\nVN"))
	got, err := promptDName(in, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if want := "CN=Jane, OU=Dev, O=Acme, L=Hanoi, S=HN, C=VN"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestExpandHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	got, err := expandHome("~/keys/upload.jks")
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "keys", "upload.jks"); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	got, err = expandHome("upload.jks")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("relative path was not made absolute: %q", got)
	}
}

func TestWriteKeyProperties(t *testing.T) {
	dir := t.TempDir()
	if err := writeKeyProperties(dir, `pa\ss`, "/keys/upload.jks"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "key.properties")
	got, _ := os.ReadFile(path)
	want := "storePassword=pa\\\\ss\nkeyPassword=pa\\\\ss\nkeyAlias=upload\nstoreFile=/keys/upload.jks\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	info, _ := os.Stat(path)
	if perm := info.Mode().Perm(); runtime.GOOS != "windows" && perm != 0o600 {
		t.Fatalf("key.properties permissions = %o, want 600", perm)
	}
}

func TestEnsureGitignored(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".gitignore")
	if err := os.WriteFile(path, []byte("*.iml"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := ensureGitignored(dir, "key.properties"); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(path)
	if want := "*.iml\nkey.properties\n"; string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestFindAppGradle(t *testing.T) {
	android := filepath.Join(t.TempDir(), "android")
	if _, _, err := findAppGradle(android); err == nil {
		t.Fatal("want error outside a Flutter project")
	}
	if err := os.MkdirAll(filepath.Join(android, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(android, "app", "build.gradle.kts"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	_, kts, err := findAppGradle(android)
	if err != nil || !kts {
		t.Fatalf("want kts file found, got kts=%v err=%v", kts, err)
	}
}

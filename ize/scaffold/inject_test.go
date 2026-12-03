package scaffold

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

func TestInsertText(t *testing.T) {
	const src = "routes = [\n    // ize:routes\n]\n"
	for name, tc := range map[string]struct {
		in   Inject
		text string
		want string
	}{
		"after keeps indent":  {Inject{After: "ize:routes"}, "a,\nb,", "routes = [\n    // ize:routes\n    a,\n    b,\n]\n"},
		"before keeps indent": {Inject{Before: "ize:routes"}, "a,", "routes = [\n    a,\n    // ize:routes\n]\n"},
		"start":               {Inject{At: "start"}, "import x", "import x\n" + src},
		"end":                 {Inject{At: "end"}, "tail", src + "tail\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := insertText(src, tc.in, tc.text, "")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got\n%q\nwant\n%q", got, tc.want)
			}
			again, _ := insertText(got, tc.in, tc.text, "")
			if again != got {
				t.Fatalf("second insert changed the file:\n%q", again)
			}
		})
	}
}

func TestInsertTextEdges(t *testing.T) {
	if got, _ := insertText("last // m", Inject{After: "// m"}, "x", ""); got != "last // m\nx\n" {
		t.Errorf("marker on a last line without newline: %q", got)
	}
	if got, _ := insertText("no newline", Inject{At: "end"}, "x", ""); got != "no newline\nx\n" {
		t.Errorf("append without newline: %q", got)
	}
	if got, _ := insertText("// m\nUserScreen()\n", Inject{After: "// m"}, "UserScreen(),", "UserScreen()"); got != "// m\nUserScreen()\n" {
		t.Errorf("skip_if ignored: %q", got)
	}
	if _, err := insertText("abc", Inject{After: "zzz"}, "x", ""); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("want marker error, got %v", err)
	}
}

func TestRunInject(t *testing.T) {
	home := isolate(t)
	userTemplate(t, home, "screen", map[string]string{
		"ize.yaml": `
variables:
  - name: name
    required: true
  - name: file
    default: "{{ .name | snake }}"
  - name: route
    type: bool
    default: true
inject:
  - path: lib/router.dart
    after: "// ize:routes"
    content: "'/{{ .name | kebab }}': {{ .name | pascal }}Screen.new,"
    when: "{{ .route }}"
  - path: lib/screens/screens.dart
    at: end
    content: "export '{{ .name | snake }}_screen.dart';"
`,
		"lib/screens/{{.file}}_screen.dart.tmpl": "class {{ .name | pascal }}Screen {}\n",
		"lib/screens/screens.dart":               "// barrel\n",
	})
	dest := t.TempDir()
	writeTree(t, dest, map[string]string{"lib/router.dart": "final routes = {\n  // ize:routes\n};\n"})

	var out bytes.Buffer
	opts := Options{Template: "screen", Vars: map[string]string{"name": "user profile"}, Cwd: dest, Out: &out}
	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "lib/router.dart")); got != "final routes = {\n  // ize:routes\n  '/user-profile': UserProfileScreen.new,\n};\n" {
		t.Fatalf("router:\n%s", got)
	}
	// Injection into a file created by the same run.
	if got := readFile(t, filepath.Join(dest, "lib/screens/screens.dart")); got != "// barrel\nexport 'user_profile_screen.dart';\n" {
		t.Fatalf("barrel:\n%s", got)
	}
	if !strings.Contains(out.String(), "insert    "+filepath.FromSlash("lib/router.dart")) {
		t.Errorf("plan does not show the insert:\n%s", out.String())
	}

	// Running again changes nothing: injections are not repeated.
	out.Reset()
	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "insert") || strings.Count(readFile(t, filepath.Join(dest, "lib/router.dart")), "UserProfileScreen") != 1 {
		t.Fatalf("second run inserted again:\n%s", out.String())
	}

	// A second screen goes into the barrel file that now exists on disk.
	opts.Vars = map[string]string{"name": "settings", "route": "no"}
	if err := Run(opts); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "lib/screens/screens.dart")); !strings.HasSuffix(got, "export 'settings_screen.dart';\n") {
		t.Fatalf("barrel after second screen:\n%s", got)
	}
	if strings.Contains(readFile(t, filepath.Join(dest, "lib/router.dart")), "Settings") {
		t.Fatal("when: false was ignored")
	}
}

func TestRunInjectErrors(t *testing.T) {
	home := isolate(t)
	userTemplate(t, home, "missing", map[string]string{
		"ize.yaml": "inject: [{path: nope.txt, at: end, content: x}]",
	})
	userTemplate(t, home, "nomarker", map[string]string{
		"ize.yaml": "inject: [{path: a.txt, after: MARK, content: x}]",
	})
	dest := t.TempDir()
	writeTree(t, dest, map[string]string{"a.txt": "no marker here\n"})

	for name, want := range map[string]string{"missing": "does not exist", "nomarker": "not found"} {
		err := Run(Options{Template: name, Cwd: dest, Out: io.Discard})
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", name, err, want)
		}
	}
	if got := readFile(t, filepath.Join(dest, "a.txt")); got != "no marker here\n" {
		t.Errorf("failed run changed a file: %q", got)
	}
}

func TestParseManifestInjectAndHooks(t *testing.T) {
	for y, want := range map[string]string{
		"inject: [{content: x, at: end}]":                    "path is required",
		"inject: [{path: a, at: end}]":                       "content is required",
		"inject: [{path: a, content: x}]":                    "exactly one",
		"inject: [{path: a, content: x, at: end, after: m}]": "exactly one",
		"inject: [{path: a, content: x, at: middle}]":        "start or end",
		"hooks: {post: [{run: ' '}]}":                        "run is required",
	} {
		_, err := ParseManifest([]byte(y), "ize.yaml")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", y, err, want)
		}
	}
}

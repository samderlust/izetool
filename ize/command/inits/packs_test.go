package inits

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/samderlust/izetool/ize/templates"
)

// installPacks installs every official pack into an isolated user folder.
func installPacks(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	dir, err := scaffold.UserTemplateDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range templates.Packs() {
		if err := InstallPack(p, dir, false); err != nil {
			t.Fatal(err)
		}
	}
}

func generate(t *testing.T, name, dest string, vars map[string]string) {
	t.Helper()
	err := scaffold.Run(scaffold.Options{Template: name, Vars: vars, Cwd: dest, Out: io.Discard, Hooks: scaffold.HooksSkip})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func exists(t *testing.T, root string, rels ...string) {
	t.Helper()
	for _, rel := range rels {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Error(err)
		}
	}
}

func TestPacksListed(t *testing.T) {
	want := map[string][]string{
		"flutter": {"flutter-feature", "flutter-screen"},
		"go":      {"go-module", "go-package"},
		"node":    {"node-api"},
		"react":   {"react-component"},
	}
	for pack, names := range want {
		if got := strings.Join(templates.PackTemplates(pack), ","); got != strings.Join(names, ",") {
			t.Errorf("pack %s = %s, want %v", pack, got, names)
		}
	}
	// Windows cannot create files whose names contain these.
	_ = fs.WalkDir(templates.FS, "packs", func(p string, _ fs.DirEntry, _ error) error {
		if strings.ContainsAny(filepath.Base(p), `|<>:"?*\`) {
			t.Errorf("%s: name is not valid on Windows", p)
		}
		return nil
	})
}

func TestGoPacks(t *testing.T) {
	installPacks(t)
	dest := t.TempDir()
	generate(t, "go-module", dest, map[string]string{"module": "example.com/acme/hello-tool"})
	root := filepath.Join(dest, "hello-tool")
	exists(t, root, "go.mod", "cmd/hello-tool/main.go", "internal/app/app.go", "internal/app/app_test.go", "Makefile", ".gitignore", "README.md")
	if mk := readText(t, filepath.Join(root, "Makefile")); !strings.Contains(mk, "\n\tgo build -o bin/hello-tool ./cmd/hello-tool") {
		t.Errorf("Makefile recipes must start with a tab:\n%s", mk)
	}
	generate(t, "go-package", root, map[string]string{"name": "store"})
	exists(t, root, "internal/store/store.go", "internal/store/store_test.go")

	fset := token.NewFileSet()
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".go") {
			if _, err := parser.ParseFile(fset, p, nil, parser.AllErrors); err != nil {
				t.Error(err)
			}
		}
		return nil
	})

	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go not on PATH")
	}
	cmd := exec.Command(goBin, "vet", "./...")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOTOOLCHAIN=local", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("go vet of the generated module: %v\n%s", err, out)
	}
}

func TestFlutterPacks(t *testing.T) {
	installPacks(t)
	dest := t.TempDir()
	generate(t, "flutter-feature", dest, map[string]string{"name": "user_profile"})
	f := "lib/features/user_profile/"
	exists(t, dest, f+"domain/user_profile.dart", f+"domain/user_profile_repository.dart",
		f+"infrastructure/user_profile_repository_impl.dart", f+"application/user_profile_controller.dart",
		f+"presentation/user_profile_screen.dart")
	if s := readText(t, filepath.Join(dest, f+"application/user_profile_controller.dart")); !strings.Contains(s, "class UserProfileController extends ChangeNotifier") {
		t.Errorf("controller:\n%s", s)
	}

	router := "import 'package:go_router/go_router.dart';\n// ize:imports\n\nfinal router = GoRouter(routes: [\n  // ize:routes\n]);\n"
	if err := os.WriteFile(filepath.Join(dest, "lib", "router.dart"), []byte(router), 0o644); err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{"name": "settings", "stateful": "yes", "add_route": "yes"}
	generate(t, "flutter-screen", dest, vars)
	generate(t, "flutter-screen", dest, vars) // idempotent: no duplicate route
	if s := readText(t, filepath.Join(dest, "lib/screens/settings_screen.dart")); !strings.Contains(s, "class _SettingsScreenState extends State<SettingsScreen>") {
		t.Errorf("stateful screen:\n%s", s)
	}
	got := readText(t, filepath.Join(dest, "lib", "router.dart"))
	for _, want := range []string{"import 'screens/settings_screen.dart';", "path: '/settings'", "const SettingsScreen()"} {
		if strings.Count(got, want) != 1 {
			t.Errorf("router should contain %q once:\n%s", want, got)
		}
	}
}

func TestReactPack(t *testing.T) {
	installPacks(t)
	dest := t.TempDir()
	generate(t, "react-component", dest, map[string]string{"name": "Button"})
	generate(t, "react-component", dest, map[string]string{"name": "Card", "with_css": "no", "with_test": "no", "test_runner": "jest"})
	c := "src/components/"
	exists(t, dest, c+"Button/Button.tsx", c+"Button/Button.module.css", c+"Button/Button.test.tsx", c+"Button/index.ts", c+"Card/Card.tsx")
	for _, rel := range []string{c + "Card/Card.module.css", c + "Card/Card.test.tsx"} {
		if _, err := os.Stat(filepath.Join(dest, filepath.FromSlash(rel))); err == nil {
			t.Errorf("%s should not be generated", rel)
		}
	}
	if s := readText(t, filepath.Join(dest, c+"Button/Button.test.tsx")); !strings.Contains(s, "from 'vitest'") {
		t.Errorf("vitest test:\n%s", s)
	}
	if s := readText(t, filepath.Join(dest, c+"Card/Card.tsx")); strings.Contains(s, "styles") {
		t.Errorf("Card without CSS uses styles:\n%s", s)
	}
	want := "export { Button } from './Button';\nexport { Card } from './Card';\n"
	if got := readText(t, filepath.Join(dest, c+"index.ts")); got != want {
		t.Errorf("index.ts = %q, want %q", got, want)
	}
}

func TestNodePack(t *testing.T) {
	installPacks(t)
	dest := t.TempDir()
	generate(t, "node-api", dest, map[string]string{"name": "orders-api", "port": "8080"})
	root := filepath.Join(dest, "orders-api")
	exists(t, root, "package.json", "tsconfig.json", "src/index.ts", ".gitignore", "README.md")
	for _, f := range []string{"package.json", "tsconfig.json"} {
		var v map[string]any
		if err := json.Unmarshal([]byte(readText(t, filepath.Join(root, f))), &v); err != nil {
			t.Errorf("%s: %v", f, err)
		}
		if f == "package.json" && v["name"] != "orders-api" {
			t.Errorf("package name = %v", v["name"])
		}
	}
	if s := readText(t, filepath.Join(root, "src/index.ts")); !strings.Contains(s, "?? 8080") {
		t.Errorf("index.ts:\n%s", s)
	}
}

func readText(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

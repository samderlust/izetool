package inits

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallTemplates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ize_templates")
	if err := InstallTemplates(dir, false); err != nil {
		t.Fatal(err)
	}

	for _, name := range []string{"example.json", "make_example.json"} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err := json.Unmarshal(data, &v); err != nil {
			t.Fatalf("%s is not a valid template: %v", name, err)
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

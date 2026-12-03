package scaffold

import (
	"strings"
	"testing"
)

func TestLegacyActions(t *testing.T) {
	actions, err := legacyActions([]byte(`{
		"{{s1}}": ["{{s1}}_screen.dart", "widgets"],
		"{{s1}}/widgets": ["{{s2}}.dart", ".gitkeep"]
	}`), map[string]string{"s1": "profile", "s2": "avatar"})
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(paths(actions), " ")
	want := "profile/ profile/profile_screen.dart profile/widgets/ profile/widgets/ profile/widgets/.gitkeep profile/widgets/avatar.dart"
	if got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	for _, a := range actions {
		if !a.Dir && !a.Touch {
			t.Errorf("legacy file %s must not overwrite", a.Path)
		}
	}
}

func TestLegacyActionsInvalid(t *testing.T) {
	for name, tc := range map[string]struct{ tmpl, want string }{
		"not json":        {`{`, "parse JSON"},
		"not an object":   {`["a"]`, "top level must be a JSON object"},
		"value not array": {`{"a": "b"}`, `value of "a" must be an array`},
		"non-string item": {`{"a": [1]}`, "non-string entry"},
		"escape":          {`{"../x": []}`, "outside the destination"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := legacyActions([]byte(tc.tmpl), nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestIsFileName(t *testing.T) {
	for name, want := range map[string]bool{
		"main.dart": true, ".gitignore": true, "widgets": false, "my.dir/widgets": false,
	} {
		if got := isFileName(name); got != want {
			t.Errorf("isFileName(%q) = %v, want %v", name, got, want)
		}
	}
}

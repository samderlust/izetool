package scaffold

import (
	"reflect"
	"strings"
	"testing"
)

func manifest(t *testing.T, y string) *Manifest {
	t.Helper()
	m, err := ParseManifest([]byte(y), "ize.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

const varsYAML = `
variables:
  - name: name
    required: true
    pattern: ^[a-z_]+$
  - name: title
    default: "{{ .name | pascal }}Screen"
  - name: kind
    type: choice
    choices: [widget, page]
  - name: tests
    type: bool
    default: true
`

func TestResolveVarsDefaults(t *testing.T) {
	got, err := ResolveVars(manifest(t, varsYAML), map[string]string{"name": "user_card"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"name": "user_card", "title": "UserCardScreen", "kind": "widget", "tests": true}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestResolveVarsGivenAreTyped(t *testing.T) {
	got, err := ResolveVars(manifest(t, varsYAML), map[string]string{"name": "a", "kind": "page", "tests": "no"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got["tests"] != false || got["kind"] != "page" {
		t.Fatalf("got %v", got)
	}
}

func TestResolveVarsErrors(t *testing.T) {
	m := manifest(t, varsYAML)
	for name, tc := range map[string]struct {
		given map[string]string
		want  string
	}{
		"required missing": {nil, "pass name=<value>"},
		"pattern":          {map[string]string{"name": "Bad"}, "does not match"},
		"choice":           {map[string]string{"name": "a", "kind": "x"}, "not one of"},
		"bool":             {map[string]string{"name": "a", "tests": "maybe"}, "not yes or no"},
		"unknown":          {map[string]string{"name": "a", "nme": "x"}, `unknown variable "nme"`},
		"invalid name":     {map[string]string{"a-b": "x"}, "invalid variable name"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ResolveVars(m, tc.given, nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

func TestResolveVarsFreeFormWithoutManifest(t *testing.T) {
	got, err := ResolveVars(&Manifest{}, map[string]string{"anything": "x"}, nil)
	if err != nil || got["anything"] != "x" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestResolveVarsPrompts(t *testing.T) {
	p := &fakePrompter{answers: []string{"Bad", "user_card", "", "page", "n"}}
	got, err := ResolveVars(manifest(t, varsYAML), nil, p)
	if err != nil {
		t.Fatal(err)
	}
	if p.warned != 1 {
		t.Errorf("want 1 warning for the invalid name, got %d", p.warned)
	}
	if got["title"] != "UserCardScreen" || got["kind"] != "page" || got["tests"] != false {
		t.Fatalf("got %v", got)
	}
	if !strings.Contains(strings.Join(p.asked, ","), "title=UserCardScreen") {
		t.Errorf("default for title was not rendered from name: %v", p.asked)
	}
}

func TestResolveVarsPromptGivesUp(t *testing.T) {
	p := &fakePrompter{answers: []string{"", "", ""}}
	if _, err := ResolveVars(manifest(t, varsYAML), nil, p); err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("want error after 3 bad answers, got %v", err)
	}
}

package scaffold

import (
	"strings"
	"testing"
)

func TestParseManifest(t *testing.T) {
	m, err := ParseManifest([]byte(`
name: x
description: d
variables:
  - name: name
    required: true
    pattern: ^[a-z]+$
  - name: kind
    type: choice
    choices: [a, b]
  - name: flag
    type: bool
exclude: [README.md]
`), "ize.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if m.Variables[0].Type != TypeString || m.Variables[0].Prompt != "name" || m.Variables[0].re == nil {
		t.Fatalf("defaults not applied: %+v", m.Variables[0])
	}
}

func TestParseManifestEmpty(t *testing.T) {
	if _, err := ParseManifest(nil, "ize.yaml"); err != nil {
		t.Fatal(err)
	}
}

func TestParseManifestErrors(t *testing.T) {
	for name, tc := range map[string]struct{ yaml, want string }{
		"unknown field":   {"variabels: []", "variabels"},
		"bad name":        {"variables: [{name: 1abc}]", "must use letters"},
		"duplicate":       {"variables: [{name: a}, {name: a}]", "declared twice"},
		"bad type":        {"variables: [{name: a, type: int}]", "unknown type"},
		"choice no list":  {"variables: [{name: a, type: choice}]", "needs choices"},
		"choices on str":  {"variables: [{name: a, choices: [x]}]", "only allowed with type choice"},
		"pattern on bool": {"variables: [{name: a, type: bool, pattern: x}]", "only allowed with type string"},
		"bad regex":       {"variables: [{name: a, pattern: '('}]", "invalid pattern"},
		"bad exclude":     {"exclude: ['[']", "invalid exclude"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseManifest([]byte(tc.yaml), "ize.yaml")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
		})
	}
}

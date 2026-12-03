package scaffold

import (
	"fmt"
	"path"
	"strings"
	"text/template"

	"github.com/iancoleman/strcase"
)

// Funcs are the helpers available in templates.
var Funcs = template.FuncMap{
	"snake":    strcase.ToSnake,
	"camel":    strcase.ToLowerCamel,
	"pascal":   strcase.ToCamel,
	"kebab":    strcase.ToKebab,
	"constant": strcase.ToScreamingSnake,
	"upper":    strings.ToUpper,
	"lower":    strings.ToLower,
	"quote":    shellQuote,
	"base":     path.Base,
	// Pipeline-friendly argument order: {{ .dir | trimPrefix "lib/" }}.
	"trimPrefix": func(prefix, s string) string { return strings.TrimPrefix(s, prefix) },
	"trimSuffix": func(suffix, s string) string { return strings.TrimSuffix(s, suffix) },
	"replace":    func(old, repl, s string) string { return strings.ReplaceAll(s, old, repl) },
}

// shellQuote quotes s for a POSIX shell, for use in hooks.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// truthy reports whether a rendered `when` condition holds.
func truthy(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "false", "no", "n", "0":
		return false
	}
	return true
}

func renderString(name, text string, data map[string]any) (string, error) {
	t, err := template.New(name).Funcs(Funcs).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse %s: %w", name, err)
	}
	var b strings.Builder
	if err := t.Execute(&b, data); err != nil {
		return "", fmt.Errorf("render %s: %w", name, err)
	}
	return b.String(), nil
}

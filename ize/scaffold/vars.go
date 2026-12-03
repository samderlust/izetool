package scaffold

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
)

const maxAttempts = 3

// Prompter asks the user for variable values.
type Prompter interface {
	// Ask returns the raw answer for v; def is the value to use when the
	// user just presses enter.
	Ask(v Variable, def string) (string, error)
	// Warn reports an invalid answer before asking again.
	Warn(err error)
}

// ResolveVars returns the template data: given values first, then a
// prompt for each remaining variable (when p is not nil) or its default.
// Values are converted to their declared type, so bool variables can be
// used directly in {{if}}.
func ResolveVars(m *Manifest, given map[string]string, p Prompter) (map[string]any, error) {
	declared := make([]string, 0, len(m.Variables))
	for _, v := range m.Variables {
		declared = append(declared, v.Name)
	}

	values := map[string]any{}
	keys := make([]string, 0, len(given))
	for k := range given {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !identRe.MatchString(k) {
			return nil, fmt.Errorf("invalid variable name %q", k)
		}
		if len(declared) > 0 && !slices.Contains(declared, k) {
			return nil, fmt.Errorf("unknown variable %q (this template takes: %s)", k, strings.Join(declared, ", "))
		}
		values[k] = given[k]
	}

	for _, v := range m.Variables {
		if raw, ok := given[v.Name]; ok {
			val, err := v.Parse(raw)
			if err != nil {
				return nil, fmt.Errorf("variable %s: %w", v.Name, err)
			}
			values[v.Name] = val
			continue
		}

		def, err := v.defaultValue(values)
		if err != nil {
			return nil, err
		}

		if p == nil {
			val, err := v.Parse(def)
			if err != nil {
				return nil, fmt.Errorf("variable %s: %w (pass %s=<value>)", v.Name, err, v.Name)
			}
			values[v.Name] = val
			continue
		}

		var val any
		lastErr := errors.New("no answer")
		for attempt := 0; attempt < maxAttempts && lastErr != nil; attempt++ {
			raw, err := p.Ask(v, def)
			if err != nil {
				return nil, err
			}
			if val, lastErr = v.Parse(raw); lastErr != nil {
				p.Warn(lastErr)
			}
		}
		if lastErr != nil {
			return nil, fmt.Errorf("variable %s: %w", v.Name, lastErr)
		}
		values[v.Name] = val
	}
	return values, nil
}

func (v Variable) defaultValue(values map[string]any) (string, error) {
	if v.Default == nil {
		switch v.Type {
		case TypeBool:
			return "false", nil
		case TypeChoice:
			return v.Choices[0], nil
		}
		return "", nil
	}
	s := fmt.Sprint(v.Default)
	if !strings.Contains(s, "{{") {
		return s, nil
	}
	out, err := renderString("default of "+v.Name, s, values)
	if err != nil {
		return "", err
	}
	return out, nil
}

// Parse checks raw against the variable's type and rules and returns the
// typed value.
func (v Variable) Parse(raw string) (any, error) {
	raw = strings.TrimSpace(raw)
	switch v.Type {
	case TypeBool:
		switch strings.ToLower(raw) {
		case "y", "yes", "true", "1":
			return true, nil
		case "", "n", "no", "false", "0":
			return false, nil
		}
		return nil, fmt.Errorf("%q is not yes or no", raw)
	case TypeChoice:
		if slices.Contains(v.Choices, raw) {
			return raw, nil
		}
		return nil, fmt.Errorf("%q is not one of: %s", raw, strings.Join(v.Choices, ", "))
	default:
		if raw == "" {
			if v.Required {
				return nil, errors.New("a value is required")
			}
			return "", nil
		}
		if v.re != nil && !v.re.MatchString(raw) {
			return nil, fmt.Errorf("%q does not match %s", raw, v.Pattern)
		}
		return raw, nil
	}
}

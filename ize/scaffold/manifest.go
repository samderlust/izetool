package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// ManifestFile is the name of the manifest inside a template folder.
const ManifestFile = "ize.yaml"

// Variable types.
const (
	TypeString = "string"
	TypeBool   = "bool"
	TypeChoice = "choice"
)

var identRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Manifest describes a template: its variables and the paths to leave out.
type Manifest struct {
	Name        string     `yaml:"name"`
	Description string     `yaml:"description"`
	Variables   []Variable `yaml:"variables"`
	// Exclude lists slash-separated path.Match patterns, relative to the
	// template folder. A matching folder is excluded with its contents.
	Exclude []string `yaml:"exclude"`
}

// Variable is a value the template asks for.
type Variable struct {
	Name     string   `yaml:"name"`
	Prompt   string   `yaml:"prompt"`
	Type     string   `yaml:"type"`
	Default  any      `yaml:"default"`
	Choices  []string `yaml:"choices"`
	Required bool     `yaml:"required"`
	Pattern  string   `yaml:"pattern"`

	re *regexp.Regexp
}

// LoadManifest reads dir/ize.yaml. A folder without a manifest gets an
// empty one.
func LoadManifest(dir string) (*Manifest, error) {
	p := filepath.Join(dir, ManifestFile)
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return &Manifest{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	return ParseManifest(data, p)
}

// ParseManifest decodes and validates a manifest. name is used in errors.
func ParseManifest(data []byte, name string) (*Manifest, error) {
	var m Manifest
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&m); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := m.validate(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &m, nil
}

func (m *Manifest) validate() error {
	seen := map[string]bool{}
	for i := range m.Variables {
		v := &m.Variables[i]
		if !identRe.MatchString(v.Name) {
			return fmt.Errorf("variable %d: name %q must use letters, digits and _ and not start with a digit", i+1, v.Name)
		}
		if seen[v.Name] {
			return fmt.Errorf("variable %q is declared twice", v.Name)
		}
		seen[v.Name] = true

		switch v.Type {
		case "":
			v.Type = TypeString
		case TypeString, TypeBool, TypeChoice:
		default:
			return fmt.Errorf("variable %q: unknown type %q (use string, bool or choice)", v.Name, v.Type)
		}
		if v.Type == TypeChoice && len(v.Choices) == 0 {
			return fmt.Errorf("variable %q: type choice needs choices", v.Name)
		}
		if v.Type != TypeChoice && len(v.Choices) > 0 {
			return fmt.Errorf("variable %q: choices are only allowed with type choice", v.Name)
		}
		if v.Pattern != "" {
			if v.Type != TypeString {
				return fmt.Errorf("variable %q: pattern is only allowed with type string", v.Name)
			}
			re, err := regexp.Compile(v.Pattern)
			if err != nil {
				return fmt.Errorf("variable %q: invalid pattern: %w", v.Name, err)
			}
			v.re = re
		}
		if v.Prompt == "" {
			v.Prompt = v.Name
		}
	}
	for _, p := range m.Exclude {
		if _, err := path.Match(p, ""); err != nil {
			return fmt.Errorf("invalid exclude pattern %q: %w", p, err)
		}
	}
	return nil
}

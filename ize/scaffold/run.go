package scaffold

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Render resolves the variables and returns the actions of the template.
func (t *Template) Render(given map[string]string, p Prompter) ([]Action, error) {
	if t.Legacy {
		data, err := os.ReadFile(t.Path)
		if err != nil {
			return nil, err
		}
		return legacyActions(data, given)
	}
	values, err := ResolveVars(t.Manifest, given, p)
	if err != nil {
		return nil, err
	}
	return renderDir(t.Path, t.Manifest, values)
}

// Options configure Run.
type Options struct {
	Template string
	// Dest is the folder to generate into, relative to Cwd unless absolute.
	Dest string
	Vars map[string]string
	// Prompter asks for missing variables; nil means use defaults.
	Prompter Prompter
	Policy   Policy
	DryRun   bool
	Cwd      string
	Out      io.Writer
}

// Run finds a template, renders it, prints the plan and applies it.
func Run(o Options) error {
	if o.Out == nil {
		o.Out = io.Discard
	}
	t, err := Find(o.Template, o.Cwd)
	if err != nil {
		return err
	}
	actions, err := t.Render(o.Vars, o.Prompter)
	if err != nil {
		return err
	}

	dest := o.Dest
	if dest == "" {
		dest = "."
	}
	if !filepath.IsAbs(dest) {
		dest = filepath.Join(o.Cwd, dest)
	}

	steps, err := Plan(actions, dest, o.Policy)
	if err != nil {
		return err
	}
	fmt.Fprintf(o.Out, "%s → %s\n", t.Name, dest)
	PrintPlan(o.Out, steps)

	if n := Count(steps, Conflict); n > 0 {
		return fmt.Errorf("%d path(s) already exist with different content: use --force to overwrite or --skip-existing to keep them", n)
	}
	if o.DryRun {
		fmt.Fprintln(o.Out, "dry run: nothing was written")
		return nil
	}
	if err := Apply(steps, dest); err != nil {
		return err
	}
	fmt.Fprintf(o.Out, "done: %d created, %d overwritten, %d unchanged, %d skipped\n",
		Count(steps, Create), Count(steps, Overwrite), Count(steps, Identical), Count(steps, Skip))
	return nil
}

// LinePrompter asks questions on a line-based reader and writer.
type LinePrompter struct {
	in  *bufio.Reader
	out io.Writer
}

// NewLinePrompter returns a Prompter reading answers from in.
func NewLinePrompter(in io.Reader, out io.Writer) *LinePrompter {
	return &LinePrompter{in: bufio.NewReader(in), out: out}
}

// Ask implements Prompter.
func (p *LinePrompter) Ask(v Variable, def string) (string, error) {
	label := v.Prompt
	switch v.Type {
	case TypeBool:
		label += " (y/n)"
		if b, err := v.Parse(def); err == nil {
			def = map[bool]string{true: "y", false: "n"}[b.(bool)]
		}
	case TypeChoice:
		label += " (" + strings.Join(v.Choices, ", ") + ")"
	}
	if def != "" {
		fmt.Fprintf(p.out, "%s [%s]: ", label, def)
	} else {
		fmt.Fprintf(p.out, "%s: ", label)
	}
	line, err := p.in.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		return "", fmt.Errorf("read answer for %s: %w", v.Name, err)
	}
	if line = strings.TrimSpace(line); line == "" {
		return def, nil
	}
	return line, nil
}

// Warn implements Prompter.
func (p *LinePrompter) Warn(err error) {
	fmt.Fprintf(p.out, "  %v\n", err)
}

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

// Render resolves the variables and returns the actions of the template
// and the values used.
func (t *Template) Render(given map[string]string, p Prompter) ([]Action, map[string]any, error) {
	if t.Legacy {
		data, err := os.ReadFile(t.Path)
		if err != nil {
			return nil, nil, err
		}
		actions, err := legacyActions(data, given)
		return actions, nil, err
	}
	values, err := ResolveVars(t.Manifest, given, p)
	if err != nil {
		return nil, nil, err
	}
	actions, err := renderDir(t.Path, t.Manifest, values)
	return actions, values, err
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
	Hooks    HookPolicy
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
	actions, values, err := t.Render(o.Vars, o.Prompter)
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

	var cmds []command
	if t.Manifest != nil {
		if actions, err = applyInjections(t.Manifest, values, actions, dest); err != nil {
			return err
		}
		if cmds, err = resolveHooks(t.Manifest, values); err != nil {
			return err
		}
	}
	steps, err := Plan(actions, dest, o.Policy)
	if err != nil {
		return err
	}

	fmt.Fprintf(o.Out, "%s → %s\n", t.Name, dest)
	PrintPlan(o.Out, steps)
	if len(cmds) > 0 && o.Hooks != HooksSkip {
		printCommands(o.Out, cmds)
	}

	if Count(steps, Conflict) > 0 && o.Prompter != nil && !o.DryRun {
		if err := resolveConflicts(steps, o.Prompter); err != nil {
			return err
		}
	}
	if n := Count(steps, Conflict); n > 0 {
		return fmt.Errorf("%d path(s) already exist with different content: use --force to overwrite or --skip-existing to keep them", n)
	}
	if o.DryRun {
		fmt.Fprintln(o.Out, "dry run: nothing was written or run")
		return nil
	}
	if err := Apply(steps, dest); err != nil {
		return err
	}
	fmt.Fprintf(o.Out, "done: %d created, %d overwritten, %d changed, %d unchanged, %d skipped\n",
		Count(steps, Create), Count(steps, Overwrite), Count(steps, Insert), Count(steps, Identical), Count(steps, Skip))

	run, err := shouldRunHooks(t, cmds, o)
	if err != nil || !run {
		return err
	}
	return runHooks(cmds, dest, o.Out)
}

var conflictChoices = []string{"abort", "overwrite", "skip", "overwrite-all", "skip-all"}

// resolveConflicts asks what to do with each file whose content differs.
func resolveConflicts(steps []Step, p Prompter) error {
	v := Variable{Name: "conflict", Type: TypeChoice, Choices: conflictChoices}
	var all Status
	for i := range steps {
		s := &steps[i]
		if s.Status != Conflict || !s.Differs {
			continue
		}
		if all != "" {
			s.Status = all
			continue
		}
		v.Prompt = s.Path + " already exists with different content"
		answer, err := p.Ask(v, "abort")
		if err != nil {
			return err
		}
		choice, err := v.Parse(answer)
		if err != nil {
			return err
		}
		switch choice {
		case "overwrite":
			s.Status = Overwrite
		case "skip":
			s.Status = Skip
		case "overwrite-all":
			s.Status, all = Overwrite, Overwrite
		case "skip-all":
			s.Status, all = Skip, Skip
		default:
			return errors.New("aborted: nothing was written")
		}
	}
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
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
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

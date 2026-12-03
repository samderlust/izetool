package scaffold

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// HookPolicy decides whether post-generate commands run.
type HookPolicy int

// Hook policies.
const (
	// HooksAsk runs commands of local templates and asks before running
	// those of templates from git; without a prompter they are not run.
	HooksAsk HookPolicy = iota
	HooksRun
	HooksSkip
)

type command struct {
	run, dir string // dir is relative to the destination
}

func resolveHooks(m *Manifest, values map[string]any) ([]command, error) {
	var out []command
	for i, h := range m.Hooks.Post {
		label := fmt.Sprintf("hook %d", i+1)
		if h.When != "" {
			w, err := renderString(label+" when", h.When, values)
			if err != nil {
				return nil, err
			}
			if !truthy(w) {
				continue
			}
		}
		run, err := renderString(label, h.Run, values)
		if err != nil {
			return nil, err
		}
		dir := "."
		if h.Dir != "" {
			d, err := renderString(label+" dir", h.Dir, values)
			if err != nil {
				return nil, err
			}
			dir = filepath.Clean(filepath.FromSlash(d))
			if !filepath.IsLocal(dir) && dir != "." {
				return nil, fmt.Errorf("%s: dir %q is outside the destination folder", label, d)
			}
		}
		out = append(out, command{run: run, dir: dir})
	}
	return out, nil
}

// fromGit reports whether a template's commands came from someone else's
// repository rather than from the user's own folders.
func (t *Template) fromGit() bool {
	return t.Source == SourceRemote || IsRemote(t.Origin)
}

// shouldRunHooks applies the policy, asking when needed.
func shouldRunHooks(t *Template, cmds []command, o Options) (bool, error) {
	switch {
	case len(cmds) == 0:
		return false, nil
	case o.Hooks == HooksSkip:
		fmt.Fprintf(o.Out, "skipped %d command(s) (--no-hooks)\n", len(cmds))
		return false, nil
	case o.Hooks == HooksRun, !t.fromGit():
		return true, nil
	}

	from := t.Origin
	if from == "" {
		from = t.Path
	}
	if o.Prompter == nil {
		fmt.Fprintf(o.Out, "not running %d command(s) from %s without confirmation; rerun with --run-hooks or run them yourself:\n", len(cmds), from)
		printCommands(o.Out, cmds)
		return false, nil
	}
	fmt.Fprintf(o.Out, "%s wants to run:\n", from)
	printCommands(o.Out, cmds)
	answer, err := o.Prompter.Ask(Variable{Name: "run_hooks", Prompt: "Run these commands?", Type: TypeBool}, "false")
	if err != nil {
		return false, err
	}
	yes, err := Variable{Type: TypeBool}.Parse(answer)
	if err != nil || !yes.(bool) {
		fmt.Fprintln(o.Out, "commands not run")
		return false, nil
	}
	return true, nil
}

func printCommands(w io.Writer, cmds []command) {
	for _, c := range cmds {
		if c.dir == "." {
			fmt.Fprintf(w, "  run       %s\n", c.run)
		} else {
			fmt.Fprintf(w, "  run       %s  (in %s)\n", c.run, c.dir)
		}
	}
}

func runHooks(cmds []command, dest string, out io.Writer) error {
	for i, c := range cmds {
		fmt.Fprintf(out, "$ %s\n", c.run)
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = exec.Command("cmd", "/C", c.run)
		} else {
			cmd = exec.Command("sh", "-c", c.run)
		}
		cmd.Dir = filepath.Join(dest, c.dir)
		cmd.Env = append(os.Environ(), "IZE_DEST="+dest)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, out, out
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("command %d (%s) failed: %w; the files were already written", i+1, c.run, err)
		}
	}
	return nil
}

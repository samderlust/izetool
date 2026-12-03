// Package newcmd implements `ize new`.
package newcmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// New builds the new command.
func New() *cobra.Command {
	var (
		vars                        []string
		yes, dryRun, force, skipped bool
		runHooks, noHooks           bool
	)
	cmd := &cobra.Command{
		Use:     "new <template> [dest] [key=value...]",
		Aliases: []string{"gen"},
		Short:   "generate files from a template",
		Long: `Generate files from a template into dest (default: the current folder).

The template is looked up by name in, in order:
  .ize/templates in this folder or a parent (templates shared with a repo)
  ~/.config/ize/templates (your own templates; $XDG_CONFIG_HOME is honoured)
  ~/ize_templates (older ize versions)
or given as a path, such as ./my-template, or as a git reference, which
is fetched (and cached) on each run:
  gh:owner/repo[/path][@ref]  gl:owner/repo[/path][@ref]  <git url>[//path][@ref]

Variables can be passed as key=value arguments or with --var. Missing ones
are asked for in a terminal; with --yes or without a terminal their
defaults are used. Nothing is written if a file would be replaced, unless
--force or --skip-existing is set.

Commands a template runs after generating (hooks) run straight away for
your own templates. For templates from git they are shown and confirmed
first; without a terminal they only run with --run-hooks.`,
		Example: `  ize new hello
  ize new hello my-app name=my_app license=MIT --yes
  ize gen component name=user_card --dry-run
  ize new gh:owner/templates/go-service@v1 svc`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if force && skipped {
				return errors.New("--force and --skip-existing cannot be used together")
			}
			if runHooks && noHooks {
				return errors.New("--run-hooks and --no-hooks cannot be used together")
			}
			given, dest, err := ParseArgs(args[1:], vars)
			if err != nil {
				return err
			}
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			opts := scaffold.Options{
				Template: args[0],
				Dest:     dest,
				Vars:     given,
				DryRun:   dryRun,
				Cwd:      cwd,
				Out:      cmd.OutOrStdout(),
			}
			switch {
			case force:
				opts.Policy = scaffold.PolicyOverwrite
			case skipped:
				opts.Policy = scaffold.PolicySkip
			}
			switch {
			case runHooks:
				opts.Hooks = scaffold.HooksRun
			case noHooks:
				opts.Hooks = scaffold.HooksSkip
			}
			if !yes && term.IsTerminal(int(os.Stdin.Fd())) {
				opts.Prompter = scaffold.NewLinePrompter(cmd.InOrStdin(), cmd.OutOrStdout())
			}
			return scaffold.Run(opts)
		},
	}
	cmd.Flags().StringArrayVar(&vars, "var", nil, "set a variable, key=value (repeatable)")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "don't ask; use defaults for missing variables")
	cmd.Flags().BoolVarP(&dryRun, "dry-run", "n", false, "show what would be written without writing")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "overwrite existing files that differ")
	cmd.Flags().BoolVar(&skipped, "skip-existing", false, "keep existing files that differ")
	cmd.Flags().BoolVar(&runHooks, "run-hooks", false, "run the template's commands without asking")
	cmd.Flags().BoolVar(&noHooks, "no-hooks", false, "don't run the template's commands")
	return cmd
}

// ParseArgs splits the arguments after the template name into variables
// (key=value) and an optional destination, then adds --var values.
func ParseArgs(rest, flagVars []string) (map[string]string, string, error) {
	given := map[string]string{}
	dest := ""
	for _, a := range rest {
		if k, v, ok := strings.Cut(a, "="); ok {
			if k == "" {
				return nil, "", fmt.Errorf("invalid variable %q: missing name", a)
			}
			given[k] = v
			continue
		}
		if dest != "" {
			return nil, "", fmt.Errorf("unexpected argument %q: only one destination is allowed (variables are key=value)", a)
		}
		dest = a
	}
	for _, a := range flagVars {
		k, v, ok := strings.Cut(a, "=")
		if !ok || k == "" {
			return nil, "", fmt.Errorf("--var must be key=value, got %q", a)
		}
		given[k] = v
	}
	return given, dest, nil
}

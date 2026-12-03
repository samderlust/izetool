// Package add implements `ize add`.
package add

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/spf13/cobra"
)

// Add builds the add command.
func Add() *cobra.Command {
	var (
		name           string
		project, force bool
	)
	cmd := &cobra.Command{
		Use:   "add <source>",
		Short: "install templates from git or a folder",
		Long: `Install templates into your template folder (~/.config/ize/templates),
or with --project into .ize/templates in the current folder.

<source> is a git reference or a local folder:
  gh:owner/repo[/path][@ref]        GitHub
  gl:owner/repo[/path][@ref]        GitLab
  <git url>[//path][@ref]           any git URL (https, ssh, git@host:...)
  ./my-template                     a folder on disk

A folder with an ize.yaml is one template. A folder without one installs
each of its subfolders that has an ize.yaml, so a repository can hold a
pack of templates. Git uses your usual credentials, so private
repositories work.

To use a git template once without installing it: ize new <source>`,
		Example: `  ize add gh:owner/templates
  ize add gh:owner/templates/react-component@v2 --name component
  ize add ./my-template --project`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			dest := filepath.Join(cwd, ".ize", "templates")
			if !project {
				if dest, err = scaffold.UserTemplateDir(); err != nil {
					return err
				}
			}
			if err := os.MkdirAll(dest, 0o755); err != nil {
				return fmt.Errorf("create %s: %w", dest, err)
			}

			installed, err := scaffold.Install(args[0], dest, name, force, cwd)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			for _, t := range installed {
				fmt.Fprintf(out, "✅  installed %s → %s\n", t.Name, t.Dir)
			}
			if len(installed) > 0 {
				fmt.Fprintf(out, "Try it: ize new %s --dry-run\n", installed[0].Name)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "install as this name (one template only)")
	cmd.Flags().BoolVar(&project, "project", false, "install into .ize/templates in the current folder")
	cmd.Flags().BoolVarP(&force, "force", "f", false, "replace templates that already exist (also updates them)")
	return cmd
}

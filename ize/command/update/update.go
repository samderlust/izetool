// Package update implements `ize update`.
package update

import (
	"fmt"
	"os"
	"slices"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/spf13/cobra"
)

// Update builds the update command.
func Update() *cobra.Command {
	var project bool
	cmd := &cobra.Command{
		Use:   "update [template...]",
		Short: "update templates installed with ize add",
		Long: `Reinstall templates from where ize add got them (a git reference or a
folder), replacing the installed copies. Without names, every template in
your template folder (or .ize/templates with --project) that has a recorded
origin is updated.`,
		Example: `  ize update
  ize update react-component --project`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			source, dir := scaffold.SourceUser, ""
			if project {
				source, dir = scaffold.SourceProject, scaffold.ProjectTemplateDir(cwd)
				if dir == "" {
					return fmt.Errorf("no .ize/templates folder in %s or its parents", cwd)
				}
			} else if dir, err = scaffold.UserTemplateDir(); err != nil {
				return err
			}

			all, err := scaffold.List(cwd)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			updated := 0
			for _, t := range all {
				if t.Source != source || (len(args) > 0 && !slices.Contains(args, t.Name)) {
					continue
				}
				if t.Origin == "" {
					if len(args) > 0 {
						return fmt.Errorf("template %q has no recorded origin: it was not installed with ize add", t.Name)
					}
					continue
				}
				if _, err := scaffold.Install(t.Origin, dir, t.Name, true, cwd); err != nil {
					return fmt.Errorf("update %s: %w", t.Name, err)
				}
				fmt.Fprintf(out, "✅  updated %s from %s\n", t.Name, t.Origin)
				updated++
			}
			for _, name := range args {
				if !slices.ContainsFunc(all, func(t scaffold.Template) bool { return t.Name == name && t.Source == source }) {
					return fmt.Errorf("template %q not found in %s", name, dir)
				}
			}
			if updated == 0 {
				fmt.Fprintln(out, "Nothing to update: no templates installed with ize add.")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&project, "project", false, "update templates in .ize/templates")
	return cmd
}

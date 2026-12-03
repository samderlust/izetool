// Package list implements `ize list`.
package list

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/spf13/cobra"
)

// List builds the list command.
func List() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "list available templates",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			templates, err := scaffold.List(cwd)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(templates) == 0 {
				fmt.Fprintln(out, "No templates found. Run `ize init` to install the starters.")
				return nil
			}
			w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tSOURCE\tDESCRIPTION")
			for _, t := range templates {
				desc := t.Description
				if t.Shadowed {
					desc = "(hidden by a template with the same name above) " + desc
				}
				if t.Origin != "" {
					desc += " [from " + t.Origin + "]"
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", t.Name, t.Source, desc)
			}
			if err := w.Flush(); err != nil {
				return err
			}
			fmt.Fprintln(out, "\nSearched:")
			for _, s := range scaffold.Sources(cwd) {
				fmt.Fprintf(out, "  %-8s %s\n", s.Name, s.Dir)
			}
			return nil
		},
	}
}

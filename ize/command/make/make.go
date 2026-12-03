// Package make implements the deprecated `ize make`.
package make

import (
	"fmt"
	"os"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/spf13/cobra"
)

const nameFlag = "name"

// Make is the old way to apply a template, kept for existing scripts.
func Make() *cobra.Command {
	var names []string
	cmd := &cobra.Command{
		Use:        "make <template>",
		Short:      "make files and folders (use `ize new`)",
		Deprecated: "use `ize new <template> s1=<value> s2=<value>` instead",
		Example:    "  ize make make_example --name=profile,avatar",
		Args:       cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			return scaffold.Run(scaffold.Options{
				Template: args[0],
				Vars:     NameVars(names),
				Policy:   scaffold.PolicySkip,
				Cwd:      cwd,
				Out:      cmd.OutOrStdout(),
			})
		},
	}
	cmd.Flags().StringSliceVarP(&names, nameFlag, "n", nil, "comma-separated values for {{s1}}, {{s2}}, ...")
	return cmd
}

// NameVars maps names to the placeholders s1, s2, ... in order.
func NameVars(names []string) map[string]string {
	vars := make(map[string]string, len(names))
	for i, v := range names {
		vars[fmt.Sprintf("s%d", i+1)] = v
	}
	return vars
}

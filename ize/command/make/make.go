package make

import (
	"fmt"
	"os"

	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

const nameFlag = "name"

// Make creates folders and files in the current directory from a template.
func Make() *cobra.Command {
	var names []string
	cmd := &cobra.Command{
		Use:   "make <template>",
		Short: "make files and folders",
		Long: `Make files and folders from a template in ~/` + utils.TemplateDirName + `.

Placeholders {{s1}}, {{s2}}, ... in the template are replaced, in order,
by the values passed to --name.`,
		Example: "  ize make make_example --name=profile,avatar",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			template := args[0]

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			data, err := utils.LoadTemplate(template)
			if err != nil {
				return err
			}

			return utils.TaskWrapper(
				fmt.Sprintf("Create template: %s", template),
				func() error { return utils.CreateFromTemplate(data, NameVars(names), cwd) },
			)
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

package flutter

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

const templateFlag = "template"

// FlutterCreate runs `flutter create` and then applies a folder template.
func FlutterCreate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "create a new Flutter project",
		Long:  "create a new Flutter project, then create the folders and files of a template inside it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			template, _ := cmd.Flags().GetString(templateFlag)

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			// Load the template first so a typo fails before anything is created.
			data, err := utils.LoadTemplate(template)
			if err != nil {
				return err
			}

			err = utils.TaskWrapper(
				fmt.Sprintf("Creating Flutter project: %s", name),
				func() error {
					var out bytes.Buffer
					c := exec.Command("flutter", "create", name)
					c.Stdout, c.Stderr = &out, &out
					if err := c.Run(); err != nil {
						return fmt.Errorf("flutter create: %w\n%s", err, strings.TrimSpace(out.String()))
					}
					return nil
				},
			)
			if err != nil {
				return err
			}

			return utils.TaskWrapper(
				fmt.Sprintf("Create template: %s", template),
				func() error { return utils.CreateFromTemplate(data, nil, filepath.Join(cwd, name)) },
			)
		},
	}

	cmd.Flags().StringP(templateFlag, "t", "example", "template from ~/"+utils.TemplateDirName+" to apply")
	return cmd
}

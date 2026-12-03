package flutter

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

const templateFlag = "template"

// FlutterCreate runs `flutter create` and then applies a template.
func FlutterCreate() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "create a new Flutter project",
		Long: `Create a new Flutter project, then apply a template inside it. Files
from the template replace the ones flutter create generated.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			template, _ := cmd.Flags().GetString(templateFlag)

			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}

			// Look the template up first so a typo fails before anything is created.
			if _, err := scaffold.Find(template, cwd); err != nil {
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

			opts := scaffold.Options{
				Template: template,
				Dest:     filepath.Join(cwd, name),
				Policy:   scaffold.PolicyOverwrite,
				Cwd:      cwd,
				Out:      cmd.OutOrStdout(),
			}
			if term.IsTerminal(int(os.Stdin.Fd())) {
				opts.Prompter = scaffold.NewLinePrompter(cmd.InOrStdin(), cmd.OutOrStdout())
			}
			return scaffold.Run(opts)
		},
	}

	cmd.Flags().StringP(templateFlag, "t", "example", "template to apply (see `ize list`)")
	return cmd
}

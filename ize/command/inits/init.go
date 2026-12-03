// Package inits implements `ize init`.
package inits

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/samderlust/izetool/ize/templates"
	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

const (
	forceFlag   = "force"
	projectFlag = "project"
	startersDir = "starters"
)

// InitIzeTool installs the starter templates.
func InitIzeTool() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "install the starter templates",
		Long: `Install the starter templates into your template folder
(~/.config/ize/templates), or with --project into .ize/templates in the
current folder so they can be committed and shared with a team.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			force, _ := cmd.Flags().GetBool(forceFlag)
			project, _ := cmd.Flags().GetBool(projectFlag)

			var dir string
			if project {
				cwd, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("get working directory: %w", err)
				}
				dir = filepath.Join(cwd, ".ize", "templates")
			} else {
				var err error
				if dir, err = scaffold.UserTemplateDir(); err != nil {
					return err
				}
			}
			if err := InstallTemplates(dir, force); err != nil {
				return err
			}
			fmt.Println("Run `ize list` to see your templates and `ize new hello --dry-run` to try one.")
			return nil
		},
	}
	cmd.Flags().BoolP(forceFlag, "f", false, "overwrite starter templates that already exist")
	cmd.Flags().Bool(projectFlag, false, "install into .ize/templates in the current folder")
	return cmd
}

// InstallTemplates copies each bundled starter into dir. A starter that
// already exists is kept unless force is set.
func InstallTemplates(dir string, force bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	entries, err := fs.ReadDir(templates.FS, startersDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		dst := filepath.Join(dir, e.Name())
		if _, err := os.Stat(dst); err == nil && !force {
			fmt.Printf("skipped %s (already exists, use --force to overwrite)\n", dst)
			continue
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := copyStarter(path.Join(startersDir, e.Name()), dir); err != nil {
			return err
		}
		utils.LogDone("installed " + dst)
	}
	return nil
}

func copyStarter(src, dir string) error {
	return fs.WalkDir(templates.FS, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(p, startersDir+"/")))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := templates.FS.ReadFile(p)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
		return nil
	})
}

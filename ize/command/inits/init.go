package inits

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/samderlust/izetool/ize/templates"
	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

const forceFlag = "force"

// InitIzeTool creates the template folder and copies the starter templates.
func InitIzeTool() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init",
		Short: "create templates folder",
		Long:  "create the templates folder (~/" + utils.TemplateDirName + ") and copy the starter templates into it",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			force, _ := cmd.Flags().GetBool(forceFlag)
			dir, err := utils.TemplateDir()
			if err != nil {
				return err
			}
			return InstallTemplates(dir, force)
		},
	}
	cmd.Flags().BoolP(forceFlag, "f", false, "overwrite starter templates that already exist")
	return cmd
}

// InstallTemplates writes the bundled templates into dir. Existing files are
// kept unless force is set.
func InstallTemplates(dir string, force bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}

	return fs.WalkDir(templates.FS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		dst := filepath.Join(dir, path)
		if _, statErr := os.Stat(dst); statErr == nil && !force {
			fmt.Printf("skipped %s (already exists, use --force to overwrite)\n", dst)
			return nil
		} else if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
			return statErr
		}
		data, err := templates.FS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", dst, err)
		}
		utils.LogDone("created " + dst)
		return nil
	})
}

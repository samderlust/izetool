// Package inits implements `ize init`.
package inits

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/samderlust/izetool/ize/scaffold"
	"github.com/samderlust/izetool/ize/templates"
	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

const startersDir = "starters"

// InitIzeTool installs the starter templates and official packs.
func InitIzeTool() *cobra.Command {
	var (
		force, project, list bool
		packs                []string
	)
	cmd := &cobra.Command{
		Use:   "init",
		Short: "install the starter templates and official packs",
		Long: `Install the starter templates into your template folder
(~/.config/ize/templates), or with --project into .ize/templates in the
current folder so they can be committed and shared with a team.

--pack also installs an official template pack (see --list).`,
		Example: `  ize init
  ize init --pack flutter --pack go
  ize init --pack all --project
  ize init --list`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			if list {
				for _, p := range templates.Packs() {
					fmt.Fprintf(out, "%-8s %s\n", p, strings.Join(templates.PackTemplates(p), ", "))
				}
				return nil
			}
			if slices.Contains(packs, "all") {
				packs = templates.Packs()
			}
			for _, p := range packs {
				if !slices.Contains(templates.Packs(), p) {
					return fmt.Errorf("unknown pack %q (available: %s)", p, strings.Join(templates.Packs(), ", "))
				}
			}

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
			for _, p := range packs {
				if err := InstallPack(p, dir, force); err != nil {
					return err
				}
			}
			fmt.Fprintln(out, "Run `ize list` to see your templates and `ize new hello --dry-run` to try one.")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "overwrite templates that already exist")
	cmd.Flags().BoolVar(&project, "project", false, "install into .ize/templates in the current folder")
	cmd.Flags().StringSliceVar(&packs, "pack", nil, "also install an official pack (repeatable, or \"all\")")
	cmd.Flags().BoolVar(&list, "list", false, "list the official packs and exit")
	return cmd
}

// InstallTemplates copies each bundled starter into dir. A starter that
// already exists is kept unless force is set.
func InstallTemplates(dir string, force bool) error {
	return installFrom(startersDir, dir, force)
}

// InstallPack copies each template of an official pack into dir.
func InstallPack(pack, dir string, force bool) error {
	return installFrom(path.Join("packs", pack), dir, force)
}

func installFrom(root, dir string, force bool) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	entries, err := fs.ReadDir(templates.FS, root)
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
		if err := copyEmbedded(path.Join(root, e.Name()), dst); err != nil {
			return err
		}
		utils.LogDone("installed " + dst)
	}
	return nil
}

// copyEmbedded copies the embedded file or folder src to dst.
func copyEmbedded(src, dst string) error {
	return fs.WalkDir(templates.FS, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(dst, filepath.FromSlash(strings.TrimPrefix(strings.TrimPrefix(p, src), "/")))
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

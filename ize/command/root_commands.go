// Package command assembles the ize command tree.
package command

import (
	"github.com/samderlust/izetool/ize/command/add"
	"github.com/samderlust/izetool/ize/command/flutter"
	"github.com/samderlust/izetool/ize/command/goencap"
	"github.com/samderlust/izetool/ize/command/inits"
	"github.com/samderlust/izetool/ize/command/list"
	"github.com/samderlust/izetool/ize/command/make"
	"github.com/samderlust/izetool/ize/command/newcmd"
	"github.com/samderlust/izetool/ize/command/strinjson"
	"github.com/samderlust/izetool/ize/command/update"
	"github.com/spf13/cobra"
)

// RootCommand builds the ize command tree.
func RootCommand(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "ize",
		Short:        "Generate projects and code from templates",
		Long:         "ize generates projects, features and files from folder templates, for any language.",
		Version:      version,
		SilenceUsage: true,
	}

	cmd.SetVersionTemplate("ize CLI {{.Version}}\n")
	cmd.AddCommand(newcmd.New())
	cmd.AddCommand(list.List())
	cmd.AddCommand(add.Add())
	cmd.AddCommand(update.Update())
	cmd.AddCommand(inits.InitIzeTool())
	cmd.AddCommand(make.Make())
	cmd.AddCommand(flutter.Cmd())
	cmd.AddCommand(goencap.Encap())
	cmd.AddCommand(strinjson.Command())

	return cmd
}

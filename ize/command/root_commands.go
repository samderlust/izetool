package command

import (
	"github.com/samderlust/izetool/ize/command/flutter"
	"github.com/samderlust/izetool/ize/command/goencap"
	"github.com/samderlust/izetool/ize/command/inits"
	"github.com/samderlust/izetool/ize/command/make"
	"github.com/samderlust/izetool/ize/command/strinjson"
	"github.com/spf13/cobra"
)

// RootCommand builds the ize command tree.
func RootCommand(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:          "ize",
		Short:        "Tools to help you push up progress",
		Version:      version,
		SilenceUsage: true,
	}

	cmd.SetVersionTemplate("ize CLI {{.Version}}\n")
	cmd.AddCommand(inits.InitIzeTool())
	cmd.AddCommand(flutter.FlutterCmd())
	cmd.AddCommand(make.Make())
	cmd.AddCommand(goencap.Encap())
	cmd.AddCommand(strinjson.StrinJson())

	return cmd
}

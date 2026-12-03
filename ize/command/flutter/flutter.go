package flutter

import (
	"github.com/spf13/cobra"
)

// FlutterCmd groups the Flutter subcommands.
func FlutterCmd() *cobra.Command {
	flutterCmd := &cobra.Command{
		Use:   "flutter",
		Short: "command lines for Flutter",
	}
	flutterCmd.AddCommand(FlutterCreate())
	flutterCmd.AddCommand(UploadKeystore())
	flutterCmd.AddCommand(FlutterFeature())
	return flutterCmd
}

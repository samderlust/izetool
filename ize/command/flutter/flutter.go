// Package flutter holds the Flutter-specific commands.
package flutter

import (
	"github.com/spf13/cobra"
)

// Cmd groups the Flutter subcommands.
func Cmd() *cobra.Command {
	flutterCmd := &cobra.Command{
		Use:   "flutter",
		Short: "command lines for Flutter",
	}
	flutterCmd.AddCommand(Create())
	flutterCmd.AddCommand(UploadKeystore())
	flutterCmd.AddCommand(Feature())
	return flutterCmd
}

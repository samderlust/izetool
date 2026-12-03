package flutter

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/samderlust/izetool/ize/utils"
	"github.com/spf13/cobra"
)

// featureNameRe matches a Dart file-name-safe feature name (snake_case).
var featureNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// FlutterFeature creates a feature folder under lib/features.
func FlutterFeature() *cobra.Command {
	return &cobra.Command{
		Use:   "feature <name>",
		Short: "create a feature folder in lib/features",
		Long:  "create lib/features/<name> with domain, presentation, application and infrastructure layers",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			return utils.TaskWrapper(
				fmt.Sprintf("Creating Flutter feature: %s", name),
				func() error { return createFeatureFolders(cwd, name) },
			)
		},
	}
}

func createFeatureFolders(root, name string) error {
	if !featureNameRe.MatchString(name) {
		return fmt.Errorf("invalid feature name %q: use snake_case (lowercase letters, digits, underscores)", name)
	}

	featurePath := filepath.Join(root, "lib", "features", name)
	featureFiles := map[string][]string{
		"domain":         {".dart", "_facade.dart"},
		"presentation":   {"_screen.dart"},
		"application":    {"_providers.dart"},
		"infrastructure": {"_repo.dart"},
	}

	for component, suffixes := range featureFiles {
		for _, suffix := range suffixes {
			if err := utils.TouchFile(filepath.Join(featurePath, component, name+suffix)); err != nil {
				return err
			}
		}
	}
	return nil
}

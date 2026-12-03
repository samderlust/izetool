// Package strinjson extracts string literals from Dart files into an i18n
// JSON file.
package strinjson

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/iancoleman/strcase"
	"github.com/spf13/cobra"
)

const (
	inputFlag  = "input"
	outputFlag = "output"
	dirKeyFlag = "dir-key"
	maxKeyLen  = 30
)

// Command builds the strinjson command.
func Command() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "strinjson",
		Short: "extract Dart strings into an i18n JSON file",
		Long: `Extract the string literals of Dart files into a JSON object keyed by
lowerCamelCase.

With --input set to a .dart file, only that file is read and the result is
written next to it as <name>.json. Otherwise every .dart file under --input
(default: the current folder) is read and the result is written to
<folder>.i18n.json. With --dir-key, strings are grouped by the name of the
folder that holds each file.`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			input, _ := cmd.Flags().GetString(inputFlag)
			output, _ := cmd.Flags().GetString(outputFlag)
			dirKey, _ := cmd.Flags().GetBool(dirKeyFlag)
			// "dirKey" as a bare argument is kept for older scripts.
			dirKey = dirKey || slices.Contains(args, "dirKey")

			root := input
			if root == "" {
				root = "."
			}
			root, err := filepath.Abs(root)
			if err != nil {
				return err
			}
			info, err := os.Stat(root)
			if err != nil {
				return err
			}

			if !info.IsDir() {
				if output == "" {
					output = strings.TrimSuffix(root, filepath.Ext(root)) + ".json"
				}
				texts, err := readDartFile(root)
				if err != nil {
					return err
				}
				dict := map[string]any{}
				merge(dict, texts)
				return writeJSON(dict, output)
			}

			if output == "" {
				output = filepath.Base(root) + ".i18n.json"
			}
			dict, err := collectDir(root, dirKey)
			if err != nil {
				return err
			}
			return writeJSON(dict, output)
		},
	}

	cmd.Flags().StringP(inputFlag, "i", "", "a .dart file or a folder to scan (default: current folder)")
	cmd.Flags().StringP(outputFlag, "o", "", "output JSON file")
	cmd.Flags().Bool(dirKeyFlag, false, "group strings by the folder each file is in")
	return cmd
}

func collectDir(root string, dirKey bool) (map[string]any, error) {
	dict := map[string]any{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".dart" {
			return nil
		}
		texts, err := readDartFile(path)
		if err != nil || len(texts) == 0 {
			return err
		}
		if !dirKey {
			merge(dict, texts)
			return nil
		}
		key := strcase.ToLowerCamel(filepath.Base(filepath.Dir(path)))
		group, ok := dict[key].(map[string]any)
		if !ok {
			group = map[string]any{}
			dict[key] = group
		}
		merge(group, texts)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", root, err)
	}
	return dict, nil
}

func readDartFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	texts, err := extractStrings(f)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return texts, nil
}

var (
	stringRe    = regexp.MustCompile(`("[^"]*"|'[^']*')`)
	keyRe       = regexp.MustCompile(`(ValueKey|GlobalKey|Key)\([^)]*\)`)
	routeRe     = regexp.MustCompile(`(?i)routeName\s*=\s*['"][^'"]*['"]`)
	loggerRe    = regexp.MustCompile(`(Logger|log|_log\.[a-zA-Z]+)\([^)]*\)`)
	decoratorRe = regexp.MustCompile(`^\s*@[A-Za-z]+\(`)
)

// extractStrings returns the user-facing string literals of Dart source,
// keyed by their lowerCamelCase form. Lines with imports, interpolation,
// asset paths, comments, keys, route names, logging or annotations are
// skipped, as are strings containing "_".
func extractStrings(r io.Reader) (map[string]string, error) {
	texts := map[string]string{}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "import ") || strings.HasPrefix(trimmed, "export ") ||
			strings.HasPrefix(trimmed, "part ") || strings.Contains(line, "$") ||
			strings.Contains(line, "assets/") || strings.Contains(line, "//") {
			continue
		}
		if keyRe.MatchString(line) || routeRe.MatchString(line) ||
			loggerRe.MatchString(line) || decoratorRe.MatchString(line) {
			continue
		}

		for _, m := range stringRe.FindAllString(line, -1) {
			t := m[1 : len(m)-1]
			if t == "" || strings.Contains(t, "_") {
				continue
			}
			k := strcase.ToLowerCamel(t)
			if k == "" {
				continue
			}
			if rs := []rune(k); len(rs) > maxKeyLen {
				k = string(rs[:maxKeyLen])
			}
			addUnique(texts, k, t)
		}
	}
	return texts, scanner.Err()
}

// addUnique stores val under key. If key already holds a different value, a
// numbered key (key2, key3, ...) is used instead.
func addUnique[V comparable](m map[string]V, key string, val V) {
	k := key
	for n := 2; ; n++ {
		cur, ok := m[k]
		if !ok {
			m[k] = val
			return
		}
		if cur == val {
			return
		}
		k = fmt.Sprintf("%s%d", key, n)
	}
}

func merge(dst map[string]any, src map[string]string) {
	keys := make([]string, 0, len(src))
	for k := range src {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		addUnique(dst, k, any(src[k]))
	}
}

func writeJSON(data map[string]any, output string) error {
	f, err := os.Create(output)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		_ = f.Close()
		return fmt.Errorf("write %s: %w", output, err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("wrote %d entries to %s\n", len(data), output)
	return nil
}

// Package templates holds the templates that `ize init` installs. They are
// embedded so the binary works without the source checkout.
package templates

import (
	"embed"
	"io/fs"
	"sort"
)

// FS holds the starters under "starters/" (one folder or .json file per
// template) and the official packs under "packs/<pack>/<template>/".
//
//go:embed all:starters all:packs
var FS embed.FS

// Packs returns the names of the official packs, sorted.
func Packs() []string {
	entries, _ := fs.ReadDir(FS, "packs")
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// PackTemplates returns the template names in pack, sorted.
func PackTemplates(pack string) []string {
	entries, _ := fs.ReadDir(FS, "packs/"+pack)
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

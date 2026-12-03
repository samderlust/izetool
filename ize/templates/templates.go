// Package templates holds the starter templates that `ize init` installs.
// They are embedded so the binary works without the source checkout.
package templates

import "embed"

// FS holds the starters under "starters/": one folder or .json file per
// template.
//
//go:embed all:starters
var FS embed.FS

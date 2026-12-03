// Package templates holds the starter templates that `ize init` copies into
// the user's template folder. They are embedded so the binary works without
// the source checkout.
package templates

import "embed"

// FS contains every bundled *.json template.
//
//go:embed *.json
var FS embed.FS

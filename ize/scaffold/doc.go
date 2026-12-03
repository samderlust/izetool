// Package scaffold renders project and code templates.
//
// A template is a folder. Every file and folder in it is copied to the
// destination, except the ize.yaml manifest, .git and paths matched by the
// manifest's exclude patterns. Path segments may contain Go template
// actions such as {{.name | snake}}; a segment that renders to an empty
// string is skipped together with everything below it, which makes files
// and folders conditional. Files ending in .tmpl have their contents
// rendered and the suffix removed; all other files are copied verbatim.
//
// Legacy JSON templates (a map of folder paths to child names, with
// {{s1}}-style placeholders) are still supported.
package scaffold

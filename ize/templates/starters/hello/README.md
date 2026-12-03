# hello starter

A small template that shows what ize templates can do. Copy it to start your
own; this README is excluded from the output by `exclude` in `ize.yaml`.

- `ize.yaml` declares the variables ize asks for.
- `{{.name}}/` is a folder named after the `name` variable.
- `{{if .with_tests}}tests{{end}}/` is created only when `with_tests` is yes.
- Files ending in `.tmpl` are rendered with Go templates and lose the suffix.
- Other files, like `.editorconfig`, are copied as they are.

Try it: `ize new hello --dry-run`

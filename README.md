# ize

`ize` generates projects, features and files from folder templates, for any
language. It is a single binary with no runtime to install.

- **Templates are folders.** Write the files you want, put variables in
  names and contents, and add an `ize.yaml` to ask for values.
- **Share templates with your repo.** Commit them to `.ize/templates` and
  everyone on the team gets the same generators.
- **Safe by default.** `--dry-run` shows the plan first, and nothing is
  replaced unless you say so.

```text
$ ize new hello --dry-run
Project name: my-app
Display title [MyApp]:
Author: Sam
License (MIT, Apache-2.0) [MIT]:
Add a tests folder? (y/n) [n]: y
hello → /home/sam/code
  create    my-app/
  create    my-app/.editorconfig
  create    my-app/LICENSE
  create    my-app/README.md
  create    my-app/tests/
  create    my-app/tests/.gitkeep
dry run: nothing was written
```

Supported: Linux, macOS.

## Install

Download a binary from the [releases page](https://github.com/samderlust/izetool/releases), or with Go 1.26+:

```bash
go install github.com/samderlust/izetool/ize@latest
```

Then install the starter templates:

```bash
ize init
```

## Usage

```bash
ize list                                  # templates you can use
ize new hello                             # ask for variables, then generate
ize new hello my-app name=my_app --yes    # into ./my-app, defaults for the rest
ize gen component name=user_card -n       # gen is an alias; -n is --dry-run
ize new ./path/to/template                # use a template folder directly
```

| Flag | Meaning |
| --- | --- |
| `--var key=value` | Set a variable (same as a `key=value` argument). |
| `-y`, `--yes` | Don't ask; use defaults for missing variables. Also the behaviour without a terminal, e.g. in CI. |
| `-n`, `--dry-run` | Print the plan without writing. |
| `-f`, `--force` | Overwrite existing files whose content differs. |
| `--skip-existing` | Keep existing files whose content differs. |

Without `--force` or `--skip-existing`, ize stops before writing anything if a
file would be replaced. Files that already have the same content are left
alone.

## Where templates live

Searched in this order; the first match wins:

1. `.ize/templates/` in the current folder or a parent, for templates shared
   with a repo. `ize init --project` creates it.
2. `~/.config/ize/templates/` (or `$XDG_CONFIG_HOME/ize/templates/`) for
   your own templates. `ize init` installs the starters here.
3. `~/ize_templates/`, where older versions of ize kept templates.

## Writing templates

See [docs/templates.md](docs/templates.md). In short:

```text
component/
├── ize.yaml
└── {{.name | snake}}/
    ├── {{.name | snake}}.dart.tmpl
    └── {{if .with_test}}{{.name | snake}}_test.dart{{end}}.tmpl
```

```yaml
# ize.yaml
description: A widget with an optional test
variables:
  - name: name
    prompt: Component name
    required: true
  - name: with_test
    type: bool
    default: true
```

## Other commands

| Command | Usage |
| --- | --- |
| flutter create | `ize flutter create <name> [--template=<template>]`: run `flutter create`, then apply a template inside the project. |
| flutter feature | `ize flutter feature <name>`: create `lib/features/<name>` with domain, presentation, application and infrastructure layers. |
| flutter uploadkeystore | `ize flutter uploadkeystore [--keystore=~/upload-keystore.jks]`: create an Android upload keystore, write `android/key.properties` and add release signing to the Gradle file. Safe to run again. |
| strinjson | `ize strinjson [--input=<file or folder>] [--dir-key]`: extract string literals from `.dart` files into an i18n JSON file. |
| goencap | `ize goencap --file=model.go [--type=user]`: generate getters, setters and an interface for unexported struct fields. |
| make | Deprecated: `ize make <template> --name=a,b` is `ize new <template> s1=a s2=b`. |

Run `ize <command> --help` for details.

## Development

```bash
make test   # go test -race ./...
make lint   # golangci-lint run
make build  # bin/ize
```

Releases are built by GoReleaser when a `v*` tag is pushed.

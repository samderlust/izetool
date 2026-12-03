# ize

`ize` generates projects, features and files from folder templates, for any
language. It is a single binary with no runtime to install.

- **Templates are folders.** Write the files you want, put variables in
  names and contents, and add an `ize.yaml` to ask for values.
- **Share templates with your repo.** Commit them to `.ize/templates` and
  everyone on the team gets the same generators.
- **Use templates straight from git.** `ize new gh:owner/repo` works with
  GitHub, GitLab and any git URL, including private repos.
- **Wire new code in.** Generators can insert routes, exports and imports
  into existing files at marker comments, and run commands like
  `go mod tidy` afterwards.
- **Safe by default.** `--dry-run` shows the plan first, nothing is
  replaced unless you say so, and commands from templates you got from git
  are confirmed before they run.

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

Supported: Linux, macOS, Windows.

## Install

Download a binary from the [releases page](https://github.com/samderlust/izetool/releases), or with Go 1.26+:

```bash
go install github.com/samderlust/izetool/ize@latest
```

Then install the starter templates, and any [official packs](docs/packs.md)
you want:

```bash
ize init                        # starters only
ize init --pack flutter,go      # plus packs: flutter, go, react, node or all
ize init --list                 # what each pack contains
```

Shell completion: `ize completion bash|zsh|fish|powershell` prints a
script; see `ize completion <shell> --help` for where to put it. For example:

```bash
ize completion zsh > "${fpath[1]}/_ize"
```

## Usage

```bash
ize list                                  # templates you can use
ize new hello                             # ask for variables, then generate
ize new hello my-app name=my_app --yes    # into ./my-app, defaults for the rest
ize gen component name=user_card -n       # gen is an alias; -n is --dry-run
ize new ./path/to/template                # use a template folder directly
ize new gh:owner/repo/path@v1 my-app      # use a template from git
ize add gh:owner/templates                # install a template or a whole pack
ize update                                # reinstall templates added with ize add
```

| Flag | Meaning |
| --- | --- |
| `--var key=value` | Set a variable (same as a `key=value` argument). |
| `-y`, `--yes` | Don't ask; use defaults for missing variables. Also the behaviour without a terminal, e.g. in CI. |
| `-n`, `--dry-run` | Print the plan without writing. |
| `-f`, `--force` | Overwrite existing files whose content differs. |
| `--skip-existing` | Keep existing files whose content differs. |
| `--run-hooks` | Run the template's commands without asking (for templates from git). |
| `--no-hooks` | Don't run the template's commands. |

Without `--force` or `--skip-existing`, ize asks what to do for each file
whose content differs (overwrite, skip, or the same for all the rest, or
abort). Without a terminal it stops before writing anything instead. Files
that already have the same content are left alone.

## Where templates live

Searched in this order; the first match wins:

1. `.ize/templates/` in the current folder or a parent, for templates shared
   with a repo. `ize init --project` creates it.
2. `~/.config/ize/templates/` (or `$XDG_CONFIG_HOME/ize/templates/`) for
   your own templates. `ize init` installs the starters here.
3. `~/ize_templates/`, where older versions of ize kept templates.

### Templates from git

Any template command accepts a git reference instead of a name:

| Reference | Example |
| --- | --- |
| `gh:owner/repo[/path][@ref]` | `gh:acme/templates/go-service@v1` |
| `gl:owner/repo[/path][@ref]` | `gl:acme/templates@main` |
| `<git url>[//path][@ref]` | `git@github.com:acme/templates.git//react@v2` |

`@ref` is a branch, tag or commit; without it the default branch is used.
ize runs your `git`, so SSH keys and credential helpers work for private
repositories. Repositories are cached (in `$IZE_CACHE_DIR` or your user
cache folder) and the cached copy is used when fetching fails, for
example offline.

`ize new <reference>` fetches and uses a template once. `ize add <reference>`
installs it into your template folder (`--project` for `.ize/templates`)
so you can use it by name. A folder with an `ize.yaml` is one template; a
folder without one installs every subfolder that has one, so a single
repository can be a pack. ize records where each template came from, so
`ize update [name...]` (`--project` for `.ize/templates`) fetches them
again and replaces the installed copies.

## Writing templates

See [docs/templates.md](docs/templates.md). In short:

```text
component/
├── ize.yaml
└── {{.file}}/
    ├── {{.file}}.dart.tmpl
    └── {{if .with_test}}{{.file}}_test.dart{{end}}.tmpl
```

```yaml
# ize.yaml
description: A widget with an optional test
variables:
  - name: name
    prompt: Component name
    required: true
  - name: file                            # file names can't contain | on Windows,
    default: "{{ .name | snake }}"        # so derive names in variables
  - name: with_test
    type: bool
    default: true
inject:                                   # wire it into an existing file
  - path: lib/components/components.dart
    at: end
    content: "export '{{ .name | snake }}/{{ .name | snake }}.dart';"
hooks:
  post:
    - run: dart format lib/components     # run after generating
```

## Other commands

| Command | Usage |
| --- | --- |
| flutter create | `ize flutter create <name> [--template=<template>]`: run `flutter create`, then apply a template inside the project. |
| flutter feature | `ize flutter feature <name>`: create `lib/features/<name>` with domain, presentation, application and infrastructure layers. The `flutter` pack's `flutter-feature` template does the same with starter code you can edit. |
| flutter uploadkeystore | `ize flutter uploadkeystore [--keystore=~/upload-keystore.jks]`: create an Android upload keystore, write `android/key.properties` and add release signing to the Gradle file. Safe to run again. |
| strinjson | `ize strinjson [--input=<file or folder>] [--dir-key]`: extract string literals from `.dart` files into an i18n JSON file. |
| make | Deprecated: `ize make <template> --name=a,b` is `ize new <template> s1=a s2=b`. |
| goencap | Deprecated and hidden; will be removed. Generates getters, setters and an interface for unexported struct fields. |

Run `ize <command> --help` for details.

## Development

```bash
make test   # go test -race ./...
make lint   # golangci-lint run
make build  # bin/ize
```

Releases are built by GoReleaser when a `v*` tag is pushed.

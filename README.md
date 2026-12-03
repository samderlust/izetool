# izetool

`ize` is a command-line toolbox that saves time on boilerplate: it creates
folders and files from your own JSON templates, scaffolds Flutter projects
and features, sets up Android release signing, generates Go accessors and
extracts Dart strings for i18n.

Supported: Linux, macOS.

## Install

Download a binary from the [releases page](https://github.com/samderlust/izetool/releases), or with Go 1.26+:

```bash
go install github.com/samderlust/izetool/ize@latest
```

From a clone, `make install` does the same with the version stamped in.

Then create the template folder `~/ize_templates` with the starter templates:

```bash
ize init
```

`ize init` keeps templates you already have; `ize init --force` overwrites them.

## Templates

A template is a JSON file in `~/ize_templates`. Each key is a folder path and
its value lists what goes inside: names with a `.` become empty files,
everything else becomes a folder. Existing files are never overwritten.

```json
{
  "{{s1}}": ["{{s1}}_screen.dart", "widgets"],
  "{{s1}}/widgets": ["{{s2}}.dart"]
}
```

`{{s1}}`, `{{s2}}`, ... are replaced, in order, by the values of `--name`.

## Commands

| Command | Usage | Notes |
| --- | --- | --- |
| init | `ize init [--force]` | Create `~/ize_templates` with the starter templates. |
| make | `ize make <template> --name=a,b` | Create the template in the current folder. `<template>` is the file name without `.json`. |
| flutter create | `ize flutter create <name> [--template=<template>]` | Run `flutter create`, then apply the template (default `example`) inside the new project. |
| flutter feature | `ize flutter feature <name>` | Create `lib/features/<name>` with `domain`, `presentation`, `application` and `infrastructure` layers. `<name>` must be snake_case. |
| flutter uploadkeystore | `ize flutter uploadkeystore [--keystore=~/upload-keystore.jks]` | Run from a Flutter project root. Creates the upload keystore (needs `keytool` from a JDK) unless it exists, writes `android/key.properties` (mode 600, added to `android/.gitignore`) and adds release signing to `android/app/build.gradle` or `build.gradle.kts`. Safe to run again. |
| goencap | `ize goencap --file=model.go [--type=user]` | Generate getters, setters and an interface for unexported struct fields into `model_encap.go`. Works with `//go:generate ize goencap`. |
| strinjson | `ize strinjson [--input=<file or folder>] [--output=<file>] [--dir-key]` | Extract string literals from `.dart` files into an i18n JSON file. `--dir-key` groups strings by folder. |

Run `ize <command> --help` for details.

## Development

```bash
make test   # go test -race ./...
make lint   # golangci-lint run
make build  # bin/ize
```

Releases are built by GoReleaser when a `v*` tag is pushed.

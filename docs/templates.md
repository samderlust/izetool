# Writing templates

A template is a folder. Running `ize new <template>` copies everything in it
to the destination, rendering variables on the way.

## Layout

```text
my-template/
├── ize.yaml                 # optional: variables and excludes
├── README.md                # copied too, unless excluded
└── {{.name}}/
    ├── main.go.tmpl         # contents rendered, saved as main.go
    ├── .github/ci.yml       # copied as it is
    └── {{if .docs}}docs{{end}}/
        └── index.md
```

Not copied: `ize.yaml` at the top of the template, any `.git` folder, and
paths matched by `exclude`.

## Names

Every file and folder name can use [Go template](https://pkg.go.dev/text/template)
actions: `{{.name}}`, `{{.name | pascal}}`.

- A name that renders to nothing is skipped, with everything inside it. Put
  the whole name inside the condition: `{{if .docs}}guide.md{{end}}`, not
  `{{if .docs}}guide{{end}}.md`, which would leave a file called `.md`.
- A name may render to several folders: with `package` set to `com/example`,
  `src/{{.package}}/App.java` becomes `src/com/example/App.java`.
- A name may not point outside the destination (`..` is rejected).

## Contents

Only files whose name ends in `.tmpl` are rendered; the suffix is removed.
Other files are copied byte for byte, so `${{ github.sha }}` in a workflow or
`{{ }}` in a Vue file is safe.

```go
// handler.go.tmpl
package {{ .name | snake }}

type {{ .name | pascal }}Handler struct{}
```

Using a variable the template doesn't have is an error, so typos are caught.

## Helpers

| Helper | `user card` becomes |
| --- | --- |
| `snake` | `user_card` |
| `camel` | `userCard` |
| `pascal` | `UserCard` |
| `kebab` | `user-card` |
| `constant` | `USER_CARD` |
| `upper`, `lower` | `USER CARD`, `user card` |

Everything in Go templates works too: `{{if}}`, `{{else}}`, `{{range}}`,
`eq`, `ne`, `and`, `or`, `printf`.

## ize.yaml

```yaml
name: component
description: A widget with an optional test    # shown by `ize list`
variables:
  - name: name                 # used as {{.name}}; letters, digits, _
    prompt: Component name     # question shown to the user
    required: true             # string only: empty is not accepted
    pattern: ^[a-z][a-z0-9_]*$ # string only: answer must match
  - name: class
    default: "{{ .name | pascal }}Widget"   # defaults can use earlier variables
  - name: state
    type: choice
    choices: [stateless, stateful]          # default: the first choice
  - name: with_test
    type: bool                              # yes/no; use in {{if .with_test}}
    default: true
exclude:
  - README.md                  # path.Match patterns, relative to the template
  - docs                       # a folder is excluded with its contents
```

Variables are asked in order. Values given on the command line
(`name=user_card` or `--var name=user_card`) are not asked. Passing a variable
the template doesn't declare is an error, unless the template has no
`variables` at all.

## Sharing templates with a repo

```bash
ize init --project        # creates .ize/templates with the starters
```

Commit `.ize/templates`. Anyone running `ize` inside the repo, in any
subfolder, sees those templates first.

## Publishing templates

Push the template folder to a git repository; others can then run

```bash
ize new gh:you/repo          # template at the repository root
ize new gh:you/repo/path@v1  # template in a subfolder, at tag v1
```

To publish several templates, put each in its own subfolder with an
`ize.yaml`. `ize add gh:you/repo` installs all of them. Tag releases so
users can pin a version with `@tag`.

A README or other files at the repository root are not installed or
generated: `ize add` copies only the template folders, and a template at
the root should list them in `exclude`.

## JSON templates

Templates from older versions of ize still work: a `.json` file mapping
folder paths to child names, where names with a `.` are empty files and
`{{s1}}`, `{{s2}}`, ... are replaced by variables `s1`, `s2`:

```json
{ "{{s1}}": ["{{s1}}_screen.dart", "widgets"] }
```

```bash
ize new screens s1=profile
```

JSON templates never change existing files.

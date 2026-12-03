# Official packs

Packs are sets of templates that ship inside the `ize` binary. Install them
with `ize init`:

```bash
ize init --pack flutter          # one pack
ize init --pack go,react         # several
ize init --pack all --project    # all of them, into .ize/templates
ize init --list                  # packs and their templates
```

Installed templates are ordinary folders: open them in your template folder
(`ize list` shows where) and change them to fit your project. `ize init
--pack <pack> --force` puts back the original files.

Values below are given as `key=value`; anything you leave out is asked for,
or takes its default with `--yes`.

## flutter

### flutter-feature

A feature folder in four layers, with a model, a repository interface and
implementation, a `ChangeNotifier` controller and a screen.

```bash
ize new flutter-feature name=user_profile
```

```text
lib/features/user_profile/
├── domain/user_profile.dart
├── domain/user_profile_repository.dart
├── infrastructure/user_profile_repository_impl.dart
├── application/user_profile_controller.dart
└── presentation/user_profile_screen.dart
```

| Variable | Default | |
| --- | --- | --- |
| `name` | | snake_case feature name |
| `root` | `lib/features` | folder for features |

### flutter-screen

A screen widget, optionally registered as a [go_router](https://pub.dev/packages/go_router) route.

```bash
ize new flutter-screen name=settings stateful=yes add_route=yes
```

| Variable | Default | |
| --- | --- | --- |
| `name` | | snake_case screen name |
| `stateful` | `no` | `StatefulWidget` instead of `StatelessWidget` |
| `dir` | `lib/screens` | folder for screens |
| `add_route` | `no` | add an import and a `GoRoute` to the router file |
| `router` | `lib/router.dart` | the router file |

With `add_route`, the router file needs two marker comments; the import goes
after the first and the route after the second:

```dart
import 'package:go_router/go_router.dart';
// ize:imports

final router = GoRouter(routes: [
  // ize:routes
]);
```

## go

### go-module

A module with a command, an internal package with a test, a Makefile and a
`.gitignore`.

```bash
ize new go-module module=github.com/acme/hello-tool
```

```text
hello-tool/
├── go.mod
├── cmd/hello-tool/main.go
├── internal/app/app.go
├── internal/app/app_test.go
├── Makefile
├── .gitignore
└── README.md
```

| Variable | Default | |
| --- | --- | --- |
| `module` | | module path |
| `name` | last part of `module` | folder and command name |
| `go_version` | `1.24` | the `go` line in go.mod |
| `git_init` | `no` | run `git init` in the new folder |

### go-package

A package with a doc comment and a test file.

```bash
ize new go-package name=store              # internal/store/
ize new go-package name=store dir=pkg      # pkg/store/
```

## react

### react-component

A TypeScript component with an optional CSS module and test, exported from
the components folder's `index.ts`.

```bash
ize new react-component name=Button
ize new react-component name=Card with_css=no test_runner=jest
```

```text
src/components/
├── index.ts                 # export { Button } from './Button';  (appended)
└── Button/
    ├── Button.tsx
    ├── Button.module.css
    ├── Button.test.tsx
    └── index.ts
```

| Variable | Default | |
| --- | --- | --- |
| `name` | | PascalCase component name |
| `dir` | `src/components` | components folder |
| `with_css` | `yes` | add a CSS module |
| `with_test` | `yes` | add a Testing Library test |
| `test_runner` | `vitest` | `vitest` or `jest` |
| `export` | `yes` | append an export to `<dir>/index.ts`, creating it if needed |

## node

### node-api

An HTTP API with Express 5 and TypeScript, run with `tsx` in development.

```bash
ize new node-api name=orders-api port=8080 install=yes
```

```text
orders-api/
├── package.json
├── tsconfig.json
├── src/index.ts             # GET /health
├── .gitignore
└── README.md
```

| Variable | Default | |
| --- | --- | --- |
| `name` | | package and folder name |
| `port` | `3000` | default port (`PORT` overrides it) |
| `install` | `no` | run `npm install` afterwards |

## Contributing a pack

Packs live in [`ize/templates/packs/<pack>/<template>/`](../ize/templates/packs)
and are ordinary templates (see [templates.md](templates.md)). Name Go
source files `*.go.tmpl` so the Go toolchain doesn't compile them, keep `|`
out of file names so they install on Windows, and add a test that renders
the template to `ize/command/inits/packs_test.go`.

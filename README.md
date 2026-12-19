<p align="center"><img src="docs/logo.png" width="160" alt="Ember Studio logo"></p>

# Ember Studio

A desktop IDE for [Firebird](https://firebirdsql.org) developers. A single
native binary for Windows, macOS and Linux. It needs no Firebird client
library, and everything it uses (editor, fonts, workers) ships inside the
binary, so it is meant to work offline.

[Русская версия](README.ru.md)

> **Status: very early (v0.1).** The first version is being tried on real
> work. Expect rough edges and breaking changes. The interface is in Russian
> for now.

## Features

- **Connections.** Profiles with dev/test/prod labels and read-only mode.
  Passwords stay in the OS keyring (Windows Credential Manager, macOS Keychain,
  Secret Service). It speaks the wire protocol directly (SRP, wire encryption),
  so no `fbclient` is needed.
- **Object explorer.** Tables, views, procedures, functions, packages,
  triggers, generators, domains and exceptions, with fuzzy filter and DDL.
- **SQL editor** (Monaco). Explicit transactions (Commit/Rollback, a prompt
  before losing changes), parameters, query plan, history, and a fast grid
  over large results with export.
- **Autocomplete** that knows the schema: tables after `FROM`, columns after
  an alias, package members, joins by foreign keys. Also hover and Ctrl+click
  to the object.
- **Procedure, function, trigger and package editor.** It shows a diff before
  compiling, puts errors on the right line, and warns when someone else
  changed the object on the server.
- **Script runner.** Runs scripts statement by statement with progress,
  cancel and continue-on-error. Reads UTF-8 and WIN1251 files.
- **Visual table editor.** Columns, keys, indexes, CHECK constraints and
  IDENTITY. It produces an ALTER script and blocks changes Firebird cannot make.
- **Data editing** in a grid, saved in one transaction.
- **Import** from CSV, XLSX and DBF, with encoding detection, column mapping,
  UPDATE OR INSERT and a dry run.

### Safety first

Nothing is committed implicitly. Every metadata change goes through a SQL
preview and a confirmation, and work on a `prod` profile asks once more.

## Firebird versions

| Version | Status |
| --- | --- |
| 5.0 | tested on every change |
| 4.0 | supported, covered by the Docker test stand |
| 3.0 | supported, covered by the Docker test stand |

## Install

Download the build for your system from
[Releases](https://github.com/demen1n/ember-studio/releases).

- **Windows 10/11 x64:** the installer, or the zip with a portable
  `ember-studio.exe`. The builds are not signed yet, so SmartScreen may ask
  for confirmation: *More info → Run anyway*.
- **macOS (Apple Silicon and Intel):** unzip and move `Ember Studio.app`
  to Applications. The app is not notarized, so on first start run
  `xattr -dr com.apple.quarantine "/Applications/Ember Studio.app"`.
- **Linux x64:** the tar.gz needs WebKitGTK 4.1 (Ubuntu 24.04+, Debian 13+,
  Fedora 40+). On Ubuntu it ships as `libwebkit2gtk-4.1-0`.

Settings, history and logs live in the user config folder, under
`ember-studio` (`%AppData%` on Windows, `~/Library/Application Support` on
macOS, `~/.config` on Linux).

## Build from source

You need Go (see `go.mod`), Node.js LTS and the
[Wails v2](https://wails.io) CLI:

```sh
go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.2
make build      # build/bin for the current platform
make dev        # live reload
make check      # linters, unit tests, frontend typecheck and lint
```

On Linux install `libgtk-3-dev` and `libwebkit2gtk-4.1-dev`, and add
`TAGS=webkit2_41` to `make` (or `-tags webkit2_41` to `wails build`).

Integration tests need a Firebird server. `make test-int` starts a local
Firebird 5 from `~/fb5`. `make test-int-docker` brings up 3.0, 4.0 and 5.0 in
Docker.

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE).

Ember Studio is an independent project and is not affiliated with the
Firebird Foundation. "Firebird" is a trademark of the Firebird Foundation,
used here only to name the database the tool works with.

<p align="center"><img src="docs/logo.png" width="160" alt="Ember Studio logo"></p>

# Ember Studio

A desktop IDE for [Firebird](https://firebirdsql.org) developers. A single
native binary for Windows, macOS and Linux. It needs no Firebird client
library, and everything it uses (editor, fonts, workers) ships inside the
binary, so it is meant to work offline.

[Русская версия](README.ru.md)

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/sql-dark.png">
  <img src="docs/screenshots/sql.png" alt="SQL editor: a query, its rows and the object tree">
</picture>

> **Status: alpha.** Expect rough edges and breaking changes, and try it on
> test databases first.
> The interface is in Russian for now.

## Features

### SQL editor

- Several query tabs share one explicit transaction: Commit, Rollback, and a
  question before changes are lost.
- Completion that knows the schema: tables, columns after an alias, joins by
  foreign keys, PSQL variables and domains. Hover, and Ctrl+click to the object.
- Snippets of your own in the completion list, and formatting of queries.
- Query plan, and an analysis of the last statement: time, pages and records
  by table.
- Results with a filter and an order by column, exact totals, editing in place, values
  picked from the referenced table (F4), and export to CSV and XLSX.
- Privileges on tables, views and routines, as a list and as GRANT statements.
- Comparison of two results, also of different databases: rows added, removed
  and changed.
- Parameters, also those of `EXECUTE BLOCK`.
- A history of statements kept for years, searched by text and date, in one
  connection or in all of them.

### Tables

![Table editor: columns with types, domains and keys](docs/screenshots/table.png)

- Columns, keys, indexes, CHECK constraints and IDENTITY. The editor builds an
  ALTER script and blocks, with a reason, the changes Firebird cannot make.
- Data in a grid with a filter and totals; edits are saved in one transaction.
  Ranges are pasted from a spreadsheet, files are loaded into BLOBs, pictures
  are shown, everything filtered is exported to CSV and XLSX.
- Import from CSV, XLSX, DBF, fixed-width text and the clipboard: encoding
  detection, column mapping, UPDATE OR INSERT and a dry run.

### Procedures, functions, triggers and packages

![Trigger editor: the whole trigger as text](docs/screenshots/trigger.png)

- A diff before compiling, errors on the right line, and a warning when
  someone else has changed the object on the server.
- Version history: local, and shared through the history table of IBExpert.
  Any version can be compared and taken back.
- A trigger is edited as text or in a form.

### Comparing databases

![Comparison: the list of differences and the DDL of both databases](docs/screenshots/compare.png)

- The structure of two databases, or of a database and a script: a report by
  object with the DDL side by side.
- A synchronization script in a working order, with dangerous statements
  marked and impossible ones explained. It only opens in the editor: you run it.

### And also

- **Connections.** Profiles with dev/test/prod labels and a read-only mode.
  Passwords stay in the OS keyring. Idle connections are kept in use, and lost
  ones are restored.
- **Backups** of the local data once a day: connections without passwords,
  settings, tabs and the history. The folder is yours to choose, and a copy is
  restored from the same dialog. Texts of tabs are copied as they are, with any
  password typed in the SQL.
- **Search** in the texts of procedures, triggers and views, in columns,
  defaults, constraints and descriptions, with regular expressions.
- **Monitoring** of attachments, transactions and statements; an
  attachment can be closed and a statement cancelled.
- **Script runner** with progress, cancel and continue-on-error; UTF-8 and
  WIN1251 files.
- Light and dark themes, a choice of fonts and of the date format.

No `fbclient` is needed: the program speaks the wire protocol itself, with SRP
and wire encryption. The status bar shows whether the connection is encrypted,
and a profile can require it.

### Keys

| Key | Action |
| --- | --- |
| F9 | Run the statement at the cursor or the selection; in the procedure editor, call the procedure |
| Ctrl+F9 | Prepare it: check and show the plan without running |
| Ctrl+Alt+C, Ctrl+Alt+R | Commit, Rollback |
| Ctrl+P, Ctrl+Shift+P | Jump to an open tab or an object, command palette |
| Alt+G, Ctrl+G | Go to a line by its number |
| Alt+Shift+F | Format the queries of the text or of the selection |
| Ctrl+Space, then Shift+↓, Shift+↑ | Mark several columns in the completion list; Enter inserts them all |
| Alt+←, Alt+→ | Back and forward over the tabs and objects shown before |
| Ctrl+Shift+F | Search in metadata |
| Ctrl+T, Ctrl+W | New query tab, close the tab |
| Ctrl+Tab, Ctrl+Shift+Tab | Next tab, previous tab |
| Ctrl+E | List of the open tabs: search by name or by the text of a query; Enter at once goes to the tab shown before |
| Ctrl+Shift+T | Reopen the tab closed last |
| F4 | Pick a value from the referenced table |

### Safety first

Nothing is committed implicitly. Every metadata change goes through a SQL
preview and a confirmation, and work on a `prod` profile asks once more.

## Firebird versions

| Version | Status |
| --- | --- |
| 5.0 | supported |
| 4.0 | supported |
| 3.0 | supported |

Integration tests run on all three for every pull request.

## Install

Download the build for your system from
[Releases](https://github.com/demen1n/ember-studio/releases).

- **Windows 10/11 x64:** the installer, or the zip with a portable
  `ember-studio.exe`. The builds are not signed, so Windows does not know the
  publisher and SmartScreen warns on the first start: *More info → Run
  anyway*. Download only from the Releases page; to be sure of a file, compare
  the output of `Get-FileHash <file>` with `SHA256SUMS` there. The program needs WebView2,
  which Windows 11 has. The installer downloads it when it is missing; without
  internet access run the *Evergreen Standalone Installer* from
  [Microsoft](https://developer.microsoft.com/microsoft-edge/webview2/) first.
- **macOS (Apple Silicon and Intel):** unzip and move `Ember Studio.app`
  to Applications. The app is not notarized, so on first start run
  `xattr -dr com.apple.quarantine "/Applications/Ember Studio.app"`.
- **Linux x64:** the tar.gz needs WebKitGTK 4.1 (Ubuntu 24.04+, Debian 13+,
  Fedora 40+). On Ubuntu it ships as `libwebkit2gtk-4.1-0`.

Settings, history and logs live in the user config folder, under
`ember-studio` (`%AppData%` on Windows, `~/Library/Application Support` on
macOS, `~/.config` on Linux).

The program goes to the network only to your servers, and to GitHub when you
press *Проверить новую версию* in the *О программе* dialog.

## Limitations

- The interface is in Russian.
- Firebird 2.5 and older are not supported, and neither is the embedded mode:
  a `.fdb` file is opened through a server.
- No backup and restore of databases, no management of users, no ER diagrams.
- Windows x64 is the main platform. The builds for macOS and Linux are checked
  less. There are none for Windows or Linux on ARM.
- A result takes up to 1 GB of memory, its BLOBs up to 256 MB: what does not
  fit is read with a query of its own.
- The PSQL debugger stops, and says why, at explicit cursors, `WHEN … DO` and
  a few other constructs.

## Reporting a bug

Open an [issue](https://github.com/demen1n/ember-studio/issues/new/choose), in
English or Russian. The menu *Ember* at the bottom right has what it needs:

- *О программе…* → *Копировать сведения*: the versions of the program, of the
  system and of WebView2;
- *Открыть папку с логами*: `ember-studio.log`, and `crash-….log` after a
  crash.

The log has no passwords, SQL texts, data, server addresses or database paths.
A crash file may quote data, so read it first. Issues are public: leave out the
names of servers and real data.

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

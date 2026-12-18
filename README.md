# bigtui

A keyboard-first terminal workspace for querying BigQuery across projects, built with Go and Charm.

![Offline BigQuery workspace](docs/v1.1/workspace.svg)

[Compact terminal](docs/v1.1/compact.svg) · [Offline recording](docs/v1.1/demo.cast) (play with `asciinema play docs/v1.1/demo.cast`)

**Ctrl+P** opens the command palette. F1 opens help. F2 names a tab. F4 expands results. Toggle Explorer and History with F9 and F10. Drag either faint vertical divider to resize its side panel, or focus the panel and use `Alt+-` or `Alt+=`. Query Editor and Results share the remaining width. Tab cycles through visible panels. In VS Code, run the **bigtui: follow preview tests** task to view the same log as the pane under the preview.

## Install

The latest production release is [v1.0.0](https://github.com/0xjrr/bigtui/releases/latest). Release binaries are standalone; Go is not required to run them.

### Homebrew

```sh
brew tap 0xjrr/bigtui
brew install --cask bigtui
```

### Scoop (Windows)

```powershell
scoop bucket add bigtui https://github.com/0xjrr/scoop-bigtui
scoop install bigtui
```

### WinGet (Windows)

```powershell
winget install --id 0xjrr.bigtui
```

### Debian or Ubuntu

Download the `.deb` package for your architecture from the [release page](https://github.com/0xjrr/bigtui/releases/latest), then install it with:

```sh
sudo apt install ./bigtui_1.0.0_linux_amd64.deb
```

For ARM64 systems, use the `linux_arm64` package instead.

### Fedora, RHEL, or compatible systems

Download the `.rpm` package for your architecture from the [release page](https://github.com/0xjrr/bigtui/releases/latest), then install it with:

```sh
sudo dnf install ./bigtui_1.0.0_linux_amd64.rpm
```

For repository-based updates, add the bigtui RPM repository:

```sh
sudo tee /etc/yum.repos.d/bigtui.repo >/dev/null <<'EOF'
[bigtui]
name=bigtui
baseurl=https://ricardoribeiro.dev/bigtui/rpm
enabled=1
gpgcheck=0
EOF
sudo dnf install bigtui
```

### APT repository

```sh
curl -fsSL https://ricardoribeiro.dev/bigtui/apt/bigtui-archive-keyring.asc \
	| sudo tee /etc/apt/keyrings/bigtui.asc >/dev/null
echo "deb [signed-by=/etc/apt/keyrings/bigtui.asc] https://ricardoribeiro.dev/bigtui/apt stable main" \
	| sudo tee /etc/apt/sources.list.d/bigtui.list >/dev/null
sudo apt update
sudo apt install bigtui
```

### Release archives

Linux and macOS `.tar.gz` archives are available for AMD64 and ARM64. Extract the archive and place the binary on your `PATH`:

```sh
tar -xzf bigtui_1.0.0_linux_amd64.tar.gz
sudo install -m 0755 bigtui /usr/local/bin/bigtui
```

Use the `darwin_amd64` archive for Intel Macs and `darwin_arm64` for Apple Silicon Macs.

### Go

Users with Go installed can install the command directly from the tagged module:

```sh
go install github.com/0xjrr/bigtui/cmd/bigtui@v1.0.0
```

Every release includes checksums in `checksums.txt`. Verify downloaded files with `sha256sum` before installing them.

For live BigQuery access, bigtui requires Google Application Default Credentials and BigQuery access. The `gcloud` CLI is needed only when credentials have not already been configured.

## Run

```sh
go run ./cmd/bigtui
```

On startup, bigtui checks for Google Application Default Credentials. If none are available, it automatically starts the interactive `gcloud auth application-default login` flow before opening the TUI. The `gcloud` CLI must be installed and available on `PATH`.

The default screen loads the Google Cloud projects available to the authenticated user and lists them in a fixed-size, scrolling pane. Datasets load when a project is expanded, tables and views load when a dataset is expanded, and table metadata plus five-row previews load only when a resource is inspected. Hidden datasets are excluded by default; focus the projects pane and press `ctrl+h` to show or hide them. This keeps startup responsive for accounts with many projects and tables. If the account has no accessible projects or datasets, the empty state is shown.

Left-click a panel to focus it, or use `tab` and `shift+tab` to move between panels.

Click a panel title or border to focus it without moving the selection. Click in SQL to place the cursor. In Explorer, click a project or dataset to expand or collapse it, then click a table or view to select it. Press `Enter` to inspect it. Click a value in Results or in the table preview to highlight it. The mouse wheel scrolls Explorer, table details and Results under the pointer. Scrolling past the end of a results page loads the next one.

Press `ctrl+r` in the editor to run a query and `?` outside the editor to open the keymap. The query editor suggests projects, datasets, tables, views, columns, and SQL keywords automatically as you type; use up/down to navigate, `enter` to accept, and `esc` to dismiss.

For UI testing without relying on BigQuery resources, start with the fixture catalog:

```sh
go run ./cmd/bigtui --mock
```

Offline mode skips authentication and never contacts BigQuery. Try `SELECT 1` for a cache hit, `pages` for 1,025 sample rows, `slow` to try cancellation, `error` to see an error location and `large` to simulate a 5 TB estimate. Other queries show sample customer rows.

### Maps and charts in v1.5

Run a query and press **Alt+A** from the editor or results to open **Visualize results** full screen. Try `atlas` with `bigtui --mock`. Run it with Ctrl+R, then press Alt+A. For a guided tour, run `python3 docs/v1.5/guide.py` from this checkout.

| View | Assignments |
| --- | --- |
| 1 Map | Choose a geometry column and a label. Press F to isolate a row, `+` or `-` to zoom and `0` to fit the page. |
| 2 Bars | Choose a category and a numeric measure. Each row has its own bar. |
| 3 Line | Choose X and Y. Numeric X uses its value. Categories follow page order. |
| 4 Scatter | Choose two numeric columns or plot one measure against row number. |

Click a field to choose a column, or use Tab to switch fields and Enter to open the list. Left and Right cycle choices immediately. Up and Down browse rows. The wheel zooms over the map and browses rows elsewhere. Esc dismisses the picker or returns to your workspace. To remap Alt+A, set `visualize_results` in `[keys]`.

The [offline basemap](docs/v1.5/basemap.md) ships inside bigtui. Try `world` in mock mode, press Ctrl+R and Alt+A, then **W** for the whole world. Zoom in with `+` or the wheel to reveal regions, rivers, highways, districts and selected roads. Drag or use Shift+arrows to pan. **B** hides or restores the basemap. Run `python3 docs/v1.5/guide.py --basemap` for a step-by-step tour.

The [visualizer](docs/v1.5/plan.md) uses only the visible page, including its filters and sort order. It reads GEOGRAPHY, WKT and GeoJSON geometry objects locally. The map uses an approximate coordinate projection without external tiles. It draws points, lines, polygon rings, multipart shapes and mixed collections.

### Customization and recovery in v1.4

Run `python3 docs/v1.4/guide.py` for a [self-paced offline demo](docs/v1.4/plan.md#guided-preview). The lower pane shows each command and what to look for. Press **N** to advance, **R** to replay, **B** to go back or **Q** to return to the watched preview.

Start with the [example config.toml](docs/v1.4/config.toml). Linux uses `~/.config/bigtui/config.toml` unless `XDG_CONFIG_HOME` is set. The [settings guide](docs/v1.4/settings.md) covers other platforms, shortcut assignments, storage and clearing saved data. You can try options for a single launch.

```sh
bigtui --mock --theme light
bigtui --mock --theme terminal --vim
bigtui --mock --no-config
```

**Draft recovery is off by default.** Enable `restore_session = true` or use `--restore-session` to keep a private plaintext snapshot of open SQL, tabs, pins, cursors and layout. Recovery opens drafts without running or estimating them. `--restore-session=false` skips that snapshot for one launch. Run history is a separate opt-in setting.

### Productivity in v1.3

Run `python3 docs/v1.3/guide.py` from this checkout for the [15-step offline walkthrough](docs/v1.3/plan.md#guided-preview). The lower pane explains each action. Press **N** to advance, **R** to replay, **B** to go back or **Q** to return to the watched preview. The guide uses temporary files, mock data and an isolated configuration directory.

```sh
go run ./cmd/bigtui --version
go run ./cmd/bigtui --mock --project sandbox-analytics --page-size 3
go run ./cmd/bigtui --mock --file report.sql
```

`--file` and `--sql-file` open SQL for editing. Loading a file leaves it unsubmitted and defers the first estimate until an edit. `--project` selects the initial billing project by ID. If it is unavailable, choose an accessible project with Ctrl+B in Explorer before running a query.

| Shortcut | Action |
| --- | --- |
| Ctrl+P | Search commands by name or shortcut. Use arrows to choose, Enter to confirm and Esc to dismiss. |
| Ctrl+O / Alt+S | Open a file in a new tab or save the active SQL. Type `OVERWRITE` to replace an existing file. |
| Ctrl+Z / Ctrl+Y | Undo or redo in the active tab. |
| Alt+Q / Alt+/ | Format SQL or toggle comments on the current line or selected lines. |
| Ctrl+F / F3 | Find literal text and select the next match. In the find prompt, Ctrl+R switches to replacement. |
| Alt+R | Replace all literal matches. Ctrl+Z undoes the entire change. |
| Alt+D | Add a cursor on the next visual line. Repeat to add more. Type or delete across cursors. Esc returns to one. |
| Alt+E | Insert a SELECT listing the selected table’s columns at the cursor. In Explorer, Ctrl+E inserts `SELECT *`. |
| Alt+V | Toggle a favorite for the selected resource. |
| Alt+I | Inspect the full result cell, including multiline and nested values. |
| Alt+L / Alt+H | Search saved queries or run history across tabs. |
| Alt+P / Alt+T | Pin or unpin the current tab, or reopen a recently closed query. |

**Explorer.** Ctrl+S searches loaded resources. Use Ctrl+P and choose **Search unloaded resources in project** to list datasets and tables across the selected project. This can take multiple metadata requests. Use **Cancel export or catalog search** to stop. The palette also offers refresh, favorite and recent resources, copying qualified names and inserting a SELECT with explicit columns. Enter on a table shows its schema, including types, modes and descriptions when available.

**Results.** In mock mode run `details` for seven rows containing Unicode, NULL, empty text and nested data. Choose a cell, then open Ctrl+P and search for `sort`, `filter`, `freeze`, `copy` or `export`. Sorting, searching and filtering operate on the loaded page and preserve source row numbers. Moving to a different page resets the page view. Freezing keeps leading columns visible as space permits. Copy a cell, row, page or full result. Tabular clipboard transfers use TSV and are capped at 16 MiB.

**Export.** CSV, TSV and JSON exports stream the complete original result, including rows outside the filtered page. Choose a path and confirm any file replacement. A cancelled or failed export leaves the destination unchanged. Delimited files use `\N` for NULL. JSON uses native null, retains nested JSON and represents scalar values as text to preserve precision. For text that may contain a literal `\N`, use JSON for an unambiguous round trip.

**Local data.** Save a query with **Save query in library** and a name such as `reports/monthly`. Saved SQL and favorites live in the `bigtui` directory under the OS user configuration directory. Recent resources and closed tabs stay in memory. Edits and pins stay in memory unless you enable draft recovery. Run history is in memory by default. `--history` opts into a private `history.json` file with the last 1,000 runs, including their SQL and billing project. With history enabled, choose **Clear run history** and type `CLEAR` to remove the file and clear open-tab history. History contains plaintext SQL, so avoid enabling it for sensitive queries.

### Query controls in v1.2

Run `python3 docs/v1.2/guide.py` for a [self-paced offline walkthrough](docs/v1.2/plan.md#guided-preview). Add `--mouse` for the [nine-step mouse guide](docs/v1.2/plan.md#mouse-walkthrough). The lower pane explains each action and waits for **N** to advance or **R** to replay.

| Key | Action |
| --- | --- |
| Ctrl+R | Run the full editor contents, including when text is selected. |
| F5 | Run the statement at the cursor. |
| Shift+arrows or Shift+Home/End, then F8 | Run only the highlighted SQL. |
| F6 | Request cancellation of the active tab’s job. Wait for the final status before retrying. |
| F7 | Change the maximum bytes billed for future runs across all tabs. Enter zero for the project default. |
| Page Up / Page Down | Fetch the previous or next page with Results focused. |

The header shows the billing project and limit. The dry run estimates the **whole script** after editing. The same byte limit applies to the actual SQL submitted in any run mode. The write confirmation opens with **Cancel** selected. Press Enter or Esc to cancel. To submit, select **Run** with Tab, the left arrow or a click, then press Enter. The local statement scanner is a convenience for common GoogleSQL syntax. Check the SQL before running it.

Set initial options with `--max-bytes-billed` (default 0) and `--page-size` (default 100, range 1–10,000). Each tab retains one result page. A failed page read can be retried without running the query again. The app waits up to 30 minutes for a job, then requests cancellation. A timeout leaves the remote outcome uncertain.

### Development data

To create real BigQuery demo data in an accessible project during development, run the standalone seed utility:

```sh
go run ./cmd/bigtui-seed --project YOUR_PROJECT_ID
```

This creates or replaces the `bigtui_demo` dataset, `customers` and `orders` tables, and the `customer_order_totals` view. It is safe to rerun for that demo dataset, but it replaces those three named resources.

The seed utility is a development tool and is not included in production release packages.

## Architecture

- `internal/app`: Bubble Tea model and keyboard-driven workspace.
- `internal/bigquery`: BigQuery transport boundary, backed by Application Default Credentials.
- `internal/completion`: provider chain for LSP and AI completion adapters.
- `internal/project`: project/session state.

Completion providers implement `completion.Provider`, so an LSP client (such as [bqls](https://github.com/kitagry/bqls)) or AI agent can be attached without coupling it to the TUI or BigQuery transport. By default, the query editor suggests completions automatically as you type using three built-in providers: `completion.KeywordProvider`, `completion.FunctionProvider`, and `completion.CatalogProvider`. The keyword and official BigQuery function mappings live in `internal/completion/catalog.go`; function descriptions are sourced from the [BigQuery Standard SQL functions reference](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/functions-all). Dataset discovery is requested only when completion enters a `FROM`/`JOIN` resource context, and table/view discovery is requested only after a dataset is named. These requests reuse the Projects pane cache and honor its hidden-dataset setting. Providers are synchronous and local once data is loaded, so no subprocess or extra catalog request is needed. Wiring in an LSP-backed provider later is possible by implementing `completion.Provider` and adding it to the providers merged in `internal/app`.

## Development

```sh
go test ./...
go vet ./...
```

### Live preview

See the [version plans](docs/plan.md) for milestones and preview controls. Run
`bash scripts/preview.sh` with Go, Git and tmux installed. The app restarts in
the same terminal on successful Go source builds, discarding preview edits.
Build errors stay in `dist/preview/build.log` while the previous app keeps running.

## Release

Releases are built by GoReleaser through GitHub Actions. To publish a new version:

```sh
go test ./...
go vet ./...
git tag -a v1.0.1 -m "Release v1.0.1"
git push origin v1.0.1
```

Pushing a `v*` tag creates the GitHub Release and publishes standalone Linux/macOS archives, Linux `.deb` and `.rpm` packages, checksums, and the Homebrew Cask. The release configuration is in [.goreleaser.yaml](.goreleaser.yaml) and the workflow is in [.github/workflows/release.yml](.github/workflows/release.yml).

## License

bigtui is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
and [NOTICE](NOTICE) for the project terms and attribution. Third-party dependency
licenses and notices are collected in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).

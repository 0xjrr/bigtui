# bigtui

**A terminal workspace for BigQuery.** Browse tables across projects, write SQL with schema-aware completion, and inspect results alongside your query. Check the estimated bytes before a run and set a billing limit with **F7**.

[Install](#install) · [Quick start](#run) · [SQL and history](#write-sql-and-revisit-a-run) · [CSV export](#from-query-to-csv) · [Explore results](#explore-results-without-rerunning-sql) · [More demos](#more-walkthroughs) · [Keyboard shortcuts](#keyboard-shortcuts) · [Configuration](docs/v1.4/settings.md) · [Releases](https://github.com/0xjrr/bigtui/releases)

<picture>
  <source media="(prefers-color-scheme: light)" srcset="docs/v1.4/media/workspace-light.png">
  <img src="docs/v1.4/media/workspace.png" alt="bigtui with the store_sales table selected in Explorer, a revenue query in the editor and Braga’s online sales highlighted in Results">
</picture>

*The walkthroughs use fictional retail data in Alacritty with JetBrains Mono. Follow the shortcuts along the bottom of each recording.*

## Write SQL and revisit a run

Start with an empty tab and select `store_sales` in Explorer. **Alt+E** writes the `SELECT` and `FROM` clauses using the table’s column names. Press **Ctrl+R** to run it.

![Generate SQL from the selected table, complete two columns, format the query, run it and restore the original SQL from Run History](docs/v1.4/media/sql-and-history.gif)

[Watch in light theme](docs/v1.4/media/sql-and-history-light.gif)

| Action | What to try |
| --- | --- |
| Complete a column | Alias the table as `s`. Type `where s.` to see its columns, then `ch` and **Enter** to accept `channel`. |
| Format SQL | Finish the filter and sort, then press **Alt+Q**. The editor puts `WHERE` and `ORDER BY` on separate lines. |
| Compare runs | Press **Ctrl+R** again. The filter reduces the result from 20 rows to 9. |
| Restore SQL | Press **F10** to open Run History. Choose the earlier run with **↓** and press **Enter**. Its SQL returns to the editor without rerunning it. |
| Search across tabs | Press **Alt+H** and type `9 rows` to find the filtered run. |

## From query to CSV

To share the online sales report, check the table schema, compare revenue by city and export the full result from the command palette.

![A 24-second terminal recording showing table search, schema inspection, SQL editing, query execution, expanded results and CSV export](docs/v1.4/media/query-to-csv.gif)

[Watch in light theme](docs/v1.4/media/query-to-csv-light.gif)

| Step | In bigtui |
| --- | --- |
| Find the table | Press **Ctrl+S**, type `store_sales` and press **Enter**. Press **Enter** again to inspect the schema. |
| Edit the query | Press **Esc** to close the schema and **Tab** to focus the editor. Replace the filter with `WHERE channel = 'Online'`. |
| Run | Press **Ctrl+R**. The result changes from 20 rows to 9. |
| Compare revenue | Press **Tab** to focus Results, use the arrows to select a value and press **F4** to expand or restore the grid. |
| Export | Press **Ctrl+P**, search for `export` and choose **Export full results as CSV**. Enter a file path and confirm. |

## Install

[Download the latest stable release](https://github.com/0xjrr/bigtui/releases/latest) or use a package manager below. Release binaries are standalone.

[Homebrew](#homebrew) · [Scoop](#scoop-windows) · [WinGet](#winget-windows) · [APT](#debian-and-ubuntu-apt) · [DNF](#fedora-and-compatible-systems-dnf) · [Go](#go)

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

The [initial catalog submission](https://github.com/microsoft/winget-pkgs/pull/510874) is pending. Until `winget search --id 0xjrr.bigtui --exact` finds it, use Scoop or download the Windows ZIP. Once listed, run `winget install --id 0xjrr.bigtui --exact`.

### Linux packages

The project maintains signed APT and RPM repositories for AMD64 and ARM64. The signing key fingerprint is `685AF10E389145E77E237532C8C13305AB76BDFB`. If you previously added the ricardoribeiro.dev repositories, replace those entries with the instructions below.

#### Debian and Ubuntu (APT)

Run these commands once with `curl` and `gpg` installed. Check the displayed fingerprint against the one above before installing the key.

```sh
base=https://raw.githubusercontent.com/0xjrr/bigtui/linux-packages/apt
curl -fsSL "$base/bigtui-archive-keyring.asc" -o bigtui.asc
gpg --show-keys --fingerprint bigtui.asc
```

```sh
sudo install -d -m 0755 /etc/apt/keyrings
sudo install -m 0644 bigtui.asc /etc/apt/keyrings/bigtui.asc
echo "deb [signed-by=/etc/apt/keyrings/bigtui.asc] https://raw.githubusercontent.com/0xjrr/bigtui/linux-packages/apt stable main" \
  | sudo tee /etc/apt/sources.list.d/bigtui.list >/dev/null
sudo apt update
sudo apt install bigtui
```

#### Fedora and compatible systems (DNF)

Verify the fingerprint when DNF asks to import the key.

```sh
sudo tee /etc/yum.repos.d/bigtui.repo >/dev/null <<'EOF'
[bigtui]
name=bigtui
baseurl=https://raw.githubusercontent.com/0xjrr/bigtui/linux-packages/rpm
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=https://raw.githubusercontent.com/0xjrr/bigtui/linux-packages/rpm/bigtui.asc
EOF
sudo dnf install bigtui
```

For a standalone installation, download a `.deb` or `.rpm` from the [release page](https://github.com/0xjrr/bigtui/releases/latest). GitHub release checksums refer to the original files. The DNF repository signs its RPMs during publication.

### Release archives

Linux and macOS `.tar.gz` archives are available for AMD64 and ARM64. Extract the archive and place the binary on your `PATH`. This example uses the Linux AMD64 release.

```sh
tar -xzf bigtui_1.4.0_linux_amd64.tar.gz
sudo install -m 0755 bigtui /usr/local/bin/bigtui
```

Use the `darwin_amd64` archive for Intel Macs and `darwin_arm64` for Apple Silicon Macs.

Every release includes checksums in `checksums.txt`. Verify downloaded files with `sha256sum` before installing them.

### Go

Install the latest tagged module directly with Go.

```sh
go install github.com/0xjrr/bigtui/cmd/bigtui@latest
```

## Run

### Try it offline

```sh
bigtui --mock
```

No Google account is required. Type `pages` and press **Ctrl+R** to load the first page of 1,025 sample rows. Press **Tab** to browse the grid, then **Page Down** for the next page. Try `details` for nested data, `slow` to practice cancellation with **F6**, `error` for a syntax error, `large` for a 5 TB estimate or `SELECT 1` for a cache hit.

Offline mode uses built-in fixtures and never contacts BigQuery. The retail catalog in the recordings was created for these walkthroughs.

### Connect to BigQuery

```sh
bigtui
bigtui --project YOUR_PROJECT_ID --file report.sql
```

bigtui uses Google Application Default Credentials. If none are available, it starts `gcloud auth application-default login`, which requires the Google Cloud CLI on your `PATH`. Your account needs access to the projects and data you query.

Use `--project` to select the billing project or press **Ctrl+B** in Explorer. Opening SQL with `--file` or `--sql-file` leaves it unsubmitted and defers the first estimate until you edit it.

### Navigate the workspace

- **Explorer** loads datasets and tables as you expand them. Press **Ctrl+H** to include hidden datasets. Press **Enter** on a table to load its metadata and a preview of up to five rows.
- **Query Editor** suggests projects, datasets, tables, views, columns, functions and SQL keywords. Choose a suggestion with the arrows and **Enter**, or dismiss it with **Esc**.
- **Results** supports cell selection and scrolling across pages. Click a value in the grid or table preview to select it.
- **Run History** shows earlier runs in the current tab. Press **Alt+H** to search across tabs.

Click to focus a panel or use **Tab** and **Shift+Tab**. Clicking in SQL places the cursor. Clicking a panel title or border preserves the selection. Drag the inner divider of Explorer or History to resize it, or focus the panel and use **Alt+-** and **Alt+=**. The editor and grid stay aligned.

### Explore results without rerunning SQL

Which city had the lowest in-store revenue on this page? Filter the 20 rows to 11 in-store sales records, sort by revenue and inspect how customers paid in Guimarães.

![Filter the current page to Store, sort by revenue, inspect the payment breakdown in row 20 as formatted JSON, then restore the original page](docs/v1.4/media/explore-results.gif)

[Watch in light theme](docs/v1.4/media/explore-results-light.gif)

1. In Results, press **Ctrl+P**, choose **Filter rows on page** and enter `Store`.
2. Move to `revenue_eur` and choose **Sort page by column** from **Ctrl+P**. The lowest value comes first and keeps its original row number, 20.
3. Move right to `payment_mix` and press **Alt+I** to see the full JSON. The three payment counts add up to 221 orders.
4. Press **Esc**, then **Ctrl+P** and choose **Reset page sort and filter** to restore the original order.

These changes apply only to the loaded page. A full export still includes every row returned by the query.

### More walkthroughs

#### Check an estimate, set a billing limit and cancel a query

The query starts with a 5 TB estimate, above the 2 GB limit. Adding a filter on the partition column `order_date` brings the simulated estimate down to 18.2 MB.

![A date filter reduces the scan estimate, F7 sets a 25 MB limit and F6 cancels the running query](docs/v1.4/media/query-cost.gif)

[Watch in light theme](docs/v1.4/media/query-cost-light.gif)

1. After editing the query, pause to read the estimate below Results.
2. Press **F7**, type `25000000` and press **Enter**. Check that the header shows **Max: 25.0 MB**.
3. Press **Ctrl+R** to run the query, then **F6** to request cancellation. In this example, Results confirms that the job was cancelled.

#### Edit five columns at once, find matches and undo a replacement

The query aliases `store_sales` as `s`. Add that prefix to five columns in one edit.

![Use multiple cursors to add s. to five columns, find the next match, remove the prefixes with Replace All and undo the change](docs/v1.4/media/multi-cursor.gif)

[Watch in light theme](docs/v1.4/media/multi-cursor-light.gif)

1. Place the cursor before `city`. Press **Alt+D** four times to add a cursor on each of the next four lines.
2. Type `s.` once, then press **Esc** to return to a single cursor.
3. Press **Ctrl+F**, enter `s.` and press **Enter**. Use **F3** to select the next match.
4. Press **Alt+R** and confirm the search text. Leave the replacement empty and press **Enter** to remove all five prefixes. **Ctrl+Z** restores them together.

## Customization and recovery

Start with the [example config.toml](docs/v1.4/config.toml). Linux uses `~/.config/bigtui/config.toml` unless `XDG_CONFIG_HOME` is set. The [settings guide](docs/v1.4/settings.md) covers other platforms, shortcut assignments, storage and clearing saved data. You can try options for a single launch.

```sh
bigtui --mock --theme light
bigtui --mock --theme terminal --vim
bigtui --mock --no-config
```

**Draft recovery is off by default.** Enable `restore_session = true` or use `--restore-session` to keep a private plaintext snapshot of open SQL, tabs, pins, cursors and layout. Recovery opens drafts without running or estimating them. `--restore-session=false` skips that snapshot for one launch. Run history is a separate opt-in setting.

## Keyboard shortcuts

Press **F1** for the full keymap or **?** outside the editor. Use **Ctrl+P** to find a command by name.

| Shortcut | Action |
| --- | --- |
| Ctrl+N / Ctrl+W | Open or close a query tab. |
| Ctrl+Left / Ctrl+Right | Switch tabs. |
| F2 | Rename the active tab. |
| F4 | Expand or restore Results. |
| F9 / F10 | Toggle Explorer or History. |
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

### Query controls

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

## Architecture

- `internal/app` contains the Bubble Tea model and keyboard-driven workspace.
- `internal/bigquery` runs queries using Application Default Credentials.
- `internal/completion` provides SQL, function and catalog suggestions.
- `internal/project` discovers projects and loads catalog metadata.

The editor combines keyword, function and catalog suggestions through `completion.Provider`. The built-in [catalog](internal/completion/catalog.go) includes descriptions from the [GoogleSQL function reference](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/functions-all). Additional providers can implement the same interface.

Completion loads datasets when you enter a `FROM` or `JOIN` context, then discovers tables and views once you name a dataset. It reuses Explorer’s cache and hidden-dataset setting. After the catalog loads, suggestions run locally.

## Development

From a checkout, use the Go toolchain to start the app and run checks.

```sh
go run ./cmd/bigtui --mock
go test ./...
go vet ./...
```

### Seed a development project

The seed utility writes to a real BigQuery project. Use a project intended for development.

```sh
go run ./cmd/bigtui-seed --project YOUR_PROJECT_ID
```

This creates or replaces the `bigtui_demo` dataset, `customers` and `orders` tables, and the `customer_order_totals` view. It is safe to rerun for that demo dataset, but it replaces those three named resources.

The seed utility is a development tool and is not included in production release packages.

### Guided walkthroughs

Run a guide from the repository root with Python 3, tmux, Bash, Git and Go installed. The guide shows the input and expected result in a separate pane. Press **N** to advance, **R** to replay, **B** to go back or **Q** to return to the workspace.

| Guide | Command |
| --- | --- |
| [Customization and recovery](docs/v1.4/plan.md#guided-preview) | `python3 docs/v1.4/guide.py` |
| [Editing, discovery and export](docs/v1.3/plan.md#guided-preview) | `python3 docs/v1.3/guide.py` |
| [Query controls](docs/v1.2/plan.md#guided-preview) | `python3 docs/v1.2/guide.py` |
| [Mouse navigation](docs/v1.2/plan.md#mouse-walkthrough) | `python3 docs/v1.2/guide.py --mouse` |

### Live preview

See the [version plans](docs/plan.md) for milestones and preview controls. Run
`bash scripts/preview.sh` with Go, Git and tmux installed. The app restarts in
the same terminal on successful Go source builds, discarding preview edits.
Build errors stay in `dist/preview/build.log` while the previous app keeps running. In VS Code, run the **bigtui: follow preview tests** task to view the same log as the pane under the preview.

## Release

Push an annotated semantic version tag from a tested release commit. The [release workflow](.github/workflows/release.yml) runs tests and vet before [GoReleaser](.goreleaser.yaml) publishes the archives, packages, checksums, Homebrew cask and Scoop manifest.

After a stable release, [Linux publishing](.github/workflows/linux-repositories.yml) signs the repositories with `APT_GPG_PRIVATE_KEY` and pushes the public files to `linux-packages`. To rebuild the latest stable repositories, run `gh workflow run linux-repositories.yml -f tag=v1.4.0` with the current tag.

The [WinGet workflow](.github/workflows/winget.yml) generates and validates manifests. Automatic pull requests require `WINGET_TOKEN` with permission to push to the `0xjrr/winget-pkgs` fork and open pull requests against `microsoft/winget-pkgs`. Without that secret, use a signed-in GitHub CLI on Windows to run `python scripts/winget.py v1.4.0`, `winget validate --manifest dist/winget/manifests/0/0xjrr/bigtui/1.4.0` and `python scripts/winget.py v1.4.0 --submit`, substituting the new version. Check for an existing submission first.

## License

bigtui is licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE)
and [NOTICE](NOTICE) for the project terms and attribution. Third-party dependency
licenses and notices are collected in [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES).

# v1.3 · Productivity

[Release plan](../plan.md) · `release/v1.3` · Follows v1.2

Reduce the steps between finding a table, editing a query and using the output.

## Work

- [x] Build a searchable Ctrl+P command palette using one action registry for commands, help and shortcuts.
- [x] Add undo/redo, SQL formatting, Ctrl+F find and replace, line comments, multiple cursors and opening/saving SQL files with overwrite protection. Support Ctrl+O and Ctrl+Z.
- [x] Complete aliases, CTEs and columns from referenced tables while respecting SQL scope and quoted identifiers.
- [x] Add favorites, recents, resource refresh and explicit search beyond loaded resources. Show schema types, nullability and descriptions. Copy qualified names and generate explicit column lists.
- [x] Inspect long and nested values, distinguish NULL from empty text, align numbers, freeze columns, search, filter and sort. Label whether an action applies to a page or the full result.
- [x] Copy cells, rows or results and stream CSV, TSV and JSON exports. Handle quoting, file collisions, cancellation and errors.
- [x] Add saved queries and folders, pinned tabs, reopen closed tabs and searchable cross-tab history with duration, billing project and row count. Make disk history opt-in, private and clearable.
- [x] Support CLI flags for version, project and SQL file. Opening a file must never automatically execute it.

## Preview checks

- [x] Open, edit, undo, format and save a multiline query. Find a previously unloaded table and complete a join using an alias.
- [x] Verify exports with Unicode, quotes, delimiters, newlines, NULL and nested fields across pages. Check clipboard failure handling.
- [x] Restart with history disabled and enabled in isolated temporary directories. Verify searches, clearing history and reopening a tab.

## Guided preview

Run `python3 docs/v1.3/guide.py` in the checkout with Go, Git, Python 3, Bash and tmux. Use at least 120 columns and 32 rows for the guide. It opens `bigtui --mock --page-size 3 --file example.sql` in a scratch directory with isolated settings. No credentials or external data are required.

The lower pane shows the inputs and expected result, runs one step and pauses. **N** advances, **R** replays, **B** goes back and **Q** returns to the watched app. Replay rebuilds the example in a fresh directory. The guide removes its scratch files on exit.

| Step | Input | Expected result |
| --- | --- | --- |
| 1 | Ctrl+P, `format` | The command list narrows to Format SQL. |
| 2 | Enter | The example splits into SELECT, FROM, JOIN and WHERE lines. |
| 3 | Ctrl+Z, Ctrl+Y | Undo returns to one line. Redo restores the formatted query. |
| 4 | Type `n` after `c.` | Suggestions show the customers alias and name column. |
| 5 | Enter, ` IS NOT NULL`, Esc | The condition is complete. |
| 6 | Ctrl+F, `customer_id`, Enter | A matching reference is highlighted. |
| 7 | Alt+S, Ctrl+U, `report.sql`, Enter | The new file is saved and its tab renamed. |
| 8 | Alt+P, Ctrl+W | A star marks the pin and the tab stays open. |
| 9 | Ctrl+N, `details`, Ctrl+R | Three of seven rows load. Compare NULL with empty text. |
| 10 | Tab, Right three times, Alt+I | The complete nested profile opens. |
| 11 | Esc, Ctrl+P, `filter rows`, Enter, `Grace`, Enter | Only row 2 is visible. |
| 12 | Ctrl+P, `export json`, Enter, `all.json`, Enter | The guide checks all seven exported rows and the null and empty values. |
| 13 | Alt+H, `details` | History shows the project, duration and row count. |
| 14 | Esc, Ctrl+N, Ctrl+S, `customers`, Enter | The customers table is selected in Explorer. |
| 15 | Ctrl+P, `insert explicit`, Enter | An editable SELECT lists the table columns. |

## Local verification and boundaries

- Ran `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...` and `git diff --check`. Rehearsed the terminal walkthrough, including replay.
- Verified the actual offline binary at 80×24, 100×30, 120×40, 140×40 and 160×50 with an explicit project and SQL file. Opening the file triggered no query or estimate.
- Restarted the offline app with and without `--history` using temporary settings. Verified mode 0600, history search and deletion. Tested reopening a closed query, protecting pinned tabs and refusing unconfirmed overwrites.
- Used a simulated catalog for discovery, refresh and delayed column loading. Tested joins, CTEs, quoted paths, nested queries, set operations and comments. Completion and formatting use a local token scanner, so review complex GoogleSQL before execution.
- Tested successful and failed clipboard writes with a substitute clipboard. Tested full exports from a filtered middle page, including Unicode, delimiters, newlines, NULL, nested values, cancellation and collisions. No real BigQuery operations or system clipboard writes were needed.

# v1.2 · Query workflow

[Release plan](../plan.md) · `release/v1.2` · Follows v1.1

Give users control over which SQL runs, how much data it can process and how much output is held in memory.

## Work

- [x] Run the selection, current statement or full script explicitly. Support F5 and retain Ctrl+R. Respect quoted semicolons, comments and scripting blocks.
- [x] Show the billing project, dry-run byte estimate and applicable maximum bytes billed. Enforce the configured limit on the actual job. Warn before destructive statements.
- [x] Track job IDs and elapsed time per run. Wire F6 to cancel the BigQuery job, report the confirmed outcome and distinguish cancellation from timeout or failure.
- [x] Report actual bytes processed, duration and cache hits when available. Locate errors in the editor, accounting for selected SQL offsets.
- [x] Fetch bounded pages of results. Display loaded range and total when known, keep memory bounded and cache widths across visible rows.
- [x] Reuse clients by project, close them on exit, set request deadlines and retry transient, idempotent reads. Avoid duplicate submission of jobs.
- [x] Extend the offline client with deterministic estimates, slow jobs, failures and multi-page fixtures.
- [x] Support mouse cursor placement in SQL, clickable Explorer rows, and cell selection and wheel scrolling in Results and table details.

## Preview checks

- [x] Exercise cancellation, stale jobs, duplicate submissions, a refused large query and destructive SQL confirmation using simulated jobs.
- [x] Page forward and backward through large results and verify header alignment, memory bounds, stable row numbers and a responsive editor.
- [x] Verify dry-run and execution options match in transport tests. Record any unverified live BigQuery behavior separately.

## Guided preview

Run `python3 docs/v1.2/guide.py` from the repository root with Go, Git, Bash, Python 3 and tmux. Allow at least 120 columns and 32 rows for the guide. It opens a disposable offline app using `./dist/preview/bigtui --mock --page-size 5` alongside the [watched preview](../plan.md#live-preview).

The lower pane drives the app. Each step shows the keys, performs the action and pauses. Use **N** for next, **R** to replay, **B** for back and **Q** to return to the watched preview. Replay and back rebuild the example in a fresh demo pane.

| Step | Keys or input performed by the guide | Expected result |
| --- | --- | --- |
| 1 | Type `SELECT 1;` | Script estimate shows 18.2 MB. Results stay empty. |
| 2 | Ctrl+R | One value, a cache hit, duration and a job ID appear. |
| 3 | Enter, `pages;`, F5 | The second statement returns rows 1–5 of 1,025. |
| 4 | Tab, Page Down | Results gain focus. The range changes to 6–10. |
| 5 | Page Up | The first page returns with the same job ID. |
| 6 | Shift+Tab, Up, End, Shift+Home, F8 | Line one is selected and returns the single value 1. |
| 7 | F7, `1000000000`, Enter | The header shows a 1.0 GB maximum. |
| 8 | Ctrl+N, `large`, Ctrl+R | The 5.0 TB estimate exceeds the maximum. |
| 9 | Ctrl+N, `SELECT 1;`, Enter, `error`, Shift+Home, F8 | The editor locates the simulated error on line two. |
| 10 | Ctrl+N, `slow`, Ctrl+R twice, wait, F6 | One job runs, blocks the duplicate and confirms cancellation. |
| 11 | Ctrl+N, `DROP TABLE demo;`, Ctrl+R | A centered dialog offers Run and Cancel. Cancel is selected. |
| 12 | Enter | The dialog closes. Query not submitted appears and history stays empty. |

## Mouse walkthrough

Run `python3 docs/v1.2/guide.py --mouse` for the separate nine-step mouse guide. The same N, R, B and Q controls apply. The guide sends simulated terminal mouse events in an offline pane. Press Q to use your own mouse in the watched preview.

| Step | Action | Expected result |
| --- | --- | --- |
| 1 | Click Sandbox Analytics | The project opens and shows its datasets. |
| 2 | Click events | Tables and views appear. |
| 3 | Click customers | The table and its path are selected. |
| 4 | Press Enter and scroll down | Table details scroll to Preview. |
| 5 | Click Ada Lovelace | The name cell is highlighted. |
| 6 | Press Esc, click Write SQL, type `pages;` and press Ctrl+R | Results show rows 1–5 of 1,025. |
| 7 | Click Grace Hopper | The selected cell moves to the name in row 2. |
| 8 | Scroll down over Results | The next page shows rows 6–10. |
| 9 | Click the g in `pages;` | The cursor moves to that character in the editor. |

## Local verification

- `go test ./...`, `go vet ./...`, `go test -race ./...` and `git diff --check` passed.
- Checked all 12 steps in the offline terminal. Tested the paged grid and panel focus at 80×24, 100×30, 120×40, 140×40 and 160×50. The 100-row test page ends with 25 rows on page 11 and keeps the editor responsive.
- `TestCloudJob` uses the Go BigQuery SDK with an in-memory HTTP transport. It checks matching estimate and job configuration, status, statistics, row offsets, read size and cancellation. The app tests also cover delayed and duplicate messages, cancellation before job creation, timeout, write confirmation and retrying a failed read without resubmission.
- Mouse tests cover cursor placement after wrapping, tabs and wide characters, Explorer loading and scrolling, grid selection after horizontal scrolling and zoom, page transitions and selection in narrow table previews.
- No live BigQuery requests were made. Real permissions, billing enforcement, cancellation timing and regional behavior remain unverified. Statement boundaries and write warnings use a local token scanner. Review the selected SQL before running complex scripts.

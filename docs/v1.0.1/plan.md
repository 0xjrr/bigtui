# v1.0.1 · Stability

[Release plan](../plan.md) · `release/v1.0.1` · Base v1.0.0

Keep the current three-pane layout usable while fixing correctness issues ahead of the redesign.

## Work

- [x] Start a visible, isolated preview that rebuilds after source changes. Keep the last working binary if compilation fails.
- [x] Route mock mode around authentication and the cloud client. Mark simulated output clearly.
- [x] Replace result data as one unit, reset row and column offsets and cache display widths.
- [x] Match query responses to stable tab IDs and individual runs. Ignore closed tabs and prevent late results from replacing newer output.
- [x] Keep validation per tab and SQL revision. Wait 400 ms after edits, cancel obsolete requests and invalidate estimates when billing changes.
- [x] Scroll history with the selection. Bound shortcut labels, search results and workspace dimensions. Preserve Unicode text and grid alignment.
- [x] Cover the fixes with offline tests and document the new behavior.

## Preview checks

- [x] Run a wide query, move to its last column, run `SELECT 1`, then run another wide query. Verify the first cell is visible each time.
- [x] Check delayed completions after closing a tab, switching tabs and submitting a newer query. Use a test client for timing and validation.
- [x] Fill history past the viewport, browse both ends, open search and change focus at every size in the release plan. Check long names and wide characters.
- [x] Verify a rebuild keeps the window open and a failed build keeps the last working app responsive.

## Verification

- `go test ./...`, `go vet ./...`, `go test -race ./...` and `git diff --check` passed.
- [Regression tests](../../internal/app/stability_test.go) cover out-of-order results, tab closure, stale validation, billing changes and all five layout sizes using 60 history entries.
- In the visible offline terminal, ran five columns, moved to the last column, ran one column and returned to five. Fixed a stale autocomplete popup caught during this check and verified Tab now focuses results after Ctrl+R.
- A temporary build failure kept the old preview process running. The next successful build changed the app process in the same window.
- Live BigQuery behavior remains unverified. The demo supplies fixed responses and the analysis tests use a stub.

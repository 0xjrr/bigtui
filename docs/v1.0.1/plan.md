# v1.0.1 · Stability

[Release plan](../plan.md) · `release/v1.0.1` · Base v1.0.0

Keep the current three-pane layout usable while fixing correctness issues ahead of the redesign.

## Work

- [x] Start a visible, isolated preview that rebuilds after source changes. Keep the last working binary if compilation fails.
- [x] Route mock mode around authentication and the cloud client. Mark simulated output clearly.
- [ ] Replace result data as one unit, reset row and column offsets and cache display widths.
- [ ] Match query responses to stable tab IDs and individual runs. Ignore closed tabs and prevent late results from replacing newer output.
- [ ] Keep validation per tab and SQL revision. Wait 400 ms after edits, cancel obsolete requests and invalidate estimates when billing changes.
- [ ] Scroll history with the selection. Bound shortcut labels, search results and workspace dimensions. Preserve Unicode text and grid alignment.
- [ ] Cover the fixes with offline tests and document the new behavior.

## Preview checks

- [ ] Run a wide query, move to its last column, run `SELECT 1`, then run another wide query. Verify the first cell is visible each time.
- [ ] Check delayed completions after closing a tab, switching tabs and submitting a newer query. Use a test client for timing and validation.
- [ ] Fill history past the viewport, browse both ends, open search and change focus at every size in the release plan. Check long names and wide characters.
- [x] Verify a rebuild keeps the window open and a failed build keeps the last working app responsive.

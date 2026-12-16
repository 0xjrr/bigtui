# v1.2 · Query workflow

[Release plan](../plan.md) · `release/v1.2` · Follows v1.1

Give users control over which SQL runs, how much data it can process and how much output is held in memory.

## Work

- [ ] Run the selection, current statement or full script explicitly. Support F5 and retain Ctrl+R. Respect quoted semicolons, comments and scripting blocks.
- [ ] Show the billing project, dry-run byte estimate and applicable maximum bytes billed. Enforce the configured limit on the actual job. Warn before destructive statements.
- [ ] Track job IDs and elapsed time per run. Wire F6 to cancel the BigQuery job, report the confirmed outcome and distinguish cancellation from timeout or failure.
- [ ] Report actual bytes processed, duration and cache hits when available. Locate errors in the editor, accounting for selected SQL offsets.
- [ ] Fetch bounded pages of results. Display loaded range and total when known, keep memory bounded and cache widths across visible rows.
- [ ] Reuse clients by project, close them on exit, set request deadlines and retry transient, idempotent reads. Avoid duplicate submission of jobs.
- [ ] Extend the offline client with deterministic estimates, slow jobs, failures and multi-page fixtures.

## Preview checks

- [ ] Exercise cancellation, stale jobs, duplicate submissions, a refused large query and destructive SQL confirmation using simulated jobs.
- [ ] Page forward and backward through large results and verify header alignment, memory bounds, stable row numbers and a responsive editor.
- [ ] Verify dry-run and execution options match in transport tests. Record any unverified live BigQuery behavior separately.

# v1.4 · Customization and recovery

[Release plan](../plan.md) · `release/v1.4` · Follows v1.3

Make preferences portable and recovery predictable while keeping sensitive SQL under user control.

## Work

- [x] Add a documented TOML configuration under the platform user config directory, including `~/.config/bigtui/config.toml` on Linux. Define defaults, CLI overrides and actionable validation errors.
- [x] Configure themes, panel widths and visibility, line numbers, highlighting, formatting, validation delay, page size and maximum bytes billed.
- [x] Drag the inner divider of Explorer or History to resize it. Keep keyboard resizing on focused side panels and let the middle panels share one width.
- [x] Add dark, light and terminal-native themes and verify focus, errors and selection in monochrome.
- [x] Add key remapping, conflict checks and optional Vim bindings. Keep the palette, footer and help synchronized.
- [x] Offer opt-in session restoration and draft recovery using atomic, private saves. Restore tabs, pins, cursor positions and layout without automatically submitting SQL. Exclude credentials and result rows.
- [x] Document storage locations, retention, recovery and clearing local data. Publish an example configuration in this directory.

## Preview checks

- [x] Start with missing, malformed and valid config files in isolated profiles. Verify fallback settings and CLI precedence.
- [x] Exercise custom and conflicting bindings under all themes. Resize and reopen the same workspace.
- [x] Simulate interruption during save. Recover drafts without running them and verify disabled persistence leaves no saved SQL.

## Guided preview

Run `python3 docs/v1.4/guide.py` at the repository root with Go, Git, Python 3, Bash and tmux. Use at least 120 columns and 32 rows. The guide opens a disposable profile with [settings](settings.md) that differ from the [default example](config.toml).

Read the command and expected result in the lower pane. Press **N** for the next step, **R** to replay, **B** to go back or **Q** to return to the watched workspace. Replay rebuilds the scratch example. Quitting the guide removes its temporary files.

| Step | Input | Expected result |
| --- | --- | --- |
| 1 | `bigtui --mock --file report.sql` | Two faint dividers, no line numbers, no submitted SQL. |
| 2 | Drag the Explorer divider right by 10 cells | Explorer grows from 24 to 34. Both center panels narrow equally. |
| 3 | Drag the History divider left by 6 cells | History grows from 26 to 32. Explorer stays at 34. |
| 4 | Click Explorer, `Alt+-` twice, Tab | Explorer returns to 30. Editor focus returns. |
| 5 | Ctrl+P, type `format` | Format SQL shows `f12`. |
| 6 | Esc, F12 | The query splits across three lines with lowercase keywords. |
| 7 | Alt+P, Ctrl+N, type `SELECT 42` | A star marks the first tab. The second tab contains the draft. |
| 8 | Esc, h, x, i, 7 | Vim edits the draft to `SELECT 72`. The cursor rests on the 2. |
| 9 | Interrupt the scratch app after its checkpoint, `bigtui --mock --theme light` | Both tabs, pin, cursor and widths return. Results stay empty. |
| 10 | `bigtui --mock --theme terminal` | Terminal colors with the same drafts. |
| 11 | `bigtui --mock --no-config` | A clean tab with default settings. |
| 12 | `bigtui --mock` | The two saved drafts return in the dark theme. |

## Local verification and boundaries

- Passed `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...` and `git diff --check`. Rehearsed the walkthrough against the offline binary using terminal mouse events and an interrupted scratch process.
- Ran the offline binary at 80×24, 100×30, 120×40, 140×40 and 160×50 in isolated profiles. Checked missing, invalid and valid configuration, conflicts, CLI precedence and disabled session storage. Tested rendering and remapped commands across all three themes, plus monochrome selection, error and focus cues.
- Injected a failed write before replacement and reopened the previous snapshot. Checked private permissions, corrupt or externally changed files, cursor offsets, separate mock storage, SQL-file startup and deferred estimates. No live BigQuery requests were made. Filesystem tests ran on Linux.

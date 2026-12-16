# v1.4 · Customization and recovery

[Release plan](../plan.md) · `release/v1.4` · Follows v1.3

Make preferences portable and recovery predictable while keeping sensitive SQL under user control.

## Work

- [ ] Add a documented TOML configuration under the platform user config directory, including `~/.config/bigtui/config.toml` on Linux. Define defaults, CLI overrides and actionable validation errors.
- [ ] Configure themes, panel widths and visibility, line numbers, highlighting, formatting, validation delay, page size and maximum bytes billed.
- [ ] Add dark, light and terminal-native themes and verify focus, errors and selection in monochrome.
- [ ] Add key remapping, conflict checks and optional Vim bindings. Keep the palette, footer and help synchronized.
- [ ] Offer opt-in session restoration and draft recovery using atomic, private saves. Restore tabs, pins, cursor positions and layout without automatically submitting SQL. Exclude credentials and result rows.
- [ ] Document storage locations, retention, recovery and clearing local data. Publish an example configuration in this directory.

## Preview checks

- [ ] Start with missing, malformed and valid config files in isolated profiles. Verify fallback settings and CLI precedence.
- [ ] Exercise custom and conflicting bindings under all themes. Resize and reopen the same workspace.
- [ ] Simulate interruption during save. Recover drafts without running them and verify disabled persistence leaves no saved SQL.

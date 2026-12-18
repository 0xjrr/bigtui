# Preferences and draft recovery

[Release plan](plan.md) · [Example config.toml](config.toml)

bigtui reads `config.toml` at startup. The file is optional. Start with a few settings or copy the example and edit it. Restart the app to pick up changes.

| Platform | Configuration directory |
| --- | --- |
| Linux | `$XDG_CONFIG_HOME/bigtui` or `~/.config/bigtui` |
| macOS | `~/Library/Application Support/bigtui` |
| Windows | `%AppData%\bigtui` |

## Try a profile

```toml
theme = "terminal"
page_size = 50

[editor]
keyword_case = "lower"
indent = 4

[panels]
explorer_width = 28
history = "hide"

[keys]
format_sql = "f12"
copy_cell = "alt+c"
```

Settings apply in order from built-in defaults to the configuration file to explicitly supplied CLI flags. A missing file uses defaults. A malformed file, unknown field, unsupported value or conflicting shortcut stops startup before authentication. Correct the reported setting or use `--no-config` to skip the file. Skipping the file also skips any billing cap defined there. Supply `--max-bytes-billed` explicitly if needed.

```sh
bigtui --mock --theme light --page-size 3
bigtui --mock --history=false --restore-session=false
bigtui --mock --no-config
```

| TOML key | Default | Choices or effect |
| --- | --- | --- |
| `theme` | `"dark"` | `dark`, `light` or `terminal`. Terminal uses your terminal colors and text attributes. |
| `project` | `""` | Initial billing project ID. If unavailable, select one in Explorer with Ctrl+B. |
| `page_size` | `100` | 1–10,000 rows per page. |
| `max_bytes_billed` | `0` | Nonnegative integer bytes. Zero uses the project default. |
| `history` | `false` | Save up to 1,000 runs with SQL and project details. |
| `restore_session` | `false` | Load the most recent snapshot and save open drafts and layout. |
| `vim` | `false` | Enable the editor navigation keys below. |
| `editor.line_numbers` | `true` | Show the line-number gutter. |
| `editor.highlight` | `true` | Highlight SQL tokens. |
| `editor.keyword_case` | `"upper"` | Format SQL uses `upper`, `lower` or `preserve`. |
| `editor.indent` | `2` | 1–8 spaces per nesting level when formatting. |
| `editor.validation_ms` | `400` | Wait 0–10,000 ms after an edit before estimating. Zero starts immediately. |
| `panels.explorer`, `panels.history` | `"auto"` | `show`, `hide` or `auto`. Automatic panels appear at 100 and 140 columns respectively. Under 100 columns only one side panel can be open at a time. |
| `panels.explorer_width` | `0` | Automatic or 18–50 columns. |
| `panels.history_width` | `0` | Automatic or 22–50 columns. |

The top-level keys have matching CLI flags with hyphens in place of underscores. For example, `--restore-session=false` overrides `restore_session = true` for one launch. `--file` opens a SQL file in an additional tab when drafts were restored.

Drag the faint vertical line along the inner edge of either side panel. The line brightens and the footer shows its width. Or focus the panel and use `Alt+-` to shrink or `Alt+=` to widen it by two columns. Each panel is limited to about one third of the terminal width. Query Editor and Results share the remaining width. Dragging leaves their heights alone. F4 still toggles the full Results view.

## Keys

Use `[keys]` to assign a command from the palette, including commands without a default shortcut. Lowercase the name and replace spaces with underscores. For example, `insert_explicit_column_list = "alt+g"` moves **Insert explicit column list** from Alt+E to Alt+G. `command_palette` changes Ctrl+P. The palette, footer and F1 help reflect the new keys.

- Use lowercase `f3` through `f12`, `alt+/`, or `alt+` plus a letter except `b` and `f`, which move between words.
- Supported Ctrl combinations use `f g l n o p r s t w x y z`. Navigation, quit, help, rename and modal controls are reserved. Ctrl+J and Ctrl+Enter remain alternate run keys in the editor. Ctrl+R in the Find prompt switches to replacement.
- Give each command a unique shortcut. You can swap two keys by assigning both in the same file. Some terminals intercept function or modifier keys before the app sees them.

With `vim = true` the editor starts in **INSERT**. Esc closes suggestions and enters **NORMAL**. Use `h j k l` to move, `0` or `$` for line boundaries, `x` to delete and `u` to undo. Use `i` to insert, `a` to append after the cursor or `A` to append at line end. This is a small navigation subset. Search fields and dialogs keep their usual controls.

## Local data and clearing it

History and recovery are independent and both default to off. **Saved SQL is plaintext.** Keep both off for sensitive work. Credentials and query results are excluded from snapshots, but literals, secrets and names you type into SQL or tab titles will be saved with that text.

| File under the configuration directory | Retention and removal |
| --- | --- |
| `session.json` | Latest live workspace. Close bigtui, disable recovery and remove this file to discard live drafts. |
| `session-mock.json` | Separate offline workspace. Follow the same procedure to remove demo drafts. |
| `history.json` | Last 1,000 completed runs when enabled. Use **Clear run history** and type `CLEAR` with history enabled, or remove the file while bigtui is closed. |
| `queries/` | Explicitly saved SQL. Remove individual files or folders you no longer want. |
| `favorites.json` | Favorite resource names. Toggle a favorite again or remove the file with the app closed. |

With recovery enabled, changes are grouped into checkpoints about once per second and saved again on normal quit. A crash may lose changes since the last checkpoint. Each private snapshot is written beside its destination and published atomically. New directories request mode `0700` and files `0600` on Unix. A hard interruption during a write can leave a private `.bigtui-*` temporary file. Inspect and remove any leftovers in the configuration directory with the app closed.

Reopen with recovery enabled to load the last snapshot. It restores tab titles, SQL, pins, cursor positions, active tab, focus, panel visibility, widths and zoom. Restored layout takes precedence over panel defaults. It omits file paths, undo stacks, closed tabs, credentials, billing project, jobs and result rows. Save a recovered draft explicitly to associate it with a file. Loading, switching or resizing restored tabs starts no query or estimate. Editing re-enables estimates for that tab.

Turning off recovery leaves existing snapshots untouched. If a snapshot is malformed or has unsafe permissions, bigtui warns and leaves it alone. Close the app and move the file aside to start fresh. Use one recovery-enabled instance per profile. If a save reports a conflict or failure, save unsaved SQL manually before quitting.

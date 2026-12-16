# v1.3 · Productivity

[Release plan](../plan.md) · `release/v1.3` · Follows v1.2

Reduce the steps between finding a table, editing a query and using the output.

## Work

- [ ] Build a searchable Ctrl+P command palette using one action registry for commands, help and shortcuts.
- [ ] Add undo/redo, SQL formatting, Ctrl+F find and replace, line comments, multiple cursors and opening/saving SQL files with overwrite protection. Support Ctrl+O and Ctrl+Z.
- [ ] Complete aliases, CTEs and columns from referenced tables while respecting SQL scope and quoted identifiers.
- [ ] Add favorites, recents, resource refresh and explicit search beyond loaded resources. Show schema types, nullability and descriptions. Copy qualified names and generate explicit column lists.
- [ ] Inspect long and nested values, distinguish NULL from empty text, align numbers, freeze columns, search, filter and sort. Label whether an action applies to a page or the full result.
- [ ] Copy cells, rows or results and stream CSV, TSV and JSON exports. Handle quoting, file collisions, cancellation and errors.
- [ ] Add saved queries and folders, pinned tabs, reopen closed tabs and searchable cross-tab history with duration, billing project and row count. Make disk history opt-in, private and clearable.
- [ ] Support CLI flags for version, project and SQL file. Opening a file must never automatically execute it.

## Preview checks

- [ ] Open, edit, undo, format and save a multiline query. Find a previously unloaded table and complete a join using an alias.
- [ ] Verify exports with Unicode, quotes, delimiters, newlines, NULL and nested fields across pages. Check clipboard failure handling.
- [ ] Restart with history disabled and enabled in isolated temporary directories. Verify searches, clearing history and reopening a tab.

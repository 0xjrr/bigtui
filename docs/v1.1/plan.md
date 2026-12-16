# v1.1 · Visual redesign

[Release plan](../plan.md) · `release/v1.1` · Follows v1.0.1

Give the editor and results priority. Keep amber for focus and actions.

## Work

- [x] Left-click a visible panel to focus it. Preserve Tab and Shift+Tab navigation, cursor position and selections. Keep mouse clicks from reaching panels behind overlays.
- [ ] Centralize layout calculations and anchor autocomplete to the visible cursor. Under 100 columns use full-width SQL and results with temporary side panels. At 100–139 show Explorer by default. From 140 show all three columns.
- [ ] Toggle Explorer and History with F9 and F10. Allow resizing side panels and maximizing results. Preserve selections when panels hide.
- [ ] Align borders, remove the separate focus line, and only cycle through interactive panels. Add a single-line shortcut footer, F1 help and meaningful loading, empty and error states.
- [ ] Highlight SQL keywords, literals, comments and the active line. Keep editing and cursor movement accurate across wraps, scrolling and multi-column characters.
- [ ] Use table-derived tab titles with F2 rename. Add tree disclosure markers, type icons and a visible billing project indicator.
- [ ] Highlight the selected cell and row, alternate row shading and distinguish status types with labels as well as color.
- [ ] Add terminal snapshots, refresh the README screenshots and record a short offline demonstration.

## Preview checks

- [x] Verified all five focus targets using simulated terminal clicks in the live tmux preview. [Mouse tests](../../internal/app/mouse_test.go) cover resizing, mixed keyboard and mouse navigation, and overlay handling.
- [ ] Resize through 99/100 and 139/140 columns with long SQL, suggestions, search and results visible. Check 80×24 still has room for a full SELECT line.
- [ ] Navigate without color, test F1 inside the editor and type a literal question mark. Check focus returns after closing each panel.
- [ ] Check syntax highlighting with quoted identifiers, strings, comments and nested queries. Saving or executing must preserve the exact SQL.

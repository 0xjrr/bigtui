# v1.1 · Visual redesign

[Release plan](../plan.md) · `release/v1.1` · Follows v1.0.1

Give the editor and results priority. Keep amber for focus and actions.

## Work

- [x] Left-click a visible panel to focus it. Preserve Tab and Shift+Tab navigation, cursor position and selections. Keep mouse clicks from reaching panels behind overlays.
- [x] Centralize layout calculations and anchor autocomplete to the visible cursor. Under 100 columns use full-width SQL and results with temporary side panels. At 100–139 show Explorer by default. From 140 show all three columns.
- [x] Toggle Explorer and History with F9 and F10. Allow resizing side panels and maximizing results. Preserve selections when panels hide.
- [x] Align borders, remove the separate focus line, and only cycle through interactive panels. Add a single-line shortcut footer, F1 help and meaningful loading, empty and error states.
- [x] Highlight SQL keywords, literals, comments and the active line. Keep editing and cursor movement accurate across wraps, scrolling and multi-column characters.
- [x] Use table-derived tab titles with F2 rename. Add tree disclosure markers, type icons and a visible billing project indicator.
- [x] Highlight the selected cell and row, alternate row shading and distinguish status types with labels as well as color.
- [x] Add terminal snapshots, refresh the README screenshots and record a short offline demonstration.

## Preview checks

- [x] Verified all five focus targets using simulated terminal clicks in the live tmux preview. [Mouse tests](../../internal/app/mouse_test.go) cover resizing, mixed keyboard and mouse navigation, and overlay handling.
- [x] Resize through 99/100 and 139/140 columns with long SQL, suggestions, search and results visible. Check 80×24 still has room for a full SELECT line.
- [x] Navigate without color, test F1 inside the editor and type a literal question mark. Check focus returns after closing each panel.
- [x] Check syntax highlighting with quoted identifiers, strings, comments and nested queries. Saving or executing must preserve the exact SQL.

## Verification

Captured [wide](workspace.svg) and [compact](compact.svg) terminals and an [asciinema recording](demo.cast) from the offline app. The shortcut footer now displays hints and leaves focus to the four workspace panels. Tests exercise mouse navigation, Unicode wrapping, F1/F2, panel controls and widths 80, 99, 100, 139 and 140. The demo uses a temporary tmux window to keep the live preview interactive.

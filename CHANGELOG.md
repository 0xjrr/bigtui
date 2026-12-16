# Changelog

## v1.1 (unreleased)

- Added responsive side panels, a result zoom mode, SQL highlighting, tab titles and a compact shortcut bar.
- Left-click a panel to focus it, then use the keyboard to continue from that panel.

## v1.0.1 (unreleased)

- Fixed a crash when a query returned fewer columns than the previous result. New results start at the first cell.
- Dismissed autocomplete after execution so Tab moves directly to results.
- Kept query responses and validation with the originating tab. Late responses can update their own history without replacing newer results.
- Delayed validation until 400 ms after the last SQL edit. Moving the cursor no longer triggers another validation request.
- Improved editor space in narrow terminals, kept the selected history entry visible and fixed clipping of shortcuts, search results and wide characters.
- Made `--mock` fully offline. Added a [live development preview](docs/plan.md#live-preview).

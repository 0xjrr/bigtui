# Changelog

## v1.5 (unreleased)

- Added **Alt+A** for full-screen maps, bars, lines and scatter charts from the current result page. Pick columns by keyboard or mouse.
- Added local WKT and GeoJSON previews for all seven BigQuery geometry families, including holes, separate parts and mixed collections.
- Bundled a [world basemap](docs/v1.5/basemap.md) with zoom-dependent boundaries, rivers, roads and city labels. Press W for the world, drag to pan and use the wheel to zoom. No map downloads are needed.
- Added the `atlas` and `world` mock fixtures and a [guided offline tour](docs/v1.5/plan.md#guided-preview).

## v1.4 (unreleased)

- Resize Explorer and History by dragging their faint vertical dividers or using `Alt+-` and `Alt+=`. Query Editor and Results stay aligned across all tabs.
- Added a [TOML configuration](docs/v1.4/settings.md) with three themes, panel settings, editor and formatting preferences, validation timing, query limits and CLI overrides.
- Added remappable palette commands with conflict checks and updated keyboard hints, plus optional Vim navigation.
- Added opt-in private draft recovery for open tabs, pins, cursor positions and panel layout. Restored SQL waits for an edit before automatic validation.
- Added a [12-step offline walkthrough](docs/v1.4/plan.md#guided-preview).

## v1.3 (unreleased)

- Added a searchable Ctrl+P palette, undo and redo, SQL formatting, find and replace, line comments, multiple cursors and SQL file controls.
- Added alias and CTE suggestions, resource discovery, schema details, favorites, recent resources and explicit column lists.
- Added a full cell inspector, numeric alignment, frozen columns, page search, filtering, sorting, clipboard commands and cancellable CSV, TSV and JSON exports.
- Added query folders, tab pinning and reopening, cross-tab history, optional private history storage and startup options for project, SQL file and version.
- Added a [guided offline demo](docs/v1.3/plan.md#guided-preview).

## v1.2 (unreleased)

- Click to place the SQL cursor, toggle projects and datasets, select tables and highlight values in Results or the table preview. Scroll Explorer, table details and paged results with the mouse wheel.
- Added statement and selection execution, a centered write confirmation with Cancel selected by default, script estimates and a configurable billing limit.
- Added job IDs, elapsed time, cancellation, processing statistics and error locations in the editor.
- Paged results now retain one page per tab. Added a [guided offline demo](docs/v1.2/plan.md#guided-preview).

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

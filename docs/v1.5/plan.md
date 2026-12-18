# v1.5 · Maps and charts

[Release plan](../plan.md) · `release/v1.5` · Follows v1.4

Explore the visible result page without running more SQL or sending data to a map service.

## Work

- [x] Open a full-screen visualizer with a remappable shortcut. Preserve the active tab, SQL, focus, page and selection when closing it.
- [x] Map every [BigQuery geography family](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/geography_functions#st_geometrytype) from WKT or GeoJSON. Respect holes and separate parts. Fit, zoom and inspect individual rows.
- [x] Embed a [world basemap](basemap.md) with zoom-dependent boundaries, rivers, cities and roads. Support drag and keyboard panning, wheel zoom, world view and a layer toggle.
- [x] Build bar, line and scatter charts by assigning columns. Support both keyboard and mouse controls and report skipped rows.
- [x] Provide mock results, tests and a self-paced guide with commands and expected results.

## Preview checks

- [x] Verify [dense point maps](basemap.md#lisbon-stress-test) on live BigQuery results from Lisbon at city and street scales.
- [x] Inspect each geometry family, including a polygon hole, separated islands and a mixed collection.
- [x] Change chart axes and switch views. Verify nulls, invalid data, negative values, constant ranges, filtering, sorting and pagination.
- [x] Run a standalone executable in a temporary directory at the five release sizes. Check all six basemap levels, hide the map and return to the grid.
- [x] Check themes, mouse targets, resize and return to the same grid at the five release sizes.

## Guided preview

For the world map, run `python3 docs/v1.5/guide.py --basemap`. The [nine-step tour](basemap.md) zooms from the whole world to roads around London, pans east, hides the basemap and fits all rows again.

For geometry families and charts, run `python3 docs/v1.5/guide.py` in the checkout with Go, Git, Bash, Python 3 and tmux. Use at least 120 columns and 32 rows for the guide. It starts `bigtui --mock --no-config` in a separate pane. The lower pane explains the input and result, then pauses. Press **N** for next, **R** to replay, **B** for back or **Q** to return to the watched app.

| Step | Input | Expected result |
| --- | --- | --- |
| 1 | Type `atlas`, Ctrl+R, Alt+A | The map shows seven synthetic districts. Geometry is `boundary` and Label is `district`. |
| 2 | F | Northbank is a Polygon with an unfilled hole. |
| 3 | Down | Islands is a MultiPolygon containing two separated islands. |
| 4 | Down | Canal is a LineString. |
| 5 | Down | Harbour is a Point. |
| 6 | Down | Westport is a MultiPoint with four markers. |
| 7 | Down | Junction is a MultiLineString with two paths. |
| 8 | Down | Eastside is a GeometryCollection with a point, line and polygon. |
| 9 | 0, Right | Return to the full extent and switch to `hub`. Each row contributes a point. |
| 10 | 2 | Compare revenue by district as horizontal bars. |
| 11 | Tab, Enter, Up | The Value picker highlights `orders`. |
| 12 | Enter | Orders replace revenue. Junction has the largest bar. |
| 13 | 3 | The line connects revenue values in page order. |
| 14 | 4 | Scatter uses orders on X and revenue on Y. |
| 15 | Esc | The original query and result grid return with their selection intact. |

## Using your own data

- Press Alt+A or choose **Visualize results** in the command palette. Configure `visualize_results` in `[keys]` to remap the shortcut. Each view remembers its column choices for the loaded result page in memory.
- Use 1–4 or click a view name. Tab switches fields. Click a field and a column, or use Enter, Up/Down and Enter. Left and Right cycle columns. Esc cancels an open picker, otherwise it closes the visualizer. Up/Down browse plotted rows. The wheel zooms over the map and browses rows elsewhere.
- The [BigQuery geography types](https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/geography_functions#st_geometrytype) can be returned in a GEOGRAPHY column or as WKT or GeoJSON geometry text. For example, use `ST_GEOGPOINT(longitude, latitude) AS location` to combine separate coordinate columns in a query. Use `ST_ASTEXT` or `ST_ASGEOJSON` for text. GeoJSON Feature wrappers and binary WKB are outside this preview.
- The map is drawn locally with Unicode block characters, dotted polygon fills and labels. It fits the visible shapes in an equirectangular view. The diamond marks the first vertex of the selected row. F isolates that row and fits its extent. Zoom with `+` or `-` around its first vertex, then press `0` to reset. Press W for the world, B to toggle the basemap and Shift+arrows or drag to pan. No geocoding or external basemap requests are made.
- The map connects projected vertices with straight segments. Long geodesic edges, polar areas and shapes spanning much of the globe can be distorted. Tiny features and overlapping labels can merge at terminal resolution. This is a visual preview, unsuitable for measuring areas or checking topology.
- Empty shapes, unparseable coordinates and null or nonfinite measurements are skipped. The footer reports skips and size limits. Geometry input is limited to 4 MiB per cell and an 8 MiB parsing budget per map selection. Simplify large geometries in the source query when necessary.
- Numeric values use floating-point display precision. The grid retains the source text. Bars share a zero baseline and scroll with selection. Line charts connect adjacent valid rows in page order, leaving gaps at invalid rows. Numeric X columns scale by value. For time series, order the query by time. To aggregate across pages, group results in SQL first.

## Local verification

- Passed `go test -count=1 ./...`, `go vet ./...`, `go test -race -count=1 ./...` and `git diff --check`. Verified each family in both WKT and GeoJSON. Tested holes, disconnected parts, longitude wrapping, invalid values, signed and constant scales, field selection, remapping, paging, filtering and return to the original cell.
- Checked all three themes, keyboard and mouse controls and all four views. Ran the binary offline at 80×24, 100×30, 120×40, 140×40 and 160×50. Rehearsed the 15-step guide. Live BigQuery was not exercised.

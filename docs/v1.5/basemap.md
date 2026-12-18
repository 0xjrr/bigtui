# v1.5 · Offline basemap

The bigtui executable includes a 5.7 MB world map. Opening the map, zooming and panning read the embedded data. There is no tile service, API key, first-run download or separate file to install. A new snapshot ships with an application update.

## Try it

Run `bigtui --mock --no-config`, type `world`, press Ctrl+R and then Alt+A. Press **W** to show the whole world. London is selected. Use **+** repeatedly to follow it into southern England. The caption at the top shows the current level. The wheel zooms over the map and changes the selected row over the sidebar.

| Level | Visible latitude span | What to look for |
| --- | --- | --- |
| World | 65° or more | Shaded land, coastlines and country borders |
| Countries | 25° to under 65° | More detailed coastlines, borders and city labels |
| Regions | 9° to under 25° | State and province lines, rivers |
| Highways | 4° to under 9° | Major routes |
| Districts | 1.8° to under 4° | Shared administrative boundaries |
| Roads | Under 1.8° | Additional roads where available |

Drag or use Shift+arrows to pan. Press **B** to hide or restore the map beneath your results. Press **F** to fit an individual result, **0** to fit the page or **W** to restore the world with the map on. Press **Esc** to return to the grid.

For a guided preview from this checkout, run `python3 docs/v1.5/guide.py --basemap`. The lower pane explains each input and expected change. It waits for **N** to advance, **R** to replay, **B** to go back or **Q** to return to the watched app.

## Dense point pages

A map with at least 50 points and only Point or MultiPoint rows switches to a density display. Each cell represents one point (`·`), two to four (`•`) or five and above (`●`). The selected row's first point is marked with `◆`. Its contribution is included in the counts. The sidebar retains the row label. The bottom line reports the visible point count, largest count in one cell and approximate viewport width. Zoom, pan and resize recompute the counts. These bins depend on terminal dimensions.

### Lisbon stress test

The [Lisbon municipal tree inventory](https://dados.cm-lisboa.pt/dataset/arvoredo) is published under CC0. The test snapshot retained 72,452 tree records with coordinates in Lisbon. The temporary BigQuery table expires after seven days. The local map needs no connection once the page loads.

Run `bigtui --page-size 10000` and use the query below with your own table path. Press Ctrl+R, Alt+A and `+` six times. At 138 columns and 43 rows the 10,000-tree page fit in roughly 9.3 km. At 64× the view covered about 145 m with 317 trees and up to four per cell. The bundled roads are too coarse for street identification at this scale.

```sql
SELECT species, tree_id, parish, location
FROM `YOUR_PROJECT.bigtui_map_test.lisbon_trees`
ORDER BY ST_DISTANCE(location, ST_GEOGPOINT(-9.183, 38.718)), tree_id
LIMIT 10000
```

For the full inventory, the following query returns 363 MultiPoint rows on one page. Each row represents a batch. Use the first query to inspect individual species.

```sql
WITH trees AS (
  SELECT location, ROW_NUMBER() OVER (
    ORDER BY ST_DISTANCE(location, ST_GEOGPOINT(-9.183, 38.718)), tree_id
  ) AS rn
  FROM `YOUR_PROJECT.bigtui_map_test.lisbon_trees`
)
SELECT DIV(rn-1, 200) AS batch, COUNT(*) AS trees,
  CONCAT('MULTIPOINT(',STRING_AGG(
    FORMAT('%.8f %.8f', ST_X(location), ST_Y(location)), ',' ORDER BY rn
  ),')') AS tree_points
FROM trees
GROUP BY batch
ORDER BY batch
```

## Coverage and attribution

- Made with [Natural Earth](https://www.naturalearthdata.com/about/terms-of-use/). The public domain 1:110m and 1:10m datasets supply land, coastlines, country and regional borders, rivers, populated places and roads.
- District lines are adapted from [geoBoundaries CGAZ ADM2](https://www.geoboundaries.org/globalDownloads), released under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Runfola, D., et al. (2020). [geoBoundaries: A global database of political administrative boundaries](https://doi.org/10.1371/journal.pone.0231866). PLOS ONE 15(4), e0231866. We extracted shared edges, simplified paths, rounded coordinates to millidegrees and grouped features by location.

ADM2 represents different units across countries. Coverage varies and disputed borders reflect the source conventions. The road layer is generalized and omits many local streets. Close zooms magnify the available data. Use the map for geographic context and refer to authoritative local sources for exact boundaries.

## Rebuilding the snapshot

Only maintainers changing the data need these steps. Go embeds `internal/visual/world.bin` directly. Normal builds and tests use the checked-in snapshot.

1. Place the nine archives listed in [basemap.sha256](basemap.sha256) in a single directory. Natural Earth files use `https://naturalearth.s3.amazonaws.com/{scale}_{category}/{filename}`. Use `110m` or `10m` from the filename. Land, coastline and rivers are `physical`. The remaining files are `cultural`. Save [geoBoundaries CGAZ ADM2](https://media.githubusercontent.com/media/wmgeolab/geoBoundaries/main/releaseData/CGAZ/geoBoundariesCGAZ_ADM2.zip) as `adm2.zip`.
2. Use Python 3.12 with `pyshp==2.3.1`, `shapely==2.1.2` and `numpy==2.2.6` in an isolated environment. Run `python3 scripts/build-basemap.py /path/to/archives` from the repository root. The script checks each archive before use. If upstream changes, review the data and license before changing any checksum.
3. Run `go test ./internal/visual ./internal/app` and the guided preview. Include the binary, input checksums and updated credits in the same commit.

The data consists of blocks grouped by layer and location. A 21-byte header stores the layer, four signed bounds in millidegrees and the payload length in little-endian order. Each path starts with a 16-bit vertex count followed by signed variable-length longitude and latitude deltas. City records include a rank, a byte count and a UTF-8 name. The renderer skips invisible layers and blocks outside the viewport.

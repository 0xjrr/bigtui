"""Rebuild the checked-in map from source ZIPs. See docs/v1.5/basemap.md."""
from collections import defaultdict
from hashlib import sha256
from pathlib import Path
import struct
import sys

import shapefile
from shapely import LineString

ROOT = Path(__file__).resolve().parents[1]
INPUT = Path(sys.argv[1])
OUTPUT = ROOT / "internal/visual/world.bin"
blocks = defaultdict(list)


def source(name):
    archive = INPUT / (name + ".zip")
    expected = checksums[archive.name]
    with archive.open("rb") as f:
        if sha256(f.read()).hexdigest() != expected:
            raise ValueError(f"Unexpected data version for {name}")
    return shapefile.Reader(str(archive))


def paths(shape):
    ends = list(shape.parts) + [len(shape.points)]
    for a, b in zip(ends, ends[1:]):
        if b - a >= 2:
            yield shape.points[a:b]


def encode(value):
    # Zigzag signed coordinate deltas, matching encoding/binary.Varint.
    value = value * 2 if value >= 0 else -2 * value - 1
    while value >= 128:
        yield (value & 127) | 128
        value >>= 7
    yield value


def store(layer, points, extra=b""):
    x, y = zip(*points)
    bbox = min(x), min(y), max(x), max(y)
    block = layer, bbox[0] // 5000, bbox[1] // 5000
    data = bytearray(struct.pack("<H", len(points)))
    px = py = 0
    for lon, lat in points:
        data.extend(encode(lon - px))
        data.extend(encode(lat - py))
        px, py = lon, lat
    blocks[block].append((bbox, data + extra))


def simplify(layer, path, tolerance):
    if tolerance:
        path = LineString(path).simplify(tolerance, preserve_topology=False).coords
    points = []
    for x, y in path:
        pt = round(x * 1000), round(y * 1000)
        if not points or points[-1] != pt:
            points.append(pt)
    if len(points) < 2:
        return
    if layer == 0:  # Whole rings for world land shading.
        store(layer, points)
        return
    for i in range(0, len(points)-1, 63):
        store(layer, points[i:i+64])


def districts():
    # Keep shared edges once. This eliminates duplicate strokes, and avoids
    # adding a second coastline from the district polygons.
    seen = set()
    for shape in source("adm2").iterShapes():
        for ring in paths(shape):
            path = []
            prev = None
            for point in ring:
                x, y = point
                key = (round(x*100000) + 18000000) << 25 | (round(y*100000) + 9000000)
                if prev is not None and key != prev:
                    edge = min(prev, key) << 51 | max(prev, key)
                    if edge in seen:
                        seen.remove(edge)
                        if not path:
                            path.append(last)
                        path.append(point)
                    else:
                        seen.add(edge)
                        if path:
                            simplify(7, path, .006)
                            path = []
                prev, last = key, point
            if path:
                simplify(7, path, .006)


def build():
    for layer, name, tolerance in [
        (0, "ne_110m_land", 0),
        (1, "ne_110m_admin_0_boundary_lines_land", 0),
        (2, "ne_10m_coastline", .006),
        (3, "ne_10m_admin_0_boundary_lines_land", .006),
        (4, "ne_10m_admin_1_states_provinces_lines", .007),
    ]:
        for shape in source(name).iterShapes():
            for path in paths(shape):
                simplify(layer, path, tolerance)

    for rec in source("ne_10m_rivers_lake_centerlines").iterShapeRecords():
        if rec.record.scalerank <= 7:
            for path in paths(rec.shape):
                simplify(5, path, .006)

    for rec in source("ne_10m_roads").iterShapeRecords():
        kind = rec.record.type
        if kind.startswith("Ferry") or kind == "Track":
            continue
        layer = 6 if kind == "Major Highway" or rec.record.scalerank <= 5 else 8
        for path in paths(rec.shape):
            simplify(layer, path, .003)

    places = sorted(source("ne_10m_populated_places_simple").iterRecords(),
                    key=lambda r: -r.pop_max)
    for r in places:
        name = r.name.encode()
        store(9, [(round(1000*r.longitude), round(1000*r.latitude))],
              bytes([r.scalerank, len(name)]) + name)

    print("Extracting shared district edges", flush=True)
    districts()
    with OUTPUT.open("wb") as out:
        for (layer, _, _), features in sorted(blocks.items()):
            x0, y0, x1, y1 = zip(*(box for box, _ in features))
            data = b"".join(line for _, line in features)
            out.write(struct.pack("<BiiiiI", layer, min(x0), min(y0), max(x1), max(y1), len(data)))
            out.write(data)
    print(f"{OUTPUT.name}: {OUTPUT.stat().st_size:,} bytes in {len(blocks)} blocks")


checksums = {}
for line in (ROOT / "docs/v1.5/basemap.sha256").read_text().splitlines():
    digest, filename = line.split()
    checksums[filename] = digest
build()

#!/usr/bin/env python3
"""Check BOX-TABLE-00 design data; this does not execute the Go layout engine."""

import json
import math
from pathlib import Path
import struct


def near(value):
    result = struct.unpack("!f", struct.pack("!f", value))[0]
    assert math.isfinite(result), value
    return result


def adjacent(value, increment):
    assert value >= 0
    bits = struct.unpack("!I", struct.pack("!f", value))[0]
    return struct.unpack("!f", struct.pack("!I", bits + increment))[0]


def down(value):
    assert value >= 0, value
    result = near(value)
    return adjacent(result, -1) if result > value else result


def up(value):
    assert value >= 0, value
    result = near(value)
    result = adjacent(result, 1) if result < value else result
    assert math.isfinite(result)
    return result


def numbers(values):
    return [near(value) for value in values]


def origins(widths, spacing):
    return [near(sum(widths[:j]) + j * spacing) for j in range(len(widths))]


def enclosure(widths, spacing, edges):
    xs = origins(widths, spacing)
    row_width = up(max(x + width for x, width in zip(xs, widths)))
    content = up(spacing + row_width + spacing)
    return up(edges[1] + edges[3] + content)


def allocate(lo, hi, edges, spacing, available):
    assert len(lo) == len(hi) and lo
    assert all(0 <= a <= b for a, b in zip(lo, hi))
    minimum = enclosure(lo, spacing, edges)
    maximum = enclosure(hi, spacing, edges)
    target = max(minimum, min(down(available), maximum))
    overhead = edges[1] + edges[3] + (len(lo) + 1) * spacing
    if sum(hi) == sum(lo):
        columns = list(lo)
    else:
        weight = min(1, max(0, (target - overhead - sum(lo)) / (sum(hi) - sum(lo))))
        columns = [down(a + weight * (b - a)) for a, b in zip(lo, hi)]
    assert all(a <= w <= b for a, w, b in zip(lo, columns, hi))
    total = max(target, enclosure(columns, spacing, edges))
    return {"intrinsic": [minimum, maximum], "width": total, "columns": columns}


def receiver(track, origin, edges):
    content_x = near(origin + edges[3])
    far_edge = near(origin + track)
    content_width = min(
        down(track - edges[1] - edges[3]),
        down(far_edge - content_x - edges[1]),
    )
    assert near(content_x + content_width) <= far_edge
    return {
        "frame_width": track,
        "content_x": content_x,
        "content_width": content_width,
        "ordinary_recomposition": near(content_width + edges[1] + edges[3]),
    }


def text_bounds(cell):
    if "image" in cell:
        width, _ = numbers(cell["image"])
        return width, width
    words = numbers(cell.get("words", []))
    return max(words, default=0), up(sum(words) + max(0, len(words) - 1) * 4)


def paragraph(cell, width):
    if "image" in cell:
        image_width, image_height = numbers(cell["image"])
        return [image_width, max(10, image_height)]
    words = numbers(cell.get("words", []))
    if not words:
        return [0, 0]
    lines, line, occupied = [], 0, False
    for word in words:
        candidate = line + 4 + word if occupied else word
        if occupied and candidate > width:
            lines.append(line)
            line = word
        else:
            line = candidate
        occupied = True
    lines.append(line)
    return [near(max(lines)), near(len(lines) * near(cell.get("line_height", 10)))]


def table(case):
    rows = case["rows"]
    count = len(rows[0])
    assert count > 0 and all(len(row) == count for row in rows)
    edges = numbers(case["edges"])
    sx, sy = numbers(case["spacing"])
    lo, hi = [0] * count, [0] * count
    for row in rows:
        for j, cell in enumerate(row):
            ce = numbers(cell.get("edges", [0, 0, 0, 0]))
            a, b = text_bounds(cell)
            lo[j] = max(lo[j], up(a + ce[1] + ce[3]))
            hi[j] = max(hi[j], up(b + ce[1] + ce[3]))
    result = allocate(lo, hi, edges, sx, near(case["available"]))
    xs = origins(result["columns"], sx)
    receivers, paragraphs, heights = [], [], []
    for row in rows:
        row_receivers, row_paragraphs, natural = [], [], []
        for j, cell in enumerate(row):
            ce = numbers(cell.get("edges", [0, 0, 0, 0]))
            width = receiver(result["columns"][j], xs[j], ce)["content_width"]
            extent = paragraph(cell, width)
            row_receivers.append(width)
            row_paragraphs.append(extent)
            natural.append(up(extent[1] + ce[0] + ce[2]))
        receivers.append(row_receivers)
        paragraphs.append(row_paragraphs)
        heights.append(max(natural))
    ys = origins(heights, sy)
    grid_height = up(max(y + h for y, h in zip(ys, heights)))
    result.update({
        "receivers": receivers,
        "paragraphs": paragraphs,
        "rows": heights,
        "height": up(edges[0] + edges[2] + up(sy + grid_height + sy)),
        "column_origins": [near(sx + x) for x in xs],
        "row_origins": [near(sy + y) for y in ys],
    })
    return result


def assert_equal(case, actual):
    assert actual == case["expected"], (case["id"], actual, case["expected"])


def unique_object(pairs):
    result = {}
    for key, value in pairs:
        assert key not in result, ("duplicate JSON key", key)
        result[key] = value
    return result


def main():
    path = Path(__file__).with_name("box-table-00.json")
    data = json.loads(path.read_text(), object_pairs_hook=unique_object)
    assert data["version"] == 1
    assert data["stage"] == "BOX-TABLE-00" and data["status"] == "contract-data-only"
    ids = set()

    def collect(value):
        if isinstance(value, dict):
            if "id" in value:
                assert value["id"] not in ids, value["id"]
                ids.add(value["id"])
            for child in value.values():
                collect(child)
        elif isinstance(value, list):
            for child in value:
                collect(child)

    collect(data)
    scenario_fields = {
        "structure": {"id", "input", "expected"},
        "rejections": {"id", "boundary", "input", "expected"},
        "lifetime": {"id", "operation", "expected"},
        "fit_traces": {"id"},
        "scope": {"id", "scope", "expected"},
        "entrypoint_gates": {"id", "entry", "enabled_stage"},
    }
    for group, required in scenario_fields.items():
        assert isinstance(data[group], list) and data[group], group
        for case in data[group]:
            assert isinstance(case, dict) and required <= case.keys(), (group, case)
            assert isinstance(case["id"], str) and case["id"], (group, case)
            if group == "fit_traces":
                assert ("steps" in case) != ("expected" in case), case["id"]
                for step in case.get("steps", []):
                    assert {"width", "height", "from", "expected"} <= step.keys(), case["id"]
            if "table_case" in case:
                assert case["table_case"] in {item["id"] for item in data["tables"]}, case["id"]
    for case in data["length_resolution"]:
        font = near(case["source_font"] or case["fallback_font"])
        result = []
        for kind, value in case["spacing"]:
            value = near(value)
            assert kind in ("px", "em") and value >= 0
            assert kind == "px" or value == 0 or font > 0
            result.append(near(value * font) if kind == "em" else value)
        assert_equal(case, result)
    for case in data["widths"]:
        a = near(case["available"])
        actual = allocate(numbers(case["min"]), numbers(case["max"]),
                          numbers(case["edges"]), near(case["spacing"][0]), a)
        actual["overflow"] = actual["width"] > a
        if case.get("auto_margins"):
            assert actual["width"] <= a
            actual["margins"] = [near((a - actual["width"]) / 2)] * 2
        assert_equal(case, actual)
    for case in data["cell_receivers"]:
        edges = numbers(case["edges"])
        actual = receiver(near(case["track"]), near(case["origin"]), edges)
        if "content_min" in case:
            bound = near(case["content_min"])
            actual["border_min"] = up(bound + edges[1] + edges[3])
            assert actual["content_width"] >= bound
        assert_equal(case, actual)
    tables = {}
    for case in data["tables"]:
        tables[case["id"]] = table(case)
        assert_equal(case, tables[case["id"]])

    geometry = data["geometry"]
    records = {record["box"]: record for record in geometry["records"]}
    assert len(records) == len(geometry["records"]) == 9

    def content_origin(name, seen=None):
        if name is None:
            return 0, 0
        seen = set() if seen is None else seen
        assert name not in seen, "coordinate cycle"
        seen.add(name)
        record = records[name]
        x, y = content_origin(record["relative_to"], seen)
        return near(x + record["content"][0]), near(y + record["content"][1])

    absolute = []
    for name in ["header-a", "header-b", "body-a", "body-b"]:
        record = records[name]
        x, y = content_origin(record["relative_to"])
        fx, fy, w, h = record["frame"]
        absolute.append([near(x + fx), near(y + fy), w, h])
    assert absolute == geometry["absolute_cell_frames"]
    numeric = tables[geometry["table_case"]]
    assert records["table"]["frame"][2:] == [numeric["width"], numeric["height"]]
    for record in records.values():
        fx, fy, fw, fh = record["frame"]
        cx, cy, cw, ch = record["content"]
        assert fx <= cx and fy <= cy and cx + cw <= fx + fw and cy + ch <= fy + fh
        if record["relative_to"] is not None:
            parent = records[record["relative_to"]]["content"]
            assert fx >= 0 and fy >= 0 and fx + fw <= parent[2] and fy + fh <= parent[3]

    for case in data["fit_traces"]:
        if "table_case" in case:
            assert case["table_case"] in tables
    retry = data["fit_traces"][0]
    h = tables[retry["table_case"]]["height"]
    assert retry["steps"][0]["height"] < h == retry["steps"][1]["height"]
    strict = data["fit_traces"][1]
    assert near(strict["table_width"]) > near(strict["receiver_width"])
    assert not strict["expected"]["fit"]
    zero = data["fit_traces"][3]
    assert tables[zero["table_case"]]["height"] == 0
    assert zero["expected"]["table_operations_consumed"] == 1
    assert all(case["boundary"].startswith("core") for case in data["rejections"])
    assert {case["enabled_stage"] for case in data["entrypoint_gates"]} == {1, 2, 4, 5, None}
    numeric_count = len(data["length_resolution"]) + len(data["widths"]) + len(data["cell_receivers"]) + len(data["tables"]) + 1
    print(f"Verified {len(ids)} unique cases: {numeric_count} numeric/geometry oracles; remaining scenarios checked for schema/coverage only.")
    print("No production Go table behavior was executed or certified.")


if __name__ == "__main__":
    main()

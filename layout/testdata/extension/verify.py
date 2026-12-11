"""Check BOX-EXT-00 contract data, never production layout or runtime evidence."""

import argparse
from fractions import Fraction
import json
import math
from pathlib import Path
import struct


def require(condition, message):
    if not condition:
        raise ValueError(message)


def f32(value):
    value = float(value)
    try:
        return struct.unpack("!f", struct.pack("!f", value))[0]
    except OverflowError:
        return math.copysign(math.inf, value)


def from_bits(value):
    return struct.unpack("!f", bytes.fromhex(value))[0]


def upward(value):
    """Least float32 >= an exact rational, rejecting nonfinite publication."""
    near = f32(value)
    if not math.isfinite(near):
        raise OverflowError("nonfinite publication")
    if Fraction(near) < value:
        bits = struct.unpack("!I", struct.pack("!f", near))[0]
        bits += -1 if near < 0 else 1
        near = struct.unpack("!f", struct.pack("!I", bits))[0]
    if not math.isfinite(near):
        raise OverflowError("outward publication overflow")
    return near


def rational(value):
    return Fraction(f32(value))


def identity_check(data, sections):
    require(data["version"] == 1, "unexpected fixture version")
    ids = []
    for section in sections:
        require(isinstance(data[section], list) and data[section], section)
        ids.extend(case["id"] for case in data[section])
    require(len(ids) == len(set(ids)), "duplicate fixture ID")
    return len(ids)


def pack(case):
    require(case["axis"] in ("h", "v"), case["id"])
    main = 0 if case["axis"] == "h" else 1
    cursor, cross, origins = 0.0, 0.0, []
    for size in case["children"]:
        size = list(map(f32, size))
        require(len(size) == 2 and all(math.isfinite(v) and v >= 0 for v in size), case["id"])
        origins.append([cursor, 0] if main == 0 else [0, cursor])
        cursor = upward(Fraction(cursor) + Fraction(size[main]))
        cross = max(cross, size[1 - main])
    size = [cursor, cross] if main == 0 else [cross, cursor]
    require(size == case["size"] and origins == case["origins"], case["id"])


def envelope(rectangles):
    left = min(r[0] for r in rectangles)
    top = min(r[1] for r in rectangles)
    right = max(r[0] + r[2] for r in rectangles)
    bottom = max(r[1] + r[3] for r in rectangles)
    x, y = -upward(-left), -upward(-top)
    return [x, y, upward(right - Fraction(x)), upward(bottom - Fraction(y))]


def composition(case):
    rectangles, leaves = [], []

    def visit(node, x, y):
        width, height = map(rational, node["size"])
        rectangles.append([x, y, width, height])
        if "tag" in node:
            leaves.append([node["tag"], float(x), float(y)])
        for child in node.get("children", []):
            dx, dy = map(rational, child["at"])
            visit(child, x + dx, y + dy)

    visit(case, Fraction(0), Fraction(0))
    require(envelope(rectangles) == case["bounds"], case["id"] + " bounds")
    require(leaves == case["leaves"], case["id"] + " leaf order/origins")


def native(case):
    x, y, w, h = map(rational, case["frame"])
    _, right, bottom, _ = map(rational, case["margins"])
    extent = [max(0, x + w + right, x + w), max(0, y + h + bottom, y + h)]
    bounds = envelope([[Fraction(0), Fraction(0), *extent], [x, y, w, h]])
    require(extent == case["extent"] and bounds == case["bounds"], case["id"])


def baseline(height, present, y):
    return not present or math.isfinite(float(y)) and 0 <= float(y) <= height


def rejected(case):
    request, operation = case["input"], case["operation"]
    invalid = False
    if operation == "empty":
        invalid = any(not math.isfinite(float(v)) or float(v) < 0 for v in request["size"])
    elif operation == "hbox":
        cursor = Fraction(0)
        try:
            for value in request["width_bits"]:
                cursor = Fraction(upward(cursor + Fraction(from_bits(value))))
        except OverflowError:
            invalid = True
    elif operation == "compose":
        if "child_valid" in request:
            invalid = not request["child_valid"]
        elif "at" in request:
            invalid = any(not math.isfinite(float(v)) for v in request["at"])
        elif "present" in request:
            invalid = not baseline(request["height"], request["present"], request["y"])
        elif "x_bits" in request:
            try:
                upward(Fraction(from_bits(request["x_bits"])) + Fraction(from_bits(request["width_bits"])))
            except OverflowError:
                invalid = True
    require(invalid and case["cause"] == "ErrInvalidBox", case["id"])


def core_data(data):
    count = identity_check(data, ("packing", "composition", "native_envelopes", "baselines", "rejections", "ownership", "grouping"))
    for case in data["packing"]:
        pack(case)
    for case in data["composition"]:
        composition(case)
    for case in data["native_envelopes"]:
        native(case)
    for case in data["baselines"]:
        valid = baseline(case["height"], case["present"], case["y"])
        require(valid == case["valid"], case["id"])
        if valid:
            require(case["published_y"] == (case["y"] if case["present"] else 0), case["id"])
    for case in data["rejections"]:
        rejected(case)
    for case in data["ownership"]:
        require(case["action"] and case["expect"], case["id"])
    for case in data["grouping"]:
        def height(child):
            return child["height"] if "height" in child else sum(map(height, child["children"]))
        heights = list(map(height, case["children"]))
        prefixes = [sum(heights[:n]) for n in range(1, len(heights))]
        require(heights == case["immediate_heights"] and [10, sum(heights)] == case["size"], case["id"])
        require(sorted((v for v in prefixes if v <= 55), reverse=True) == case["future_prefixes_at_55"], case["id"])
    return count


def content_data(data, core):
    count = identity_check(data, ("selection", "native_spacing", "text_bounds", "generated_text", "ownership"))
    outcomes = {
        "complete": (True, True, True, "exhausted"),
        "partial": (True, True, True, "exact-remainder"),
        "no-fit": (True, False, False, "same-input"),
        "exhausted": (True, False, False, "same-exhausted-input"),
        "error": (False, False, False, "invalid"),
        "interrupted": (False, False, False, "invalid"),
    }
    for case in data["selection"]:
        actual = tuple(case[key] for key in ("valid", "box_valid", "progress", "rest"))
        require(actual == outcomes[case["outcome"]] and case["input_unchanged"], case["id"])
        if "logical_units" in case:
            require(case["logical_units"] == 1 and case["box_size"] == [0, 0] and case["progress"], case["id"])
    packs = {case["id"]: case for case in core["packing"]}
    for case in data["native_spacing"]:
        origins = packs[case["core_case"]]["origins"]
        require(len(origins) == len(case["root_frames"]), case["id"])
        moved = [[x + dx, y + dy, w, h] for (x, y, w, h), (dx, dy) in zip(case["root_frames"], origins)]
        require(moved == case["placed_frames"], case["id"])
        if "border_gap" in case:
            require(moved[1][1] - moved[0][1] - moved[0][3] == case["border_gap"], case["id"])
    for case in data["text_bounds"]:
        w, h = case["receiver"]
        aw, ah = case["allocation"]
        x, y, tw, th = case["text"]
        fits = aw <= w and ah <= h and y >= 0 and y + th <= h
        fits = fits and (case["allow_text_overflow"] or x >= 0 and x + tw <= w)
        require(fits == case["fits"], case["id"])
    for case in data["generated_text"]:
        if "inject" in case:
            require(not case["content_valid"] and not case["partial_result"] and case["source_unchanged"] and case["cause_preserved"], case["id"])
            continue
        words, space = case["word_widths"], case["space_width"]
        require(case["intrinsic"] == [max(words), sum(words) + space * (len(words) - 1)], case["id"])
        require(case["prepared_inputs"] == 1 and case["prior_result_unchanged"], case["id"])
        for trial in case["trials"]:
            lines, used = 1, 0
            for word in words:
                if used and used + space + word > trial["width"]:
                    lines, used = lines + 1, word
                else:
                    used += (space if used else 0) + word
            require(lines == trial["lines"] and lines * case["line_height"] == trial["height"], case["id"])
    for case in data["ownership"]:
        require(case.get("action", case.get("input")) and case["expect"], case["id"])
        if case["id"] == "independent-local-ids":
            a, b = case["input"]
            require(a["box"] == b["box"] and a["snapshot"] != b["snapshot"], case["id"])
    return count


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--content-fixtures", type=Path)
    args = parser.parse_args()
    core = json.loads(Path(__file__).with_name("box-ext-00.json").read_text())
    print(f"Core: {core_data(core)} contract records checked")
    if args.content_fixtures:
        content = json.loads(args.content_fixtures.read_text())
        print(f"Pagelayout: {content_data(content, core)} contract records checked")
    print("Schema/arithmetic checks passed; runtime evidence remains outstanding")


if __name__ == "__main__":
    main()

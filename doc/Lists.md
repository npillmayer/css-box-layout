# Unordered lists and markers

A list item participates in [normal flow](CSS-Algo-Overview.md) as a block.
The source adapter resolves list properties and indentation. The core owns
generated occurrences, their positions and consumption. The paragraph backend
owns line metrics and breaks. The painter owns marker ink.

## Input and identity

[`Display.ListItem`](../layout/list.go) requires static non-replaced block flow
and a copied `Style.List` with explicit type (none, disc, circle or square)
and position (outside or inside). Other boxes omit this style. The list item
does not implicitly establish a separate block formatting context. None keeps
the principal block and its edges. Image markers, counters, strings and
positioned items are outside this profile. See the
[CSS list model](https://www.w3.org/TR/CSS2/generate.html#lists) for the
distinction between the principal box and generated material.

Each visible item owns one `MarkerOccurrence` in the build's box-ID namespace.
Its `Source` is the item's source node, including zero. Suppression and none
allocate no marker. An outside marker lives on the principal. An inside marker
also appears as a leading `BoxMarker` leaf with the **same ID**, inserted before
mixed-run normalization. If the first authored child is a block, the marker
gets its own anonymous paragraph. A zero-sized marker remains significant.
The generated leaf has no ordinary style, source bytes, provenance endpoint,
atomic interior or independent structural cut.

[`MarkerMeasurer`](../layout/marker.go) receives the occurrence and a positive
effective source font size. It returns finite CSS-pixel width W, height H,
baseline from top B and gap G, with W, H, G nonnegative and 0 ≤ B ≤ H.
The service is pure and width independent. Metrics are cached within a call.
None needs no service. Only inside markers can require intrinsic measurement.
A missing or typed-nil service when needed gives `ErrMarkerServiceRequired`.

## Outside position

Follow the item's first normalized child through ordinary block and anonymous
block owners to the first inline group. A nested list item, independent
formatting context, atomic object, table or absent eligible child stops descent.
Do not skip an empty first paragraph or try a later sibling. This makes the
choice independent of line breaks and keeps nested targets separate.

An eligible target receives active `FirstLineMinimum` with ascent B and
descent H − B. Even an empty target must produce a line. Its anchor satisfies
`0 ≤ Top ≤ Baseline ≤ Bottom ≤ Extent.H` and both minima.
`AllowsMarginCollapse` must be false even for zero minima. An inactive request
requires a zero anchor.

Translate the target baseline through the final child content origins after
margin collapse. Let Y be the result relative to the item's content origin,
and L the item's used left border plus padding.

```text
marker origin = (−(L + G + W), Y − B)
```

The gap starts outside the left border. The marker adds no intrinsic or line
width. When descent stops, anchor at content start with Y = B and ensure a
natural content height of at least H. This fallback leaves descendant line
metrics alone. A positive minimum prevents collapse through the item.

## Inside position

An [inside occurrence](../layout/marker_inline.go) contributes one indivisible
advance W + G. Align B to the baseline and include its ascent and descent in
line metrics. Allow a break after the marker where whitespace policy permits.
Keep the gap even at a break. A marker too wide for an empty line overflows
that line without producing an empty line before it. The next line has no
marker indentation. The placement including its gap must fit the declared
paragraph extent, even if the extent exceeds the line measure.

With two breakable words of 24 px, a 4 px space and a 10 px marker advance,
min/max contributions are 24/62 px. Outside and none give 24/52 px. A suffix
after a consumed inside marker also excludes its advance.

## Geometry and fitting

`MarkerGeometryTable` is keyed by marker ID. Its `RelativeTo` points to the
item for outside placement and the group owner for inside placement. Markers
have no second rectangle in ordinary box geometry. A finite receiver checks
the actual marker rectangle, including left overflow. Text overflow permission
cannot excuse it.

- An outside marker travels with the first choice consuming its target line.
  The item-start fallback travels with the first progressing choice for the
  item. No independent outside-marker-only cut exists.
- Inside placements identify the newly consumed source-order prefix, even if
  returned in visual order. A complete choice consumes all pending markers.
  Marker-only progress can advance `Step` at byte offset zero.
- [Continuation state](../layout/fit_marker.go) records consumed IDs explicitly.
  Rejected trials change nothing. A block scope keeps pending decoration.
  A detached paragraph keeps its inside occurrence and source font but loses
  enclosing outside constraints. Accepted atomic interiors retain marker facts.

The [HTML adapter](../../pagelayout/content/list.go) requires an LTR source
item for visible markers. Markerless RTL items and bidirectional text in LTR
items are supported. [Marker records](../../pagelayout/content/marker.go)
retain color and geometric drawings. Paint visits outside records at the item
and inside records at the selected paragraph. See the [Go examples](../layout/list_example_test.go)
and [numeric fixtures](../layout/testdata/lists/box-list-00.json).

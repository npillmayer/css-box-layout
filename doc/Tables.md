# Native tables

A [table](../layout/table.go) participates as one block in the outer flow.
Inside it, cells in a column share a track width and cells in a row share
a height. The widest contribution can come from the last cell, so no cell
receives final line layout until all column widths are known. The structure
matches the header and body of a [GFM table](https://github.github.com/gfm/#tables-extension-).
The adapter supplies typed roles. Markdown conversion happens outside core.

## Projection and validation

```text
BoxTable
├─ BoxTableHeaderGroup
│  └─ BoxTableRow → one or more BoxTableCell
└─ BoxTableRowGroup (optional)
   └─ one or more BoxTableRow → the same number of cells per row
```

`InnerTable` on a block principal requires `Style.Table` with separate
`BorderSpacingX` and `BorderSpacingY`. Internal participants use
`DisplayInternal` and the matching `TableRole`. Roles retain their source IDs
and styles. Only cells own anonymous inline groups, one per cell even when
empty. Core accepts ordinary inline text and explicitly sized replaced inline
leaves in cells. A table may be a root or a normal block child, including in
a list item. Tables and cells contain margins. The table's outer margins still
participate in normal flow.

[Construction](../layout/table_build.go) checks the visible rectangle after
suppression. It drops collapsible inter-element whitespace at structural
positions. Preserved text there, block children in cells, nested tables,
non-replaced inline atomics, inline or positioned ancestry and anonymous
repairs are excluded. Internal roles cannot be standalone roots. A malformed
grid or misplaced metadata gives `ErrInvalidTable`. An unsupported layout such
as explicit track widths gives `ErrUnsupportedTable`.

- Widths are auto. Rows and groups have zero edges and cells have zero margins.
  Table and cell padding and borders and both spacings are finite nonnegative
  px or em. Table margins can be signed, with horizontal auto distribution
  and vertical auto resolving to zero. Percentages, including 0%, are excluded.
- Preflight resolves table lengths before measurement. Nonzero em needs an
  effective font size. Source fonts pass through structural roles. Zero em
  requires no scale. Validation also applies to hand-built input.
- The [`pagelayout` adapter](../../pagelayout/content/table_profile.go) verifies
  native tag roles, one slot per cell, LTR, auto layout, separate borders,
  visible empty cells, absolute spacing and transparent rows/groups.
  Authors supply `vertical-align: top` on cells. Left, right and center
  alignment become paragraph constraints. The HTML source profile excludes
  replaced elements even though typed core input admits sized leaves.

## Column sizing

The algorithm uses the minimum and maximum contributions of
[CSS automatic table layout](https://www.w3.org/TR/CSS22/tables.html#auto-table-layout)
with an explicit interpolation rule for this restricted grid.

[Used-value resolution](../layout/table_sizing.go) resolves edges and spacing.
Pending widths include structural roles and non-replaced inline records.
Horizontal auto table margins stay pending. A sized replaced leaf already has
its prescribed width. No pending storage can become a paragraph measure.

1. Measure each cell's min/max content widths and add its own horizontal
   padding and borders once. Take column-wise maxima over **all** rows.
2. Let `lo` and `hi` be the sums of column minima and maxima. Let `E` include
   the table's horizontal padding and borders and `columnCount + 1` spacing
   gaps. The table's own margins stay outside its intrinsic bounds.
3. Subtract specified margins from the containing width, count auto margins as
   zero and floor the result A at zero. Select the border width T between
   the minimum and maximum. For exact arithmetic the relationships are

```text
T = max(E + lo, min(A, E + hi))
t = (T − E − lo) / (hi − lo)
track[i] = min[i] + t × (max[i] − min[i])
```

When `hi == lo`, take the minima directly. Limit the interpolation factor to
[0, 1] for rounding at the endpoints. Preserve genuine intrinsic overflow.

For column minima [40, 80, 30], maxima [80, 240, 30] and E = 20 px, the
[fixture](../layout/testdata/tables/box-table-00.json) gives

| Available width | Table border width | Tracks |
| ---: | ---: | --- |
| 100 | 170 | 40, 80, 30 |
| 270 | 270 | 60, 160, 30 |
| 500 | 370 | 80, 240, 30 |

At 500 px two auto margins each take 65 px. A wide receiver does not force
stretch. [Finalization](../layout/table_widths.go) uses the allocated border
width when solving outer margins. It resolves cell descendants against final
receivers and clears pending flags on a private copy, including for zero widths.

## Rows and geometry

[Final layout](../layout/table_layout.go) calls each cell paragraph once.
A row takes the largest natural cell border height. Every cell receives that
height with content top-aligned. Keep the natural paragraph extent separately.
Row expansion never requires a second line break. Empty cells receive no
invented strut. Total height includes the table edges and `rowCount + 1` gaps.

For two rows with natural border heights [12, 20] and [30, 10], 4 px spacing
and 6 px of vertical table edges, row starts in table-content coordinates
are 4 and 28 px. The height is 6 + 20 + 30 + 3 × 4 = 68 px. Exactly one
gap separates header and body.

`RelativeTo` follows cell → row → group → table. Row and group frames equal
their content rectangles. Each cell frame uses the track and row allocations.
The smaller inner rectangle supplies the paragraph receiver.

## Numeric enclosure

The public geometry is float32. Compute sums in float64. Below, `near` rounds
once to nearest, `up` rounds outward and `down` rounds inward. Reject nonfinite
values. These rules specialize the [ordinary arithmetic](CSS-Algo-Overview.md#arithmetic-and-publication)
for shared tracks.

1. Use `up(contentBound + cellEdges)` for intrinsic contributions. For each
   candidate vector, publish cell x positions as
   `near(sum(previousWidths) + columnIndex × sx)`. Enclose the published
   frames outward to get row width, then compute `up(sx + rowWidth + sx)`
   and add table edges outward. Use these envelopes for both intrinsic limits.
2. Select T with `down(A)`. Publish each interpolated track inward, respecting
   its representable minimum. Recompute the enclosing border requirement and
   allocate the larger of T and that requirement. Actual excess remains visible
   to fitting. Fractional slack stays in the allocation.
3. Keep `Frame.W` equal to the column width. Use `down(trackWidth − cellEdges)`
   for the local receiver. Publish the content origin with `near` and also
   bound the receiver by the remaining distance to the published far edge.
   A 20 px track with a float32 left edge of 0.3 gives an inward receiver
   of 19.69999885559082 px. Adding the edge back would yield 19.999998092651367
   and incorrectly shrink the shared frame.
4. Natural cell heights use `near(paragraphHeight + verticalEdges)`. Enclose
   paragraph and edges outward for row allocation and check the inward receiver
   after publishing the leading edge. Extreme ratios may require advancing
   the allocation by one float32 step and checking again.
5. Flatten row starts as `near(sum(previousHeights) + rowIndex × sy)`.
   A group starts at `near(sy + firstRowStart)` and a local row at
   `near(rowStart − firstRowStart)`. Enclose both the flattened grid and
   the published groups, including the outer gaps. Recompute the table content
   origin and far-edge limits after external placement. Keep child frames and
   natural paragraph output intact.

## Finite receivers

[Structural fitting](../layout/fit_table.go) treats a native table as one
operation. Cuts exist before and after the table. A whole table can be a
block scope. Rows, cells and cell paragraphs cannot be detached for fitting.
Each cell must yield a complete choice with `Complete=true` and zero requested
height. Freeze the first complete result, including images and final geometry.
A retry before the table may recompute columns. A continuation after the table
cannot consume it again. A zero-height grid still makes structural progress.

Check all structural frames, cell allocations, image placements, text policy,
margins and pending edges. Deferring outer vertical bounds cannot waive the
table's own height limit. A first-child table triggers the outside list marker's
item-start fallback. [Repeated headers](API.md#fixed-sequences-and-repeated-table-headers)
require a separate declaration on a finished table. See the
[executable layout and fitting example](../layout/table_example_test.go).

# Initial table layout design

Status: initial design, 2026-12-10. BOX-TABLE-00 has now frozen the
[target contract](CSS-Algo-Overview.md#initial-table-contract),
[input types](Pass-Signatures.md#table-contract-signatures) and
[numeric fixtures](../layout/testdata/tables/README.md); those resolve the
representation and float32 details of this sketch. The target is tables generated
by GitHub Flavored Markdown (GFM), with a deliberately small supported CSS profile.
BOX-TABLE-01–05 now implement construction, provenance, cell-group enumeration,
intrinsic measurement, preliminary used values and private column/receiver
finalization, whole-tree layout/geometry and indivisible fitting. BOX-TABLE-06
validates real GFM through the bounded w3c-dom/tytui continuous-flow consumer;
consumer pagination remains future work. The implemented contract
remains [CSS-Algo-Overview.md](CSS-Algo-Overview.md); frozen implementation
decisions belong in [Exec-Roadmap.md](Exec-Roadmap.md).

The main addition is a table coordinator: measure every cell, allocate shared
column widths, lay out the cells at those widths, then allocate row heights.
Existing paragraph measurement and layout services remain responsible for text.

## 1. Supported profile

| Area | Initial support |
| --- | --- |
| Placement | Static block-level table in normal block flow, including a list-item body; also usable as the supplied layout root |
| Structure | One header group with one row, followed by an optional nonempty body group; every row has the same positive cell count |
| Cells | Exactly one row and one column per cell; empty cells are retained |
| Contents | Supported inline text, inline styling and explicitly sized replaced leaves such as images |
| Widths | Automatic table and cell widths; no explicit columns or column groups |
| Heights | Content-driven; no specified table, row or cell heights |
| Alignment | Top vertical alignment; left/center/right text alignment through the paragraph adapter |
| Borders | Separate cell borders; `empty-cells: show`; horizontal and vertical border spacing |
| Edges | Table/cell padding and border widths, plus table margins; definite px/em lengths, with horizontal auto table margins allowed |
| Direction | Existing horizontal, left-to-right layout profile |
| Fitting | Whole table indivisible; no break inside any row or cell |

Nested tables are rejected at every depth inside a cell. Block paragraphs,
lists and non-replaced inline-block interiors inside cells are also outside this
first profile. Existing inline typography limitations still apply: table support
does not expand the text service's whitespace or decoration capabilities.

Defer spans, collapsed borders, captions, footers, explicit table/column/cell widths,
percentage sizing/edges, fixed table layout, baseline/middle/bottom alignment,
inline tables, and tables inside positioned or inline-atomic subtrees. Separate
borders with zero spacing remain separate borders, including adjacent double
edges. No border conflict resolution is needed.

This is a supported stylesheet profile, not a replacement for arbitrary author
CSS. An adapter must reject unsupported requests rather than silently translating
collapsed borders, spans or baseline alignment into supported behavior.

## 2. Source adaptation and structural input

[GFM tables](https://github.github.com/gfm/#tables-extension-) produce a header
row and zero or more body rows, with inline cell contents. The Markdown parser
already pads short body rows and drops excess cells. A header-only table has no
body group. Core receives the resulting styled structure; it does not parse
Markdown or repair its row lengths.

The HTML/CSS adapter supplies typed roles for table, header/body group, row and
cell. It also supplies resolved border spacing and existing box styles. It checks
effective `rowspan` and `colspan` before projection: only one is accepted,
including rejection of `rowspan=0`. Header fonts, colors, text alignment and
image dimensions remain adapter/typography/renderer responsibilities. Core must
not derive these from tag names or inspect raw CSS strings.

Normalized shape accepted in BOX-TABLE-00:

```text
BoxTable                         (block-level; table formatting context)
  BoxTableHeaderGroup
    BoxTableRow
      BoxTableCell               (independent flow interior)
        BoxAnonymousInline
          existing inline/text/replaced nodes
      ...
  BoxTableRowGroup [body]         (optional)
    BoxTableRow
      BoxTableCell
        BoxAnonymousInline
      ...
    ...
```

Keep groups, rows and cells as identified nodes, preserving their source
association and styles. Empty cells receive an empty inline group. Ignore only
collapsible inter-element whitespace in structural positions; reject other
content and malformed visible structure. General CSS anonymous-table fixup is
deferred. Validate before ordinary block normalization can split or hoist an
unsupported cell child out of its table.

CSS distinguishes a table wrapper from its grid. For this caption-free profile,
one `BoxTable` can represent their coincident border-edge extent: margins belong
to outer participation, while borders/padding enclose the grid. An explicit
wrapper can be introduced with captions later. This does not turn table children
into ordinary stacked blocks. See [CSS Display](https://www.w3.org/TR/css-display-3/#table).

`IsBlockLevel` should recognize the table's outer participation. Cell interiors
can use block-container helpers; tables, groups and rows require table dispatch.
Do not classify all table roles as ordinary block containers to reuse traversal.
`InlineGroups` must enumerate cell groups in row order with the cell as owner.
No new typography interface is required for this profile.

## 3. Fit into the existing passes

The public pipeline remains:

```text
BuildLayoutTree -> ResolveUsedValues -> FlowLayout
                        MeasureIntrinsic is also available independently
```

| Pass | Table responsibility |
| --- | --- |
| [Build](../layout/build.go) | Validate the bounded structure, snapshot typed input, allocate IDs, normalize cell inline groups |
| [ResolveUsedValues](../layout/used_values.go) | Resolve definite edges and spacing; mark table-dependent widths pending |
| [Intrinsic measurement](../layout/intrinsic.go) | Measure cells and aggregate column/table bounds without final layout |
| Flow width finalization | Choose table/column widths and re-resolve cell descendants in a private used-values table |
| [Flow geometry](../layout/layout.go) | Lay out cell interiors once, select row heights and publish positions |

Extend the existing intrinsic traversal and late-width finalization rather than
calling public `MeasureIntrinsic` independently for every cell. Reuse an
invocation-local cache. An enclosing auto-sized ordinary container must see the
table's intrinsic contribution before choosing its own width; final table sizing
then uses the resulting containing width.

All final widths must be ready before final paragraph callbacks. Do not pass
provisional zero widths or the full table width to cell paragraphs. Border
spacing belongs to table sizing; cell margins are zero. Rows and groups have zero
layout edges in this profile; internal table roles do not run the ordinary block
margin equation. Resolve outer table auto margins after choosing the table width,
as for a known-width outer box.

Keep the existing root anchoring convention. The table contains its interior
margins and cannot collapse through; its own outer margins participate in the
surrounding normal-flow rules. Cells never collapse margins with neighboring
cells, rows or the surrounding document.

## 4. Width and height algorithm

These are mathematical equations for the restricted profile, not a claim to
implement the complete CSS Tables Level 3 algorithm. CSS 2 permits different
automatic algorithms; [its table width discussion](https://www.w3.org/TR/CSS22/tables.html#auto-table-layout)
and the [Level 3 distribution rules](https://www.w3.org/TR/css-tables-3/#width-distribution)
provide the basis for this proposal. Fixed layout is deliberately omitted.

Let `C >= 1` be the column count, `R >= 1` the total row count, and `sx`, `sy`
the nonnegative horizontal and vertical spacing. Flatten header/body rows into
one ordered grid view for calculation, retaining their structural nodes.

### Measure cells and columns

For cell `(r,j)`, obtain content min/max widths from the existing intrinsic
service and add its horizontal padding and separate borders once:

```text
cellMin[r,j] = contentMin[r,j] + horizontalCellEdges[r,j]
cellMax[r,j] = contentMax[r,j] + horizontalCellEdges[r,j]

min[j] = max over r of cellMin[r,j]
max[j] = max over r of cellMax[r,j]

E   = horizontalTablePaddingAndBorders + (C + 1) * sx
MIN = E + sum(min[j])
MAX = E + sum(max[j])
```

The spacing includes both outer gaps, not just gaps between columns. Table
intrinsic bounds exclude its own margins, matching the public measurement
contract. Require finite values and `0 <= min[j] <= max[j]`.

### Select widths

Let `A` be the containing content width minus the table's specified horizontal
margins, treating auto margins as zero, floored at zero. Choose a table border
width `T`, then a column budget `B`:

```text
T = max(MIN, min(A, MAX))
B = T - E
```

If `A < MIN`, retain `T = MIN`: the table overflows horizontally. Do not shrink
text, discard cells or clamp intrinsic bounds to make it fit. If `A > MAX`, the
auto table remains at `MAX`; a full-width table is a later explicit-width feature.

Distribute the budget by interpolating between the two column vectors:

```text
lo = sum(min[j])
hi = sum(max[j])

if hi == lo:
    width[j] = min[j]
else:
    t = (B - lo) / (hi - lo)
    width[j] = min[j] + t * (max[j] - min[j])
```

For this profile, `0 <= t <= 1`; no excess-width distribution is needed.
`width[j]` is a cell border-box allocation. Each cell's paragraph receives that
allocation minus its own horizontal padding and borders.

Example: `min = [40,80,30]`, `max = [80,240,30]`, `E = 20`, `A = 270` gives
`B = 250`, `t = 0.5`, and columns `[60,160,30]`. At `A = 100` the table remains
170 wide; at `A = 500` it remains 370 wide.

BOX-TABLE-00 pins the [publication policy](CSS-Algo-Overview.md#table-publication):
accumulate in float64, round intrinsic/grid enclosure outward and content
receivers inward. Cell frames use the shared column allocation, not ordinary
block recomposition of an already narrowed receiver. Include published-position
enclosure in table bounds, retain actual overflow and leave ordinary-flow
arithmetic unchanged. The equations above describe the unrounded algorithm;
the accepted contract and fractional fixtures govern publication.

### Lay out cells and rows

For each cell, realize its supported inline atomics and call the existing inline
layouter once at the final content width. Preserve paragraph results by group
BoxID and cell OwnerID in the adapter's invocation-local storage.

```text
naturalHeight[r,j] = paragraphHeight[r,j] + verticalCellEdges[r,j]
rowHeight[r]       = max over j of naturalHeight[r,j]

tableHeight = verticalTablePaddingAndBorders
            + (R + 1) * sy + sum(rowHeight[r])
```

Allocate each cell the row height, keeping content top-aligned. The cell's
allocated `Content.H` is its row height minus its own vertical edges; the actual
paragraph extent remains unchanged. This allows backgrounds and borders to
cover the complete cell without adding fictitious lines or invoking layout again.
An empty cell has only the height supplied by the existing empty-group contract
and its edges; do not invent a table-specific text strut.

## 5. Geometry and ownership

Publish table, group, row and cell geometry in the existing result table. In
table-content coordinates, the first cell starts at `(sx, sy)`. Subsequent column
and row origins advance by the preceding allocation plus one spacing gap.
There is exactly one gap between header and body, as between any two rows.

Keep `RelativeTo` consistent with the structural parent: groups refer to the
table, rows to their group, and cells to their row. A group's rectangle encloses
its rows and their intervening gaps; it adds no leading/trailing spacing. Rows
enclose their cells and intervening column gaps. Cell descendants continue using
cell-content coordinates. Root `RelativeTo` remains zero.

Cell border origins and allocated widths must align by column despite differing
cell padding. `Frame` is the table-cell allocation; `Content` is the inward
receiver within its edges. A representational remainder does not change those
edges. Retain actual paragraph extents separately. Painting remains external; supporting separate
cell/table borders does not add table-layer painting or row/group decorations.

Trees and styles stay immutable. Column allocations, natural cell heights and
geometry are invocation-local scratch/results, never node fields. Resize starts
a new invocation. Failure preserves callback causes and publishes no partial
result; the adapter commits retained paragraph output only with successful
document layout. Build failures retain the existing root/node source locations.

## 6. Indivisible fitting boundary

Whole-tree layout does not imply support in `StructuralFitter`. Its first table
extension must expose only before-table and after-table cuts. Snapshot table
structure as usual, measure columns across the entire table, complete every cell,
and accept the table only when the complete allocation fits the receiver.
Never expose a paragraph or block cut inside a cell as a legal table break.

This needs a dedicated indivisible block operation; a table is not an inline
atomic. Reuse the fitter's complete-paragraph protocol and ownership rules for
the interiors. Non-fit leaves the continuation before the table. A table taller
than an empty receiver remains non-fitting; core does not scale or split it.
Complete layout can still return finite overflowing geometry without certifying
fit. Existing text-overflow permission must not license an oversized table box.

It is reasonable to land whole-tree support first. Until the indivisible
operation exists, reject table-bearing fitter input explicitly with the existing
unsupported-fit mechanism, before callbacks. Do not route it through ordinary
block traversal as an approximation. Row-boundary pagination, repeated headers
and per-cell continuations are later work.

## 7. Implementation boundary and acceptance examples

Work can proceed in three small steps, without introducing a general table API:

1. Add typed table roles, bounded validation, identity/provenance and inline-group
   enumeration. Add only metadata needed by this profile; retain header/body
   identity but defer span allocation and general wrapper/fixup machinery.
2. Add table intrinsic aggregation, late column allocation, cell layout and
   geometry. Dispatch through the existing public layout/measurement entry
   points. Update their contracts when behavior is implemented.
3. Add indivisible table fitting and one real GFM-to-layout integration example.
   Keep HTML/CSS projection and typography changes in their owning modules.

Initial regression cases should cover:

- Unequal columns: the numeric example above at narrow, intermediate and wide
  receivers, including an unbreakable word and a sized image.
- Global measurement: the widest content appears in the last body row and
  changes earlier cells' wrapping. Header typography also contributes.
- Structure: header-only table, empty cells, and a table between ordinary blocks
  or in a list-item body; retain IDs and cell ownership through enumeration.
- Heights and edges: different padding, multiline cells, top alignment,
  zero/nonzero spacing, and exactly one header/body gap.
- Numerical behavior: fractional edges and column allocations, zero intrinsic
  widths, nonfinite rejection, and no concealed horizontal overflow.
- Validation: nested table, span, block cell content, malformed row length and
  unsupported style fail at the appropriate adapter/core boundary.
- Lifetime: layout at two widths leaves the tree, used input and earlier result
  unchanged; service failure publishes nothing; each final cell group is laid
  out once per whole-tree invocation.
- Fitting: whole-table acceptance, non-fit without consumption, complete
  overflow, and absence of internal cuts. Reject unsupported fitter input until
  this path is implemented.

Future spans should extend the grid/constraint calculation around identified
cells. They should not require flattening away the cell content trees. No span
solver, border-collapse machinery or pagination state is designed into this
first slice.

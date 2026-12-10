# BOX-TABLE-00 acceptance data

Status: accepted core contract data, 2026-12-10; BOX-TABLE-01–05 construction,
intrinsic measurement, preliminary resolution, width finalization and whole-tree
geometry, plus indivisible structural fitting, are implemented.
The [target contract](../../../doc/CSS-Algo-Overview.md#initial-table-contract),
[typed input](../../../doc/Pass-Signatures.md#table-contract-signatures),
and [execution stages](../../../doc/Tables-Exec-Roadmap.md) own the semantics.
Separate BOX-TABLE-06 [consumer evidence](../../../doc/Tables-Exec-Roadmap.md#table-stage-06)
covers GFM, w3c-dom, real fonts and retained SVG painting. These core fixtures
remain independent of those modules and resources.

`box-table-00.json` contains literal expected results, independent of production
layout code. `verify.py` checks schema, arithmetic, published float32 values and
scenario coverage without importing or calling core. Run:

```sh
python3 layout/testdata/tables/verify.py
```

This verifies the design data only. The runtime evidence below separately checks
callback requests, identities, error causes and immutable lifetimes. Scenario
records are test specifications, not runnable paragraph checkpoints.

BOX-TABLE-01 runtime evidence is in [table_test.go](../../table_test.go) and
[table_gates_test.go](../../table_gates_test.go): all five structural cases and
19 construction-time rejections, plus source/ownership, ancestry, enumeration
and gate regressions. BOX-TABLE-02 now executes `nonzero-em-missing-font` during
resolution; build still preserves unresolved em values.

[table_sizing_test.go](../../table_sizing_test.go) executes the intrinsic portions
of all eight `widths` and seven `tables` fixtures, plus all three `length_resolution`
fixtures. It also checks pending values, effective fonts, bounds/protocol errors,
overflow, cache ownership, retries and concurrent reuse. These tests do not yet
certify heights, geometry or fit traces.

[table_widths_test.go](../../table_widths_test.go) executes all eight selected
`widths`, all four `cell_receivers` and the horizontal portions of all seven
`tables` fixtures through private finalization. Additional tests cover margin
budgets, font/descendant resolution, finite interpolation-enclosure overflow,
maximum-finite spacing, cache reuse, failure/cancellation and copied/concurrent
ownership. BOX-TABLE-04 enables public flow and BOX-TABLE-05 enables fitting;
fixed tables remain unsupported.

[table_layout_test.go](../../table_layout_test.go) executes the complete seven
`tables` fixtures and nine-record `geometry` oracle through public flow, including
one final call per cell, realized images, natural paragraph heights, shared row
allocations and composed cell coordinates. Additional regressions cover multirow
bodies, zero spacing/separate borders, margin and marker barriers, fractional
height/placement budgets, overflow, service/protocol errors, resize and concurrent
ownership. Real typography, painting and indivisible fit traces remain unverified
by this whole-tree milestone.

[fit_table_test.go](../../fit_table_test.go) executes the seven table fixtures in
finite and complete fitting and the six `fit_traces` plus scope scenarios. It
checks before/after cuts, whole-table child rebinding, exact remaining intrinsics,
changed-width retries, zero-height progress, strict physical bounds, retained
cell/image output and copied/concurrent ownership.
[fit_table_protocol_test.go](../../fit_table_protocol_test.go) adds completion
failure, stop, cancellation, work-limit, marker, font and overflow-policy cases.
The [public example](../../table_example_test.go) demonstrates measurement,
wrapping and indivisible fitting with deterministic services. Real typography
and painting are covered by the separate consumer proof linked above.

## Conventions and services

- Units are CSS pixels. Numeric input resolves to float32 before wider arithmetic.
  Edges are `[top,right,bottom,left]`, representing combined padding and border
  for numeric examples; runtime fixtures must supply the documented decomposition
  (padding only unless a case says otherwise). Rectangles are `[x,y,w,h]`.
  Intrinsics are `[min,max]`, extents `[w,h]`. Row zero is the single header row;
  subsequent rows belong to one body group. IDs/names are case-local.
- `widths` uses already measured cell-border column bounds. `available` excludes
  specified table margins; `auto_margins` requests the known-width centering
  result for a non-root table. Root placement remains anchored.
- `tables` supplies fake cell contents. Words are indivisible advances separated
  by a 4px space only when on the same line. Min-content is the largest word;
  max-content is the sum including interword spaces. Greedy wrapping places an
  oversized word on an otherwise empty line, retaining overflow. Line height is
  the cell's explicit `line_height`, or 10. Empty contents have zero extent.
- An `image:[w,h]` is an explicitly sized replaced leaf, with no margins/edges in
  these cases. Its bounds are `[w,w]`; its single fake line has height max(10,h)
  and top-aligned atomic placement `[0,0]`. This is a deterministic provider
  policy, not new image baseline behavior in core. Mixed image/text wrapping can
  be tested later with the existing atomic protocol.
- Measurement returns bounds only, without layout/output. Final layout records
  cell OwnerID/group BoxID and the exact assigned ContentWidth. It supplies the
  fake extents/placements and detached output, once per group in a successful
  whole-tree invocation. Fault injection raises the supplied sentinel cause.
- The fake fitter uses `Complete=true` inside a table and yields one complete
  cell result with cloneable output. It does not expose a cell-prefix choice as
  a table cut. Empty completion still lets core consume the table operation.
  A stopped/failed provider is not exhaustive non-fit. Retained output must
  survive mutation of provider scratch and later retries.

## Publication oracle

The verifier implements these small equations independently of core:

1. Cell border bounds round outward; column bounds are maxima. Publish column
   origins from float64 prefix sums once to nearest. Enclose published frames
   outward, then include both outer spacing gaps and table edges. Use that
   enclosure for table min/max bounds.
2. Select the table target between those bounds and inward available width.
   Interpolate min/max column vectors, cap only representational endpoint excess,
   and publish tracks inward. Enclose the chosen tracks again and retain any
   real overflow; no epsilon and no redistribution to a cell margin.
3. Cell `Frame.W` equals the track allocation. Its content receiver rounds
   inward after subtracting edges and is additionally limited by the published
   far-edge budget. A small remainder is allocation rounding, not a modified
   padding value. Ordinary block width recomposition is intentionally not the
   oracle for an allocated table cell.
4. Row allocation encloses natural cell heights. Published row origins and
   complete grid bounds determine table height, with exactly one header/body gap.
   Paragraph extents remain natural; cell allocations stretch to row height.

The 159-by-68 fixture carries all nine table/group/row/cell geometry records.
Its row rectangles exclude outer horizontal gaps; group rectangles add no
vertical gaps. First cell/row origins in table-content coordinates are `(3,4)`;
the next column/row origins are `66` and `28`. Every `RelativeTo` names the
structural parent. Anonymous inline/text geometry remains governed by the
existing paragraph contract and is not invented here.

The fractional 20px-column case deliberately uses different 0.3px/0.25px cell
insets. Both allocated frames stay 20px wide even though ordinary recomposition
of one inward receiver would produce the preceding float32 number. Endpoint
excess at an outward max-content bound and nonfinite/negative inputs have
separate cases. JSON strings `NaN` and `+Inf` denote injected nonfinite input.

## Coverage and owning stages

| Group | Runtime obligation |
| --- | --- |
| `length_resolution` | BOX-TABLE-02: source/fallback font and zero-em spacing, without typography dependencies |
| `structure`, `rejections` | BOX-TABLE-01: shape, typed values, suppression, errors and source ownership; later entry points repeat validation |
| `widths`, `cell_receivers` | BOX-TABLE-02/03: intrinsic bounds, column selection, publication, late margins and receivers |
| `tables`, `geometry` | BOX-TABLE-04: wrapping, row allocation, coordinate composition, images and empty cells |
| `lifetime` | BOX-TABLE-02–05: callback ordering, rollback and copied ownership |
| `fit_traces`, `scope` | BOX-TABLE-05: whole-table consumption, retries, completion, scopes and strict fit |
| `entrypoint_gates` | BOX-TABLE-01–05: temporary rejection and eventual support, including hand-built trees |

The structural scenario symbols describe typed roles, not HTML parsing.
Adapter preconditions are exercised in BOX-TABLE-06; their tests and CSS
property resolution remain outside these BOX-TABLE-00 core fixtures.

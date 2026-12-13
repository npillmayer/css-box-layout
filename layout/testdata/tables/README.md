# Native table fixtures

Use the [input and sizing rules](../../../doc/Tables.md) to interpret the grid.
Compare the [numeric enclosure rules](../../../doc/Tables.md#numeric-enclosure)
and [finite receiver checks](../../../doc/Tables.md#finite-receivers) separately.

`box-table-00.json` contains literal expected results, independent of production
layout code. `verify.py` checks schema, arithmetic, published float32 values and
scenario coverage without importing or calling core. Run:

```sh
python3 layout/testdata/tables/verify.py
```

Run the structural, measurement, allocation and fitting cases from the module root.

```sh
go test ./layout -run 'Table|_tables' -count=1
```

The [public example](../../table_example_test.go) demonstrates measurement,
wrapping and indivisible fitting with deterministic services. For the source
profile see [native HTML tables](../../../../pagelayout/doc/CONTENT-LOADING.md#native-tables).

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

## Find the corresponding test

| Fixture | Test |
| --- | --- |
| `structure`, `rejections`, `entrypoint_gates` | [Construction](../../table_test.go) and [input validation](../../table_gates_test.go) |
| `length_resolution`, intrinsic `widths` | [Sizing](../../table_sizing_test.go) |
| Final `widths`, `cell_receivers` | [Allocation](../../table_widths_test.go) |
| `tables`, `geometry` | [Whole layout](../../table_layout_test.go) |
| `fit_traces`, `scope`, `lifetime` | [Fitting](../../fit_table_test.go) and [service protocol](../../fit_table_protocol_test.go) |

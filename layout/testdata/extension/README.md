# Composition and packing fixtures

Use the [finished-box contract](../../../doc/API.md#finished-boxes) and
[declared cuts](../../../doc/API.md#declared-fragmentation) to interpret
allocations, coverage and legal prefixes.

`box-ext-00.json` contains literal independent expected results. `verify.py` uses
only Python's standard library and imports no production code. It checks case
identity, schema obligations, small equations and float32 publication; it never
rewrites expected data. Run from the css-box-layout module:

```sh
python3 layout/testdata/extension/verify.py
python3 layout/testdata/extension/verify.py --content-fixtures ../pagelayout/extension/testdata/box-ext-00.json
```

The second command also checks the owning adapter's linked expectations. Sibling
data is optional; core has no runtime or default-check dependency on pagelayout.

## Conventions and independent oracles

- Sizes are `[w,h]`, origins `[x,y]`, rectangles `[x,y,w,h]` and margins
  `[top,right,bottom,left]`, all in CSS pixels. Decimal inputs narrow to float32
  before arithmetic. Strings `NaN`, `+Inf`, `-Inf` denote explicit invalid runtime
  inputs, not JSON nonstandard numeric values. Bit strings encode IEEE float32.
- Packing cases use ordinary child allocations, including zero-axis spacers.
  Each cursor addition is evaluated exactly as a rational sum of published
  float32 values, then rounded upward to the next representable float32. The
  checker uses integer/Fraction arithmetic rather than the production helpers.
  Cross-axis allocation is max, with zero for empty input. Baselines are absent.
- The small-positive-advances case pins origins `0,1,1+2^-23` and final size
  `1+2^-22`. Accumulating tiny advances with ordinary float32 nearest addition
  would lose content. The outward-overflow case adds a quarter top ULP to MaxFloat32;
  it must fail publication rather than saturate.
- Composition bounds union every declared allocation, including nested wrappers,
  with translated child allocations. These fixtures contain no text-overflow
  exceptions, so AllocationBounds and ContentBounds coincide. Leaf order follows
  declaration order, not coordinates. Runtime tests must additionally retain
  owner-specific text facts, not use these unions as fit certificates.
- Native-envelope cases describe already laid-out facts, not CSS source inputs.
  Their simple extent equation is max(0, frame right + right margin, frame right)
  and similarly vertically; bounds union that origin-anchored extent with the
  signed frame. Real adaptation uses the native result's published Extent and
  retained descendant facts; it must not recalculate arbitrary native output from
  this simple root-only equation. In the native packing cases, B's border origins
  are `(2,30)` vertically and `(44,4)` horizontally. Root spacing is applied once.
- Use the grouping fixtures to compare nested tree shapes and the eligible
  immediate cuts. Neither boundary adjacent to a standalone spacer is legal.

## Run the Go cases

```sh
go test ./layout -run 'Compose|Spacer|Packing|Split|FragmentSequence|ExampleHBox' -count=1
```

Compare [construction](../../composition_test.go), [packing](../../packing_test.go)
and [retention](../../composition_retained_test.go) for signed overflow,
nested groups and copied inspection. The [split cases](../../fragmentation_test.go)
exercise eligible prefixes and exact remainders. For source-backed output see
the [rendering example](../../../../pagelayout/extension/testdata/proof/README.md).

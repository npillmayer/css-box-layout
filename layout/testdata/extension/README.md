# BOX-EXT-00 acceptance data

Status: frozen contract expectations, 2026-12-11. BOX-EXT-01–02 execute the
construction and packing subsets in Go tests; BOX-EXT-03 adds native adapter
and retained rendering evidence. Fragmentation remains future work. The
[frozen decisions](../../../doc/Exec-Roadmap.md#extension-initial-decisions),
[target signatures](../../../doc/Pass-Signatures.md#extension-contract-signatures)
and [execution packages](../../../doc/Extension-Exec-Roadmap.md) own the contract.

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
- Grouping fixtures verify retained tree shape now. Their future prefix heights
  describe the agreed shallow-cut policy for BOX-EXT-07, not currently callable
  fragmentation. No standalone spacer sits at those proposed cut boundaries.

## Runtime evidence and remaining obligations

| Data | Implementing package / obligation |
| --- | --- |
| Composition, baseline and relevant rejection cases | BOX-EXT-01 complete: actual checked construction, nested bounds, errors and copied inspection |
| Packing, zero axes, fractional publication and packer overflow | BOX-EXT-02 complete: actual constructors and fixed packing |
| Native envelopes, identity and payload lifetime | BOX-EXT-01 covers private retained facts; BOX-EXT-03 adds native adaptation, detached source/paint retention and a [rendering proof](../../../../pagelayout/extension/testdata/proof/README.md) |
| Source/zero-height coverage and selection outcomes in pagelayout data | BOX-EXT-03 covers native scopes/selection and zero-size coverage; 04–06 retain supplied-text and host-acceptance work |
| Grouping and future prefixes | BOX-EXT-01–02 retain manual/packed groups; BOX-EXT-07 still must execute declared splitting |

[Construction tests](../../composition_test.go) execute the three composition
fixtures, five baselines and 11 non-packer rejection cases. The `empty` fixture
operations exercise the same dimension contract through childless `Compose`.
[Packing tests](../../packing_test.go) execute all ten packing cases, both grouping
cases, both packer rejections on both axes, and all five invalid-dimension cases
through `EmptyBox`. They also cover invalid spacers/children, retained zero-size
children, input/inspection ownership, child baselines and signed overflow.
Independent literal expectations cover both axes' fractional/subnormal advances,
including an operand lost in a float64 sum, and nested fractional groups whose
published total differs from a flattened assembly. Native-envelope packing checks
retain the original frame offsets and payload order without reapplying margins.
[Private retention tests](../../composition_retained_test.go) exercise the three
published native envelopes, cloned payload lifetime and independently qualified
local IDs; they are not public native-adapter or real painting evidence.
Additional runtime checks cover detached inspection, zero axes, nested groups,
concurrent reuse, per-owner text permission, retained payload order and numeric
publication from original facts rather than cached rounded aggregates. Run:

```sh
go test ./layout -run 'TestCompose|TestSpacer|TestPacking|ExampleCompose|ExampleHBox' -count=1
```

Schema/arithmetic verification cannot establish cloned ownership, callback counts,
painting, error causality or exact continuation behavior. Those prose scenarios
remain required runtime tests in the named packages. Invalid construction must
publish no partial Box; all alternatives preserve original inputs and prior output.

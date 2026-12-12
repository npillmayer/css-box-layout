# layout

This package implements the core CSS box layout pipeline. It defines the layout tree (E), builds it from a styled render tree (D), and provides the entry points for resolving used values and running flow layout. The focus is correctness and clarity over optimization.

## Scope
- BuildLayoutTree: structural box tree construction (anonymous boxes, split+hoist).
- Bounded GFM table construction, source provenance and cell-group enumeration;
  intrinsic bounds, column allocation, cell layout and shared row geometry.
  Structural fitting consumes whole tables, supports retries and whole-table
  child scopes. Complete layout retains finite overflow; fixed tables are outside
  the profile. See the [table roadmap](../doc/Tables-Exec-Roadmap.md).
- InlineGroups: pure enumeration of normalized groups, owners and atomic boundaries.
- Used-values resolution (lengths, padding/border/margins).
- Standalone intrinsic border-box measurement without final layout or geometry.
- Flow layout entry points (block stacking + inline delegation).
- Finite-height structural fragments and exact continuation through paragraph callbacks.
- Resolved none/disc/circle/square list items, outside/inside marker geometry, and exact fragment consumption.
- Shared types for layout nodes, geometry, and inline extent requests/results.
- Immutable finished `Box` values, checked manual `Compose`, ordinary spacers and
  fixed `HBox`/`VBox` packing, with copied inspection and signed descendant bounds.
  See the [extension roadmap](../doc/Extension-Exec-Roadmap.md#ext-stage-03).

## Files (overview)
- `box.go`: core layout types (LayoutNode, BoxKind, geometry, edges).
- `boxid.go`: deterministic BoxID generation.
- `composition.go`: immutable finished Boxes, manual placements, bounds and errors.
- `composition_retained.go`: private retained facts, cloned output and qualified identities.
- `retained_box.go`: checked native attachments, copied inspection and ordered traversal.
- `packing.go`: ordinary spacer constructors and fixed horizontal/vertical packing.
- `build_style.go`: typed style validation, snapshots, and anonymous inheritance.
- `build_error.go`: structured source/root locations and preserved error causes.
- `display.go`: typed display values, validation, and supported display profile.
- `flow.go`: Pass 1 helpers (flow items, normalizeBlockChildren, split+hoist).
- `table.go`, `table_build.go`: typed table roles, profile validation and direct construction.
- `table_sizing.go`: table length preflight, pending used values and intrinsic grid aggregation.
- `table_widths.go`: private column allocation, cell receivers and final used widths.
- `table_layout.go`: cell paragraph/image layout, row heights and structural table geometry.
- `fit_table.go`: indivisible table completion and frozen geometry replay.
- `groups.go`: read-only normalized group enumeration for preparation/indexing.
- `layout.go`: public entry points for layout passes.
- `interfaces.go`: interfaces for inline layout and intrinsic measurement.
- `render.go`: minimal render-node stub for BuildLayoutTree (to be replaced by CSSDOM adapter).
- `stubs.go`: temporary types/placeholders used during early implementation.
- `*_test.go`: construction, identity, source/style, used-value, and flow tests.

## Notes
- CSSDOM creation, line breaking, and text shaping are external concerns and are integrated via interfaces.
- This package currently contains stubs while interfaces and adapters are finalized.

## Usage examples

The runnable [composition example](composition_example_test.go) uses `Compose`
to place a child at a negative offset while retaining both the declared parent
allocation and the full descendant bounds. `Box{}` is invalid;
`Compose(CompositionSpec{})` constructs a valid zero allocation. `Info` and
`Children` return detached inspection data; nested child handles share immutable
storage. Complete composition permits overflow and is not a finite-fit approval.
Dimensions must be finite and nonnegative, placements finite, and a present
baseline within `[0, Height]`. Invalid input or unpublishable bounds returns an
invalid Box and `*BoxError`, preserving `errors.Is(err, ErrInvalidBox)` and an
optional immediate child index.

The runnable [packing example](packing_example_test.go) uses `EmptyBox`,
`HSpace`, `VSpace`, `HBox` and `VBox`. HBox aligns allocation tops; VBox aligns
left edges. Each main-axis advance rounds upward, while the cross-axis allocation
is the maximum child dimension. Packing retains child order, nested groups and
zero-size spacers, with no parent baseline inference or child resizing. It advances
by child allocation, preserving overflow bounds separately. Empty variadic input
returns a valid zero allocation. An invalid child identifies its argument index
in `BoxError`; numeric failure returns no partial result.

`NewRetainedBox` attaches checked native allocation/paragraph facts and cloneable
`FitPayload` to the same value. `Attachment` returns copied facts; `WalkBox` visits
nested placements in declaration order with accumulated float64 origins and
root-qualified occurrence paths. `BoxSourceScope` qualifies local IDs without
retaining source trees. Content adapters own source coverage and paint/resource
retention; see [pagelayout composition](../../pagelayout/extension/README.md).
No CSS flow embedding or fragmentation is enabled by construction itself. Core
introduces no facade, painting or concrete typography dependency.

The runnable [table example](table_example_test.go) uses the public build,
intrinsic, flow and fitting entry points with deterministic services. It shows
unequal columns, wrapping at two widths, an empty cell and a height retry.
The separate [GFM consumer proof](../../tytui/demo/testdata/tables/README.md)
exercises real Markdown, DOM/CSS, typography and retained SVG decoration through
tytui continuous flow. It adds no core dependency or consumer pagination support.

Minimal build of the layout tree (structural pass only):

```go
root := &layout.RenderNode{
	ID: 1,
	HTML: &html.Node{Type: html.ElementNode, Data: "div"},
	Display: layout.Display{
		Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerFlow,
	},
}

tree, err := layout.BuildLayoutTree(root, layout.BuildOptions{})
if err != nil {
	// handle error
}
_ = tree
```

Flow layout entry point (requires inline/intrinsic adapters):

```go
used, err := layout.ResolveUsedValues(tree, layout.ResolveContext{
	ContainingBlock: layout.Rect{W: 800}, // fill in constraints
	FontSizePx:      16,
})
if err != nil {
	// handle error
}

res, err := layout.FlowLayout(
	tree,
	used,
	inlineLayouter,
	intrinsicMeasurer,
	layout.LayoutContext{ContainingBlock: layout.Rect{W: 800}},
	layout.LayoutOptions{},
)
if err != nil {
	// handle error
}
_ = res
```

## Supplying styles and text sources

`ComputedStyle.WhiteSpace` uses the shared `text.WhiteSpace` type. Box construction
recognizes all six modes; text processing lives in [`text`](../text/README.md).
Its checked `PrepareInline` supports normal/pre with explicit fixed tab expansion
and source maps. This does not implement preserved-space line layout in an
external paragraph service or change any document loader profile.


`MeasureIntrinsic(tree, resolveContext, intrinsicMeasurer, markerMeasurer)` exposes the same
recursive intrinsic pass used by auto sizing. It returns CSS-pixel border-box
bounds excluding the supplied root's margins. Definite widths contribute their
prescribed width plus padding/borders; auto widths recurse. The context supplies
a definite percentage basis for the root and a fallback font size. No final
heights, used-value table or geometry are produced. Each call owns fresh scratch;
callbacks borrow read-only views and errors return zero widths with causes intact.
The tree must be normalized and obey the existing normal-flow atomic profile.
Pass nil for the marker service when no inside-marker content is measured;
outside markers and definite-width shortcuts do not call it.

Normal-flow horizontal arithmetic accumulates in float64 before publishing CSS
float32 values. The conversion depends on what the value represents:

| Value | Conversion |
| --- | --- |
| Available auto content width, including shrink-to-fit availability | Inward; never enlarge the receiver |
| Intrinsic bounds after edge/margin contributions | Outward; preserve the bound |
| Physical border-box width | One nearest conversion of content plus padding/borders |

An auto width may leave a representational remainder; it does not become an
auto margin. Intrinsic bounds can conservatively exceed exact physical sizes.
They are not a general fit certificate: signed margins, outside markers,
overflowing descendants of a definite-width box and height still require finite
fitting. Complete layout retains actual overflow; fitting does not hide it with
an epsilon or clamp. [Fractional-width regressions](fractional_width_test.go)
cover enclosure, nested edges, intrinsic receivers and strict overflow rejection.

Private helpers in `arithmetic.go` centralize directed narrowing and finite CSS
publication checks. `widthDown`/`widthUp` mean toward negative/positive infinity,
including for signed inputs; nonnegative clamping stays in the owning equation.
Nonfinite conversion results remain invalid and are never saturated to a usable
finite width. `finiteCSS` checks the nearest float32 result, allowing underflow
to zero; it does not assert an exact representation or a conservative bound.

Fixed-axis equations retain nearest publication of solved sizes, insets and
margins. Their operation order, normal-flow margin arithmetic, and fit/inside-marker
comparisons in the published float32 domain remain separate contracts. Do not
regroup expressions or substitute directed rounding just to share a helper.
[Arithmetic tests](arithmetic_test.go) cover adjacent representable values,
subnormals, signed zero and overflow; [geometry tests](arithmetic_geometry_test.go)
retain the distinct normal/fixed policies and signed marker-origin checks.
All helpers operate in CSS pixels. DOM DU and typography DU conversions belong
to source and typography adapters; this module gains no dependency on either.

The builder reads typed display from `RenderNode.Display` and box values from
`RenderNode.Style`. It does not parse CSS syntax or apply cascade/defaults.
Elements require an explicit display; text nodes leave it zero. Supported values:

| Kind | Outer | Inner | Result |
| --- | --- | --- | --- |
| DisplayBox | OuterBlock | InnerFlow | Ordinary block |
| DisplayBox | OuterBlock | InnerFlowRoot | Block with an independent block formatting context |
| DisplayBox | OuterInline | InnerFlow | Ordinary inline |
| DisplayBox | OuterInline | InnerFlowRoot | Atomic inline-block |
| DisplayNone | OuterNone | InnerNone | Omit subtree |

`Display.Validate()` checks structure. All four outer/inner pairs are supported
for ordinary non-replaced elements. Static block-flow list items are
also supported as described below. Flex/grid/table/ruby/contents and other
list-item profiles are outside this subset; adapters reject unsupported projections. `InnerFlow` does not choose
between inline and block children; normalization still makes that decision.

The bounded unordered-list sequence BOX-LIST-00 through BOX-LIST-05 is complete.
See the [contract](../doc/CSS-Algo-Overview.md#unordered-list-contract) and
[release evidence](../doc/Current-Checklist.md#unordered-list-checklist).
[Runnable public examples](list_example_test.go) demonstrate:

- `ExampleFlowLayout_listMarkers`: none/outside/inside geometry and intrinsic
  widths, using synthetic 6×6 marker metrics and two 24px words.
- `ExampleStructuralFitter_insideMarker`: a marker-only prefix with zero source
  bytes consumed, exact suffix intrinsics, and resumption without a repeated marker.

These examples exercise core layout with deterministic services. Actual HTML/CSS
projection, font shaping, marker representation and painting belong to the consumer.
Services must be safe for concurrent calls when shared; all core metric caches
are invocation-local. A missing or typed-nil marker service reports
`ErrMarkerServiceRequired` only when marker measurement is needed.

### Markerless list items (BOX-LIST-01)

Supply `Display.ListItem = true` on a non-replaced block-flow element and an
explicit resolved `ComputedStyle.List`:

```go
style := layout.DefaultComputedStyle()
style.List = &layout.ListStyle{
    Type: layout.ListMarkerNone,
    Position: layout.ListPositionOutside, // Inside is accepted for None too.
}
display := layout.Display{
    Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerFlow,
    ListItem: true,
}
```

The principal box remains an ordinary `BoxBlock`, preserving supplied indentation,
edges, margin collapse, source IDs, normalized children and paragraph callbacks.
Root/nested items, atomic/fixed-container interiors, intrinsic measurement and
resumable block/paragraph fitting use the same paths as markerless ordinary blocks.
No generated marker or marker service is involved. Construction and fitting
snapshot the List value independently of caller-owned pointers.

Non-items must leave List nil; item styles are not inherited by core or anonymous
wrappers. Zero ListStyle enums are invalid. `DefaultListStyle()` returns the CSS
disc/outside selection explicitly. Positioned, replaced, inline and flow-root items are
unsupported. Missing/mismatched typed style and legacy list-style strings fail
with `ErrInvalidList`; construction retains `BuildError` source locations.
Hand-built layout trees receive equivalent role/profile checks before callbacks.
HTML/CSS parsing, cascade and default spacing remain the adapter's responsibility.

### Outside list markers (BOX-LIST-02)

Select Disc, Circle or Square with `ListPositionOutside` (or use
`DefaultListStyle()`). Construction allocates one owned `LayoutNode.Marker`
descriptor in the build's BoxID namespace, without a child, text range or
provenance occurrence. None has no descriptor.

Provide `LayoutOptions.Markers` or `FixedLayoutOptions.Markers`, implementing
`MarkerMeasurer`. It receives a copied occurrence and the item's effective source
font size; it returns finite width/height/baseline/gap metrics. The font must be
positive. Metrics are measured once per marker per layout invocation, including
atomic interiors. Outside-only `MeasureIntrinsic` needs neither this service nor
a marker font: pass nil as its fourth argument. Outside content widths remain
ordinary block widths.

The first eligible paragraph receives `InlineRequest.FirstLine`: an active
minimum ascent/descent, including for empty or zero-size lines. The provider must
return `InlineResult.FirstLine` with a valid first-line anchor and cannot certify
margin collapse. Inactive requests require a zero anchor. Selection follows the
first normalized child through ordinary blocks; nested items and independent
formatting contexts stop it. That fallback starts at the item's content top and
reserves at least the marker's height without changing descendant paragraphs.

`LayoutResult.Markers` and `FixedLayoutResult.Markers` are separate value tables,
keyed by marker ID. Outside rectangles use the item's content coordinate origin;
their gap is measured from its left border. Markers do not reduce line width,
disable ordinary parent/child margin collapse, or enter Geometry/UsedValues.
Finite overflow is retained for the consumer. Errors publish no partial result;
missing services and malformed provider results have dedicated error sentinels.

### Inside list markers (BOX-LIST-03)

Select Disc, Circle or Square with `ListPositionInside`. Construction inserts a
generated `BoxMarker` leaf before normalization. It shares the principal's marker
descriptor and ID, has no source text or ordinary style, and survives whitespace
suppression even at zero size. Before a block child it creates its own anonymous
paragraph. Provenance exposes neither a source occurrence nor a cut for the leaf.

`InlineGroups` exposes copied `Markers` separately from Atomics. Paragraph layout
and measurement receive `Markers []InlineMarker` with copied occurrences and
metrics. Treat each as an indivisible Width+Gap advance, with a soft break after
it and no preceding empty line; retain the gap at line ends. Include its ascent
and descent in line height. A marker wider than an empty line overflows, and
following text may start on a new line. Apply the same rules to intrinsic widths.

Return exactly one `MarkerPlacement` per requested marker in `InlineResult.Markers`,
including zero-size markers. Placements use the normalized paragraph owner's
content coordinates; the declared extent must contain their advance and height.
It may exceed the requested line width. Marker lines cannot certify margin
collapse. Missing, duplicate, foreign, nonfinite or out-of-extent placements fail.

Inside markers use the same result table as outside markers, with RelativeTo set
to the paragraph owner, which may be anonymous. Auto inline-blocks and fixed
containers share a metric cache between intrinsic and final layout: one marker
measurement per invocation, using the source item's effective font. A later
invocation has a fresh cache. `MeasureIntrinsic` now requires the fourth marker
service argument; no compatibility overload is retained.

Structural fitting supports both positions through `StructuralFitOptions.Markers`
(BOX-LIST-04). Painting and HTML/CSS adaptation remain external.

`BuildLayoutTree` requires a non-replaced element root with block flow or block
flow-root display. Nil input or an element with `DisplayNone` returns `(nil, nil)`. Inline,
inline-block, replaced, text, missing-HTML and other non-element roots return
`ErrInvalidRoot`; no root is silently blockified. The supplied root keeps its
existing containment behavior. Filter non-element/non-text descendants in the
adapter. Suppression skips descendant and box-style validation, but the hidden
element's own display input must be valid.

`Styles["display"]` is rejected with `ErrInvalidDisplay`, even when empty or
accompanied by typed display. Missing or malformed element display is also an
error. `Styles` remains available for adapter metadata and invalid-string diagnostics;
known box-value strings still fail validation. Construction errors carry structured
source identities and can be classified with `errors.Is`.

### Construction diagnostics and independent trees

`BuildLayoutTree` and `BuildLayoutTrees` return `*BuildError` on failure, with no
partial tree/result. `RootID` is the supplied render root's source NodeID;
`HasNode` and `NodeID` identify the offending source when one applies. Check
`HasNode` rather than comparing NodeID with zero: callers may supply zero IDs.
An allocation-wide failure has only the tree boundary, not an invented source
for an anonymous box. Display/style/text/replaced/fixed diagnostics use the
relevant source; nested failures are not relabeled as their outer ancestors.

```go
var construction *layout.BuildError
if errors.As(err, &construction) {
    if construction.HasNode {
        // Map construction.NodeID to the adapter's original source record.
    } else {
        // Report the input branch identified by construction.RootID.
    }
}
// errors.Is(err, layout.ErrInvalidDisplay) and errors.As for a ReadText
// callback's error still work through BuildError.Unwrap().
```

The error retains IDs and its cause, not input DOM/render/layout nodes. The
caller's cause may itself retain application data. This contract applies to
construction only; direct value validators and geometry/layout errors keep their
existing error types. Diagnostic prose is not an API to parse.

Adapters may filter `RenderNode.ChildrenNodes` into independent projections and
call the existing builder on each block root. Filter before normalization so
residual inline runs become adjacent and empty decorated ancestors remain.
Snapshot effective root fonts/whitespace and other source styles before
detaching: the builder does not rediscover the original cascade. It preserves
source NodeIDs and TextRefs, snapshots typed values and leaves inputs unchanged.
Named channels and cross-tree ownership remain adapter responsibilities; no
channel callback or forest builder is required.

BoxIDs are unique across flow/fixed roots within one `BuildLayoutTrees` call,
not across independent calls. Identical builds can reuse numerical IDs; edits
can change allocation. Use `(caller tree identity, BoxID)` for retained boxes,
and original NodeIDs/TextRefs for source correspondence. Anonymous boxes have
NodeID zero; split inline fragments can share a source NodeID. Tests in
`partition_test.go` cover detached source context, filtering, copied values,
failed later builds and concurrent read-only construction.

Display migration is complete across w3c-dom, CSS core and tytui. Tytui uses
GetDisplay and typed RenderNode.Display. The unused string accessor and tree-view
interface are removed; legacy display strings remain explicitly rejected.

`LayoutNode.EstablishesBFC` records the independent block formatting context for
non-replaced block/inline flow-root containers. Block flow-root stays `BoxBlock`
with normal block widths and outer flow; it is not an atomic inline item.
`FCBlock` continues to describe internal layout, and ordinary/anonymous blocks
do not inherit the new flag. Supplied-root containment remains separate.

Flow-root contains its children's margins, including collapsed empty-child
chains, and cannot collapse its own top/bottom margins through itself, even at
zero height. Its own margins can still collapse with adjacent blocks and with
an eligible ordinary parent; sibling collapse inside it also remains active.
See [CSS Display](https://www.w3.org/TR/css-display-3/#valdef-display-flow-root)
and [CSS 2.2 margin rules](https://www.w3.org/TR/CSS22/box.html#collapsing-margins).
This implements containment for the current in-flow subset; floats, clearance,
positioning, and explicit/min/max heights remain outside the profile.

For example, to supply box lengths:

```go
style := layout.DefaultComputedStyle()
style.Width = layout.Length{Kind: layout.LenPx, Value: 240}
style.FontSizePx = 16
root.Style = &style
```

A text node must carry its adapter-owned source reference:

```go
leaf := &layout.RenderNode{
    ID: 2,
    HTML: &html.Node{Type: html.TextNode, Data: "hello"},
    Text: &text.TextRef{
        Source: 7,
        Range: text.TextRange{Start: 100, End: 105},
    },
}
root.ChildrenNodes = []*layout.RenderNode{leaf}
```

Here `text` is `github.com/npillmayer/css-box-layout/text`. The adapter supplies
source 7 and validates the range against its bytes. Supplied ranges are copied
without rebasing; HTML.Data is not the storage contract. The builder drops empty
ranges and rejects reversed ranges or nonempty text without a reference.

Nil Style uses defaults; a non-nil zero style has explicit width 0px. FontSizePx
zero means inherit/fallback, not explicit CSS zero. Anonymous wrappers inherit
font size but not box edges. See [Tree-Type.md](../doc/Tree-Type.md) for the supported
subset and adapter responsibilities. Run `go test ./...` and `go vet ./...` for
validation.

## Enumerating normalized groups

`InlineGroups(root) iter.Seq[InlineGroup]` visits actual `BoxAnonymousInline`
groups in structural preorder. Each descriptor contains `Group`, its nearest
block-container `Owner`, immediate `Atomics` in inline order, and the nearest
enclosing `ParentAtomic` (nil outside an inline-block). Owners may be anonymous
blocks. Ordinary inline elements are not separate groups.

```go
for group := range layout.InlineGroups(tree) {
    // Retain identities with the caller's tree/snapshot identity.
    fmt.Println(group.Group.BoxID, group.Owner.BoxID, len(group.Atomics))
}
```

The outer group precedes groups inside its atomics. Its `Atomics` list stops at
each inline-block boundary; nested interiors are enumerated separately. Empty
groups are included. Replaced leaves appear as atomics but have no interior
group. The iterator does not reconstruct runs omitted during normalization.
See the executable [example](groups_example_test.go).

Supply a normalized block-container tree or subtree. Nil yields nothing;
ancestors outside the supplied root are ignored. An inline-block root encloses
its own interior groups. This is a traversal, not a malformed-tree or cycle
validator, and performs no text processing, style resolution or sizing.

All node pointers borrow the input tree: nodes, styles and child slices must
remain read-only while descriptors are used. Each returned `Atomics` slice is
independent caller-owned storage; changing that slice does not change traversal.
The iterator is repeatable after early termination and supports concurrent reads
of an immutable tree. BoxIDs remain local to their construction call; enumeration
neither assigns IDs nor establishes identity across independent trees.

## Inline adapter migration

Implement `LayoutInline(InlineRequest) (InlineResult, error)`. AtomicSizer is
removed. Core resolves and lays out atomic interiors before outer delegation;
`req.Atomics.Lookup(node.BoxID)` returns copied border-box dimensions for that
branch. Do not flatten its inner text or initiate sizing. Retain paragraphs by
Group.BoxID with OwnerID; local whatsit handles map to atomic BoxID.

Return full finite nonnegative Extent plus exactly one AtomicPlacement per
realized item. X/Y denotes the border origin relative to OwnerID content, already
including margins/alignment. Negative positions are valid. Core rejects invalid
identity coverage or dimensions and applies validated placements without keeping
slice aliases. Extent-only adapters return `InlineResult{Extent: extent}`.

`InlineResult.AllowsMarginCollapse` defaults to false, including at zero extent.
Set it true only when the paragraph has no separating line boxes (applying CSS
empty-line rules), no atomic items, and no consumed height. Core rejects true
with positive height or atomics, then checks owner edges and containment itself.
An empty structural group alone is not sufficient: adapters may reserve space.
Existing keyed result literals remain conservative; consuming adapters must
explicitly opt in for eligible empty output. Core collapses sibling and eligible
parent/child margins, including through empty blocks; supplied root, flow-root
and inline-block boundaries contain descendant margins. Atomic dimensions include collapsed
internal layout. Existing adapters without permission still prevent collapsing
through their inline groups.

LayoutGeometry.RelativeTo explicitly identifies the content-coordinate parent
(root=0). Compose that chain once; do not reapply retained whatsit positions.
Fixed pixel atomic widths (including zero) and auto widths are supported. Percent
and em atomic widths still fail explicitly. For auto sizing, implement
`IntrinsicMeasurer.MeasureInline(InlineMeasureRequest) (IntrinsicWidths, error)`;
MaxContentWidth and InlineIntrinsic are removed. Core supplies nested intrinsic
border bounds by BoxID and a resolved edges-only view. The service returns ordered,
finite, nonnegative content bounds without publishing retained layout results.

Core selects bounded shrink-to-fit width, re-resolves descendants in a private
used-values table, then performs final layout once. UsedValues.WidthPending and
EdgesPending mark provisional values from ResolveUsedValues; they are never exposed
as final constraints. Percentage dependencies on unknown auto widths fail explicitly;
percentages with definite bases remain supported. Fixed-width flow needs no
intrinsic service. No speculative layout or cross-invocation cache is introduced.
The [pagelayout typography bridge](../../pagelayout/preparation/typography/README.md)
implements these interfaces using retained paragraph preparation. It preserves
incoming atomic bounds when converting to DU, adds signed physical margins once,
and returns outward CSS bounds; concrete fonts and shaping remain outside core.

## Snapshot ownership and geometry migration

`LayoutNode.Frame` and `LayoutNode.Content` are removed. Read geometry through
`res.Geometry[node.BoxID].Frame` and `.Content` instead. Each FlowLayout invocation
owns a fresh geometry table; success and failure leave the input tree, used values,
and previous results unchanged, provided callbacks honor the read-only contract.

`res.Root` shares the structural input rather than copying it. Keep that tree,
its styles, and published result tables immutable for their lifetime. Go does not
enforce this contract. Build a new tree for changed styles/structure. For resized
constraints, reuse the tree and call ResolveUsedValues again before FlowLayout;
changing LayoutContext alone does not recompute widths.

Adapters retain concrete paragraph results and paint per invocation, publishing
them with geometry only after complete success. Core tests exercise this ownership
pattern with a fake document adapter; real tytui publication remains integration
work. Resize, failed callbacks, atomic-callback immutability, and concurrent
read-only layouts have regression coverage. No caching is introduced.


Explicit replaced leaves: RenderNode.Replaced supplies ReplacedContent with a
finite nonnegative content Height in px; Style.Width must be fixed nonnegative
px. Only inline/inline-block display and no children are accepted. Build snapshots
this value into a childless BoxInlineBlock. Intrinsic width includes normal box
edges; final layout uses the explicit height without a paragraph callback/strut.
Payloads remain adapter/renderer-owned. No intrinsic image or ratio sizing is
implied. See replaced_test.go; ordinary empty containers retain their old behavior.

### CSS whitespace and empty lines

`ComputedStyle.WhiteSpace` carries normal, nowrap, pre, pre-wrap, pre-line or
break-spaces. Zero is normal; nil styles inherit the parent's computed mode.
`BuildOptions.ReadText` provides the exact UTF-8 range identified by a TextRef.
Without a reader, HTML.Data must contain that exact range. Incorrect lengths,
invalid UTF-8 and read errors fail construction. Input is never mutated.

Core derives anonymous-block suppression from text, whitespace mode and inline
edges. Collapsed-only runs vanish from mixed flow; preserved spaces/newlines,
NBSP, decorated inlines and atomics remain. Font size alone is not a barrier.
Explicit empty blocks keep their principal boxes and paragraph groups; the inline
service must return no line/height for empty CSS content, allowing margin collapse.

`text.NormalizeNormal` implements the supported normal-whitespace transformation
with byte source maps. Other modes require corresponding inline services; accepting
a typed mode for box generation does not implement preserved-text line layout.
The former WhitespaceParticipation/transparent-wrapper permission API is removed.


### Fixed boxes: independent layout against a viewport

Set `ComputedStyle.Position = PositionFixed` and call `BuildLayoutTrees` to obtain
`LayoutTrees{Flow, Fixed}`. Fixed roots (including nested fixed elements) are
separate from normal flow before normalization and share the build's BoxID space.
Use `trees.Flow` with the existing resolver and FlowLayout. Call the fixed branch
independently, supplying its viewport and services:

```go
fixed, err := layout.FixedLayout(trees.Fixed, viewport, inline, intrinsic,
    layout.FixedLayoutOptions{FontSizePx: 16})
```

FixedLayout resolves root constraints and descendant widths internally, then
lays out each interior once. Content-based height completes bottom anchoring;
explicit/stretch height remains fixed even if its contents overflow. Root
Frame/Content coordinates are viewport-local (`RelativeTo == 0`); add the returned
Viewport origin once externally. Descendants stay relative to parent content.
The result owns its root slice and geometry table, sharing read-only nodes.
On error, discard the invocation's adapter results; no partial geometry is returned.

Optional `ComputedStyle.Fixed` holds `FixedStyle{Insets, Height}`. Nil means auto;
start from `DefaultFixedStyle()` to override selected constraints. Explicit zero
values remain zero. Width and box edges stay on ComputedStyle. Position and fixed
constraints are not inherited, and input styles are copied. Fixed roots currently
support non-replaced elements using the supported display pairs. Each axis needs
at least one non-auto inset; static-position fallback is unsupported. Viewport
W/H must be finite and nonnegative; zero is definite. The fallback font size must
be nonnegative, and em lengths need a positive effective font size. No page,
repetition, clipping or paint-order rules are applied.

`BuildLayoutTree` reports `ErrFixedLayoutRequired` instead of discarding fixed
roots. ResolveUsedValues and FlowLayout reject fixed participants before callbacks.
Malformed fixed values use `ErrInvalidPosition`; unsupported schemes or fixed
replaced elements use `ErrUnsupportedPosition`. See `ExampleBuildLayoutTrees` in
[position_example_test.go](position_example_test.go) for construction and
`ExampleFixedLayout` for independent calls with invocation-owned adapter results.

### Fixed geometry without content (BOX-01)

`ResolveFixedGeometry(style, viewport, opts)` accepts `ComputedStyle` directly
and returns one `LayoutGeometry`. It shares typed constraint preparation, axis
equations and rectangle construction with `FixedLayout`, but needs no DOM,
layout tree, BoxIDs, intrinsic measurer or inline layouter. See
[`ExampleResolveFixedGeometry`](fixed_geometry_example_test.go) for a complete
example using default constructors and the resulting border/content rectangles.

The style must use `PositionFixed`, with at least one definite inset per axis.
An explicit content size or opposing-inset stretch resolves without content;
auto size with one definite inset is a content dependency, even for an empty box
or a zero-size viewport. Px, percentages with viewport bases, and em with a
positive effective font size follow the existing fixed contract. Zero sizes,
negative margins/insets, auto margins, overconstraints and finite overflow remain
valid core inputs. Callers enforce stricter receiving-frame or bounds policies.

Errors are classifiable with `errors.Is`: `ErrInvalidFixedGeometry` for malformed
input, unresolved font context or arithmetic overflow; `ErrUnsupportedPosition`
for non-fixed positioning or both-auto static-position fallback;
`ErrFixedContentDependency` for unresolved content sizing. Wrapped validation
causes are preserved. Every failure returns a zero geometry value.

The result is detached and viewport-local (`RelativeTo == 0`). Apply the external
viewport origin once during composition. Inputs and prior results remain
unchanged across concurrent calls and resize/replay. `FixedLayout` retains its
existing content measurement, interior layout and callback lifecycle.

## Inspect normalized source boundaries

Use `BuildLayoutTreesWithProvenance` when source positions must survive anonymous
wrapping, inline splitting and block hoisting:

```go
trees, provenance, err := layout.BuildLayoutTreesWithProvenance(renderRoot, layout.BuildOptions{})
if err != nil {
    return err
}
for _, source := range provenance.Sources() {
    if source.Before.Disposition == layout.BoundaryRetained {
        position := source.Before.Position
        fmt.Println(source.Source, position.Root, position.Box, position.Group, position.Order)
    }
}
_ = trees
```

Each input `NodeID` must be unique within this build, including suppressed
subtrees; zero is permitted. Source records follow input preorder. Before/after
positions enclose the source's emitted flow, including hoisted blocks. Retained
occurrences list boxes actually bearing that source ID, so a split inline can
have several occurrences and a hoisted-only inline can have none. Generated
anonymous boxes have structural positions but no invented source identities.

`Boundaries()` returns depth-first before/after positions for every box. Order
is one-based and restarts within each root; compare it only for positions in the
same root and build. Flow precedes fixed roots in the returned inventory. These
positions describe structure, not legal line/page cuts. `Group` identifies a
containing anonymous inline group; atomic interiors have their own groups.
Existing `TextRef` byte ranges describe retained text without text processing.

Check each endpoint's disposition. `BoundaryOmitted` means normalization dropped
its emitted endpoint, such as a whitespace-only mixed-flow run; `BoundaryEmpty`
means the source emitted no boxes, such as zero-length text; `BoundarySuppressed`
means display suppression. These have no fabricated position or nearest-box
fallback. Even an empty inline may be retained in an inline-only group but omitted
between blocks. Choosing affinity or mapping to processed text is the caller's
separate responsibility. Sources filtered out before this build are absent.

All returned records and slices are independent value copies without mutable
node pointers. Qualify identities by your build/tree snapshot. Errors return no
trees or provenance and retain `BuildError` source locations and original causes.

## Measure a structural remainder

Use `fitter.MeasureIntrinsic(ctx, layout.IntrinsicRequest{Width: width,
Continuation: cursor}, measurer)` for exact whole/continued block or paragraph
scopes. Zero cursor selects the whole program. Blocks retain source widths and
horizontal decoration, excluding root margins. Detached paragraphs use their
undecorated envelope. The intrinsic pass skips consumed children and atomics and
forwards cloned paragraph checkpoint evidence through `InlineMeasureRequest`.
`ConsumedAtomics` and `ConsumedMarkers` identify the accepted source-order
prefixes absent from the views. Pending inside markers receive fresh metrics
from the fitter's bound service; consumed markers contribute no suffix advance. No layout is performed; no input is consumed. Width is a definite
containing context, not a line measure. Unknown-auto percentage dependencies
remain errors. Invalid/foreign inputs, cancellation and callback/numeric errors
return zero widths. The request has no work-budget field.

## Markers in structural fragments (BOX-LIST-04)

Bind visible-marker metrics with `StructuralFitOptions.Markers`. A paragraph
request supplies pending inside `Markers`, explicit `ConsumedMarkers`, and an
active `FirstLine` minimum only while an outside target marker is pending.
Return `ParagraphAlternative.Markers` for exactly the newly consumed source-order
prefix, in physical placement order. Complete choices consume all remaining
inside markers. A marker-only partial line advances `End.Step` even when its
source `Offset` is unchanged. Checkpoints must preserve that exact logical state.

Core consumes an outside marker with the first progressing choice for its target
line or item-start fallback; opening a container alone consumes nothing. Frozen
anchors, placements and metrics replay without callbacks. Changed-width resumes
measure pending occurrences; accepted atomic interiors keep their earlier facts.
`FitAlternative.Markers()` and `AtomicFragment.Markers()` return copied tables.
Marker rectangles count in receiver bounds. `DeferVerticalBounds` defers vertical
rejection only; `Complete` retains finite overflow without claiming receiver fit.

Block scopes retain their marker state. Independent paragraph scopes retain
inside markers and source-item typography while excluding outside owner/ancestor
decoration. Removing the private paragraph envelope rebases its marker coordinate
parent to zero (the receiver). Scope extraction does not consume the parent.

### Scoped horizontal text overflow (PRE-3)

Set `LayoutNode.AllowTextOverflow` on the exact normalized non-replaced block
container whose direct anonymous inline group may overflow horizontally. It is
false by default, is not inherited by nested owners, and is never inferred by
Build from whitespace styles or tags. Assign anonymous block owners individually.
Source/HTML admission and whitespace-to-permission projection belong to consumers;
this core API does not enable `pre` in a document loader.

`InlineRequest` and `ParagraphFitRequest` carry that owner permission.
`InlineResult` and `ParagraphAlternative` report allocated space in `Extent` and
optional actual text layout bounds in `TextBounds`, relative to the group origin.
Nil bounds use the allocation rectangle. Bounds include preserved spaces, not
ink; atomics and markers retain their own physical geometry. For a 400px receiver
and a 520px line, report `Extent.W: 400` and `TextBounds.W: 520`; intrinsic widths
still report the full unwrapped requirement. All values must be finite; dimensions
must be nonnegative and text bounds must lie within the allocated height.

Finite fitting always checks allocation, structural boxes, atomics, markers and
height. Only the exact owner's text may cross either horizontal edge; neither
its enclosing owner's permission nor `Complete` on an atomic interior waives
these checks. No epsilon, clipping or font scaling is applied. `Complete` remains
whole-scope completion, and `DeferVerticalBounds` still defers only vertical
fragment rejection, not the paragraph height ceiling.

Core copies text bounds before the paragraph service resumes. `Paragraphs()` and
atomic interior paragraphs retain them with owner identity and permission;
selected replay invokes no paragraph service. `FitAlternative.AllocationBounds()`
and `ContentBounds()` return detached receiver-relative rectangles, conservatively
rounded outwards. Content bounds union allocation/structural material with actual
text, including signed overflow. `Extent()` remains allocation advance: permitted
text cannot enlarge surrounding boxes. Continuations and block/paragraph scopes
preserve the policy; rejected choices consume nothing. Whole-tree `FlowLayout`
continues to leave paragraph payload retention with its adapter.

[Focused regressions](text_overflow_test.go) cover both edges, sub-DU excess,
nested owners, signed margins and edges, atomics/markers, height, intrinsic widths,
changed-width continuation, copied callback/replay state, failures and concurrency.

## Fit a structural fragment and resume

Create a `StructuralFitter` from a normalized block root and a `ParagraphFitter`.
Static blocks support px/em/percentage widths, margins, padding and borders,
nested blocks, ordinary inline/text groups, inline-blocks and fixed-size replaced
leaves. Percentages use each local containing width. Supply source font sizes
(or `StructuralFitOptions.FontSizePx`) for em. Positioned material and cuts inside
inline material/atomic interiors return `ErrUnsupportedFit`.

For auto-width atomics, use `NewStructuralFitterWithOptions(tree, paragraphFitter,
layout.StructuralFitOptions{Intrinsic: measurer})`. Definite atomic widths need
no intrinsic service; percentages depending on unknown auto widths fail.

```go
fitter, err := layout.NewStructuralFitter(tree, paragraphFitter)
if err != nil {
    return err
}
var choices []layout.FitAlternative
status, err := fitter.Enumerate(ctx, layout.FitRequest{
    Width: 320, Height: 480, // finite, nonnegative CSS pixels
}, func(a layout.FitAlternative) bool {
    choices = append(choices, a)
    return true
})
if err != nil {
    return err
}
if status != layout.FitExhausted {
    // Interrupted: choices are valid snapshots, but enumeration is incomplete.
    return fmt.Errorf("fitting interrupted")
}
if len(choices) == 0 {
    // No legal progressing prefix fits these dimensions.
    return nil
}
selected := choices[0] // apply the client's selection policy here
fmt.Println(selected.Extent(), selected.Progress(), selected.Complete())
next := layout.FitRequest{
    Width: 240, Height: 480, Continuation: selected.Continuation(),
}
_ = next // pass to the same fitter; the accepted prefix remains unchanged
```

Set `FitRequest.Complete: true` to lay out an entire whole or continued scope
without a height cut. Leave `Height`, `Stop`, `IncludeEmpty` and
`DeferVerticalBounds` zero. `Width` is containing space, with ordinary source
width and margin resolution. Only complete alternatives are published; finite
overflow is retained for inspection rather than rejected. Numerical errors,
work limits and interruptions retain their ordinary meaning. Completion does
not certify physical receiver fit.

In this mode, and for indivisible atomic interiors, the paragraph request has
`Complete: true` and zero `Height`. The provider must offer at least one complete
suffix, including overfull lines, or return an error. Partial choices may also
be yielded, but are ignored. Missing completion is `ErrFitProtocol`.

`ParagraphFitter.EnumerateParagraph` receives copied group/owner/root identities,
resolved owner content width, a conservative receiving-height ceiling, a logical
`From` and the selected opaque checkpoint. Core checks exact fragment geometry
after assembling a candidate, including closing edges and collapsed margins. Supply
all legal whole-line prefixes, including shorter choices. Partial choices must
advance their width-independent `ParagraphPosition` and provide a checkpoint;
complete choices consume the remaining group and have no checkpoint. Each choice
includes its exact extent and matching output. An empty group may complete with
zero extent and unchanged paragraph position; consuming it still advances the
structural cursor. Oversized prefixes are filtered as non-fit.

Checkpoint and output types implement `FitPayload.Clone`. Return an independent
snapshot, or the same value only when immutable. Core clones on receipt, output
inspection and checkpoint resumption. Do not retain mutable callback scratch in
a clone. The service owns text preparation and line breaking; core does not
reconstruct checkpoints from offsets. See the runnable
[changed-width example](fit_example_test.go).

Enumeration is depth first. Within each paragraph, complete choices come first,
then descending logical ends, with provider order preserved for ties. Extensions
precede their shorter block prefix. Per-group choices are collected and frozen
before traversal. `IncludeEmpty` adds an unchanged, non-progress alternative last;
an already completed or stopped cursor is reported even without that option.
`Paragraphs()` returns copied outputs at `(X,Y)` in the receiving rectangle.
`Geometry()` and `UsedValues()` return copied tables for the selected material;
geometry's `RelativeTo` names a parent content origin, with zero for the receiver.
`Containers()` provides first/last flags, geometry and retained margin/padding/
border values. Apply source paint using these fragment facts: continuing
containers omit top edges, nonlast containers omit bottom edges, and contained
children retain all edges. The last content and closing edges must fit together.
Signed and empty-block margins collapse within a fragment, never across frames.
`Extent()` includes allocated paragraph and physical box/marker bounds plus root
margin advances; permitted text overflow is reported separately in `ContentBounds()`.
Continuation inspection lists open ancestors, next children and pending edges.

`selected.Continuation().BlockChild(childBoxID)` derives the exact available part
of an immediate block child as a new immutable program and continuation. A
continued child keeps its open descendants, paragraph carry and accepted atomics;
a later untouched sibling starts at its own beginning. Consumed children and
nonchildren fail; use `ParagraphChild` for a paragraph group.

Bind the returned checkpoint with
`NewStructuralFitterFrom(childFrom, paragraphFitter, structuralFitOptions)` and pass
`childFrom` in the subsequent `FitRequest`. Passing zero instead starts that
program at its beginning. Binding retains the program's source-font context and
calls no services. Supply intrinsic and marker services in the options again.
A zero FontSizePx inherits the retained fallback; a new positive fallback is
accepted only when no positive context was retained. Independently constructed
fitters still reject foreign
continuations; this constructor explicitly binds the retained exact program.

The child program ends at its own closing operation, excluding ancestor exits
that ordinary after-stops may include. Its geometry is receiver-relative and
contains no enclosing ancestor or sibling decoration. Source styles and the
parent checkpoint remain unchanged; root margins follow standalone fitting rules.
Projection shares only immutable structure/checkpoint data, and new receiving
widths resolve remaining used values normally. See the
[child-scope regressions](fit_child_test.go).

An unconsumed immediate table child can be projected and rebound in the same way.
A table is one operation: its only fit cuts are before and after the entire grid.
Internal groups, rows, cells and cell paragraphs cannot be detached. Before-table
retries recompute column widths using `StructuralFitOptions.Intrinsic`; after-table
continuations skip the accepted table. Exact remaining-scope intrinsics include
the whole unconsumed grid and exclude it after consumption.

Each cell uses the complete-paragraph protocol at its assigned content width.
Core freezes the stable first complete result, including cell images, and replays
the allocated geometry without more service calls. `Paragraphs()` includes the
complete cell outputs; `Containers()` includes table/group/row/cell facts with
`First` and `Last` true. Tables are not `ParagraphAtomic` occurrences. Finite fits
check physical allocation and image bounds even with text-overflow permission;
`DeferVerticalBounds` cannot admit a table taller than the receiver. A zero-height
table still advances once. Complete mode retains finite overflow. See the
[table fitting tests](fit_table_test.go).

`NewParagraphContinuation(owner)` snapshots the whole group of a normalized
normal-flow owner with exactly one anonymous inline group.
`selected.Continuation().ParagraphChild(groupID)` extracts that group's exact
available suffix from a block program. Both bind through
`NewStructuralFitterFrom`. The new program root is the original group; its source
owner identity, typography, checkpoint and accepted atomics remain intact.

The offered width is the line measure. A private undecorated owner enables the
ordinary used-value/atomic/flow machinery, but its width and edges are excluded.
It is absent from published geometry, used values and containers. Top-level
paragraph coordinates and selected atomic roots are relative to the receiver;
atomic interiors retain their own source geometry and decoration. The fitted
allocation includes the line width and all selected physical bounds. Group
before/after boundaries belong to the paragraph program; the private owner's
boundaries are unavailable. Extraction performs no service work. The
[paragraph-scope regressions](fit_paragraph_test.go) cover whole and continued
groups, source identities, bounds, exact remainders and consumed atomic interiors.

For intermediate composition of independently rooted fragments, set
`FitRequest.DeferVerticalBounds: true`. This retains finite negative/oversized
vertical margins that can change when adjoining sibling margins collapse.
Horizontal checks and the paragraph height ceiling still apply. Such candidates
are not certified to fit: compose their frozen interiors in source order and
check every final physical box/paragraph/marker and the total allocated extent against
the receiver. Keep each root's interior contained while letting outer margins
adjoin through `FlowLayout`. The default request enforces complete bounds.

The callback's `Used` view and `Atomics` slice are borrowed, read-only inputs.
Atomics are realized before the enclosing paragraph callback; each input has
border dimensions, separate margins and a `Consumed` flag. Consumed occurrences
retain their accepted dimensions and must not be placed again. Return placements
for a source-order prefix of unconsumed occurrences; physical order may differ.
A complete paragraph must consume all remaining atomics. `Atomics()` on a
selected paragraph/alternative returns immutable `AtomicFragment` handles with
copied interior geometry, used values and cloned paragraph output. Interior
geometry is local to the atomic border origin; `Placement()` is relative to the
enclosing owner's content. Only suffix atomics are re-realized after a width
change. Interior paragraph callbacks must supply a complete alternative.

Set `AllowsMarginCollapse` only for a selected zero-height prefix without line
boxes or newly placed atomic occurrences. Zero extent alone does not authorize
margin collapse.

Use `fitter.Boundary(boxID, edge)` for an optional `FitRequest.Stop`. Block and
anonymous-group boundaries are supported; cuts inside inline material return
`ErrUnsupportedFit`, as do table-internal cuts. A trailing child's after-cut includes closing ancestors.
Boundaries and continuations belong to exactly one fitter, even when another
fitter has the same numerical BoxIDs. `End().Compare` compares progress only
within that identity; positions are not continuation authority.

A false visitor or voluntary service stop returns `FitStopped`. Context errors,
`MaxSteps` limits, malformed callback results and backend failures return
`FitFailed` with an error. Only `FitExhausted` certifies full enumeration; an empty
exhaustive result is ordinary non-fit. `FitError` identifies the box and preserves
causes for `errors.Is`/`errors.As`. Limits and cancellation are cooperative between
structural steps, table cell measurements/completion requests and paragraph
yields/calls. Results retain a private structural
snapshot, never caller nodes or execution services. Concurrent use requires concurrency-safe paragraph/intrinsic services.

## Custom block interiors

`FixedBlock(box)` admits finished geometry; `FormattedBlock(capability, children...)`
admits a responsive complete formatter with copied logical child identities.
Set the descriptor on `RenderNode.Custom` or explicitly on a `BoxCustom` LayoutNode.
A custom node is a static, contained block leaf with no CSS child nodes. The first
profile excludes inline, positioned, table and list-marker ancestry.

CSS resolves the wrapper's width, padding, borders and external margins. The
interior stays contained. Fixed Boxes preserve dimensions; responsive callbacks
receive the resolved content width and must return that allocation width.
`LayoutOptions.Containers` and `StructuralFitOptions.Containers` borrow the
engine-owned ContainerExecutor. Whole layout publishes frozen interiors in
LayoutResult.Custom; finite alternatives expose copied associations through
FitAlternative.Custom. Their origins are the wrapper content origins in Geometry.

The structural fitter treats each custom block as one operation, including at
zero height. Rejection advances no continuation. Width/height checks include
retained descendants and wrapper edges, with only the exact existing paragraph
owner's horizontal text exception. `BoxFits` checks the same finished facts
without invoking services. A paragraph service may be nil for a custom-only
structural scope. `MeasureIntrinsicWithContainers` supplies optional custom
measurement; no layout is performed during intrinsic measurement.

See [runtime examples](custom_test.go) and the
[cross-module bridge](../doc/Extension-Exec-Roadmap.md#ext-stage-06). Core neither
imports the facade nor decides flow acceptance, page policy or fragmentation.

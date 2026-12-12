# Pass Boundaries and Signatures

Reviewed against `layout/` on 2026-11-02; list/fitting contracts updated
2026-12-07; table construction, intrinsics, layout and fitting implemented 2026-12-10.
Except for explicitly marked target sections, signatures below describe the
current Go API; they are not a claim that implementation meets every requirement.
`doc/CSS-Algo-Overview.md` is the authoritative algorithm contract.
Open changes are tracked in `doc/Current-Checklist.md`.

<a id="extension-contract-signatures"></a>
## Box construction and native adaptation — BOX-EXT-01–03 implemented

The [frozen decisions](Exec-Roadmap.md#extension-initial-decisions) define the
ownership, numeric and native-adaptation contracts. BOX-EXT-01–03 implement the
following checked construction, inspection, packing and adapter APIs (2026-12-11).

```go
// package layout
type Box struct { /* private immutable geometry and retained associations */ }

type OptionalBaseline struct {
    Present bool
    Y       float32
}

type BoxInfo struct {
    Width, Height                   float32
    Baseline                        OptionalBaseline
    AllocationBounds, ContentBounds Rect
}

type Placement struct {
    Box  Box
    X, Y float32
}

type CompositionSpec struct {
    Width, Height float32
    Baseline      OptionalBaseline
    Children      []Placement
}

func (b Box) Valid() bool
func (b Box) Info() (BoxInfo, bool)
func (b Box) Children() []Placement

func Compose(CompositionSpec) (Box, error)
func EmptyBox(width, height float32) (Box, error)
func HSpace(width float32) (Box, error)
func VSpace(height float32) (Box, error)
func HBox(boxes ...Box) (Box, error)
func VBox(boxes ...Box) (Box, error)

var ErrInvalidBox error

type BoxError struct {
    Child    int  // index into the submitted Children/variadic arguments
    HasChild bool // false for a parent dimension/baseline/numeric failure
    Err      error
}
func (e *BoxError) Error() string
func (e *BoxError) Unwrap() error
```

`Info` returns zero/false for an invalid Box; `Children` returns a caller-owned
slice, or nil for an invalid/childless Box. Use `Valid` to distinguish them.
There is no `Box.Empty`: geometric emptiness is not logical exhaustion.
`Compose(CompositionSpec{})` constructs a valid zero allocation with zero bounds
and no baseline; `Box{}` is invalid.
The optional baseline's Y is ignored and canonicalized when absent.

Validation failures wrap `ErrInvalidBox` in `*BoxError`; child locations are
optional and preserve nested causes. Successful complete composition can overflow
its allocation. Failure returns `Box{}`, never a partial child prefix. Finite-fit
admission and source/generated-origin errors remain at the owning adapter/fitter
boundaries; no source location is fabricated for a manual geometry failure.

`EmptyBox(0,0)`, `HBox()` and `VBox()` have zero allocation/bounds and no
baseline, with the same valid-empty distinction as childless `Compose`.
`HSpace(w)` and `VSpace(h)` are ordinary allocations `(w,0)` and `(0,h)`.
HBox/VBox preserve every argument and nested group, align tops/left edges, advance
by child allocation with upward publication after each addition, and use the
maximum cross-axis allocation. Child bounds do not enlarge packing advances;
child baselines remain inspectable and no parent baseline is inferred. Invalid
arguments carry their variadic index in `BoxError`; aggregate arithmetic failures
carry no child index. Both leave inputs and earlier results unchanged.

The BOX-EXT-03 facade uses the same canonical value. Its current package is
`pagelayout/extension`; the module location remains provisional. These signatures
describe the implemented facade API, not imports required by the engines:

```go
// package extension; namespace exports, not new representations
type Box = layout.Box
type BoxInfo = layout.BoxInfo
type OptionalBaseline = layout.OptionalBaseline
type Placement = layout.Placement
type CompositionSpec = layout.CompositionSpec

// Existing layout/fill signatures keep Selection and exact Content remainders.
func (s *LayoutService) Layout(context.Context, Content, LayoutRequest) (Selection, error)
func (s *LayoutService) Fill(context.Context, Content, FillRequest) (Selection, error)
func (s Selection) Box() Box
func (s Selection) Rest() Content
func (s Selection) Progress() bool
func (s Selection) Valid() bool
```

The facade supplies `Compose`, `EmptyBox`, `HSpace`, `VSpace`, `HBox` and `VBox`
with the core signatures, adding adapter coverage validation where relevant.
Existing `Content`, `Item.Content`, `LayoutRequest`, `FillRequest` and selection
semantics are retained. A selected prefix is a Box too; no `Selection.Fragment`
alias remains. Core exposes `NewRetainedBox(CompositionSpec, BoxAttachment)`,
`Box.Attachment()`, `NewBoxSourceScope()` and `WalkBox(Box, func(BoxVisit) error)`.
Attachments contain copied `RetainedAllocation` and `RetainedParagraph` records
plus cloneable `FitPayload`; they cannot supply guessed aggregate bounds. Original
local allocation rectangles keep wide parent-origin offsets until publication.
`BoxSourceRef` qualifies local IDs without source back-references; `BoxOccurrence`
qualifies copied placement paths by the containing root. Source coverage belongs
to `content.ValidateBox`, not geometry. See [retained_box.go](../layout/retained_box.go).
BOX-EXT-04 adds the neutral supplied-text boundary (no core text dependency):

```go
// package content
type GeneratedOrigin struct {
    Name string
    Template layout.BoxSourceRef // optional identity, no source-byte claim
}
type TextRequest struct {
    Text string
    Style textstyle.Style
    Origin GeneratedOrigin
}
func PrepareText(TextRequest, Preparer) (*PreparedSnapshot, *PreparationSession, error)

// package extension; request/origin are aliases of content's types
func NewTextService(content.Preparer, content.GroupFitter) (*LayoutService, error)
func (s *LayoutService) PrepareText(context.Context, TextRequest) (Content, error)
```

The text service owns the sessions it creates; configured fonts and engines remain
borrowed. `Close` releases them in reverse creation order. The document service
still borrows its session. Generated preparations have no `Document`; their group
input and retained output carry origin and generated-byte ranges. All measurement,
layout, filling and Box signatures remain shared. BOX-EXT-05 adds these
engine-owned hook boundaries:

```go
// package layout; Capability retains only immutable declaration identity/name
func NewCapability(name string) (Capability, error)
type ContainerRequest struct { Width float32 }
type ContainerExecutor interface {
    ComposeContainer(context.Context, Capability, ContainerRequest) (Box, error)
    MeasureContainer(context.Context, Capability, ContainerRequest) (IntrinsicWidths, error)
}
func FixedBoxIntrinsic(Box) (IntrinsicWidths, error)
func WithWorkLimit(context.Context, uint64) context.Context
func ChargeWork(context.Context) error

// package content; PreparedInput holds only snapshot/root/exact checkpoint
func NewPreparedInput(*PreparedSnapshot, Box, FitContinuation) (PreparedInput, error)
type ProducerExecutor interface {
    ProduceContent(context.Context, layout.Capability) (PreparedInput, error)
}
func ValidateComposition(layout.Box, [][]layout.Box, []layout.Box) error

// package extension; callbacks are per-run bindings, not descriptor fields
func NewProducer(string, []Content, map[string]string) (Producer, error)
func NewContainer(string, ...Content) (Container, error)
func NewExecution(ExecutionConfig) (*Execution, error)
func (*Execution) Produce(context.Context, Producer) (Content, error)
func (*Execution) Compose(context.Context, Container, layout.ContainerRequest) (Box, error)
func (*Execution) Intrinsic(context.Context, Container, layout.ContainerRequest) (layout.IntrinsicWidths, error)
```

`Execution` implements both native interfaces. Its config snapshots producer and
formatter bindings, borrows compatible LayoutServices, optionally enables producer
preparation through a TextService, and sets one MaxWork budget per top-level
invocation including nested work. Scoped services enforce admission, lifetime,
resource reservation and cycle checks. The [package guide](../../pagelayout/extension/README.md#scoped-producers-and-formatters)
contains callback contracts and examples. BOX-EXT-07 implements shallow split
signatures below; BOX-EXT-08 adds the client fragmenter boundary. BOX-EXT-06 adds explicit typed CSS/flow integration below.
Production pagelayout packages and core must not import the facade or use its
Content/Selection types in engine interfaces. Engine-facing contracts use native
types defined at their owning boundaries; application code wires facade adapters
to them. Relocating the facade does not change this direction.

BOX-EXT-06 adds these implemented boundaries (all receivers use CSS pixels):

```go
// layout: input descriptors never hold execution
func FixedBlock(Box) (CustomBlock, error)
func FormattedBlock(Capability, ...BoxSourceRef) (CustomBlock, error)
// RenderNode.Custom / LayoutNode.Custom; normalized kind BoxCustom
// LayoutOptions and StructuralFitOptions borrow Containers ContainerExecutor
func (FitAlternative) Custom() map[BoxID]Box
func BoxFits(Box, float32, float32) (bool, error)
func MeasureIntrinsicWithContainers(context.Context, *LayoutNode, ResolveContext,
    IntrinsicMeasurer, MarkerMeasurer, ContainerExecutor) (IntrinsicWidths, error)

// content: immutable native admission/selection, no facade dependency
func NewBlock(BlockSpec) (Block, error)
func FitBlocks(context.Context, []Block, BlockRequest, layout.ContainerExecutor) (BlockSelection, error)
func MeasureBlock(context.Context, Block, float32, layout.ContainerExecutor) (layout.IntrinsicWidths, error)

// extension: same Content / Box / Selection model
func NewBoxContent(Box, BlockOptions) (Content, error)
func NewContainerContent(Container, BlockOptions) (Content, error)
func (Content) FlowBlock() (content.Block, error)
func (*Execution) Layout(context.Context, Content, LayoutRequest) (Selection, error)
func (*Execution) Fill(context.Context, Content, FillRequest) (Selection, error)

// pagelayout: bounded FIFO bridge, independent of source-document Pagination
func NewBlockFlow(registers.Register[content.Block]) (BlockFlow, error)
func FillBlockFlow(context.Context, BlockFlow, content.BlockRequest,
    layout.ContainerExecutor) (BlockFlowSelection, error)
func (BlockFlowSelection) Accept(BlockFlow) (BlockFlow, error)
```

A successful custom selection consumes whole entries or declared shallow prefixes,
including zero-height units. `Progress` includes partial entries; `Count` records
completed entries, and `Rest` retains the exact remaining blocks. Only Accept derives the selected flow suffix; rejected trials leave the
original register reusable. Frozen output retains no callback, fitter or queue.
The [package example](../../pagelayout/extension/README.md#custom-block-flow)
shows host wiring. Existing source routing and pagination are unchanged.

BOX-EXT-07 adds these implemented boundaries:

```go
// layout: built-in shallow capability, sealed cuts and exact remainder Boxes
func WithVerticalBreaks(Box) (Box, error)
func (Box) Fragmentation() Fragmentation
func SplitCuts(Box) []SplitCut
func SplitAt(Box, SplitCut) (SplitAlternative, error)
func EnumerateSplits(context.Context, SplitRequest,
    func(SplitAlternative) bool) (FitEnumeration, error)
func (FitAlternative) CustomSelections() map[BoxID]CustomSelection
// SplitAlternative: Box, Rest, Progress, Complete, Matches
// CustomSelection: Box, Rest (CustomBlock), Progress, First, Last, Matches

// content: exact remainder entries; no guessed offsets
func EnumerateBlocks(context.Context, []Block, BlockRequest, layout.ContainerExecutor,
    func(BlockSelection) bool) (layout.FitEnumeration, error)
func (BlockSelection) Rest() []Block
func (BlockSelection) Progress() bool

// extension: same canonical Box, with native coverage validation
func WithVerticalBreaks(Box) (Box, error)

// pagelayout: all legal alternatives, with version-qualified acceptance
func EnumerateBlockFlow(context.Context, BlockFlow, content.BlockRequest,
    layout.ContainerExecutor, func(BlockFlowSelection) bool) (layout.FitEnumeration, error)
func (BlockFlowSelection) Progress() bool
```

A cut belongs to one exact Box and its declared capability; stale/foreign handles
fail. A complete alternative has no remainder. Nested children and fixed widths
survive resumption. Standalone-spacer boundaries are excluded. The initial policy
is built in; no global registry or client callback is retained in finished Boxes.

BOX-EXT-08 adds immutable table inspection and a call-local client service:

```go
// layout: native inspection and generic fixed sequences
func SnapshotTable(*LayoutNode, UsedValuesTable, LayoutGeometryTable) (TableSnapshot, error)
func NewFragmentSequence(FragmentSequenceSpec) (Box, error)
func (Box) Sequence() FragmentSequence
// FragmentSequence: Identity, First, Prefix, Units, Tracks, GroupSizes
// FragmentSequenceSpec: Capability, Prefix, Units, Cuts, Tracks, Width, InsetX, SpacingY
// StructuralFitOptions.Fragments borrows this service:
type FragmenterExecutor interface {
    EnumerateFragments(context.Context, Capability, SplitRequest,
        func(SplitAlternative) bool) (FitEnumeration, error)
}

// content: preserve source identity/paint and authorize header repetition
func BoxTable(layout.Box) (Table, error)
func NewTableBlock(layout.Box, TableBreakSpec) (Block, error)
// Table: Header, Rows, Geometry; TableBreakSpec: Capability, Groups ([]int counts)
// BlockRequest.Fragments supplies layout.FragmenterExecutor

// extension: same canonical Box/Content, provisional facade location
type Fragmenter interface {
    Enumerate(context.Context, layout.SplitRequest,
        func(layout.SplitAlternative) bool) (layout.FitEnumeration, error)
}
func NewTableContent(Box, TableBreakSpec) (Content, error)
// ExecutionConfig.Fragmenters []FragmenterBinding; Execution implements FragmenterExecutor
```

Table snapshots are inspection, not continuation authority. Completed header/row
Boxes and whole-table columns are reused without reflow. Declared groups determine
legal cuts; repeated prefixes have fresh presentation occurrences and sequence-bound
permission. Headers with owning events fail explicitly. `FillBlockFlow` callers
supply the per-call service through `content.BlockRequest.Fragments`; direct facade
fill supplies its execution automatically. No callback is retained in Boxes.

<a id="table-contract-signatures"></a>
## Table input — BOX-TABLE-01–05 core profile complete

BOX-TABLE-06 adds external GFM continuous-flow evidence without changing these
core signatures; see the [consumer audit](Tables-Exec-Roadmap.md#table-stage-06).

These types support build/provenance/enumeration, `MeasureIntrinsic` and
preliminary `ResolveUsedValues`, followed by private column/receiver finalization
and public `FlowLayout` (also `ComputeLayoutWithConstraints`), plus indivisible
structural fitting. Fixed table layout remains unsupported. See the
[target contract](CSS-Algo-Overview.md#initial-table-contract) and
[stage gates](Tables-Exec-Roadmap.md). Existing paragraph interfaces stay unchanged.

```go
type TableRole uint8
const (
    TableRoleNone TableRole = iota
    TableRoleHeaderGroup
    TableRoleBodyGroup
    TableRoleRow
    TableRoleCell
)

type TableStyle struct {
    BorderSpacingX Length
    BorderSpacingY Length
}
```

`DisplayKind` includes `DisplayInternal`, `DisplayInner` includes `InnerTable`,
and `Display` has `Internal TableRole`. An ordinary display pair requires
`Internal == TableRoleNone`. An internal display requires `OuterNone`,
`InnerNone`, a nonzero valid role, and no list-item flag. `DisplayNone` also
requires no internal role. Structural validation accepts the ordinary outer
values with `InnerTable`; the executable profile accepts only `OuterBlock`.
Unknown enum values remain invalid display, not an implicit table default.

`ComputedStyle.Table *TableStyle` is required only on a table
principal and nil everywhere else, including anonymous groups. `DefaultComputedStyle`
continues to leave it nil. `&TableStyle{}` explicitly requests zero px spacing on
both axes; no CSS inheritance/defaulting is done here. Only finite nonnegative
px/em spacing is accepted. Build copies the pointed-to value and preserves
unresolved lengths. BOX-TABLE-02 resolves em with the effective source/fallback
font, requiring positive context for nonzero em. Resolution never edits input.

Box kinds include `BoxTable`, `BoxTableHeaderGroup`, `BoxTableRowGroup` (body),
`BoxTableRow`, `BoxTableCell`, with formatting context `FCTable`. Separate header
and body box kinds retain the group role without another node field. There are no
span, caption, column or table-wrapper fields in this profile.

| Box | FC | EstablishesBFC | Block-level | Block-container helper eligibility |
| --- | --- | --- | --- | --- |
| Table | FCTable | true | yes | no; table dispatch |
| Header/body group | FCNone | false | no | no |
| Row | FCNone | false | no | no |
| Cell | FCInline | true | no | yes; exactly one anonymous inline group |

Table cells' group/atomic descriptors use their existing BoxIDs and cell owner.
`RenderNode` and `LayoutNode` need no other table metadata. A cell role means one
grid slot; effective HTML spans other than one must be rejected before projection.
Mode invariants are auto layout, separate borders, show empty cells and top
alignment. They are not new configurable enums. Consumers must not project other
modes as these invariants. `text-align` stays paragraph-side data.

Error exports are `ErrInvalidTable` (inconsistent structure/metadata or
invalid table values) and `ErrUnsupportedTable` (valid semantics outside the
profile or a table execution path not implemented yet). Build wraps errors in
the existing source-located `BuildError`; internal-role roots additionally retain
`ErrInvalidRoot`. Fitting wraps malformed table input with `ErrInvalidFit` and
unsupported table input with `ErrUnsupportedFit`, preserving the table cause.
Existing paragraph/service failures keep their original causes; no table text
service or new callback protocol is introduced.

`UsedValuesTable` now exposes resolved table/cell edges and pending flags;
resolved spacing is private value data on the table's record. Table/group/row/cell
and non-replaced inline records have `ContentWidth=0, WidthPending=true` until
allocation. Explicitly sized replaced leaves retain definite widths. Horizontal
auto table margins remain zero/provisional with `EdgesPending=true`; specified
px/em margins are preserved. No new public sizing API or paragraph interface was
added. BOX-TABLE-03's private finalizer copies these records and clears pending
flags after selecting all widths. Private value-only allocation records retain
border widths and structural horizontal origins for table/group/row/cell boxes;
no shared mutable column slice escapes. Cells expose individual inward content
receivers, and descendants resolve against those receivers. Do not recover a
cell's allocated border width by recomposing its inward-rounded content width.
`LayoutGeometry` remains unchanged; BOX-TABLE-04 publishes allocated table/group/
row/cell frames with structural `RelativeTo` parents. Rows/groups have coincident
Frame/Content; cell Content is the inward receiver inside its shared track/row
allocation. Each cell has one final inline request after all widths are ready;
its adapter-owned natural paragraph extent is not replaced by the row height.
Images use existing `RealizedAtomicsView` and cell-content-relative placements.
No new callback or public result table is added. The precise
[publication rule](CSS-Algo-Overview.md#table-publication) distinguishes allocation
from an inward content receiver without modifying computed edges.

`NewStructuralFitterWithOptions` accepts table roots and tables in ordinary flow;
its `Intrinsic` service is required when an unconsumed table is sized. Construction,
scope extraction and rebinding call no services. Each cell receives the existing
`ParagraphFitRequest` with `Complete=true`, zero `Height` and its final content
width. The stable first complete result is frozen, as for atomic interiors.
There is no new table callback, paragraph checkpoint or `ParagraphAtomic` for the
table itself. `FitAlternative.Paragraphs()` includes the complete cell paragraphs;
`Containers()` includes table/group/row/cell records with `First` and `Last` true.
`Atomics()` contains consumed cell images; `Geometry()` and `UsedValues()` expose
copied allocation facts. Replay uses frozen output and never calls cell services.

`Boundary` exposes only before/after cuts for a table. An unconsumed immediate
table is eligible for `FitContinuation.BlockChild`; internal group/row/cell and
cell-paragraph extraction are unsupported. Scope intrinsic measurement includes
the complete unconsumed table and excludes it after consumption. A retry before
the table recomputes widths; a continuation after it does not repeat it. Zero-height
tables still make progress. Finite requests reject oversized physical allocations,
including the table's own height under `DeferVerticalBounds`; `Complete` retains
finite overflow. See the [public example](../layout/table_example_test.go).

<a id="list-contract-signatures"></a>
## List contracts — BOX-LIST-00 through BOX-LIST-05 complete

Static non-replaced block-flow items support None (both positions) and
Disc/Circle/Square (Inside or Outside), including structural fitting. The [list contract](CSS-Algo-Overview.md#unordered-list-contract)
defines the bounded policy; parsing, inheritance and painting remain external.
The [external-package examples](../layout/list_example_test.go) exercise these
signatures with deterministic metric/paragraph services.

Implemented input and metric types:

```go
type ListMarkerType uint8
const (
    ListMarkerInvalid ListMarkerType = iota
    ListMarkerNone
    ListMarkerDisc
    ListMarkerCircle
    ListMarkerSquare
)
type ListMarkerPosition uint8
const (
    ListPositionInvalid ListMarkerPosition = iota
    ListPositionOutside
    ListPositionInside
)
type ListStyle struct {
    Type ListMarkerType
    Position ListMarkerPosition
}
func DefaultListStyle() ListStyle // disc/outside

type MarkerOccurrence struct {
    ID, Item BoxID
    Source NodeID // source item; zero is valid
    Type ListMarkerType
    Position ListMarkerPosition
}
type MarkerMeasureRequest struct {
    Marker MarkerOccurrence
    FontSizePx float32 // effective source font; finite and positive
}
type MarkerMetrics struct { Width, Height, Baseline, Gap float32 }
type MarkerMeasurer interface {
    MeasureMarker(MarkerMeasureRequest) (MarkerMetrics, error)
}
type FirstLineMinimum struct {
    Active bool // distinguishes a required zero-sized line from no request
    Above, Below float32
}
type FirstLineAnchor struct {
    Present bool
    Top, Baseline, Bottom float32 // paragraph-owner content coordinates
}
type MarkerGeometry struct {
    Item, RelativeTo BoxID
    Rect Rect // layout rectangle, not glyph ink; gap excluded
}
type MarkerGeometryTable map[BoxID]MarkerGeometry
```

`Display.ListItem` requires explicit `ComputedStyle.List`; non-items require nil.
Zero enums are invalid. `DefaultComputedStyle` keeps List nil. Build and fitter
snapshots copy ListStyle. Anonymous wrappers do not inherit item semantics.
`LayoutNode.Marker *MarkerOccurrence` is build-owned metadata on a visible item;
None has nil. Box and marker IDs share a build-local namespace. Outside markers
have no generated child leaf. Inside markers have one leading BoxMarker leaf
sharing the principal's descriptor and ID; neither form adds source occurrences
or marker-specific provenance cuts.

`Display.Validate` checks flag structure; unsupported pairs fail construction
with `ErrUnsupportedList`. Bad enums, missing/mismatched List/flag and inconsistent
marker descriptors use `ErrInvalidList`. Positioned/replaced items are outside
the profile. DisplayNone requires the flag false and suppresses style/descendant
validation. Build failures retain source IDs and causes. Legacy `list-style` and
its longhand strings fail explicitly; adapters must provide typed values.

Implemented additions:

| Type | Fields | Meaning |
| --- | --- | --- |
| `LayoutOptions`, `FixedLayoutOptions` | `Markers MarkerMeasurer` | Invocation-local metric service |
| `InlineGroup` | `Markers []MarkerOccurrence` | Copied immediate inside occurrences in source order |
| `InlineRequest` | `FirstLine FirstLineMinimum`, `Markers []InlineMarker` | Outside constraint and inside metrics |
| `InlineResult` | `FirstLine FirstLineAnchor`, `Markers []MarkerPlacement` | Requested first-line facts and exactly one inside placement per occurrence |
| `InlineMeasureRequest` | `Markers []InlineMarker` | Inside metrics for intrinsic contributions |
| `LayoutResult`, `FixedLayoutResult` | `Markers MarkerGeometryTable` | Separate authoritative marker rectangles |

Inactive requests require a zero anchor. Active requests require a present,
finite anchor within Extent.H, sufficient ascent/descent and
AllowsMarginCollapse=false, even for empty/zero-size lines. Outside geometry
uses the owning item's content origin and final collapsed descendant offsets.
Services and render payloads never enter retained trees/results. Invalid metrics,
anchors or coordinate arithmetic fail with `ErrMarkerProtocol`; a missing
service, including a typed-nil interface value, uses `ErrMarkerServiceRequired`.
Missing/nonpositive effective marker
font context uses `ErrInvalidList`. Callback causes retain item/marker context.

Outside-only width measurement never invokes a marker service or requires a
marker font. BOX-LIST-03 adds a fourth service argument to MeasureIntrinsic for
inside measurement (pass nil when unused). The same invocation-local metric
cache serves auto atomic sizing, fixed sizing and final paragraph layout.
ResolveFixedGeometry rejects list style on its positioned input. Structural
fitting supports visible markers in blocks, paragraph scopes and atomic interiors.

Implemented inside-marker types and measurement signature:

```go
type InlineMarker struct {
    Marker MarkerOccurrence
    Metrics MarkerMetrics
}
type MarkerPlacement struct {
    Marker BoxID
    X, Y float32 // normalized paragraph-owner content coordinates
}
func MeasureIntrinsic(root *LayoutNode, ctx ResolveContext,
    measure IntrinsicMeasurer, markers MarkerMeasurer) (IntrinsicWidths, error)
```

`BoxMarker` is inserted as the inside leaf before normalization. Its BoxID equals the
occurrence ID; its Marker references the principal's immutable descriptor.
Its Style is nil, Text zero, Children empty and NodeID zero; it is not a source
occurrence. Its FC is FCInline and its descriptor is the same immutable pointer
as the principal's. It must remain first in the principal's initial normalized
paragraph, directly owned or inside the first anonymous block.
The metadata/leaf pair is one identity. Metric resolution replaces ordinary
used-width/edge resolution for this leaf. It is absent from UsedValues and
ordinary Geometry. Its separate marker rectangle uses the normalized paragraph
owner as RelativeTo. The paragraph extent must contain its Width+Gap advance and
height, including zero-size lines; it can exceed the requested line width.
Missing, duplicate, foreign, nonfinite or out-of-extent placements fail with
ErrMarkerProtocol, as does a marker line certifying margin collapse.

### Fitting additions (BOX-LIST-04 implemented)

| Type | Fields | Meaning |
| --- | --- | --- |
| `InlineMeasureRequest` | `ConsumedMarkers []BoxID` | Separately identified consumed leaves; Markers contains only pending metrics |
| `ParagraphFitRequest` | `Markers []InlineMarker`, `ConsumedMarkers []BoxID`, `FirstLine FirstLineMinimum` | Pending metrics, consumed IDs and active outside constraint |
| `ParagraphAlternative` | `Markers []MarkerPlacement`, `FirstLine FirstLineAnchor` | Newly consumed inside prefix and first-line facts |

`StructuralFitOptions.Markers` supplies the metric service; suffix measurement
uses that bound service. Rebinding continuations supplies services afresh:

```go
type StructuralFitOptions struct {
    Intrinsic IntrinsicMeasurer
    FontSizePx float32
    Markers MarkerMeasurer
}
func NewStructuralFitterFrom(from FitContinuation, paragraphs ParagraphFitter,
    options StructuralFitOptions) (*StructuralFitter, error)
```

A zero options.FontSizePx inherits the retained fallback. A positive fallback
may be supplied when no positive context was retained; an established context
cannot change. Source-item fonts survive anonymous paragraph projection. All
slices/views are call-local read-only inputs; providers copy retained values.
Zero progress neither consumes a marker nor satisfies an active request.

Inside metrics are indivisible and source ordered; placements can be in physical
order. Whole-group calls place every requested marker once; partial choices
place a prefix, and complete choices all remaining markers. Consumed IDs are
copied core facts, not an instruction to reconstruct backend checkpoints.
Outside consumption is tracked through item/target state, not inside placements.

`FitAlternative` and `AtomicFragment` provide copy-returning
`Markers() MarkerGeometryTable` methods. Core freezes anchors/placements for
geometry replay and preserves pending/consumed IDs without synthetic source
boundaries. Paragraph-envelope
removal rebases marker RelativeTo to receiver origin (zero) if its original
coordinate parent is not published. Independent paragraph scopes exclude outside
owner decoration; accepted atomic interiors retain their marker geometry.

## 1) Pass ownership

- BuildLayoutTree owns structural construction, anonymous wrappers, split/hoist,
  and B1-B4 normalization. It does not resolve used values or compute geometry.
- ResolveUsedValues owns edges and known content widths in a BoxID-keyed table.
  It does not change structure or position boxes.
- FlowLayout owns block stacking, inline delegation, and result geometry.
  It does not change structure. Auto inline-block sizing requires a still-open
  design for descendant resolution; current boundaries do not solve this by
  themselves (checklist tasks 2 and 3).

Core passes use explicit dependencies. FlowLayout leaves its tree and used
values unchanged and owns a fresh geometry table. LayoutResult.Root shares the
read-only structural tree; changed styles/structure require a new tree.

## 2) Current shared types

All layout types and interfaces currently live in package `layout`; text
references live in package `text`. Geometry and lengths use `float32`.

```go
type BoxID uint64
type NodeID uint64
type Rect struct { X, Y, W, H float32 }
type Edges struct { Top, Right, Bottom, Left float32 }

type LayoutNode struct {
    BoxID BoxID
    NodeID NodeID
    Box BoxKind
    FC FormattingContextKind
    Style *ComputedStyle
    Marker *MarkerOccurrence
    Children []*LayoutNode
    Text text.TextRef
}

type UsedValues struct {
    Margin Edges
    Padding Edges
    Border Edges
    ContentWidth float32
    WidthPending bool
    EdgesPending bool
}
type UsedValuesTable map[BoxID]UsedValues

type LayoutGeometry struct { RelativeTo BoxID; Frame, Content Rect }
type LayoutGeometryTable map[BoxID]LayoutGeometry

type LayoutResult struct {
    Root *LayoutNode
    Geometry LayoutGeometryTable
    Markers MarkerGeometryTable
}
```

`text.TextRef` contains `Source text.TextSourceID` and `Range text.TextRange`;
Start and End are `uint64` byte offsets. It is a value field used for BoxText.
Box kinds are BoxBlock, BoxInline, BoxText, BoxAnonymousBlock,
BoxAnonymousInline, BoxInlineBlock, and BoxMarker.

IsBlockLevel classifies outer block flow and excludes inline-blocks.
IsBlockContainer includes inline-blocks for internal layout and width resolution.

## 3) Current entry points

```go
func BuildLayoutTree(root *RenderNode, opts BuildOptions) (*LayoutNode, error)
func BuildLayoutTrees(root *RenderNode, opts BuildOptions) (*LayoutTrees, error)

func ResolveUsedValues(root *LayoutNode, ctx ResolveContext) (UsedValuesTable, error)

func FlowLayout(
    root *LayoutNode,
    used UsedValuesTable,
    inline InlineLayouter,
    intrinsic IntrinsicMeasurer,
    ctx LayoutContext,
    opts LayoutOptions,
) (*LayoutResult, error)
```

`ComputeLayoutWithConstraints` has the same signature as FlowLayout and forwards
to it as a compatibility wrapper. BuildLayoutTree uses the RenderNode stub;
`doc/Tree-Type.md` describes the current typed Display/Style/Text projection contract
without a string-style adapter interface. RenderNode.Style and Text are
snapshotted during construction; external source/paint lookup remains adapter-owned.

`RenderNode.Display` is a `Display{Kind, Outer, Inner, ListItem}` value. Elements require
an explicit pair or subtree suppression; text leaves it zero. Legacy display
strings are rejected. The root must be a non-replaced block flow or block
flow-root element; nil and display:none yield no tree. `Display.Validate() error`
validates structure. Non-replaced block/inline flow-root containers carry
`LayoutNode.EstablishesBFC bool`; this contains descendant margins without
changing the box's outer participation or width rules. The flag is separate
from `FCBlock` and supplied-root containment, and is not inherited by wrappers.
Errors wrap `ErrInvalidDisplay`, `ErrUnsupportedDisplay` or `ErrInvalidRoot` and
identify the source NodeID. The tytui adapter uses this typed contract.

```go
type ResolveContext struct {
    ContainingBlock Rect
    FontSizePx float32
    Policy ResolvePolicy
}
type LayoutContext struct {
    ContainingBlock Rect
    Policy LayoutPolicy
}
```

BuildOptions.ReadText supplies referenced source text during either builder.
LayoutOptions carries the optional marker service. ResolvePolicy and LayoutPolicy
are currently empty; FlowLayout's context is unused. Do not infer supported behavior
from their presence. Future features may require interface changes,
not just policy fields.

## 4) Inline integration - task 2A implemented

Fixed CSS-pixel atomic widths (including zero), em, definite-basis percentages
and auto widths are supported. Descendant percentages use their local definite
bases. Unknown-auto-width percentage dependencies fail explicitly.
Core lays out atomic subtrees before outer delegation without sizing callbacks or
external reentrancy. The intrinsic service is used for auto width only.

### Realized atomic items and placement

The following interfaces are implemented. The older AtomicSizer and extent-only method signature are removed.

`RealizedAtomic` is invocation-specific border-box geometry in CSS pixels after
the atomic interior has been laid out. Padding and borders are included; margins
and the eventual outer paragraph placement are separate. These values are not
reusable paragraph preparations. BOX-PREP-02 migrated the former `PreparedAtomic`
and `PreparedAtomicsView` names without aliases; consumers use the realized names.

```go
type InlineExtent struct { W, H float32 }
type RealizedAtomic struct {
    BoxID BoxID
    BorderWidth, BorderHeight float32
}
type RealizedAtomicsView interface {
    Lookup(BoxID) (RealizedAtomic, bool)
}
type InlineRequest struct {
    Group *LayoutNode
    OwnerID BoxID
    ContentWidth float32
    Used UsedValuesView
    Atomics RealizedAtomicsView
    Markers []InlineMarker
    FirstLine FirstLineMinimum
}
type AtomicPlacement struct {
    BoxID BoxID
    X, Y float32
}
type InlineResult struct {
    Extent InlineExtent
    Atomics []AtomicPlacement
    Markers []MarkerPlacement
    FirstLine FirstLineAnchor
    AllowsMarginCollapse bool
}
type InlineLayouter interface {
    LayoutInline(InlineRequest) (InlineResult, error)
}
```

One read-only view serves one group. Lookup uses the atomic branch's existing
BoxID and returns a copy; items inside an atomic boundary belong to inner groups.
The adapter extracts ordinary inline text but replaces atomic branches with ordered
whatsits. Local handles map back to BoxID; source mapping, item encoding, retained
paragraphs, and position storage remain adapter-owned. Missing realized geometry is an
error, not an invitation to initiate layout.

Extent is finite/nonnegative; H includes paragraph trailing space, W does not
resize the owner. Every realized item requires exactly one placement, including
zero-sized items. Unknown, foreign, duplicate or missing IDs and non-finite
coordinates fail with nil LayoutResult. Negative coordinates are valid. Core
validates the entire placement answer before applying it and retains no slice
alias. Paragraph errors remain wrapped with group/owner identity.

AllowsMarginCollapse defaults to false. True certifies no separating line boxes
under CSS empty-line rules and requires zero H and no atomic items. The core
rejects contradictory declarations, then combines permission with owner edges
and supplied-root/flow-root/inline-block containment. This eligibility contract is
implemented and used by collapsed placement. The tytui adapter grants permission
only for line-free zero-height output without atomics. Empty CSS-processed
paragraphs now produce exactly that output; principal block boxes remain.

Placement X/Y is the border-box origin relative to request.OwnerID content, after
margin/alignment effects. Core adds no further margin, preserves dimensions, and
sets Content origin by adding own border/padding. RelativeTo names the geometry
coordinate parent: owner for atomics, containing block for stacked children, zero
for root. Descendant-local geometry is not translated; compose each parent content
origin once. No core paragraph lines, glyphs or opaque payloads are returned.

Trees, styles, used tables and prior results remain unchanged. Publish geometry
and invocation-local typed results together only after whole-document success.
The fake adapter uses explicit inter-item breaks, indivisible whatsits, overflow
on an empty line, and bottom-margin-edge baseline alignment. These are bounded
test policies, not full CSS baseline support or real P integration.

## Intrinsic measurement

Implemented under tasks 2B/3B. MaxContentWidth and InlineIntrinsic are removed;
external providers implement the measurement-only operation below. Fixed-width
flow does not require a measurer.

PREP-03 standalone entry point, extended by BOX-LIST-03 (2026-12-07):

```go
func MeasureIntrinsic(root *LayoutNode, ctx ResolveContext,
    measure IntrinsicMeasurer, markers MarkerMeasurer) (IntrinsicWidths, error)
```

This runs the same recursive pass without final layout or a used-value table.
It returns root border-box bounds, excluding root margins; definite root widths
contribute their prescribed width plus padding/borders, while auto roots recurse.
The context supplies the root's definite containing-width percentage basis and
fallback font size. Unknown-auto descendant percentage dependencies remain
unsupported. Each call owns fresh scratch and returns zero bounds on error,
preserving callback causes; input trees and earlier outputs are unchanged.
Inside markers contribute measured advances; outside markers do not contribute
to widths. Definite widths can bypass marker measurement. No final heights,
paragraph layout, geometry or cross-call cache are introduced.

```go
type IntrinsicWidths struct {
    MinContent float32
    MaxContent float32
}
type IntrinsicAtomic struct {
    BoxID BoxID
    BorderWidths IntrinsicWidths
}
type IntrinsicAtomicsView interface {
    Lookup(BoxID) (IntrinsicAtomic, bool)
}
type BoxEdges struct {
    Margin  Edges
    Padding Edges
    Border  Edges
}
type ResolvedEdgesView interface {
    Lookup(BoxID) (BoxEdges, bool)
}
type InlineMeasureRequest struct {
    Group   *LayoutNode
    OwnerID BoxID
    Edges   ResolvedEdgesView
    Atomics IntrinsicAtomicsView
    Markers []InlineMarker
    From ParagraphPosition
    Checkpoint FitPayload
    ConsumedAtomics []BoxID
    ConsumedMarkers []BoxID
}
type IntrinsicMeasurer interface {
    MeasureInline(InlineMeasureRequest) (IntrinsicWidths, error)
}
```

Widths are CSS pixels, finite and nonnegative, with MinContent <= MaxContent.
Core accumulates horizontal edges in float64 and rounds intrinsic contributions
outward to float32. Receiving auto widths round inward; final border widths use
one conversion of the complete sum. An external measurer converting
IntrinsicAtomic bounds into another unit domain must preserve their conservative
meaning; physical margins and realized sizes have separate conversion semantics.
Finite fitting still rejects actual overflow without a tolerance.
MeasureInline returns group content bounds, excluding the owner's edges/margins.
Each IntrinsicAtomic carries border-box bounds including its own padding/borders
but excluding margins. The measurer adds that atomic item's horizontal margins
from Edges exactly once, not its padding/borders again. It handles ordinary inline
span edges within the group. Core accounts for owner edges when constructing an
atomic contribution and combines internal block contributions (maximum horizontal
contribution in the supported normal-flow subset, not vertical-stack summation).

There is one read-only atomic view per group; node.BoxID is the lookup key and
returned BoxID matches it. Core recursively measures atomic boundaries before
outer measurement, without reentrant external calls. Fixed-width items have equal
border bounds; auto items derive their bounds from recursively measured content.
Nested interiors belong to separate requests, not the outer mixed input. Local
whatsit handles may map to BoxID exactly as during final layout.

Min-content measurement uses the supported minimum-content breaking rules and
atomic minimum contributions. Max-content suppresses optional wrapping, preserves
mandatory breaks and uses atomic maximum contributions. At either bound an atomic
item is indivisible to the outer paragraph. Text semantics and typography inputs
must match final layout; source/style lookup is explicit adapter-owned state.

There is no available-width field and no fabricated infinite constraint. Edges
exposes only independently resolved values, never a provisional ContentWidth.
Lookup returns copies; views and measurements are invocation-scoped. Missing
items/edges, invalid bounds and unsupported dependencies fail explicitly. No
heights, baselines, geometry, placements or retained paragraph payloads are
produced or published by measurement. Internal typography scratch work is allowed
but cannot replace accepted layout results.

Core selects content width using min(max(minContent, availableContent), maxContent).
Available content width is the containing block's content width minus the atomic
box's horizontal margins, padding and borders, clamped to zero; it is not remaining
line space. Then task 3B records the selected width in invocation-local used values,
re-resolves descendants, and performs one accepted layout. Intrinsic min width may
force overflow. Empty content may have zero bounds; zero is not unresolved state.

This adopts bounded shrink-to-fit instead of the earlier max-content-only plan.
Percentage dependencies needing an unknown auto width are rejected initially,
not evaluated against zero. Percentages with a definite basis, including descendant
resolution after width selection, remain a distinct supported operation. The
UsedValues.WidthPending and EdgesPending flags distinguish provisional values
from resolved zero. ResolveUsedValues preserves resolution context internally;
FlowLayout copies the table, selects widths, re-resolves descendants, and finishes
all late resolution before any LayoutInline call. Measurement receives only
resolved edges, not pending content widths. Invocation-local content bounds are
reused for nested auto items, but there is no cross-invocation cache. Full CSS intrinsic sizing, speculative layout
trials/caching and full baseline behavior remain outside this slice.

## 5) Package organization and remaining decisions

Current organization: construction, resolution, flow, and integration interfaces
are all in `layout/`, which imports `text/`. A future split into `boxtree/`,
`flow/`, shared types, and integration interfaces is provisional. Shared type
ownership must be designed to avoid import cycles before splitting packages.

Checklist task 7 covers API/document alignment, input immutability, geometry
coverage, and numeric representation. Tasks 2 and 3 cover explicit auto-width
state and descendant resolution. Geometry exists only in LayoutResult.Geometry;
LayoutNode.Frame/Content have been removed. Published trees, styles, and result
tables must remain read-only for their lifetime, not only during a layout call.

<a id="fixed-layout-api"></a>
## 6) Fixed-layout client boundary (implemented)

PR 1 implements LayoutTrees and BuildLayoutTrees below. PR 2 implements the
internal sizing contract. PR 3 integrates it and exposes FixedLayout.
The [roadmap](Exec-Roadmap.md#fixed-layout-plan) records that sequence. All types
live in package `layout`.

```go
type LayoutTrees struct {
    Flow  *LayoutNode
    Fixed []*LayoutNode // fixed roots in source preorder; nested fixed roots diverted too
}

func BuildLayoutTrees(root *RenderNode, opts BuildOptions) (*LayoutTrees, error)
```

PositionKind supports PositionStatic (zero) and PositionFixed. ComputedStyle.Fixed
is an optional `*FixedStyle{Insets EdgeLengths, Height Length}`; it is accepted only
with PositionFixed. Width and ordinary box edges remain on ComputedStyle. Nil
Fixed means auto insets/height; DefaultFixedStyle supplies explicit auto defaults.
A non-nil zero record means explicit zero constraints. Both the style and fixed
record are snapshotted. Build validates length kinds, finiteness, and nonnegative
non-auto height, but does not resolve or reject both-auto axes. Negative insets
are valid. Legacy positioning/inset/height strings and positioned text are rejected.

ErrInvalidPosition classifies malformed positioning input; ErrUnsupportedPosition
classifies unknown schemes and fixed replaced roots. ErrFixedLayoutRequired guards
BuildLayoutTree against lost branches and both normal-flow pass entry points
against fixed participants, before measurement/final callbacks. Errors include
source NodeID during construction or BoxID during flow-input validation.

Internal sizing contract (PR 2 implemented):

```go
func resolveFixedSizing(root *LayoutNode, viewport Rect, fontSizePx float32,
    measure IntrinsicMeasurer) (*fixedSizing, error)
func (s fixedSizing) withContentHeight(height float32) (*fixedSizing, error)
```

This remains private, orchestrated by FixedLayout. The resolver accepts one
normalized fixed root, validates its subtree/identities/styles and the existing
atomic-width profile, and returns no partial result on error. Nil roots, duplicate
IDs, un-diverted fixed descendants and malformed subtrees fail before measurement.
Viewport coordinates must be finite, W/H nonnegative. FontSizePx is a nonnegative
fallback; an em dependency requires a positive effective computed/inherited font.

fixedSizing.Used contains **root-only** edges, final ContentWidth and resolution
context for later descendant preparation. Horizontal contains solved margin-edge
insets, content size, and margins. Vertical has the same form but is unavailable
while HeightPending is true. That flag applies to auto height with one definite
inset; a zero Vertical value is not evidence of resolved zero height.
withContentHeight accepts a finite nonnegative natural **content** height and
returns a fresh completed value, including bottom anchoring. Explicit/stretch
heights ignore natural overflow. Neither operation retains style aliases.

Only auto width with one definite inset triggers intrinsic content measurement;
auto width between two definite insets stretches instead. The resolver shares
intrinsic traversal and its existing unknown-width percentage restrictions. It
runs no final inline callbacks and resolves no descendant used-values table.
Normal-flow root width/margin equations are not used for fixed roots.

Constraint rules follow [CSS 2.2 width](https://www.w3.org/TR/CSS22/visudet.html#abs-non-replaced-width)
and [height](https://www.w3.org/TR/CSS22/visudet.html#abs-non-replaced-height):
positive free space splits between two auto margins; negative horizontal space
uses zero left margin and the residual right margin, while negative vertical
space splits equally. Overconstraint solves right/bottom, retaining fixed margins.
An auto-size negative stretch is re-solved with the default minimum size zero.
One auto inset makes auto margins zero. Signed arithmetic uses float64 before
checking finite float32 insets, sizes, margins, border sizes and local origins.
No page-layout rules are used.

Geometry-only API (BOX-01 implemented):

```go
func ResolveFixedGeometry(style ComputedStyle, viewport Rect,
    opts FixedLayoutOptions) (LayoutGeometry, error)
```

No tree, BoxID or content services are involved. Position must be fixed; default
constructors preserve auto versus explicit zero. The shared typed kernel resolves
px, viewport percentages and em with an explicit effective font size. Width and
height must be definite or stretched between opposing insets. `Frame` and
`Content` are viewport-local CSS pixels with `RelativeTo == 0`; viewport X/Y
are not added. The function retains no inputs and returns zero geometry on error.

- `ErrInvalidFixedGeometry`: invalid context/style, missing em font context or
  numeric overflow; original validation causes remain wrapped.
- `ErrUnsupportedPosition`: non-fixed positioning or a both-auto inset axis.
- `ErrFixedContentDependency`: an auto content size with only one definite inset.

Core accepts zero dimensions, signed insets/margins, auto margins and finite
overflow, with the same LTR equations as the tree path. It does not enforce page
bounds, positive receiving areas or overlap policy. Definite vertical constraints
are checked before intrinsic measurement in the tree path; final callbacks and
pending content-height completion remain there.

Public content sizing/placement API:

```go
type FixedLayoutOptions struct {
    FontSizePx float32 // explicit fallback where computed font size is absent
    Markers MarkerMeasurer
}

type FixedLayoutResult struct {
    Roots    []*LayoutNode
    Viewport Rect
    Geometry LayoutGeometryTable
    Markers MarkerGeometryTable
}

func FixedLayout(
    roots []*LayoutNode,
    viewport Rect,
    inline InlineLayouter,
    intrinsic IntrinsicMeasurer,
    opts FixedLayoutOptions,
) (*FixedLayoutResult, error)
```

Construction and migration (implemented):

- Build both branches in one traversal with one BoxID allocator. Preserve source
  identity and inherited styles before diversion; allocate no duplicate subtree.
  Normalize each fixed interior independently, after diverting nested fixed boxes.
- Keep the existing supplied-root restrictions for ordinary flow. Permit an
  eligible non-replaced fixed root as a fixed-only input; its Flow result is nil.
  Nil/display:none input yields empty branches. Suppressed descendants stay absent.
- BuildLayoutTree preserves existing normal-flow behavior and returns an error
  if a fixed branch would be lost. Use BuildLayoutTrees for fixed input. Both
  ResolveUsedValues and FlowLayout reject fixed participants in hand-built input.
- Construction profile: non-replaced fixed roots with supported flow/flow-root
  interiors. Blockify their outer display without inserting them into parent flow.
  Position remains distinct from BoxKind; fixed roots set EstablishesBFC even
  when their original display was ordinary flow. Anonymous descendants stay static.

FixedLayout orchestration (implemented):

- FixedLayout orchestrates a dedicated internal fixed sizing resolver. Do not
  make clients manufacture UsedValuesTable entries or call the normal-flow width
  solver on fixed roots. Normal descendants can reuse existing resolution helpers
  after the fixed root's content width is final.
- Viewport coordinates must be finite and W/H nonnegative; zero is definite.
  Insets/dimensions use the appropriate axis; margin/padding percentages retain
  their existing width basis. Use a finite positive fallback FontSizePx when a
  computed font size needed for resolution is absent; do not invent a font size.
- Finalize every fixed-root width and descendant width before any LayoutInline.
  Share one invocation-local intrinsic cache across sizing and descendant
  preparation so nested auto boxes are not measured twice. Reuse
  IntrinsicMeasurer for shrink-to-fit, including nested atomic realization, without
  publishing paragraph results during measurement. Determine content-based height
  from one final interior layout before resolving bottom anchoring. A prescribed
  root content height remains prescribed even when interior material overflows.
- In the supported profile, require at least one non-auto inset per axis.
  Reject a box needing static-position fallback, rather than assuming (0,0).
  Every fixed root, including one extracted from another fixed subtree, uses the
  supplied viewport. Ancestor-established fixed containing blocks are deferred;
  the adapter must reject unsupported inputs that depend on them.
- Validate branch shape, globally unique nonzero IDs and supported styles across
  all roots before measurement. Nil roots and overlapping subtrees fail. Keep all
  derived values private. On any sizing/callback/geometry error, return nil result;
  the client discards this invocation's retained paragraphs. No partial root set
  is published. Empty roots return a successful empty result for a valid viewport.

Coordinates and lifetime:

- Fixed-root Frame and Content coordinates are viewport-local; RelativeTo is 0
  for each fixed root. The result's Viewport supplies the external origin. Add its
  X/Y once when mapping to client coordinates. Descendants retain the existing
  RelativeTo/parent-content convention; never translate every descendant directly.
- FixedLayoutResult distinguishes this reference space from LayoutResult's normal
  root space. Neither the normal-flow root nor a synthetic page is the parent.
  Geometry coverage inside each fixed subtree matches existing FlowLayout coverage;
  this branch does not add line/text rectangles.
- Copy the input root slice for the result; structural nodes remain shared and
  read-only. Use a fresh geometry table per call. Calls with different rectangles
  share no derived state; identical calls are deterministic given the same services.
- Inline adapters retain paragraphs by group BoxID with OwnerID, as today. Each
  invocation owns its retained state. A client choosing to combine normal and
  fixed output coordinates publication itself; neither branch invokes the other.
  Root order is deterministic traversal order, not a promise about paint order.

Client sequence (error handling elided; see the compiling ExampleFixedLayout):

```go
trees, err := layout.BuildLayoutTrees(renderRoot, buildOptions)
// The client may independently resolve/layout trees.Flow through the existing API.
fixed, err := layout.FixedLayout(
    trees.Fixed, viewport, inline, intrinsic,
    layout.FixedLayoutOptions{FontSizePx: 16},
)
// On success, retain fixed together with this call's adapter paragraph results.
```

This endpoint performs no clipping, painting, repetition, pagination, register
consumption, or page composition. Placement outside the viewport remains geometry
for the client to handle. There is no page index in this API.

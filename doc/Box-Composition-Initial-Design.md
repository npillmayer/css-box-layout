# Initial design: custom box construction and composition

Status: initial proposal, 2026-12-10. No composition API or custom-formatting
hook is implemented by this document. The Go declarations below illustrate
contracts; names and representation remain provisional.

This develops the native composition boundary anticipated by
[pagelayout's extension discussion](../../pagelayout/doc/EXTENSION_API.md#proposed-package-structure).
The implemented CSS contract remains [CSS-Algo-Overview.md](CSS-Algo-Overview.md).
Record approved implementation decisions in [Exec-Roadmap.md](Exec-Roadmap.md),
actual signatures in [Pass-Signatures.md](Pass-Signatures.md), and completion
evidence in [Current-Checklist.md](Current-Checklist.md). This is an initial
design and three-stage outline, not another decision log.

## 1. Purpose and scope

Let clients construct larger boxes by arranging smaller boxes, including nested
horizontal and vertical assemblies and arbitrary calculated placements. Complex
tables, title blocks, parallel text, diagrams and annotations can then use
application-specific calculations without expressing their internal layout as
CSS box generation and placement rules.

The client owns its layout algorithm. Core supplies geometry, child execution,
validation, immutable results and fitting integration. Paragraph preparation,
shaping, line breaking and drawing stay with their existing owners. A custom
table still needs a column/span algorithm; the API makes that algorithm possible
without implementing it in CSS core.

The first profile is horizontal LTR, translation-only composition of complete
boxes. Start with fixed dimensions, explicit gaps and alignment. Elastic glue,
stretch/shrink optimization, arbitrary transforms, a TeX language interpreter,
general CSS layout modes and automatic fragmentation are separate work. The
construction model is TeX-inspired; it does not promise TeX primitive semantics.

## 2. Existing foundations and missing capability

| Existing surface | Reusable responsibility | Additional work needed |
| --- | --- | --- |
| [RenderNode and normalization](Tree-Type.md) | Typed CSS input, source identity and normalized paragraph ownership | A direct construction path without fabricated HTML nodes or CSS display values |
| [Geometry](../layout/geometry.go) and [functional constraints](Functional.md) | Parent-relative coordinates, separate structure/results, immutable publication | Checked composition of independently produced fragments |
| [Inline and intrinsic services](../layout/interfaces.go) | External paragraph execution and measurement | Scoped child-result retention during custom layout trials |
| [Structural fitting](../layout/fit.go) | Exact progress, alternatives and copied continuation state | Indivisible custom operations, then explicitly supported composition cuts |
| [Whole-table fitting](../layout/fit_table.go) | Freeze complete interior output and replay without callbacks | A generic composition contract; no reuse of table roles for arbitrary boxes |
| [pagelayout/extension](../../pagelayout/extension/README.md) | Prepared content, child extraction, measurement, layout and exact remainders | Composition/attachment and a user-facing formatter bridge |
| [docrender/print](../../docrender/print/README.md) | Retained drawing, inspection, rewriting and output | Consume composition results through adapters; no layout calculations here |

Hand-building current `LayoutNode` values still invokes the supported CSS
algorithms. Accepting a caller-populated `LayoutGeometryTable` alone would leave
used values, source associations, paragraph output and fitting replay unchecked.
The new path therefore needs validated fragment construction and imports, not
just writable rectangles.

## 3. Two levels: finished fragments and responsive recipes

A **fragment** is complete laid-out material with fixed geometry. A
**recipe/formatter** produces a fragment for supplied constraints. Placing a
fragment translates it; it does not reflow its text. Running a recipe again at
another width may produce a different fragment while preserving earlier output.

Illustrative client operations, not current APIs:

```text
title = paragraph(preparedTitle, width=312)
left  = paragraph(preparedLeft,  width=120)
right = paragraph(preparedRight, width=180)

row    = hbox(left, gap(12), right, align=top)
result = vbox(title, gap(8), row, align=left)
```

The paragraph operations use existing preparation/layout services. Horizontal
and vertical packing assemble the returned fragments. A formatter can instead
calculate every `(fragment, x, y)` placement itself. Generated wrapper boxes and
spacers need identities but need not have an originating DOM element.

Standalone construction and CSS embedding use the same checked composition
operation. The CSS bridge adds an outer participation contract; it does not
reinterpret the assembly as an ordinary block-child sequence.

## 4. Proposed composition API

Keep the first native contracts in `layout`, close to the existing geometry,
fitting and validation machinery. The following is a semantic sketch, not a
complete compilable API:

```go
type Fragment struct { /* opaque immutable geometry and retained references */ }

type OptionalBaseline struct {
    Present bool
    Y       float32 // offset from the fragment's top allocation edge
}

type Placement struct {
    Fragment Fragment
    X, Y     float32 // child's allocation origin in parent-local coordinates
}

type CompositionSpec struct {
    Width, Height float32
    Baseline      OptionalBaseline
    Children      []Placement
}

func Compose(spec CompositionSpec) (Fragment, error)
```

`Compose` copies and validates the specification and returns a complete immutable
value. Its own allocation is `(0, 0, Width, Height)`. Plain composites have no
implicit CSS padding, borders or margins; clients express insets as placements.
Imported CSS fragments retain their existing content/border geometry.

Proposed convenience operations `HBox` and `VBox` compute a `CompositionSpec`
and delegate to the same constructor. Initially they pack natural fixed sizes
with explicit nonnegative gaps; horizontal packing supports top/baseline
alignment and vertical packing supports explicit horizontal alignment. Arbitrary
placements provide overlap when needed, without a second packing engine.
Baseline alignment requires supplied baseline metrics; it must not guess from
height. Initially a supplied baseline is finite and inside the allocation.

Fragment inspection should return copied metrics and placements:

- Declared allocation width/height and optional baseline.
- Aggregate structural allocation bounds and content-layout bounds, including
  translated descendants. These are not exact glyph-ink bounds.
- Qualified occurrence and source associations, with explicit generated cases.
- Ordered child occurrences. Position does not determine logical source order.

Core computes aggregate bounds from retained children; the caller cannot hide
overflow by declaring a small outer allocation. Retain the individual facts and
owner-specific text-overflow permissions as well as aggregate inspection bounds.
Overlap is allowed and does not imply clipping or content deletion. Initial paint
traversal follows declared child order; custom stacking and transforms are later
contracts. Rendering must not sort children by their X/Y coordinates.

### Leaf creation and importing native results

The host bridge creates drawable leaf fragments from complete native layout
results and retained payload associations. Core validates and snapshots geometry
and qualified identities; the adapter retains the corresponding paragraph/image
material. Payload-free spacers can use checked numeric construction. Arbitrary
client-supplied IDs alone must not manufacture a drawable fragment.

An import must identify the source/build scope, original local identities,
allocation/content coordinates and retained descendants. It converts them into
one composition occurrence namespace. Independent builds can reuse numeric
`BoxID`s; their geometry maps must never be merged directly by integer key.
The exact import constructor is an implementation-stage design item.

Imports must preserve the native result's root offsets and spacing advances.
Packing uses the imported allocation and does not apply its source margins a
second time. Freeze the mapping from native frame/content/advance coordinates
to fragment-local coordinates before implementing the import constructor.

Native glyph arrays, colors, DOM pointers and preparation sessions do not enter
the core fragment. The content adapter joins the frozen core result with its
typed/opaque retained output before publishing a renderable composition.
Retain custom border/rule geometry in that adapter so painting does not repeat
the client's table calculations.

## 5. Proposed formatter hooks

Responsive composition needs child measurement and layout, with explicit trial
ownership. A possible contract separates required composition from optional
intrinsic sizing:

```go
type ContainerFormatter interface {
    Compose(ComposeRequest) (CompositionSpec, error)
}

type IntrinsicFormatter interface {
    Intrinsic(MeasureRequest) (IntrinsicWidths, error)
}

type ChildMeasurements interface {
    Intrinsic(ItemRef) (IntrinsicWidths, error)
}

type ChildLayouts interface {
    ChildMeasurements
    Layout(ItemRef, ChildRequest) (Fragment, error)
}

type ComposeRequest struct {
    Items        []ItemRef // ordered, qualified read-only handles
    ContentWidth float32   // definite custom-container allocation width
    Children     ChildLayouts
}

type MeasureRequest struct {
    Items    []ItemRef
    Children ChildMeasurements
}

type ChildRequest struct {
    ContainingWidth float32
}
```

The full requests also need the relevant source/unit context and execution
control; the sketch omits those details. `ItemRef` is opaque and qualified by its
source scope and execution invocation. It does not expose mutable layout nodes.

The intended invocation is:

1. The host chooses a formatter through explicit per-run configuration and an
   immutable descriptor on the custom container. No global mutable registry.
2. Core resolves outer constraints and supplies the intended logical children.
3. The formatter measures children, chooses their receiving widths, obtains
   complete candidate fragments and computes placements and natural height.
4. The engine validates the selected child coverage and the composition.
5. Core and the content adapter publish the frozen geometry and matching retained
   material together. Failed or unselected candidates do not replace old output.

For CSS embedding, the returned width must agree with the resolved custom
content allocation. Child overflow remains visible rather than enlarging or
silently overriding that allocation. Standalone `Compose` accepts its explicitly
supplied dimensions without CSS width resolution.

An initial formatter can require a definite width. A responsive formatter used
in an auto-width intrinsic context must also implement `IntrinsicFormatter`.
Missing measurement is unsupported, not an invented zero or unbounded size.
For a fixed assembled box, both intrinsic allocation-width endpoints are its
fixed width. All answers retain the existing finite min/max-width requirements.
Measurement services do not expose final layout or publish fragments.

### Execution and lifetime

Child layout runs through the scoped service, not by recursively reopening an
already-borrowed public preparation session. Requests can explore alternatives;
the returned composition selects among them. This requires new adapter retention
support: current final inline callbacks are not implicitly speculative callbacks.

Required children must each be represented exactly once in a successful complete
custom-container result, including empty children. Imported scopes and descendants
must not be consumed twice. Standalone construction defines its own child list;
it does not by itself consume or advance an existing parent content value.

Services expire at the end of their invocation and cannot be retained or used
concurrently without an explicit host contract. Frozen results retain no service
or callback. Repeated trials share execution limits and cancellation accounting
where the caller supplies them. The engine checks service boundaries; arbitrary
client Go code must cooperate with cancellation and cannot be forcibly bounded.
Reject recursive self-layout/dependency cycles and account for nested work.

Errors preserve causes and source/occurrence locations. Unsupported capability,
invalid output, service failure, cancellation/work limits and exhaustive non-fit
remain distinct. A callback failure must not silently fall back to ordinary CSS
layout or publish a provisional best result.

## 6. CSS boundary and sizing policy

| Input kind | Sizing and placement contract |
| --- | --- |
| Manual composite | Client supplies dimensions and placements; no CSS anonymous boxes, margin collapse or table fixup |
| Prepared paragraph leaf | Supplied width is its line measure; the extracted owner's box edges/width are excluded |
| Imported CSS subtree | Supplied width is containing space; authored dimensions, edges and internal CSS behavior still apply |
| Custom container in CSS flow | CSS owns its outer width/edges/margins and placement; formatter owns its interior |

Do not add an implicit "ignore CSS" flag to existing layout operations. A caller
wanting manual sizing obtains suitable content leaves and constructs new boxes.
Composing prepared material does not reparent the DOM, rerun the cascade or
change source font selection.

The source adapter must preserve custom-container identity and child boundaries
before ordinary normalization can split or regroup them. Recognition of a CSS
display value alone does not provide this admission path. The eventual bridge
may use a typed custom node/formatting-context descriptor; it must not disguise
the container as `BoxTable`, an image leaf or an ordinary block.

Initially the embedded custom container establishes a containment boundary.
Its internal margins cannot collapse into outer flow. Outer CSS edges are applied
once around its content allocation. Inline embedding, special baseline fallback,
positioned ancestry and generalized source syntax require separate admission
decisions; static block embedding is the first target.

## 7. Geometry, ownership and fitting invariants

Use CSS pixels at the public core boundary and the current float32 geometry
representation. Accumulate in float64 where required, reuse directed publication
and finite checks, and compare fit in the published domain. Custom composition
must not introduce tolerance-based acceptance or duplicate DOM/typography unit
types. Conversion to print coordinates remains an adapter responsibility.

Input descriptors and child fragments are immutable; output owns copied
placements and metadata. No formatter can modify source nodes, used values or
an earlier result. An invalid zero fragment is distinct from a valid empty box;
empty material can still have identity, decoration and consumption obligations.

Reusable material and a placed occurrence are distinct. Initially reject repeated
source coverage within one composition, while permitting reuse in alternative
trials. Deliberate duplication needs fresh occurrence identities plus explicit
source/event semantics before admission. Repositioning content never changes its
original source association or infers reading order from coordinates.
Coverage checks use qualified content occurrences and consumed ranges; sharing
a source `NodeID` alone is not evidence of duplicate consumption.

Complete layout can retain finite overflow. Finite fitting separately checks
structural and atomic bounds and preserves only existing owner-specific text
exceptions. An outer fit exception does not authorize overflowing descendants.
Clipping is not a substitute for fitting.

Initially every composite is indivisible: fitting can cut before or after it.
An oversized composite consumes nothing. Even a zero-height accepted composite
makes logical progress. Freeze accepted geometry and child output for replay;
accepted callbacks must not run again on resumption. An unconsumed responsive
recipe may be rerun at a changed width. A fixed assembled box stays fixed unless
the caller explicitly requests a new recipe result.

Future fragmentation must expose legal cuts and exact continuation state.
Vertical child boundaries are the first candidate; coordinated splitting of
parallel columns requires several child continuations and an explicit selection
policy. Never reconstruct a remainder from a bounding rectangle or clip a
completed composite to manufacture a valid fragment.

## 8. Module and package boundaries

| Owner | Responsibility |
| --- | --- |
| `css-box-layout/layout` | Neutral fragment geometry, qualified occurrences, checked assembly, packing helpers, native child-service and formatter contracts, structural fitting/replay |
| `w3c-dom` | CSS syntax/cascade and checked source values for the optional CSS bridge; no manual packing or custom algorithm |
| `pagelayout/content` | Prepared source handles, native-result imports, source coverage/events, retained paragraph/paint associations and exact consumption |
| `pagelayout/extension` | Convenient content/composition facade and eventual script binding, implemented through checked native services |
| Root `pagelayout` | Receiver/page choices, placement acceptance, activation, scoring and progression of document state |
| Typography/preparation adapters | Paragraph measurement/layout, baseline evidence and immutable glyph/image resources; no table or page arrangement policy |
| Painting and `docrender` adapters | Traverse selected retained occurrences and emit completed drawing, including custom rule geometry |
| Client algorithm | Choose widths, gaps, alignment, nesting and positions; implement application-specific table/span calculations |

Dependencies point from the extension/content adapters toward core. Core must
not import `pagelayout` content types, typography, a script runtime or `docrender`.
Keep the initial native contracts in `layout`; a child package imported back by
the engine would otherwise risk a cycle. Extract a lower-level contract package
only if demonstrated dependencies justify it, without copying geometry types.

One execution path should validate both direct compositions and formatter
results. Keep `docrender/print` downstream: rewriting completed drawing cannot
change the widths used to break paragraphs or the consumption used by pagination.

## 9. Three implementation stages

All stages below are proposed and unstarted. Their acceptance examples should
drive the final signatures before a detailed execution roadmap is frozen.

### Stage 1 — Explicit immutable composition

Implement checked fragment creation/import, arbitrary child translations and
horizontal/vertical packing of complete fixed boxes. Include optional baseline
metrics, generated wrappers/spacers, copied inspection and qualified occurrence
identity. Supply a bounded adapter proof joining composition geometry to retained
child output; no responsive callbacks or automatic CSS embedding yet.

Acceptance criteria:

- A nested title/row/column assembly has independently calculated coordinates,
  dimensions and baseline alignment; fixed gaps introduce no margin collapse.
- Negative positions, overlap and oversized children retain honest bounds;
  nonfinite coordinates and negative dimensions fail atomically.
- Independent source trees with colliding local IDs import without collisions;
  duplicate source consumption is rejected and empty children are retained.
- Changing a returned inspection slice cannot change a fragment; later assembly
  failure cannot change an earlier result.
- An owning adapter renders assembled paragraph/image output using retained
  resources and translations, without reshaping, restyling or reopening sources.

### Stage 2 — Responsive formatters and indivisible flow integration

Implement scoped child execution, immutable formatter selection and checked
callback results. Start at definite width, then admit auto-width contexts only
with the explicit intrinsic contract. Add the source-admission bridge, static
block embedding, and one indivisible fitting operation with frozen replay.

Acceptance criteria:

- A client formatter measures and lays out unequal text columns at two widths;
  wrapping changes while earlier geometry and paragraph output remain unchanged.
- Each selected child result matches its actual request. Failed/unselected
  trials neither publish output nor consume source material.
- CSS subtrees honor authored widths; extracted paragraph leaves use their
  supplied line measure. Outer wrapper edges occur exactly once.
- Wrong-scope/stale handles, omissions, duplication, recursive cycles and missing
  intrinsic capability fail explicitly before result publication.
- Finite-fit retries consume either the whole composite or nothing. Changed
  widths rerun only unconsumed recipes; resuming/replaying accepted material makes
  no formatter or paragraph callback.
- Failure, cancellation/work limits, zero-height progress, source mapping and
  ordinary block/table/list controls retain their existing contracts.

### Stage 3 — Explicit fragmentation and continuation

Add a declared fragmentation capability without changing indivisible formatters.
Begin with supported cuts between vertical children. Design the remainder,
progress and selection contract before adding coordinated parallel-column
splitting, repeated headers or breakable custom tables.

Acceptance criteria:

- Legal cuts are explicit; enumeration distinguishes exhaustion, voluntary stop,
  failure and work limits. No partial best is published on interruption.
- Prefix and remainder preserve exact child checkpoints, pending edges and
  source/event coverage, with no omission or duplication across boundaries.
- Continued material can enter a differently sized receiver; already accepted
  interiors remain frozen and only unconsumed material is recalculated.
- Independent trials and extracted scopes remain reusable and qualified; expired
  execution resources cannot resume work, while frozen output stays inspectable.
- Unsupported interior cuts fail explicitly. A complete-layout result cannot be
  turned into a valid partial result by clipping.

For implementation stages, use deterministic core services and numeric oracles,
plus owning-module integration/proof evidence. Run the core test/race/build/vet
release checks and relevant adapter checks. A core-only test suite does not
certify source retention, rendering or consumer pagination integration.

## 10. Questions to settle before implementation

- Exact fragment-import contract and allocation of occurrence identities,
  including how adapter payload associations accompany imports and freezing.
- Whether the CSS bridge needs a new node kind, a formatting-context descriptor,
  or both; admission must precede ordinary normalization either way.
- The minimal baseline vocabulary and which native results can supply it without
  new shaping or line-metric queries during painting.
- Intrinsic sizing under unknown dimensions, and the precise per-call context
  needed by supported imported CSS subtrees.
- The stage-3 continuation representation and permitted cuts, especially where
  several children advance together or owning events are present.

Transforms, elastic glue, deliberate source duplication, arbitrary stacking,
broader inline/positioned embedding and full table fragmentation remain separate
extensions. None is implied by permission to construct and translate boxes.

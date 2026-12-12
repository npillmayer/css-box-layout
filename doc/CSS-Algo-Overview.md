# Core Algorithm Contract (CSS Box + Flow Layout)

BOX-EXT-00–03 (2026-12-11) freeze the
[initial composition contract](#initial-extension-contract) and independent
fixture expectations and implement immutable `layout.Box`, checked `Compose`,
copied inspection, ordinary spacers, fixed `HBox`/`VBox` packing and neutral
native retention/traversal. The pagelayout adapters expose shared Box results and
retained painting. BOX-EXT-04 (2026-12-12) adds supplied-string preparation in
pagelayout using existing neutral core APIs. Supported CSS entry points are
unchanged. BOX-EXT-05 adds neutral capability/executor contracts and cooperative
work budgets, with scoped execution in the facade. BOX-EXT-06 adds indivisible
custom blocks and a bounded content/flow bridge. BOX-EXT-07 adds declared shallow
vertical fragmentation; BOX-EXT-08 adds explicitly declared repeated-header tables.

BOX-TABLE-00–05 (2026-12-10) freeze the
[initial table target contract](#initial-table-contract),
[typed input](Pass-Signatures.md#table-contract-signatures) and
[acceptance fixtures](../layout/testdata/tables/README.md), and implement table
construction, provenance, enumeration, intrinsic measurement, preliminary
used values, column/receiver finalization, whole-tree table geometry and
indivisible structural fitting.
`FlowLayout` supports the initial profile, including finite overflowing results.
Finite fitting consumes a complete table or leaves it unconsumed. Fixed table
layout remains unsupported. BOX-TABLE-06 validates the bounded continuous-flow
GFM consumer in w3c-dom/tytui; consumer pagination remains future work.

BOX-LIST-00 through BOX-LIST-05 are complete (2026-12-07): markerless items retain
ordinary geometry, intrinsics and fitting. Outside Disc/Circle/Square markers
have generated identity, external metrics, first-line/fallback placement and
separate geometry. Inside markers have generated leaves, paragraph placements
and intrinsic contributions. Both positions support flow/fixed layout, atomic
interiors and structural fitting with exact marker consumption across resumes
and scopes. The [list contract](#unordered-list-contract),
[typed API](Pass-Signatures.md#list-contract-signatures),
[roadmap](Exec-Roadmap.md#unordered-list-plan) and
[checklist](Current-Checklist.md#unordered-list-checklist) record the bounded
implementation and release evidence. [Executable public examples](../layout/list_example_test.go)
use deterministic metrics; HTML/CSS adaptation, shaping and painting remain external.

Finite-height structural fitting is available through `NewStructuralFitter`
and `Enumerate`, separately from whole-tree `FlowLayout`. The static profile
includes resolved block widths/edges, signed within-frame margin collapse,
inline-blocks and fixed-size replaced leaves. Used values are resolved afresh at
each receiving width; positioned material and cuts inside atomics are unsupported.
A neutral paragraph service
enumerates shorter legal prefixes with matching cloneable output/checkpoints;
core freezes each choice, traverses structure, and retains exact open ancestors,
next-child/group position and pending opening/closing facts. Results and
continuations retain neither input nodes nor services. Boundary/progress identity
is fitter-local, with BOX-SHIP-01-compatible structural ordinals. Only exhaustive
enumeration certifies all choices; service/caller stops, cancellation, work limits
and failures never imply non-fit. See
[the fitting API](../layout/README.md#fit-a-structural-fragment-and-resume).
Selected paragraphs are replayed through the existing flow-layout rules on a
private pruned fragment tree. Source styles stay unchanged; used top edges are
omitted only on continuation containers, bottom edges only on nonlast containers.
Wholly contained children retain all edges. Closing edges must fit with the last
content; no edge-only remainder is created. Root margins belong to the receiving
rectangle, with no collapse across frame boundaries. Extent includes box, marker and
allocated paragraph bounds and root margin advances; unpermitted overflowing
physical bounds produce non-fit, while invalid/nonfinite geometry produces an error.

PRE-3 adds explicit, default-false `LayoutNode.AllowTextOverflow`, qualified by
its exact normalized non-replaced block owner. Build does not infer it from CSS;
nested owners and anonymous block owners require their own permission. Paragraph
requests carry it; callbacks separate allocated `Extent` from optional signed
`TextBounds` (nil means allocation). Text bounds are finite layout bounds, not
ink, and must stay within the allocated height. Allocation, structural boxes,
atomics and markers remain strict. Only permitted text can cross horizontal edges.
Intrinsic widths are unchanged. Core copies bounds before callbacks resume and
retains them through paragraph/atomic output, selected replay and continuations.
`FitAlternative.AllocationBounds()` and `ContentBounds()` publish separate copied,
receiver-relative rectangles with outward rounding. Content unions physical
material and actual text; allowed text never grows `Extent()` or surrounding boxes.
The [API contract](../layout/README.md#scoped-horizontal-text-overflow-pre-3) and
[regressions](../layout/text_overflow_test.go) pin the policy. Document projection,
composition forwarding and admission remain consumer work (PRE-4/5).

`FitRequest.Complete` completes the exact available block or paragraph scope
without a height cut. Width remains containing space; source widths and margins
resolve normally. Height and finite fitting options must be zero. Traversal
publishes only complete alternatives and retains finite overflowing geometry,
including negative positions. Numerical validation and work limits still apply;
completion does not establish receiver fit. Paragraph requests use an explicit
`Complete` flag, also for atomic interiors, and require a complete suffix choice.
Partial paragraph choices are ignored in this mode. Missing completion is a
protocol error; no large numeric ceiling stands for unbounded layout.

`FitContinuation.BlockChild` projects an available immediate normal-flow block
into a child-only immutable program, preserving its exact paragraph checkpoint,
open descendants, pending edges, accepted atomics and inherited source-font
context. The end is the child's own exit, excluding adjoining ancestor exits.
Untouched children start at their beginning; consumed children/nonchildren are
invalid. `NewStructuralFitterFrom`
explicitly binds that retained program to services without reconstructing a
checkpoint or executing layout. Parent and child inputs remain reusable. This
supplies no operation for joining child results back into the parent.

`NewParagraphContinuation` snapshots the whole group of a normalized single-group
normal-flow owner; `FitContinuation.ParagraphChild` projects an available immediate
group from an exact block checkpoint. Both bind through `NewStructuralFitterFrom`.
The group is the scope root. Original group/owner identity, source typography,
exact carry and locked atomic interiors survive. Receiving width is the line
measure; a private undecorated owner supplies used-value/flow replay and is removed
from published geometry, used values and containers. Paragraph and selected atomic
root coordinates use the receiver origin. Group cuts and completion stop at the
group end; the private envelope supplies no public boundary or source box.

`StructuralFitter.MeasureIntrinsic` measures that same exact scope without
geometry or consumption. It projects available structure, keeps side/closing
edges and removes consumed opening edges, children and atomic interiors. The
existing intrinsic pass resolves source width contributions; the active group
receives cloned checkpoint evidence and consumed-atomic IDs. Paragraph suffix
measurement belongs to the backend. Requests supply a definite containing width,
with no line measure or work-budget field. Unresolved percentage dependencies
remain errors; cancellation and errors return zero widths. Per-call scratch and
borrowed callbacks never enter retained continuations or results.

An explicit `FitRequest.DeferVerticalBounds` supports intermediate same-receiver
composition of independent roots. It defers negative-Y and height-bound rejection
so external sibling margins may collapse before final acceptance. Finite geometry,
horizontal bounds and paragraph height ceilings remain checked. The caller must
compose and validate final physical bounds/allocated extent; this option alone
does not certify a fitting arrangement. Default requests retain full checks.

Atomic interiors are completed before the outer paragraph callback. Fixed, em
and definite-percentage widths need no intrinsic service; auto widths use the
existing intrinsic pass. ParagraphAtomic inputs are in source order and include
locked consumed occurrences. Each alternative places exactly a prefix of the
remaining occurrences (physical placement order may differ). Continuations keep
consumed interiors unchanged; only suffix occurrences can be re-realized.
AtomicFragment inspection returns copied geometry, used values and cloneable
interior paragraph output. Selected output retains no execution services.
Paragraph shaping, source paint and page/register policy remain external.

Normalization provenance is available through `BuildLayoutTreesWithProvenance`.
It is an out-of-band result of the same builder, not layout material. Source
before/after endpoints, retained occurrences and per-root structural ordinals
preserve split/hoist and anonymous-group correspondence. Omitted/empty/suppressed
endpoints are explicit and do not imply a nearby position or consumer affinity.
Accessors return detached copies; identity is build-local. See
[boundary inspection](../layout/README.md#inspect-normalized-source-boundaries).

Implementation update: tasks 2A/3A and bounded auto-width tasks 2B/3B are
implemented. Core measures nested intrinsic bounds, selects auto content widths,
resolves descendants privately, then performs final layout. Fixed pixel widths
including zero remain supported; atomic em widths and percentages with definite
bases are supported too.
Percentage dependencies on unknown auto widths fail explicitly; definite bases
remain supported. Horizontal block auto margins are now resolved in the core
(2026-11-15), including after late containing-width selection. See [current API](Pass-Signatures.md#intrinsic-measurement).
Diagrams illustrate the fixed-width final-layout phase, not intrinsic measurement.
PREP-03 (2026-11-23) exposes `MeasureIntrinsic` for standalone border-box bounds
using the existing recursive pass. It adds no used sizing, final heights, geometry,
font dependencies or persistent cache; input and failure contracts remain unchanged.
Bounded tytui/typography integration is verified through pipeline stage 5
(2026-11-15): normalized input, intrinsic/final callbacks, nested geometry,
transactional result lifetime and retained real-font proofs. See
[the integration evidence](Document-Layout-Integration.md#7-bounded-integration-evidence).
Full CSS baseline behavior, speculative trials and broader core work remain open.


This document is the single, authoritative contract for the core CSS layout pipeline in this repo. It consolidates the spec surface previously spread across `doc/Algo-Spine.md` and `doc/Functional.md`.

Implementation status and open work: `doc/Exec-Roadmap.md` and
`doc/Current-Checklist.md`. Requirements here are not claims of completed code.

---

## 1) Scope and assumptions

Inputs and environment:
- A DOM annotated with computed styles (CSSDOM) already exists.
- A line-breaking module exists but is treated as a black box.
- Outer flow is LTR only; outer RTL and vertical writing modes are deferred.
  Delegated paragraphs may contain bidi text, as verified by tytui proofs.
- Text positions are `uint64` byte offsets; empty ranges are dropped.
- Coordinates are relative to the parent content box; root origin is (0,0).
- Adjacent text-node merging and core selection/caret mapping are deferred.
  Tytui retains decoded DOM byte provenance outside the core.

<a id="unordered-list-contract"></a>
### Accepted unordered-list contract — bounded profile implemented

BOX-LIST-00 defines the full bounded target below. BOX-LIST-01 implements its
input validation/snapshots and None path. BOX-LIST-02 implements outside-marker
identity, measurement, first-line/fallback geometry and whole-tree validation.
BOX-LIST-03 implements inside normalization, paragraph metrics/placements and
intrinsic contributions. BOX-LIST-04 implements fitting consumption and scopes;
BOX-LIST-05 audits entry-point consistency, identity, lifetime and concurrency,
and supplies executable external-package examples.

This is the bounded core policy, not full CSS Lists support or browser pixel
parity. Only static, non-replaced block-flow list items are accepted. Marker
types are none/disc/circle/square; positions are outside/inside; outer flow is
LTR. Source HTML defaults, indentation, inheritance and parsing are external.
Markers are generated from each item's explicit resolved style, never its tag
name or ancestor's marker choice. None preserves the principal block and edges.
Images, counters, strings, RTL and positioned list items are unsupported.

**Input, normalization and identity.** `Display.ListItem` is orthogonal to the
normal outer/inner pair. Item style is required, including explicit none; a
missing pointer or invalid enum is an error. Non-items carry no item style.
The principal box remains `BoxBlock`, without an implicit BFC. Copy item style
before normalization. Anonymous boxes have neither item style nor item markers.
Suppressed subtrees allocate no markers and retain existing suppression rules.

Each visible item owns exactly one marker ID allocated in the same build-local
BoxID namespace. None owns none. Outside occurrences are metadata on the
principal box; inside occurrences additionally have a `BoxMarker` leaf at the
beginning of input flow, before mixed-child normalization. That leaf uses the
same marker ID, not a second occurrence. It has no source text, children or
ordinary box style; it is neither an atomic interior nor a replaced element.
The descriptor's source identity names the item; the generated leaf's NodeID is
not a source occurrence. ID validation recognizes the metadata/leaf pair once.
Provenance excludes generated marker leaves from source occurrences and public
structural boundaries/cuts. Their enclosing groups remain real boundaries.
An explicit inside leaf is significant even at zero dimensions; it cannot be
removed as collapsible source whitespace. An inside marker before a block child
therefore occupies its own anonymous paragraph.

**Metric boundary.** A pure external service supplies width W, height H,
baseline-from-top B, and following gap G in CSS pixels. All are finite;
W,H,G >= 0 and 0 <= B <= H; sums must remain finite. These are layout metrics,
not an ink-bounds promise. Measuring a visible marker requires a finite positive effective
source font size; core invents none. Service requests identify the item and
marker, not a font object. Metric results are width-independent within the
source style/context. Cache copied metrics only within an invocation, at most
once per marker there. Intrinsic-only calls measure inside markers when needed,
never outside markers. Definite widths can bypass intrinsic callbacks normally.
None invokes no marker service. Nil and typed-nil marker services both report
ErrMarkerServiceRequired when measurement is needed. Services and render payloads never enter retained
trees/results/checkpoints; accepted atomic geometry remains frozen across resumes.

**Outside target selection.** Choose the target structurally before callbacks:
starting at the item, follow its first normalized child through ordinary block
or anonymous-block containers until reaching an anonymous inline group. Stop
at a nested item, independent BFC, atomic/replaced boundary or absent eligible
child; use the item-content-start fallback instead. Do not search later siblings
or skip an empty first paragraph in response to a backend result. The supplied
item root's containment does not itself block this descent. This policy makes
ownership independent of width, fit trials and line existence. Nested items have
separate targets; two enclosing outside markers cannot share one target.

Give the target paragraph an active first-line minimum A=B, D=H-B before layout.
For the numeric fake paragraph service, natural ascent a/descent d become
max(a,A)/max(d,D). Real services may reserve more, never less. Return the first
line's top, baseline and bottom relative to the paragraph owner's content origin;
0 <= top <= baseline <= bottom <= paragraph extent H. An active request requires
an anchor, sufficient ascent/descent, and `AllowsMarginCollapse=false`, even when
every metric is zero. Empty target paragraphs emit a fallback line with at least
the requested dimensions, rather than returning an absent anchor. This is a
narrow geometry summary; full line records, shaping and font metrics stay external.

Express outside marker geometry relative to the item's content origin. With L
equal to its used left border plus padding, and target group baseline Y already
translated through final child content origins (including collapsed margins):

```text
x = -(L + G + W)
y = Y - B
rect = (x, y, W, H)
```

The gap is measured from the item's left border edge. Width/intrinsic content
contributions remain unchanged. Use final collapsed offsets for translation;
do not disable ordinary parent/child margin collapse just because a marker exists.
When structural descent stops, the fallback baseline is B at the item's content
start, so y=0; natural content height becomes max(natural height,H). It creates no
new paragraph inside the barrier and does not change descendant line metrics.
A positive fallback minimum prevents through-collapse; a zero minimum by itself
does not. An empty item with its normal empty group instead uses the active-line
path and cannot certify through-collapse, including zero-sized marker metrics.

**Inside line policy.** Supply the marker leaf and metrics as a generated inline
item with indivisible advance W+G. It has a soft break opportunity after it; it
cannot split internally and cannot create an empty line before itself. The gap
is retained even if the line ends there; it is not source whitespace. If the
advance exceeds an empty line's measure, it overflows that line. Following text
can start on a subsequent line; marker-only first lines are legal. Align B to
the line baseline and include marker ascent/descent in line height. It is not
an exclusion/indent applied to subsequent lines. Exactly one placement is required
in whole-group layout, including zero-sized occurrences. Empty inside items still
have a line; `AllowsMarginCollapse` must be false.
Inside placements must fit the declared nonnegative paragraph extent, including
the following gap and marker height. That extent may exceed the line measure;
it must remain finite. Comparisons use the public float32 coordinate domain.

Use the same break/advance rules for intrinsics. With one marker and breakable
words of widths 24 and 24, a word-space of 4 and marker advance 10, min-content
is 24 and max-content is 62. Outside/none controls yield 24 and 52. After the
inside occurrence has been consumed, suffix measurement excludes its advance.

**Results and physical fit.** Marker rectangles have one authority: a separate
marker table, keyed by marker ID, with item ownership and an explicit content
coordinate parent. They are not also entries in principal `Geometry`/`UsedValues`.
Outside coordinates use the item; inside coordinates use the normalized group
owner, which can be anonymous. Resolve parent origins exactly as for boxes.
Copy marker inspection data and include markers from accepted atomic interiors.
Validate finiteness of coordinates, translated bounds and arithmetic. Failed
callbacks or protocol validation publish no partial tables.

Finite fitting checks the physical rectangles, including outside left overflow,
without changing line width or inventing indentation. `DeferVerticalBounds`
continues to defer only vertical rejection. `Complete` retains finite overflow
without certifying fit. Padding/borders stay on the principal box; drawing,
clipping and paint order remain external.

**Consumption and scopes.** An outside target marker is emitted with the choice
consuming its first target line, including an empty fallback line. An item-start
fallback is emitted with the first progressing choice for that item's content;
there is no independently selectable outside-marker-only cut. A cut before that
choice leaves it pending. Record core-owned pending/consumed IDs explicitly;
neither item container presence nor a source byte offset proves consumption.
First-line constraints are inactive once that outside marker has been consumed.

Inside placements identify exactly the newly consumed source-order prefix of
pending generated occurrences, independent of physical placement order. A
complete paragraph choice must consume every remaining inside occurrence. A
marker-only partial paragraph must advance its logical position (Step can advance
with Offset unchanged); a completed empty group can advance structurally. Frozen
checkpoint, placements and core-owned consumed IDs must agree on every resume.
Reject missing, duplicate, foreign or already-consumed placements. Replay retained
facts without callbacks; aborted alternatives consume nothing in another branch.

Block scopes retain their pending/consumed markers. Independent paragraph scopes
retain inside leaves but exclude outside markers and constraints belonging to the
removed owner/ancestor decoration. Extracting a scope never consumes its parent.
Use source-item identity for typography even after an anonymous owner or private
paragraph envelope is introduced. Descendant item markers in indivisible atomic
interiors remain part of those interiors. Changed-width resumes remeasure only
pending markers; locked accepted interiors retain their earlier geometry.

BOX-LIST-04 implements these fitting contracts. The fixtures in
`layout/testdata/lists/box-list-00.json` pin numeric policy and protocol cases;
whole-tree and fitting regressions execute the outside, markerless, inside,
block-first, fit-trace and receiver-bound oracles. Scope and protocol tests
add ownership, source-font, snapshot and failure evidence.

---

## 2) Pipeline phases (passes, inputs, outputs, responsibilities)

ASCII pipeline:

D (CSSDOM) -> E (Layout Box Tree) -> Used Values -> F (Layout Result)

### Phase 1: BuildLayoutTree (D -> E)
Inputs:
- CSSDOM render tree with computed styles.

Outputs:
- Layout box tree `E` (`LayoutNode`), structurally normalized.

Responsibilities:
- Require explicit typed `RenderNode.Display`; reject legacy display strings
  and missing/malformed element values. Text nodes carry no display property.
- Accept a non-replaced block flow, block flow-root or block table element root;
  nil or display:none yields no tree. Reject other roots instead of blockifying them. The supplied subtree
  root retains its existing containment boundary, not viewport semantics.
- Support block flow, block flow-root, inline flow and inline flow-root (atomic
  inline-block), plus explicit static block-flow list items with None or visible Outside markers.
  Item style is resolved externally, copied, and never inherited here. Visible
  markers remain unsupported. Suppress display:none subtrees. Non-replaced flow-root containers
  set `LayoutNode.EstablishesBFC`; block flow-root retains `BoxBlock` outer
  participation and normal block widths, independent of this containment flag.
- Insert anonymous boxes for mixed inline/block children, except runs made
  entirely of text that collapses away under computed `Style.WhiteSpace` and
  inline wrappers with zero edges. `BuildOptions.ReadText` supplies source ranges;
  core derives suppression without adapter permissions. Atomic boxes remain
  significant. Explicit empty blocks retain their boxes; empty processed CSS
  paragraphs produce no line height in the inline service.
- Split + hoist when inline elements contain blocks.
- Represent inline-block as atomic inline with internal block container.
- Build the [bounded table hierarchy](#initial-table-contract) directly, before
  ordinary block normalization. Table principals participate as outer blocks;
  cells own inline groups. Rows/groups are structural, not ordinary block containers.
- Enforce structural invariants B1-B4 (see below).

### Phase 2: ResolveUsedValues (E -> E + used values)
Inputs:
- Layout box tree `E` and containing block context (width, etc.).

Outputs:
- Used values table (edges + used widths), keyed by BoxID.

Responsibilities:
- Resolve lengths (px/%/em/auto) into used values.
- Make padding/border/margins available before the line-breaking decisions that use them.
- Normal and anonymous blocks solve the horizontal width constraint under the
  LTR policy: positive free space goes to one auto margin or equally to two;
  auto width keeps auto margins zero. Overflow and all-fixed constraints solve
  the right margin, which may differ from its computed value and may be negative.
  Padding and borders count before distributing space. See
  [CSS 2.2 section 10.3.3](https://www.w3.org/TR/CSS22/visudet.html#blockwidth).
- Horizontal edge arithmetic accumulates in float64 before publishing float32
  CSS values. Available auto widths (including shrink-to-fit availability) round
  inward; a representational remainder does not create an auto margin. Border
  widths use one nearest conversion of content plus padding/borders, rather
  than separately rounded additions. Intrinsic contributions round outward,
  including owner edges and signed child margins. These rules keep measured
  bounds usable as receivers without relaxing physical overflow checks.
- Private CSS arithmetic helpers centralize directed float32 narrowing and
  finite-publication checks. Direction means negative/positive infinity for
  signed inputs; nonnegative clamping belongs to the calling equation. Nonfinite
  conversion results are never saturated. Nearest-publication checks allow
  underflow to zero and do not certify bounds. Preserve expression order.
  Fixed-axis equations retain nearest publication of solved values; fit and
  inside-marker comparisons retain their published float32 coordinate domain.
  These are CSS-pixel operations, independent of DOM or typography DU.
- Inline-block/ordinary-inline auto margins and vertical auto margins remain zero.
  The root remains anchored at (0,0); block children use their resolved left margin.
- Auto inline-block widths are selected by intrinsic sizing. Descendant block
  margins depend on that width even if their own width is definite: mark them
  EdgesPending and recompute on the private final used-values table before any
  layout callback. Intrinsic contributions use undistributed computed edges;
  centering space must not inflate min/max-content widths.
Notes:
- Percent lengths are represented as 0..1 in `Length.Value` (e.g., 0.10 = 10%).

### Phase 3: FlowLayout (E -> F)
Inputs:
- Layout box tree `E` + used values table + inline layouter + intrinsic measurer.

Outputs:
- Layout result `F` (structural root reference + authoritative box geometry).

Responsibilities:
- Block layout: vertical stacking with margin collapsing for the supported
  [normal-flow profile](#margin-collapse-contract).
- Inline layout: delegate to inline layouter when inline-only.
- Use the returned overall inline extent for content height. Line/glyph results
  are retained by the integration adapter, including for anonymous owners.

### Fixed-box branch (client API implemented 2026-11-20)

BuildLayoutTrees now diverts fixed boxes before normal-flow normalization and
returns LayoutTrees{Flow, Fixed}. Fixed roots use BoxBlock with independent
formatting-context containment; their interiors are normalized independently.
Position is orthogonal to BoxKind. BuildLayoutTree rejects input that would lose
a fixed branch; ResolveUsedValues and FlowLayout reject fixed participants before
resolution or callbacks, including in manually constructed trees.

Typed input uses ComputedStyle.Position (zero/static or fixed) and optional
ComputedStyle.Fixed constraints. Nil Fixed means auto insets/height; a supplied
FixedStyle is copied. DefaultFixedStyle initializes auto values, while a non-nil
zero FixedStyle means explicit zero. Static boxes cannot carry Fixed constraints;
position/insets are not inherited. Fixed replaced roots and other positioning
schemes are rejected. Non-replaced fixed roots accept all supported display pairs;
nested fixed roots are diverted in source preorder with one shared ID allocator.
Both-auto axes are retained at build time and rejected by the bounded fixed resolver.

The shared typed `prepareFixedConstraints` kernel accepts computed style and an
explicit viewport without a tree. The internal `resolveFixedSizing` adds tree
measurement when needed. Together they resolve px/em/percentage dimensions and insets,
auto/stretch/shrink-to-fit widths, auto margins, and overconstraints under the
current LTR profile. Horizontal percentages use viewport width; vertical insets
and height use viewport height. Percentage margins/padding retain a width basis.
Each axis requires at least one non-auto inset. The zero minimum content size is
applied by re-solving with size zero if a stretched tentative size is negative.

Root width is final before any final paragraph layout. Content-based height stays
explicitly pending; withContentHeight later returns a completed value without
mutating the prior one. Prescribed/stretch height is retained despite natural
content overflow. Intrinsic measurement is reused for shrink-to-fit, never for
height or final paragraph results. Inputs and prior results stay read-only.

FixedLayout accepts the diverted roots, viewport, inline/intrinsic services and
FixedLayoutOptions (fallback FontSizePx). It validates the whole forest, including
cross-root identities, before measurement. Root sizing and descendant preparation
share an invocation-local intrinsic cache; all widths resolve before final inline
callbacks. Shared recursive helpers lay out interiors once, then complete height
and position roots without translating descendants or repeating callbacks.
Fixed-root frame validation uses the completed height; no temporary natural-height
frame is constructed. Natural extents and descendant geometry still require finite values.
The fixed root contains child margins; ordinary internal sibling collapse remains.

FixedLayoutResult carries a copied Roots slice, the Viewport, and fresh Geometry.
Root Frame/Content coordinates are viewport-local with RelativeTo zero; add the
viewport origin once externally. Descendants keep their content-coordinate
parents. Empty input succeeds for a valid viewport, including definite zero size.
Any validation, service or geometry failure returns no partial result; the client
also discards that invocation's adapter-retained paragraphs. Trees/styles remain
shared and read-only across resize, replay and independent concurrent calls.
The normal-flow and fixed branches share one build's BoxID namespace but return
independent immutable geometry. Normal-flow widths, heights, paragraph grouping,
and margin collapse must not include fixed participants.

`ResolveFixedGeometry` (BOX-01, implemented 2026-11-22) exposes the same typed
kernel and rectangle construction directly. It accepts one `ComputedStyle`,
viewport and `FixedLayoutOptions`, returning a detached `LayoutGeometry` without
tree construction or callbacks. Both axes must have a definite content size or
opposing-inset stretch. `ErrFixedContentDependency` rejects unresolved content
sizing; `ErrUnsupportedPosition` rejects both-auto static-position fallback and
non-fixed positioning. `ErrInvalidFixedGeometry` classifies invalid typed inputs,
missing effective em font context and numeric overflow. Errors return zero
geometry. Local-coordinate, zero-minimum, percentage-basis and immutability rules
match `FixedLayout`; strict positive receivers and bounds remain caller policy.
Tree validation and content-dependent measurement/layout remain in the existing
tree path. Definite vertical validation still precedes intrinsic measurement.

The implementation boundary ends at an external client calling this branch and receiving
its geometry and adapter-retained paragraph results. There are no page-layout
rules in this extension: no automatic repetition, pagination, page assignment,
page-instance identities, or page composition. The viewport is supplied by the
client; core does not infer it from the normal-flow root or a page standard.

Agreed direction and completed milestones are in
[the roadmap](Exec-Roadmap.md#fixed-layout-plan); client signatures and
coordinate/ownership contracts are in
[Pass-Signatures](Pass-Signatures.md#fixed-layout-api).

<a id="margin-collapse-contract"></a>
### Normal-flow margin collapsing

Core eligibility, immutable summaries, and collapsed placement implemented
2026-11-16, with consuming-adapter integration verified. This slice covers the existing
normal/anonymous block model with auto height and zero minimum
height. `ComputedStyle` does not yet carry height or min/max-height properties;
these assumptions describe the supported input profile, not new style support.

Rules for this slice, based on
[CSS 2.2 section 8.3.1](https://www.w3.org/TR/CSS22/box.html#collapsing-margins):

- Adjoining vertical margins of in-flow block-level boxes in the same block
  formatting context collapse; horizontal margins do not.
- Include sibling bottom/top, parent/first-child top, and last-child/auto-height
  parent bottom margins, transitively across nested boxes.
- Separating borders, padding, or non-ignorable line boxes prevent adjacency.
  Check the relevant edge: a parent's bottom border does not block top collapse.
  Sibling borders do not separate their outside bottom/top margins.
- Eligible empty blocks collapse through: no vertical border/padding or
  separating lines, no new block formatting context, and all in-flow children
  (if present) also collapse through.
- Supplied root, flow-root and inline-block margins do not collapse with their
  children or through themselves, even at zero height. Eligible sibling blocks
  inside these containers still collapse. A block flow-root's own outside margins
  can collapse with adjacent blocks and with an eligible ordinary parent.
- For an entire adjoining group, use `max(0, margins...) + min(0, margins...)`.
  Keep both extrema until the group is complete; pairwise scalar reduction loses
  information. Zero margins participate normally.

Acceptance examples (CSS pixels):

| Adjoining margins | Result |
|---|---:|
| 13, 8 | 13 |
| 13, -8 | 5 |
| -13, -8 | -13 |
| 13, -8, 10 | 5 |
| 0, 0 | 0 |

Repository boundaries:

- Apply collapsing during FlowLayout after final used-value resolution; preserve
  the input margin values. Vertical auto margins already resolve to zero.
- Treat the supplied layout root as the containment boundary and retain its
  existing (0,0) origin. Viewport/body margin propagation is outside this slice.
- Preserve anonymous wrappers and inline delegation, including empty groups.
  `FCBlock` currently labels all block containers, not just formatting-context
  roots. `LayoutNode.EstablishesBFC` records display-derived flow-root containment;
  it is not inherited by ordinary or anonymous descendants. Internal eligibility
  also preserves explicit supplied-root and inline-block boundaries.
  `InlineResult.AllowsMarginCollapse` supplies inline permission;
  false is conservative even at zero extent. True requires zero height and no
  atomic items, and certifies no separating line boxes. Neither an empty wrapper
  nor zero extent alone establishes eligibility. Positive reserved paragraph
  space remains consumed. Eligibility propagates through block children.
- Recursive layout returns an invocation-local value summary: eligibility,
  leading/trailing margin struts, and completed border dimensions. Each strut
  preserves positive/negative extrema with pure merge/value operations. Leading
  and trailing groups include adjoining empty-child chains and stop at separating
  content; internal sibling groups do not escape. A through summary exposes the
  same group at both ends, to be consumed once by future placement. Containment
  boundaries retain their own margins without absorbing descendant groups.
  UsedValues margins remain unchanged. Dimensions match completed collapsed
  geometry and feed atomic realization.
- Placement carries a pending adjoining group until the next separating child.
  Groups escaping through an open parent edge are excluded from content height;
  contained groups are counted once. Through boxes do not advance the cursor.
  Their own origins use a separate hypothetical-bottom-border leading strut,
  unless they adjoin the parent top, where their border origins coincide.
  Descendant-local coordinates and paragraph results are not translated or
  recomputed. Negative margins may overlap boxes; content height is clamped to
  zero and non-finite placement/dimensions fail without publishing a result.
- Explicit heights, min/max heights, floats, clearance, positioning, additional
  overflow/display modes, and vertical writing modes remain deferred. This
  contract does not introduce their style fields, parsing, or layout semantics.

---

## 3) Core data model (E and F)

Box kinds:
- BoxBlock
- BoxInline (structural only)
- BoxText (leaf)
- BoxAnonymousBlock
- BoxAnonymousInline (root of inline formatting context)
- BoxInlineBlock (atomic inline; contains a block formatting context internally)

LayoutNode (minimal):
- BoxID BoxID (unique box identity, including anonymous boxes and fragments)
- NodeID NodeID (source identity; split inline fragments may share it)
- Box BoxKind
- Style *ComputedStyle
- Children []*LayoutNode
- Text TextRef (BoxText only)
- No derived geometry on nodes; Frame and Content exist only in the result table.

TextRef:
- TextRef{ Source TextSourceID, Range: [Start,End) }
- Empty ranges are dropped at build time.

LayoutResult (F):
- Root *LayoutNode (shared immutable structural tree reference)
- Geometry table `LayoutGeometryTable[BoxID]` (fresh per invocation, authoritative)
- Published trees, styles, and result tables are read-only by ownership contract.
  Reuse the tree for resized constraints; build a new tree for style/structure edits.
- No core line table or opaque paragraph payload. The integration layer retains
  a typed group-BoxID -> owner-BoxID + paragraph-result table per invocation.
- Used values table is a separate pass output: `UsedValuesTable[BoxID]`.

---

## 4) Structural invariants (frozen)

B1. Block-container normalization
- Every block container (BoxBlock, BoxAnonymousBlock, BoxInlineBlock) has children in exactly one shape:
  1) Block-only: all children are block-level boxes
  2) Inline-only: exactly one child of kind BoxAnonymousInline
- Empty containers use the inline-only shape with an empty BoxAnonymousInline.
- Block-container capability is distinct from outer block-level participation:
  BoxInlineBlock is atomic inline, even though it is a block container internally.
- BoxTableCell is a paragraph owner restricted to the inline-only shape.
  BoxTable is block-level but uses its own group/row/cell hierarchy; it and its
  groups/rows are not ordinary block containers.

B2. Inline formatting contexts are explicit
- Inline formatting always starts at BoxAnonymousInline.

B3. Inline subtree purity
- No block-level flow participants appear within an inline formatting context.
- An inline-block is an atomic boundary: its internal block descendants belong
  to its own context. Validation does not descend through that boundary as part
  of the outer inline-purity check.
- Inline elements that contain blocks are split and hoisted.

B4. BoxText is leaf
- BoxText has no children.

---

## 5) Interfaces (conceptual signatures)

- BuildLayoutTree(renderRoot) -> *LayoutNode
- ResolveUsedValues(root, containingBlock) -> UsedValuesTable
- FlowLayout(root, usedValues, inlineLayouter, intrinsicMeasurer, containingBlock) -> LayoutResult

Inline layouter (black box):
- Current API: LayoutInline(InlineRequest) -> InlineResult{Extent, Atomics}, error
- Implemented task-2A boundary: LayoutInline(InlineRequest) -> InlineResult{Extent, Atomics}, error
  - Request: anonymous inline Group (Group.BoxID is the retention key), OwnerID,
    definite ContentWidth in CSS pixels, a UsedValuesView, and read-only realized
    atomic items through Atomics; see the implemented realization boundary below
    and current signatures in Pass-Signatures.md.
  - Extent is finite and nonnegative, including at zero available width. H is
    authoritative consumed height, including paragraph-owned trailing spacing;
    W may exceed available width but does not resize the owner's content width.
  - Extent excludes owner margins/padding/borders and is not glyph ink bounds.
    Empty groups may return zero or reserved nonzero height; no dummy lines.
  - Paragraph-local lines, baselines, glyphs, and precise geometry remain in the
    adapter's concrete retained result, never in an opaque core payload.
  - Adapter retention is invocation-local, with group -> owner association for
    every group. Publish it with document geometry only on successful completion.
    No new BoxID is allocated for the vlist. Repeated/speculative group calls
    require an acceptance policy before they are supported.
  - UsedValuesView returns value copies. Treat Group and input tables as read-only
    for the lifetime of shared snapshots. Adapter-owned source/style lookup is
    explicit immutable adapter state.
  - Flow validates used-value presence and finite/nonnegative widths and box
    edges (margins may be negative) before callbacks. Invalid extents and callback
    failures return an error with no LayoutResult; adapter errors are wrapped.
    The core never mutates the input tree or used values, on success or failure.
    Callbacks must honor the read-only contract; discard partial retained state.

Atomic realization (implemented 2A/3A boundary):
- Core discovers atomic boundaries through ordinary inline descendants and lays
  out each internal block container recursively before delegating its outer group.
  Ordinary inline spans stay within the current group; nested block children are
  stacked inside their atomic owner. Prefer recursive core helpers; an explicit
  work stack is an equivalent implementation choice, not required machinery.
- External AtomicSizer callbacks are replaced by read-only realized-item lookup by
  existing atomic BoxID. Group-local items have complete finite border-box sizes
  before LayoutInline starts. Missing realized geometry is an error. Current Go code
  uses request.Atomics with
  RealizedAtomicsView.Lookup(BoxID) returning RealizedAtomic{BoxID, BorderWidth,
  BorderHeight}; see Pass-Signatures.md. One view serves one group; the branch's
  node.BoxID is its lookup key. Local whatsit handles map back to that same ID.
- The adapter translates text/styles and realized atomic leaves, not layout
  scheduling. It must not flatten inner text into outer input. Inner paragraph
  calls finish before the outer call starts; this no longer requires reentrancy
  of the adapter. Input trees/tables stay immutable; realized geometry is per invocation.
- Two adapter/P contracts are implemented in tytui/typography: anchored input with identity,
  dimensions, source mapping, alignment/margin/break policy; and identity-preserving
  final-placement output. Core owns internal geometry; P chooses line placement,
  retained by the adapter and reported as AtomicPlacement{BoxID, X, Y}.
  X/Y is the border-box origin relative to request.OwnerID's content origin,
  including alignment/margin effects. Core applies it without adding margins or
  changing dimensions/descendant-local coordinates. Geometry.RelativeTo
  identifies that coordinate parent explicitly (root=0, stacked block=container,
  atomic=request.OwnerID), not necessarily the structural parent. Validate exactly
  one placement per realized item, identity membership and finite coordinates
  before applying; negative positions are allowed. P's input/position storage
  remains private. Neither realized sizes nor provisional origins are positions.
- Start with fixed CSS-pixel widths including zero; do not clamp them to remaining
  line width. Resolve descendants against atomic content width before layout.
  Border-box dimensions include padding/borders but not margins. Lay out each
  atomic box once per invocation initially. Auto/intrinsic sizing follows the measurement-first 2B/3B design below;
  speculative trials and their acceptance semantics remain later work. Inner failure
  prevents dependent outer delegation and aborts publication of pending results.
- InlineResult deliberately adds atomic placements to extent-only
  returns, not line summaries or opaque paragraph payloads. The types and RelativeTo are implemented. Checklist 2A/3A covers migration, realized geometry
  access and bounded alignment policy; 2B/3B covers bounded auto sizing. Full
  baseline alignment remains deferred.

Intrinsic measurement (implemented bounded 2B/3B design):
- MaxContentWidth and InlineIntrinsic are removed. Auto sizing uses
  MeasureInline(InlineMeasureRequest) -> IntrinsicWidths{MinContent, MaxContent}.
  Current types are in Pass-Signatures.md section 4.1.
- Core owns recursive measurement and block aggregation. A request has Group,
  OwnerID, an edges-only view, and intrinsic atomic items keyed by existing BoxID.
  Atomic bounds include padding/borders, not margins; external measurement adds
  margins once. Its result is group content bounds, excluding owner edges.
- Both bounds are finite/nonnegative and ordered. Min-content uses supported
  minimum-content breaks; max-content preserves mandatory breaks but suppresses
  optional wrapping. Nested atomics remain indivisible in outer measurement.
- No available width, provisional content width, height, placement or retained
  paragraph result crosses this boundary. Measurement does not publish geometry.
- Core selects min(max(minContent, availableContent), maxContent), where available
  content is containing-block content width minus own horizontal edges/margins,
  clamped to zero, never remaining line space. It then re-resolves descendants
  in invocation-local used values before one final accepted layout.
- Reject percentage dependencies requiring an unknown auto width initially;
  unresolved is not zero. Independently definite percentage bases remain usable.
  No speculative-layout acceptance protocol is introduced in 2B/3B.

---

<a id="initial-table-contract"></a>
## Initial table contract — BOX-TABLE-01–05 core profile complete

Construction, validation, measurement, allocation, geometry and indivisible
fitting below are implemented; see the [stage evidence](Tables-Exec-Roadmap.md).
The scope is a caption-free, static block table with one
header group containing one row and an optional nonempty body group. Every row
has the same positive cell count. Cells have one inline group and may contain
the existing inline/text nodes and explicitly sized replaced inline leaves.
Table nesting, block cell children and non-replaced inline atomics are unsupported.

Typed roles, spacing and copied box styles are supplied by the caller. Core
does not interpret HTML names/attributes, cascade CSS, or invent header fonts.
One slot per cell is implicit; rejecting source row/column spans other than one
(including rowspan zero) is an adapter precondition. Source `table-layout`,
`border-collapse`, `empty-cells` and vertical alignment must project as auto,
separate, show and top. No upstream module work is required to exercise this
contract with typed inputs.

### Construction and validation

- The table is a block-level participant with an independent interior and one
  identified grid principal; no separate caption wrapper exists in this profile.
  Header/body groups, rows and cells retain their source IDs and copied styles.
  Cells own paragraphs; rows/groups/table never receive synthetic paragraphs.
- After ordinary display-none suppression, require the visible rectangular
  structure above. A removed body group is allowed; a removed header or cell
  that breaks the profile is rejected. Suppressed descendants are not inspected.
  Discard only collapsible inter-element whitespace in structural positions;
  preserved whitespace or non-whitespace there is unsupported. Do not perform
  anonymous-table repair or split/hoist unsupported cell children out of a table.
- Table and internal-role widths are auto. Cells have zero margins; rows/groups
  have zero margin/padding/border. Table/cell padding and borders are finite
  nonnegative px/em; table margins use finite px/em, with horizontal auto
  permitted and vertical auto resolving to zero. Zero em needs no font scale;
  nonzero em requires a positive effective source font at resolution, beginning
  in BOX-TABLE-02. Construction retains unresolved em lengths. Percentages, including
  zero percentages, are outside this first profile.
- Table/internal roles have no list marker, replaced payload or fixed style.
  The table is allowed as a supplied root or under ordinary block flow, including
  list-item bodies. A table inside a positioned or inline-atomic subtree is
  unsupported. Internal roles are not independent build/layout/measurement roots.
  `AllowTextOverflow` may belong to a cell under the existing exact-owner policy;
  it does not affect table intrinsics or permit structural allocation overflow.
- Validate all visible input before measurement/layout callbacks, including
  hand-built trees. Invalid shape, missing table metadata, stray metadata,
  nonfinite/negative spacing and nonzero row/group edges are `ErrInvalidTable`.
  Nested tables, block cell content, explicit widths, percentage values and
  unsupported placement are `ErrUnsupportedTable`. Preserve source locations
  and existing error causes; do not identify categories by parsing error text.
- On table participants, raw layout strings for table-layout, border-collapse,
  border-spacing, empty-cells and vertical-align are invalid typed input. Existing
  raw-box-style rejection continues. Paint/text metadata remains external.

The table and each cell record containment boundaries for later layout: no internal margin collapse
and no collapse-through. The table's own margins retain ordinary outer-flow
placement. A first-child table stops an outside-list-marker baseline search,
using the existing item-start fallback instead of a cell's first line.

### Sizing and cell layout

BOX-TABLE-02 implements intrinsic measurement and preliminary resolution;
BOX-TABLE-03 adds private column allocation and width finalization, followed by
BOX-TABLE-04 whole-tree cell layout and structural geometry.
The same recursive pass/cache measures cell groups and sized atomic leaves;
table/group/row nodes never request paragraphs. Fonts inherit through structural
roles before each cell's own override. Ordinary definite-width ancestors retain
their existing prescribed-width shortcut, after table input validation.

Preflight resolves every table subtree's px/em edges and spacing before any
measurement callback. Nonzero em needs positive effective font context; zero em
does not. Reject nonfinite resolution and unknown-auto percentage edges, including
zero percentages in cell descendants. Invalid table lengths cannot reach an
earlier cell's or sibling's measurer. Service failures retain their cause and
return zero public bounds. Nil/typed-nil measurers fail when a cell needs measurement.

`ResolveUsedValues` publishes fresh records without running measurements.
Table/group/row/cell and non-replaced inline records retain zero storage with
`WidthPending=true`; sized replaced leaves already have definite content widths.
Padding/borders and specified margins are resolved; horizontal auto table margins
remain provisional, marked by `EdgesPending`. Resolved spacing is private value
data on the table record. Ordinary auto-block fill and margin correction do not
run on the table. Pending storage never becomes a final paragraph receiver.

Private `finalizeAutoWidths` dispatches tables before ordinary pending-edge
rejection. It copies supplied used values, reuses the recursive cell intrinsic
cache and finalizes shared tracks and individual receivers. Value-only private
allocation records retain table/group/row/cell border widths and horizontal
origins. All table-subtree pending flags are cleared on success, including
genuine zero-width cells. Inline descendants are re-resolved against the final
cell receiver; ordinary inline records keep their non-owning zero content width
and replaced leaves keep their prescribed width. Source styles and input records
never change; failures return no finalized table.

Known-width LTR outer margins use the final allocated table border width, not
recomposition from its inward content width. Auto margins distribute positive
free space; overflow preserves the left margin and solves the right margin.
The table's local origin stays zero; parent placement applies its outer
margin, while a supplied root remains anchored. Width finalization itself
does not call final paragraph services or calculate heights/geometry.

Measure all cell content min/max bounds before final layout, adding its own
horizontal edges once. Use column-wise maxima, then sum columns, outer table
edges and `columnCount+1` spacing gaps. The table's own margins are excluded from
its intrinsic bounds. Use the same recursive pass/cache as other boxes.

With `E` the table edges plus all horizontal gaps, `lo=sum(columnMin)` and
`hi=sum(columnMax)`, choose `T=max(MIN,min(A,MAX))`, where `A` subtracts specified
outer margins (auto counts as zero) from the containing width and is floored at
zero. Interpolate column min/max vectors with
`t=(T-E-lo)/(hi-lo)`, handling `hi==lo` directly. Only representational excess
at the bounds is discarded by constraining `t` to `[0,1]`; never clamp actual
intrinsic overflow. The publication rules below make the scalar sketch precise.

Resolve all final cell/descendant widths privately before final paragraph calls.
Each cell group has one accepted whole-tree layout call at its inward content
receiver; sized atomic placements follow the existing contract. Row natural
height is the maximum of cell paragraph height plus vertical edges. Allocate
that height to every cell, keep content top-aligned and preserve the original
paragraph extent. Empty groups have no invented strut. Total height includes
`rowCount+1` vertical gaps and the table's vertical edges.

BOX-TABLE-04 implements this coordination in normal flow. Cell layout reuses the
ordinary inline request/atomic realization path, including exact owner overflow
policy, paragraph validation and cell-content-relative image placements. There
are no synthetic paragraphs for tables, groups or rows. Final callbacks run only
after widths across the whole invocation are ready. Natural paragraph output
stays adapter-owned; expanding a cell to its row height never causes relayout.

<a id="table-publication"></a>
### Float32 allocation and geometry publication

`down`/`up` mean existing directed narrowing, `near` means one nearest float32
publication, and all sums below use float64. Reject nonfinite results; no epsilon
fit allowance is introduced. This rule is specific to table allocations and
does not change ordinary flow's `borderBoxWidth` calculation.

1. Publish resolved edges/spacing using existing length resolution. Column
   intrinsic bounds are `up(contentBound + cellEdges)`. For any candidate column
   vector, publish cell x positions within a row as
   `near(sum(previousWidths) + columnIndex*sx)`. Row width is the outward bound
   of these published cell frames. Table content requirement is
   `up(sx + rowWidth + sx)`. Its border requirement is
   `up(tableHorizontalEdges + contentRequirement)`. Use these enclosing values
   for table MIN/MAX so placement rounding is included in intrinsic bounds.
2. Select `T` from those bounds and `down(A)`. Interpolate as above and publish
   each track width inward; it cannot fall below its representable column
   minimum. Do not distribute leftover fractional space to individual cells.
3. Enclose the chosen published tracks with the same rule as step 1. Final table
   border allocation is `max(T, enclosingRequirement)`. If placement rounding
   makes it exceed the receiver, retain that finite overflow for strict fitting;
   never enlarge a paragraph receiver or excuse the overflow. Resolve outer
   auto margins against this final allocation, excluding root placement.
4. Every cell in a column uses exactly the shared track width as `Frame.W`.
   Its content receiver is `down(trackWidth - cellHorizontalEdges)`. These are
   two views of a definite allocation: do not reconstruct `Frame.W` from the
   narrowed receiver. The nonnegative representational remainder stays inside
   the allocation; it is not padding, a margin, new text width or a style edit.
   The same rule supplies inward content height after row allocation.
5. Natural cell heights use one nearest publication of paragraph height plus
   vertical edges. Row height must also enclose its paragraph and edges; use an
   outward allocation where nearest narrowing would exclude them. Publish row
   origins from float64 prefix sums, and enclose published rows plus both outer
   gaps before selecting the table's final vertical allocation.

Vertical allocation also checks the inward receiver after publishing its leading
edge. If an extreme edge/content ratio loses a deficit in float64 addition but
exposes it during subtraction, advance the allocation one float32 step outward
and recheck strict enclosure. Nonfinite allocation still fails; no fit tolerance
or enlarged paragraph receiver is introduced.

For example, a 20px shared track with a resolved left inset
`float32(0.3)=0.30000001192092896` receives content width
`19.69999885559082`. Recomposition by ordinary block arithmetic would produce
`19.999998092651367`; the table cell's authoritative frame remains 20. Another
cell with a 0.25px inset receives 19.75 while retaining the same frame width.
Both content receivers fit strictly inside their shared allocation. This is
allocation rounding, not a change to the computed edge values.

Geometry covers table/group/row/cell allocations. `RelativeTo` is the structural
parent: group to table, row to group, cell to row. Group bounds enclose their
published rows without an extra group gap. Columns have the same x/width in all
rows; content origins include each cell's own edges. For content origin
publication, use one nearest conversion of frame origin plus leading edges and
floor the receiver by both its local inset budget and its remaining published
far-edge budget. This can only narrow the receiver. Validate physical boxes and
retained text bounds in the same float32 coordinate domain as existing fitting.

Publish flattened row starts as `near(sum(previousHeights) + rowIndex*sy)`.
A group's table-content origin is `near(sy + firstRowStart)`; each row's local
origin is `near(rowStart - firstRowStart)`. Enclose these local row frames in the
group, and include both flattened-grid and published-group envelopes in the
table's height. Any extra enclosure is representational remainder, not another
header/body gap. After outer block placement, re-publish table content from the
final frame origin and narrow its receivers if required by the published far
edges. Child frames and natural paragraphs remain intact, retaining finite
overflow rather than certifying a fit.

Rows/groups have no layout edges; their Frame and Content coincide. Cell Frame
is its track/row allocation and Content is the inward receiver inside it. Thus
the ordinary recomposition equality is not used to shrink allocated table-cell
frames. A table's own Content excludes its supplied edges and contains the grid.
Keep natural paragraph extent in the adapter's retained result, separately from
the cell allocation. No new public geometry table is needed.

### Entry-point and fitting boundaries

BOX-TABLE-01–05 implement build/provenance/enumeration, intrinsic measurement,
pending used values, width finalization, whole-tree layout and structural fitting.
`FlowLayout` and `ComputeLayoutWithConstraints` accept the initial profile and
publish only complete results. Fixed layout never admits this profile.

Current guards validate table structure/metadata, including hand-built trees,
before generic layout callbacks or publication. Fitter construction snapshots
the complete table and validates its effective font context without invoking
services. Paragraph-scope construction checks the original owner before removing
decoration. Rebinding and child scopes share only owned immutable snapshots,
excluding subsequent source edits. Standalone internal
roles are invalid roots. `InlineGroups` remains a pure traversal of normalized
input, not a validator for arbitrary trees.

BOX-TABLE-05 represents a table as one indivisible structural operation, never an inline
atomic. Only before-table and after-table are legal fit cuts. Table roots and
immediate whole-table BlockChild scopes are supported; internal row/cell or
cell-paragraph scopes are rejected. Complete every cell through the existing
complete-paragraph protocol (`Complete=true`, zero height), choosing the stable
first complete result as for atomic interiors. Freeze cell payloads, image
placements, final used values and allocated geometry. Replay never measures or
lays out the accepted cells again. Non-fit consumes nothing;
retrying before a table at a new width recomputes all columns. Resuming after it
never repeats the table. Zero-height tables still advance structural position.
Exact remaining-scope intrinsics include the whole unconsumed grid and exclude
it after consumption. Outside list markers use the table barrier's fallback and
are consumed with the table, without requesting a cell's first line.

Complete mode retains finite overflow. Finite fitting checks allocated table
and structural frames, cell paragraph allocations, images and unpermitted text,
including surrounding margins and pending ancestor edges. Text-overflow permission
does not enlarge the cell receiver or excuse structural/image overflow.
`DeferVerticalBounds` may defer external vertical placement/margins, but cannot
admit a table whose own allocated height exceeds the receiver. Final composition
validation remains the caller's obligation. Callback failures, missing complete
cell results, provider stops, cancellation and work limits remain distinct from
exhaustive non-fit; cell measurement/completion work participates in those checks.

All passes own fresh scratch/results. Snapshot table metadata and clone fitter
payloads; retain no mutable caller nodes/services in continuations. Publish
complete table results only. Runtime tests execute the BOX-TABLE-00 construction,
resolution, intrinsic, allocation, geometry, fitting and scope cases. The
[public core example](../layout/table_example_test.go) exercises measurement,
wrapping and indivisible retries with deterministic services. Real GFM projection,
typography and retained SVG decoration are exercised by the external
[continuous-flow consumer proof](Tables-Exec-Roadmap.md#table-stage-06). That proof
adds no core semantics or dependencies and does not enable consumer pagination.

<a id="initial-extension-contract"></a>
## Initial composition and hook contracts — BOX-EXT-01–06 implemented

The canonical `layout.Box` is immutable finished geometry with neutral
retained-content associations. The facade's Content remains prepared input above
core; its current home is `pagelayout/extension`, with module location provisional. The
[signatures](Pass-Signatures.md#extension-contract-signatures) distinguish the
implemented core API, facade adaptation, scoped hooks, flow and shallow splitting
from future table repetition. The
[frozen decisions](Exec-Roadmap.md#extension-initial-decisions) specify ownership.
Ordinary CSS layout and paragraph fragmentation retain their behavior. Custom
interiors have a separate typed admission and remain indivisible unless shallow
vertical cuts are explicitly declared.
Production pagelayout packages and core must not depend on the facade. Engines
define their own hook/input contracts; application code supplies facade adapters.
`Capability` retains immutable declaration identity/name, not callbacks or lookup
state. `ContainerExecutor` accepts that identity and definite width, returning a
Box or intrinsic bounds. `FixedBoxIntrinsic` reports allocation width at both
endpoints; descendant overflow stays in the Box. The optional context work budget
charges fitting steps and intrinsic traversal checkpoints, alongside extension
calls. Existing local fitting limits still apply. Calls without this budget keep
their previous behavior; callbacks must cooperate with cancellation/work limits.
These contracts do not admit custom CSS nodes or automatically invoke extensions
from flow by itself; BOX-EXT-06 adds explicit admission and whole-entry acceptance.

- `Compose` retains declared allocation and ordered child placements; complete
  output permits signed offsets, overlap and finite overflow. Aggregate structural
  and content-layout bounds retain every allocation and descendant, including
  zero-axis spacers. They are distinct from glyph-ink bounds and from fit approval.
- Native adaptation preserves published extent, root-relative offsets, margin
  advances, signed bounds and owner-specific text permissions. Manual packing
  applies no CSS margins/edges or sibling margin collapse. A later outer CSS
  wrapper owns its own edges independently.
- HBox/VBox use fixed top/left alignment and preserved nesting. Each main-axis
  cursor addition uses float64 followed by upward float32 publication; the final
  cursor is allocation. Cross-axis allocation is the maximum child allocation.
  A positive addend lost in the wide sum still requires an outward step beyond
  the larger operand; zero does not advance. Nonfinite publication fails atomically.
  No baseline is inferred; explicitly present baselines must lie within allocation.
- Bounds use retained facts and published placements with outward publication.
  Finite fit still checks structural/atomic/vertical bounds and each text owner's
  permission. An undersized outer declaration, clipping or a shifted rounded bound
  cannot conceal overflow. No numerical tolerance is introduced.
- Cloneable adapter payloads retain frozen resources and qualified origins, not
  execution services or mutable scratch. Presentation occurrence identity is
  separate from adapter-owned logical coverage; pure geometry does not authorise
  duplicate source consumption. Only host acceptance advances Content/registers.
- Invalid values fail atomically. Valid empties, exhausted Content, exhaustive
  no-fit and interrupted/failed enumeration remain distinct. New compositions
  stay indivisible unless `WithVerticalBreaks` declares immediate-child cuts.

BOX-EXT-01 implements `Valid`, `Info`, `Children`, `Compose` and structured
`BoxError`/`ErrInvalidBox` failures. A childless `Compose` can allocate zero on
either axis; the Go zero value remains invalid. Private retention snapshots use
the existing `FitPayload` clone contract and copied per-owner geometry. Bounds
walk original facts in declaration order, accumulate translations in float64 and
publish outward; rounded child summaries are never reused as exact facts.
Internal source tokens distinguish local-ID scopes; a composition root and full
placement path distinguish occurrences, including shared nested subtrees.
No resumable Content checkpoint is stored in a Box. `NewRetainedBox` exposes
checked neutral attachment facts; `Attachment` returns copied facts/cloned output.
`WalkBox` exposes retained preorder with wide accumulated origins and root-qualified
occurrences. Adapters detach source/paint facts, qualify local IDs through
`BoxSourceScope`, and validate logical coverage independently of occupied area.
Pagelayout owns native retention and painting, including supplied images; no facade
or source preparation enters core.

BOX-EXT-02 implements `EmptyBox`, `HSpace`, `VSpace`, `HBox` and `VBox` through
checked composition. Empty variadic input returns a valid zero allocation. All
children remain in declaration order, including zero-axis and zero-size spacers;
nested groups remain immediate children. Packing uses published child allocations,
never their overflow bounds, and does not apply or collapse native CSS margins.
It retains child baselines and per-owner facts without child layout or preparation.
Invalid arguments identify their index; aggregate failures return no partial Box.

The [fixture oracle](../layout/testdata/extension/README.md) validates contract
data; [construction evidence](Extension-Exec-Roadmap.md#ext-stage-01) and
[packing evidence](Extension-Exec-Roadmap.md#ext-stage-02) and
[native rendering evidence](Extension-Exec-Roadmap.md#ext-stage-03) cover the implemented
subset. Core gains no concrete typography, DOM, painting, page-policy
or script dependency. Penalties and spacer disposal remain undecided.

### Indivisible custom blocks — BOX-EXT-06

`FixedBlock` and `FormattedBlock` construct immutable `CustomBlock` descriptors.
`RenderNode.Custom` normalizes to `BoxCustom` without anonymous paragraph grouping,
retaining capability and ordered logical child references. There are no CSS child
nodes inside this boundary. Explicit `LayoutNode` input follows the same checks.
The initial profile is static block flow, excluding inline, positioned, table and
list-marker ancestry. The interior establishes containment; external CSS margins
still adjoin siblings. Source-less entries need no DOM or preparation scaffolding.

`FlowLayout` borrows `LayoutOptions.Containers` and optional Context. Fixed interiors
preserve geometry; responsive formatters receive the resolved content width and
must return that allocation width. LayoutResult.Custom stores frozen interiors by
wrapper BoxID. The StructuralFitter uses one operation per custom entry and exposes
its frozen interiors through FitAlternative.Custom. Wrapper geometry remains in
Geometry/UsedValues, and acceptance accounts for all earlier flow and wrapper edges.
A complete layout may overflow; finite fitting must enclose all structural facts.
`BoxFits` preserves exact paragraph-owner horizontal exceptions but never relaxes
structural or vertical checks. No fit consumes nothing; zero-height consumption
advances the structural cursor. Replay invokes no formatter.

`MeasureIntrinsicWithContainers` supplies the optional measurement-only executor;
fixed boxes report their allocation width, while CSS wrapper edges are added by
the ordinary pass. Core stores no facade Content or page/register policy. The
content adapter and bounded `pagelayout.BlockFlow` bridge are described in the
[execution evidence](Extension-Exec-Roadmap.md#ext-stage-06).

### Shallow custom fragmentation — BOX-EXT-07

`WithVerticalBreaks` annotates a nonempty, undecorated vertical assembly with a
capability identity. Its immediate children remain whole, even if independently
annotated. Plain Boxes have only whole completion. A childless Box without retained
content is an ordinary spacer; neither adjacent boundary is admitted. No spacer is
removed. General cuts, penalties and spacer disposal remain deferred.

`SplitCuts` issues opaque input-qualified handles; `SplitAt` checks exact ownership
and returns a sealed prefix, exact remainder and logical unit count. Remainders
preserve the capability and original allocation width, retaining unchanged child
Boxes packed from zero. The remainder Box itself is continuation authority; no
coordinate/height reconstructs consumption. A complete choice has no remainder.
`EnumerateSplits` offers all fitting prefixes, longest first, with the existing
Exhausted/Stopped/Failed protocol and cancellation/work limits.

Custom structural fitting accounts for prior flow and opening wrapper edges before
checking candidate interiors; final replay checks all geometry and closing edges.
First/last wrapper facts omit opening edges on continuation and closing edges on
partial output. `CustomSelections` carries sealed input/prefix/remainder facts;
structural positions count partial custom units independently of height. Child
projection and intrinsic measurement preserve exact remaining fixed geometry.
Resumption never invokes the original formatter, even at a changed receiver width.
Core retains no callback, facade Content, generic-register policy or page semantics.

The native content adapter exposes all alternatives through `EnumerateBlocks`.
Selecting `FitBlocks` publishes most logical progress only after exhaustion.
`BlockSelection.Rest` preserves exact remaining entries. Flow acceptance is
input-version qualified; partial custom output advances `Progress` without adding
to the completed-entry `Count`. Detached coverage includes custom unit ranges, so
separate fragments compose but repeated middle fragments fail. Final wrapper and
primitive bounds are checked before publication; retained painting performs no work.

### Fixed sequences and native table repetition — BOX-EXT-08

`SnapshotTable` exposes copied row/header/cell associations and completed column
allocations without retaining the normalized tree. `NewFragmentSequence` constructs
fixed geometry from one repeated prefix and declared whole units. Cuts are explicit
unit-end boundaries; `GroupSizes` and `Tracks` return copies. Every fragment counts
the prefix and fixed spacing. Header-only output cannot progress; zero-height units
can. Child subtrees are shared, with fresh root/path occurrences at each placement.

A sealed split retains the exact remaining units/groups, prefix, column vector,
sequence identity and capability. Whole completion has no remainder. Body wrappers
do not declare grouping; client-authored groups do. No cell is remeasured or cut.
Fixed widths survive wider receivers; narrower receivers may return no-fit.

Nonzero sequence capabilities require a call-local `FragmenterExecutor` in
`StructuralFitOptions.Fragments`. The client enumerates checked `SplitAlternative`
values. Core verifies exact input, unique progress, fitting geometry and complete
coverage of the declared fitting cuts. Exhaustion, stop, cancellation, limits and
errors remain distinct; selecting consumers never publish a provisional best.
The usable budget excludes prior flow/opening edges; final replay checks closing
edges as in shallow custom splitting. No service is stored in a result or remainder.

The native content adapter explicitly authorizes presentation repetition for one
sequence's exact header subtree. Only that prefix on continuation omits duplicate
logical claims. Ordinary duplication still fails; headers with owning events are
rejected before detachment. Table/row/cell source identities and paint are retained.
CSS wrapper top edges occur on the first fragment, bottom edges on the last, and
sides throughout. `NewTableBlock` / `NewTableContent` opt in after whole-table layout;
ordinary native tables stay indivisible. The bounded direct/flow bridge uses the
same fitting path. This adds no source-document pagination or activation policy.
See the [adapter profile and proof](Extension-Exec-Roadmap.md#ext-stage-08).

## 6) Explicit deferrals (not yet)

- Preserved-whitespace text layout and decorated inline metrics beyond the current
  normal-whitespace document profile. Empty CSS-processed paragraphs now have no
  line height and can collapse through under the [contract](#margin-collapse-contract).
- Floats, general positioning, z-index and painting/stacking contexts.
  Fixed construction and internal sizing are implemented above; public layout remains planned.
- Full CSS intrinsic-sizing and cyclic-percentage semantics (bounded shrink-to-fit
  is implemented under 2B/3B; this supersedes the max-content-only deferral)
- Span-level line-height / fine inline metrics
- Inline fragments for span backgrounds/borders
- Outer bidi/RTL flow and vertical writing modes (paragraph bidi stays external)
- Selection/caret mapping back to DOM/text
- Adjacent text-node merging
- Core/global or cross-invocation caching/memoization. Tytui already reuses
  paragraph preparation within one invocation; it never caches on Document.

---

## 7) Correctness emphasis

- Box tree structure (anonymous wrappers, split+hoist, inline-block internal block formatting) is correctness-critical.
- Used edges must be resolved before line breaking.
- IDs are stable; BoxID is unique per box; split inline fragments may share NodeIDs.

## 8) Open representation decisions

- Define geometry coverage for structural inline nodes, text, and anonymous
  inline roots; a single rectangle may not represent fragmented inline content.
- Auto-width state and LTR horizontal block margins are implemented as described
  above. Outer RTL, min/max constraints and other excluded sizing policies remain
  separate work.
- The current typed adapter subset and anonymous styles are specified in
  `doc/Tree-Type.md`: anonymous wrappers inherit font size, have auto width and
  zero edges; real boxes preserve copied styles and supplied text references.


### Explicit replaced-leaf boundary (2026-11-15)

RenderNode.Replaced opts into a childless atomic inline leaf, with fixed px width
from Style and finite nonnegative px content height from ReplacedContent. Build
copies the supplied size. No anonymous inline group is created inside it, and no
paragraph callback or strut supplies its height. The ordinary box-edge rules and
realized-atomic placement contract apply unchanged; fixed intrinsic width includes
padding/borders. Payloads remain outside CSS core. Auto/ratio image sizing and
block-level replaced items are not part of this bounded contract.

Verification: full ordinary/race suites, build and vet pass in css-box-layout and
tytui. The integration includes mixed direction, zero size and retained proofs.

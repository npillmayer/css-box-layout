# Execution Roadmap

BOX-TABLE-00–05 (2026-12-10) freeze the bounded table contract and implement typed
construction, provenance, enumeration, intrinsic measurement and pending used
values, column allocation, width finalization, whole-tree table geometry and
indivisible structural fitting. See the
[frozen choices](#initial-table-decisions) and
[staged roadmap](Tables-Exec-Roadmap.md). BOX-TABLE-06 adds the bounded real-GFM
continuous-flow proof in w3c-dom/tytui, including retained SVG decoration. Core
and consumer evidence are complete; consumer pagination remains future work.

BOX-LIST-00 through BOX-LIST-05 are complete (2026-12-07). Markerless static block-flow items
retain ordinary geometry, intrinsics and fitting. Outside Disc/Circle/Square
markers now have generated identity, external metrics, first-line/fallback
placement and separate flow/fixed result geometry, including atomic interiors.
Inside markers now have generated leaves, paragraph metrics/placements and
intrinsic contributions. Structural fitting retains exact marker consumption,
geometry and source context across retries, scopes and atomic interiors. See
[the list plan](#unordered-list-plan) and
[checklist](Current-Checklist.md#unordered-list-checklist) for audit, example and
release-check evidence. HTML/CSS adaptation and painting remain external.

BOX-SHIP-02 (2026-11-25) is implemented: pure finite-height traversal over a
detached structural snapshot, qualified opaque continuations/stops, logical
positions, occupied extents and first/last container facts. `ParagraphFitter`
supplies whole-line choices and cloneable payloads without font/typography
dependencies. Stable depth-first enumeration visits complete choices before
partial ones, descending paragraph end and provider order for ties; extensions
precede shorter block prefixes. Exhaustion, voluntary stop and typed failure
(including cancellation/limits) are distinct. Tests conserve material across
every supported structural/line cut, changed widths and repeated resumes, and
cover zero-height progress, oversized non-fit, copied inspection, late failures,
callback scratch reuse and concurrent independent runs. An external-package
example demonstrates narrower-width continuation with fixed earlier output.
BOX-SHIP-03 (2026-11-26) extends this to used-width/edge resolution, signed
within-frame margin collapse, fragment paint facts and indivisible atomics.
The fitter snapshots styles/structure and replays frozen paragraphs through core
FlowLayout on selected topology; only crossed top/bottom edges are omitted.
Final bottom edges must fit beside the last content. Copy-returning geometry,
used values and container edge facts leave source styles unchanged. No margins
collapse across receivers. Atomics are realized before outer fitting, with
consumed interiors locked across changed-width resumes and only suffix atomics
re-realized. Auto widths use optional intrinsic measurement; definite percentages
and em are supported. Tests pin first/middle/last edges, contained children,
percent/font bases, signed/empty margin collapse, shrink-to-fit, nested/replaced
atomics, oversized retry, invalid placements, interruption and retained output.
Registers, spans, paragraph shaping and page loss do not enter this core API.

Block-scope fitting is available through `FitContinuation.BlockChild` and explicit
`NewStructuralFitterFrom` binding. Projection retains exact carry, open child
containers, accepted atomics and source-font context in a child-only program.
Completion and geometry exclude adjoining ancestors and later siblings. Tests
cover nested changed-width resumption, foreign program rejection, untouched
openings/later children, inherited em context and accepted atomic preservation.
Paragraph scopes use `NewParagraphContinuation` for whole groups and
`FitContinuation.ParagraphChild` for exact available groups. They retain source
group/owner identity, carry and accepted atomics while excluding the owner's
layout decoration. A private envelope reuses ordinary geometry replay and is
removed from output. Tests cover new line measures, leaf scopes, group boundaries
and receiver-relative atomic geometry. Joining child checkpoints into parents
remains separate.

SHIP-06 composition support (2026-11-26): the opt-in `DeferVerticalBounds` request
keeps intermediate finite geometry for independently rooted siblings whose
vertical margins may collapse together. Horizontal bounds and paragraph ceilings
remain enforced; default calls still require full physical fit. External
composition must check final bounds before acceptance. Regression tests cover
negative leading/oversized trailing margins and retained horizontal/height guards.

BOX-SHIP-01 (2026-11-25) is implemented. `BuildLayoutTreesWithProvenance`
returns unchanged normalized trees plus detached source/structural boundary
records. Source IDs are unique within this opt-in build (zero is permitted).
Before/after source boundaries track emitted flow through split/hoist; retained
occurrences distinguish multiple boxes from one source. Structural enter/exit
ordinals are local to each flow/fixed root, never numeric BoxID order. Anonymous
groups and atomic interiors are identified without source/channel/font semantics.
Omitted, empty and suppressed endpoints have explicit dispositions and no guessed
nearby position. No layout markers or additional text reads are introduced.
Tests cover splits, hoisted-only inlines, empty anchors, mixed-flow whitespace,
suppression, anonymous groups, atomics, fixed roots, text ranges, copied results,
independent/concurrent builds and atomic error publication. Consumer affinity and
prepared-text mapping remain outside core normalization.

Implementation update: tasks 2A/3A and bounded auto-width tasks 2B/3B are
implemented. Core measures nested intrinsic bounds, selects auto content widths,
resolves descendants privately, then performs final layout. Fixed pixel widths
including zero remain supported; atomic em widths and percentages with definite
bases are supported too.
Percentage dependencies on unknown auto widths fail explicitly; definite bases
remain supported. See [current API](Pass-Signatures.md#intrinsic-measurement).
Diagrams illustrate the fixed-width final-layout phase, not intrinsic measurement.
Bounded tytui/typography integration is verified through pipeline stage 5
(2026-11-15): normalized input, intrinsic/final callbacks, nested geometry,
transactional result lifetime and retained real-font proofs. See
[the integration evidence](Document-Layout-Integration.md#7-bounded-integration-evidence).
Full CSS baseline behavior, speculative trials and broader core work remain open.

BOX-CONT-01 (2026-11-23) is implemented: construction failures expose
`layout.BuildError` with input RootID, offending NodeID when HasNode is true,
and preserved error causes. Tree-wide failures identify the input boundary.
Independent filtered-projection tests pin source/text/style preservation,
normalization after filtering, input immutability and build-local BoxID scope.
This adds no routing/forest API and changes no geometry pass. See
[construction diagnostics](../layout/README.md#construction-diagnostics-and-independent-trees).

BOX-CONT-02 (2026-11-23) is implemented: `registers.Register[T any]` and
`RegisterBank[T any]` replace the provisional FlowMaterial interface, with no
GetBoxID requirement or layout dependency. Existing queue/map algorithms retain
persistent versions, FIFO/front insertion, structural sharing and zero-value
usability. Empty reads return zero T/false; stored zero/nil items return true.
Referenced payload data must remain immutable. Tests cover concrete and
noncomparable payloads, independent/concurrent derivation, exhausted-name removal
and drained-storage release. Consumer-specific Box validity remains pagelayout's
responsibility; no routing or preparation behavior is added to storage.

BOX-PREP-01 (2026-11-23) is implemented: `layout.InlineGroups` returns a repeatable
`iter.Seq[layout.InlineGroup]` in normalized structural preorder. Descriptors
identify the actual group/owner, immediate atomics and nearest parent atomic;
empty groups and nested interiors remain separate. Nodes are borrowed read-only;
each descriptor owns its Atomics slice. Nil/subtree inputs and early termination
have explicit semantics. Pagelayout's content index now consumes this traversal
while retaining source-context validation and qualified immutable Box handles.
Tests cover split/anonymous owners, replaced leaves, empty groups, nested atomics,
tree-local ID collisions, slice independence and concurrent enumeration without
input changes. No typography, font or DOM dependency is added by enumeration,
and no preparation engine or geometry pass is implemented. See
[group enumeration](../layout/README.md#enumerating-normalized-groups).


BOX-PREP-02 (2026-11-23) is implemented: `RealizedAtomic` and
`RealizedAtomicsView` replace the prepared-atomic names without aliases. Private
`layoutAtomicInteriors` completes each atomic interior before outer delegation;
its copied border dimensions are CSS-pixel geometry for that invocation.
Margins and outer placements remain separate. Pagelayout and tytui consumers,
guides and diagrams use the new names. This changes no sizing, callback ordering,
immutable input contract or result publication. Reusable paragraph preparation
still belongs to consumers. See [the geometry contract](Pass-Signatures.md#realized-atomic-items-and-placement).

High-level milestones for the core layout pipeline, reviewed on 2026-11-02;
integration sequencing aligned through bounded pipeline stage 5 on 2026-11-15.
`doc/CSS-Algo-Overview.md` is the authoritative algorithm contract.
`doc/Current-Checklist.md` holds prioritized tasks and detailed acceptance criteria.
Implementation status below does not imply that all invariants are validated.

## 1) Consolidate the spec surface

Status: the core contract exists, supported by `doc/Algo-Spine.md` (sequencing)
and `doc/Functional.md` (purity and memoization readiness).

B3 boundary wording is clarified in the core contract. Remaining: align
validation predicates and geometry coverage. Track these under checklist task 7;
settle any ambiguity needed by a fix before implementing it. M4 establishes
table-only geometry and immutable structural inputs, with no node mirrors.

## 2) Freeze IRs and invariants

Status: the main identity and side-table decisions are established; some
representation details and validation semantics remain open.

Frozen decisions for the current phase:

- `BoxID` is unique per box; `NodeID` is for source mapping and may be shared by
  split inline fragments. All side tables use `BoxID`.
- Anonymous IDs are deterministic from the allocation parent and run/traversal
  order, with build-local collision resolution; no shared sentinel ID.
- Generated BoxIDs are nonzero and unique within a build. Candidate arithmetic
  uses an allocated-ID set and deterministic probing, including wraparound.
  Identical builds and omission of empty text preserve IDs; arbitrary structural
  edits need not. Allocation parents may precede normalization wrappers, so IDs
  do not encode final tree paths. NodeID is the source association across edits.
- Used values live in `UsedValuesTable[BoxID]`, outside the structural tree.
- `LayoutGeometryTable[BoxID]` exclusively owns geometry and is fresh per flow.
  LayoutResult.Root shares the immutable structural tree. No node mirrors remain.
  Callers/adapters must treat published trees, styles, and results as read-only.
  Resize recomputes used values; changed styles/structure require a new tree.
- Frame is the border box; Content excludes padding and borders. Margins remain
  separate. Coordinates are relative to parent content boxes; root origin is (0,0).
- Empty block containers receive one empty `BoxAnonymousInline` child.
- The inline API returns extent and atomic placements; its H sets owner content height,
  including paragraph trailing space. Core line storage and opaque payloads are
  removed. This supersedes non-anonymous-only line retention.
- Typed paragraph results belong to an invocation-local adapter table keyed by
  group BoxID with owner BoxID, including anonymous groups. Publish with geometry
  only on success. Group/owner identities already exist; no vlist BoxID is added.
- Text references use a stable `TextSourceID` and non-empty `[Start,End)` byte
  ranges. Empty ranges are dropped without destabilizing other IDs.
- Inline-blocks are atomic inline participants with an internal block container.
  Core owns recursive discovery, sizing, and dependency scheduling: finish inner
  groups and atomic block stacks before delegating an outer group. Prefer recursive
  core helpers; an explicit work stack is optional. This supersedes adapter-driven
  AtomicSizer callbacks and removes that reason for adapter reentrancy.
- The request's external sizing callback is replaced by read-only group-local
  realized items keyed by existing atomic BoxID. Implemented contract:
  request.Atomics RealizedAtomicsView with Lookup(BoxID) -> RealizedAtomic, copied
  border dimensions, one view per group, branch lookup by node.BoxID. Local whatsit
  IDs map back to BoxID; encoding/position storage stays private. Current code
  uses Atomics lookup; core realizes sizes, P determines line placements.
- Implemented output: InlineResult{Extent, Atomics}, with each
  AtomicPlacement carrying BoxID and border-origin X/Y relative to request.OwnerID
  content. This narrowly extends extent-only returns, without paragraph summaries.
  LayoutGeometry.RelativeTo makes coordinate parents explicit: atomic
  owner, stacked-block container, or zero at root. Core validates then applies
  placements once, without moving local descendants or adding margins again.
  These types are implemented and integrated. Tytui emits ordered U+FFFC anchors
  and retains occurrence-to-BoxID/source associations. The bounded profile uses
  normal CSSLineHeight, AlignBottomMarginEdge, zero side skips and NoHyphenation.
  General CSS baseline and per-span hyphenation policies remain deferred.
- Fixed CSS-pixel recursive support comes before auto sizing. Checklist 2A/3A
  specifies realized geometry access and both adapter/P contracts, then dependency-order
  fixtures, core scheduling/sizing/resolution, API migration, and fake-adapter
  proof. Lay out each atomic once per invocation initially. Auto sizing follows measurement-first 2B/3B; speculative trials and their
  acceptance/discard protocol remain outside that slice.

Anonymous style rules and explicit pending auto-width/edge state are implemented.
Remaining: broader geometry scope,
and validation predicates that distinguish block containers from block-level
flow participants. The detailed validation checklist lives in
`doc/Current-Checklist.md`; these are requirements, not completed checks.

## 2.1) Frozen scope and deferrals

Keep frozen decisions here; no separate decision log is needed.

- CSSDOM creation, line breaking, and text shaping are external concerns.
- Used edges must be available before the line-breaking decisions that need them.
- Margin-collapse scope is frozen as of 2026-11-16 in the
  [core contract](CSS-Algo-Overview.md#margin-collapse-contract): the existing
  normal-flow block profile, including nested and empty blocks. Steps 1 (scope),
  2 (eligibility and inline permission), 3 (immutable summaries), 4 (collapsed
  placement/height accounting), 5 (bounded core regression audit), and 6 (adapter
  integration) are complete. Empty CSS-processed paragraphs now have no line strut; height constraints and
  additional formatting modes remain deferred.
- Bounded shrink-to-fit is accepted for 2B/3B, superseding the max-content-only
  approximation plan. Full CSS intrinsic/cyclic-percentage semantics remain deferred.
- IntrinsicMeasurer measures normalized groups, not whole atomic subtrees:
  MeasureInline returns min/max content bounds, with edges-only input and nested
  atomic border bounds keyed by BoxID. Core owns recursion and width selection.
- PREP-03 (2026-11-23) adds standalone `MeasureIntrinsic` over that same pass:
  root border-box bounds exclude root margins, definite widths retain their
  prescribed contribution, and auto widths recurse with fresh scratch. No
  used-value table, final heights, geometry or new font dependency is introduced.
- Use containing-block available content width, not line remainder; select
  min(max(minContent, availableContent), maxContent), resolve descendants privately,
  then lay out once. Reject unknown-width percentage dependencies initially.
  Measurement never publishes geometry or paragraph results. No speculative-layout
  protocol or baseline expansion is required for this slice. The bounded interfaces are implemented;
  see Pass-Signatures.md section 4.1 and checklist 2B/3B.
- Floats, general positioning, z-index, and painting/stacking contexts remain
  deferred. Fixed branch construction is implemented below; its sizing/placement
  remain planned.
- Fine inline metrics, span-level line-height, and inline background/border
  fragments are deferred.
- Outer flow is LTR only; outer RTL and vertical writing modes are deferred.
  Delegated paragraphs already support bidi; real-font proofs verify that path.
- Adjacent text merging and selection/caret mapping to DOM/text are deferred.
- Core/global and cross-invocation caching remain deferred. Tytui preparation
  reuse is invocation-local, separate from final attempts and accepted results.
- Convert each CSS primitive with round(px * 49152), then check signed sums.
  Keep CSS border dimensions unquantized and paragraph positions float64 big
  points. Budget half a DU per primitive plus each float32 CSS narrowing.
  Positive overflow remains valid; negative completed line widths are unsupported.
- Tytui publishes geometry and all accepted paragraphs together after success.
  Failed final callbacks remain attempted; no same-invocation retry is allowed.
  Results retain immutable normalized input and stable font/scale services.
- Glyph coverage is caller-owned; no new validation is introduced. Relocation of
  existing itemizer checks is separate future work. Bounded explicit discretionary
  measurement/reuse exists below CSS; automatic intrinsic hyphenation and
  successive splits remain deferred.

Auto-margin distribution has incomplete implementation and needs a decision;
this roadmap does not silently add it to the frozen deferrals.

<a id="fixed-layout-plan"></a>
## 2.2) Fixed-layout branch plan (2026-11-20)

Status: all three implementation slices are complete. User-agreed direction:

- Divert fixed boxes before FlowLayout; classify before normal-flow normalization.
- Give fixed boxes a separate sizing resolver.
- Expose an independently callable FixedLayout branch taking a viewport rectangle.
- Stop at that external-client boundary. Do not infer or implement page-layout
  behavior from external paged-media standards.

Controlled PR sequence agreed with the user and implemented:

1. **Typed input and branch construction — implemented.** Added typed static/fixed positioning,
   insets with explicit auto defaults, and fixed-root height constraints. Position
   and insets are not inherited, including by anonymous wrappers. Preserves
   existing normal-flow default behavior and rejects unsupported positioning and
   legacy string values rather than silently treating them as static. The optional
   ComputedStyle.Fixed points to a copied FixedStyle (Insets and Height); nil means
   auto, DefaultFixedStyle sets auto, and a non-nil zero record means explicit zero.
   Static boxes reject Fixed constraints. The additive BuildLayoutTrees result is in
   [Pass-Signatures](Pass-Signatures.md#fixed-layout-api). The old normal-only builder
   returns an explicit error for otherwise discarded fixed roots. One ID allocator
   serves both branches; source inheritance/order is preserved and nested fixed
   boxes are diverted to the same viewport branch. No fixed participant may
   enter its outer flow's normalization, measurement, atomic realization or stacking.
   Source association remains available for later static-position work; there is
   no contributing placeholder.

2. **Dedicated sizing resolver — implemented.** Internal resolveFixedSizing
   resolves one non-replaced fixed root in the LTR profile. It supports px/em/%,
   auto/stretch/shrink-to-fit widths, height constraints, auto margins and
   overconstraints, requiring at least one non-auto inset on each axis. Negative
   insets/margins and finite overflow are allowed. Percentages use axis-correct
   bases; percentage margins/padding use width. A negative stretch is re-solved
   at zero minimum content size, including auto-margin redistribution.
   Root used width/edges are separated from explicitly pending content height;
   withContentHeight completes that height later and preserves prescribed sizes.
   Intrinsic measurement uses the existing recursive service contract. Validation
   covers normalized subtree shape, unique IDs, styles, effective em font bases,
   numeric finiteness and the existing descendant atomic profile. No final inline
   callbacks, descendant used-value resolution or geometry publication occur
   in this resolver.
   Tests cover the equations, percentage/font bases, numeric limits, nested
   measurement and failure, height completion, resize, immutable snapshots and
   concurrent replay. See [the private contract](Pass-Signatures.md#fixed-layout-api).

3. **FixedLayout integration and client API — implemented.** Resolves fixed width and descendant
   widths before final inline callbacks, sharing an invocation-local intrinsic
   cache. Validates the entire forest and cross-root identities before measurement.
   Lays out each fixed interior as an independent formatting context using shared
   recursive helpers. Its margins never enter outer flow; internal normal-flow
   margin rules still apply. Separates
   natural content extent from prescribed fixed-root height, then finishes vertical
   sizing and placement. Keeps descendant coordinates local; does not rerun paragraph
   layout just to translate a bottom/right-anchored root. This branch has no
   scheduling dependency on FlowLayout within the supported explicit-inset profile.

   Exposes FixedLayout and a result carrying a copied root slice, viewport and
   fresh geometry. Resolves internally so callers cannot accidentally supply
   normal-flow used widths for fixed roots. Preserves
   callback transaction ownership, input immutability, and independent concurrent
   calls. The external-package ExampleFixedLayout builds branches and calls both
   APIs independently. Integration/lifecycle tests cover geometry, nested atomics,
   margin containment, descendant resolution, complete publication, late failures,
   resize/replay and concurrent calls. External clients can obtain positioned
   fixed-box geometry and retain their paragraphs; this completes the milestone.

4. **Geometry-only service (BOX-01) — implemented 2026-11-22.**
   `ResolveFixedGeometry(ComputedStyle, Rect, FixedLayoutOptions)` returns one
   viewport-local `LayoutGeometry`, sharing typed constraint preparation, the
   axis solver and rectangle construction with `FixedLayout`. It requires no
   DOM/tree/identity or content callbacks and rejects content-dependent sizing
   explicitly. Invalid input/overflow, unsupported static-position fallback and
   content dependencies have distinct errors. Zero sizes and finite overflow
   retain core semantics; page policy stays downstream. Tests cover direct
   geometry, parity with the tree path, callback validation order, invalid inputs,
   percentages/em, ownership, resize/replay and concurrency. Existing content
   layout and callback contracts remain unchanged.

Build accepts structurally valid auto constraints without performing sizing. PR 2
rejects static-position fallback (both insets auto on an axis) in its initial
profile. Defer ancestor-established fixed containing blocks, fixed replaced roots, additional writing modes and
broader size constraints. Unsupported dependencies must fail explicitly within
core's input contract or be rejected by the adapter before projection; they are
not approximated as viewport-relative supported inputs. Source identity is
preserved, but detailed static-position anchors/callbacks need a later design.

Also outside this plan: painting/z-index order, clipping policy, page assignment,
repetition, pagination, page-instance IDs, page composition and register-based
storage of fixed content. The client controls subsequent use of returned results.
PR 1 tests compare normal-flow structure, geometry, intrinsic measurements and
paragraph callbacks with fixed content omitted, including margins, whitespace and
auto inline-blocks. They cover branch order, shared identity, source style copying,
root/default/error contracts and concurrent deterministic builds. Acceptance cases
are in the [checklist](Current-Checklist.md#fixed-layout-checklist).

<a id="unordered-list-plan"></a>
## 2.3) Unordered-list core plan (2026-12-07; whole-tree list subsets implemented)

This plan changes only `css-box-layout`. The upstream `w3c-dom` now expands
list-style declarations and resolves inheritance and HTML marker defaults.
Core receives those resolved values through typed input; it does not import
`w3c-dom`, inspect tag names to choose markers, implement cascade, or supply HTML
indentation. Lists remain ordinary block containers. Their item principal boxes
use the existing width, edge, normalization and margin-collapse machinery.

### Supported profile and ownership

- Start with static, non-replaced `block flow list-item`, including a supplied
  item root, nested lists, empty items, block children and inline-block contents.
  Ordinary list items inside atomic/fixed interiors work through
  the shared content path. Positioned list items themselves and other list-item
  display combinations are explicitly unsupported in this initial profile.
- Marker types: `none`, `disc`, `circle`, `square`; positions: `outside`, `inside`.
  Image markers, numbered/custom/string markers, counters, `::marker` styling,
  outer RTL and vertical writing are follow-ups. Upstream syntax acceptance is
  not a promise of core support; adapters must reject unsupported projections.
- `none` produces no marker, preserving the principal box, source identity,
  edges, children and normal-flow behavior. It is not `display:none`. A nested
  item's resolved marker style is independent of its parent's marker selection.
- External code owns marker appearance, font/color lookup, glyphs and painting.
  Core owns generated occurrence identity, placement, occupied bounds and exact
  consumption. Resource/render payloads do not enter structural input.
- Existing block/inline behavior and immutable result lifetimes are controls.
  The feature adds neither float exclusion nor absolute-position layout.

CSS basis: [CSS2 lists](https://www.w3.org/TR/CSS2/generate.html#lists) and
[marker placement](https://www.w3.org/TR/CSS2/generate.html#propdef-list-style-position).
Outside-marker precise alignment has implementation latitude; the numeric
policies below must be documented as this module's policy, not a browser-parity
claim. [HTML defaults](https://www.w3.org/TR/CSS2/sample.html) remain external.

### BOX-LIST-00 decisions — implemented through BOX-LIST-05

The [authoritative contract](CSS-Algo-Overview.md#unordered-list-contract),
[implemented types and signatures](Pass-Signatures.md#list-contract-signatures)
and [numeric acceptance fixtures](../layout/testdata/lists/README.md) complete
BOX-LIST-00. That stage exported no Go APIs; BOX-LIST-01 now implements the
markerless input subset, BOX-LIST-02 adds outside-marker layout and BOX-LIST-03
adds inside layout and measurement. BOX-LIST-04 adds exact fitting/scopes;
BOX-LIST-05 completes the audit, runnable examples and release checks.

- Use `Display.ListItem` and explicit `ComputedStyle.List`; zero enum values are
  invalid. `DefaultListStyle` explicitly selects disc/outside. None has no marker
  occurrence. Preserve the existing principal `BoxBlock` and BFC rules.
- Visible marker IDs share the build allocator. Attach one descriptor to the
  item; an inside `BoxMarker` leaf references the same occurrence. No fake text
  range, replaced leaf or recursive atomic is introduced. Source provenance
  skips generated leaves; enclosing source/group boundaries remain available.
- A pure `MarkerMeasurer` returns width/height/baseline/gap. Paragraph APIs carry
  copied inside occurrences/placements and a minimal first-line geometry exchange.
  Marker rectangles have a separate authoritative result table with explicit
  coordinate parent. Glyphs, colors and full lines stay external.
- Select outside anchors by the first normalized-child path through ordinary
  blocks, before callbacks. Stop at nested items, independent BFCs and atomic
  boundaries. Do not search later paragraphs when an early one is empty: an
  active minimum creates its fallback line. Structural barriers instead use an
  item-content-start fallback without changing their descendant typography.
- This resolves two ambiguities in the initial proposal: first-line ownership
  cannot depend on a speculative backend result, and enclosing outside markers
  cannot share a target because nested items are barriers. The earlier proposed
  shared-line-minimum example is replaced by a nested-anchor-isolation fixture.
- Outside x is `-(left border + left padding + gap + marker width)` relative to
  item content. Align y using final collapsed content offsets and the returned
  baseline. Inside advance is width+gap, with a soft break afterward, retained
  gap at line end, and whole-item overflow on an empty narrow line.
- Empty/zero-size marker lines still disallow a false margin-collapse certificate.
  Outside item-start fallback height is max(natural content height,marker height).
  Its physical bounds count in fitting without reserving horizontal line measure.
- Marker consumption is explicit, frozen per alternative, independent of source
  byte offsets. Paragraph-only scopes exclude outside owner decoration and retain
  inside occurrences; discarded trials do not consume their parent's markers.
- Images, numbered/custom/string markers and RTL remain out of scope. Integration
  supplies resolved values; no sibling module is changed in this core sequence.

### Delivery sequence and affected code

| Task | Deliverable | Main implementation surface | Acceptance gate |
| --- | --- | --- | --- |
| BOX-LIST-00 (complete) | Accepted geometry/identity/service contract | Contract, typed signatures and numeric acceptance data | Empty, block-first, nested, inside wrap and fragment policies specified; later stages execute runtime fixtures |
| BOX-LIST-01 (complete) | Markerless list items end to end within core | `display.go`, `render.go`, `box.go`, `build_style.go`, `build.go`, `flow.go`; snapshot/validation paths | `none` matches ordinary block layout, measurement and fitting without marker callbacks |
| BOX-LIST-02 (complete) | Generated occurrences, metrics and outside markers | New marker types/measurement/placement helpers; `layout.go`, `interfaces.go`, `geometry.go`, `groups.go`, `intrinsic.go`, `margin_collapse.go` | Correct first-line/fallback placement, unchanged line measure and transactional geometry |
| BOX-LIST-03 (complete) | Inside markers through normalization and paragraph contracts | `flow.go`, `groups.go`, `interfaces.go`, `intrinsic.go`, flow/fixed validators | Width/height/break contributions and generated identity survive all normalization cases |
| BOX-LIST-04 (complete) | Exact marker consumption in finite-height fitting and scopes | `fit.go`, `fit_snapshot.go`, `fit_enumerate.go`, `fit_geometry.go`, `fit_intrinsic.go`, `fit_child.go`, `fit_paragraph.go`, `fit_atomic.go` | No lost/repeated markers across alternatives, completion and changed-width resumes |
| BOX-LIST-05 (complete) | Cross-pass audit and public contract/examples | `provenance.go`, `fixed_layout.go`, tests and existing docs | Supported entry points agree; prior non-list controls pass |

BOX-LIST-01 is implemented independently of marker services. Its ordinary-block
controls cover construction/provenance, changed widths, margin collapse,
intrinsics, fixed/atomic interiors, completion and block/paragraph scopes. The
markerless fixture now distinguishes content intrinsic bounds (24/52) from
border-box bounds including its 24px padding (48/76). BOX-LIST-02 executes all
eight outside fixtures and adds identity/provenance, nested/empty/zero-size,
collapsed-margin, resize/font, atomic/fixed forest and transactional failure
regressions. BOX-LIST-03 executes the four inside and block-first fixtures, with
normalization/provenance, invalid leaf/placement, source-font, nested fixed/atomic
cache and failure controls. MeasureIntrinsic now takes a fourth MarkerMeasurer
argument; outside-only callers pass nil. BOX-LIST-04 adds explicit consumed
marker IDs, frozen replay geometry, marker-aware bounds, exact suffix intrinsics
and independent block/paragraph scopes. Accepted atomic interiors retain markers
without remeasurement. `NewStructuralFitterFrom` now takes StructuralFitOptions
to rebind intrinsic/marker services; retained source context stays fixed.
The fit-trace/receiver fixtures and scope, conservation and failure regressions
exercise these paths. Unsupported shared paths still fail before callbacks.
BOX-LIST-05 extends malformed-tree checks to fitting and paragraph projection,
checks fixed-forest collisions and provenance/cut agreement, and exercises shared
read-only trees/services across concurrent flow, intrinsic, fixed and fitting
invocations. The audit fixed typed-nil marker service handling in the common
metric cache. `list_example_test.go` supplies public examples of none/outside/inside
geometry and marker-only fitting/resumption. Full tests, race tests, build and vet
pass. Each stage updated its touched validators; no sibling-module edits are part
of this sequence. These gates establish core layout behavior, not rendered glyphs
or browser pixel parity.

### Fitting, scopes and completion requirements

Marker emission follows consumption, not the mere appearance of a container in
a candidate. An outside marker belongs to the fragment consuming its anchor or
fallback event. A cut before that event leaves it pending; resumed content after
it must not repeat it. Inside markers are explicit generated occurrences in the
paragraph protocol, with consumption evidence even for zero dimensions and no
source bytes. Do not infer this from glyph output, height or text offset alone.

Snapshot marker descriptions and consumption state. Clone/freeze callback facts
before trying another alternative. Preserve accepted marker geometry with locked
atomic interiors; measure only still-pending occurrences when width changes.
Replay selected line anchors/marker placements without measuring or shaping again.
Include physical marker rectangles in final receiver bounds, independent of
normal-flow advances; preserve `Complete` and `DeferVerticalBounds` semantics.

`BlockChild` projections retain their owned pending/consumed markers. A paragraph
scope retains inside markers in its group, but excludes outside markers owned by
the discarded block envelope; extracting it does not consume the parent's marker.
Document this alongside the existing removal of owner decoration. Exact suffix
intrinsic measurement includes only remaining inside occurrences; outside markers
never become content-width contributions. No marker-only cut is manufactured for
an outside marker attached to an existing content line. Empty marker-only items
still have defined logical progress and occupied height.

Completion requires pure fake-service tests in this repository. Real glyph
appearance, HTML/CSS projection, default spacing and renderer proofs remain
separate integration work; passing core tests alone does not establish those.

<a id="initial-table-decisions"></a>
## 2.4) Initial GFM table decisions — BOX-TABLE-00

The [target contract](CSS-Algo-Overview.md#initial-table-contract),
[typed signatures](Pass-Signatures.md#table-contract-signatures), and
[fixtures/checker](../layout/testdata/tables/README.md) complete this contract
stage. These are frozen implementation targets, not claims of runtime support.
Only documentation and acceptance data change in BOX-TABLE-00.

BOX-TABLE-01 now implements the typed input, copied metadata, direct structural
construction, cell groups and source mappings below. It rejects unsupported
ancestry/content before split/hoist or fixed diversion. Shared table validation
guards all pending execution entry points; fitting constructors preserve both
fit and table causes. See [stage evidence](Tables-Exec-Roadmap.md#table-stage-01).
BOX-TABLE-02 now aggregates cell intrinsics through the existing recursive pass,
including published-grid enclosure, and resolves px/em edges/spacing before
callbacks. Preliminary grid/non-replaced-inline widths remain explicitly pending;
images retain definite widths and auto table margins await final sizing.
Spacing stays private value data in used records; no extra public interface is
needed. See [stage 02 evidence](Tables-Exec-Roadmap.md#table-stage-02).
BOX-TABLE-03 now selects shared tracks and final cell receivers in a private
used-value copy, reusing the recursive measurement cache. Table-role records
retain value-only border allocations and horizontal origins for later geometry;
descendants receive the assigned cell content width. Known-width outer margins
use the allocated border width and never move the root's local origin. Finite
enclosure overflow remains visible, and failures publish no partial result.
No new public sizing API or final paragraph callback is introduced by this pass. See
[stage 03 evidence](Tables-Exec-Roadmap.md#table-stage-03).
BOX-TABLE-04 now enables whole-tree flow using the existing inline/image path,
after finalizing every width. Cells share the row's maximum natural border height
with top alignment; natural paragraph output stays with the adapter. Geometry
retains structural parents, separately allocated frames and inward content
receivers. Flattened row origins are rebased onto their groups; both published
rows and groups contribute to outward enclosure without an extra group gap.
Ordinary BFC barriers prevent internal collapse and cell marker targeting;
outer table margins still join ordinary flow. Finite overflow stays visible,
and failures return no partial layout. Fixed layout remains unsupported. See
[stage 04 evidence](Tables-Exec-Roadmap.md#table-stage-04).
BOX-TABLE-05 now executes one indivisible structural operation per table, with
complete cell requests and frozen geometry/output replay. Only before/after cuts
are exposed; whole-table child scopes and exact remaining intrinsics work.
Retries remeasure unconsumed tables; accepted tables never repeat after resume.
Physical allocation/image checks remain strict, including the table's own height
under deferred vertical checking. Protocol failures, stops, cancellation and work
limits remain distinct from exhaustive non-fit. The public deterministic example
and core audit/release checks pass, without sibling-module changes. See
[stage 05 evidence](Tables-Exec-Roadmap.md#table-stage-05).

- Add `DisplayInternal`/`TableRole` and `InnerTable`. Internal values have no
  outer/inner pair or list flag; only block table is executable. Use distinct
  `BoxTableHeaderGroup` and `BoxTableRowGroup` kinds to retain group identity
  without an extra node field. `BoxTable` is block-level with `FCTable` and a
  containment boundary; cells are independent inline-content owners, not outer
  block-level siblings. Rows/groups have no ordinary block layout dispatch.
- Require a copied `ComputedStyle.Table *TableStyle` only on the table. The
  two spacing lengths are explicit px/em values; the zero struct means zero px.
  Defaults do not implicitly supply Table. Zero em needs no source font;
  nonzero em resolves with the effective source/fallback font. Add no public
  column vectors, row heights, span metadata, wrapper or generalized table API.
- The typed profile fixes auto layout, separate borders, show empty cells and
  top alignment. One header row and an optional nonempty body form a rectangular
  positive-column grid. Source spans other than one are an adapter rejection
  precondition; core does not read HTML attributes. General CSS syntax, cascade,
  header typography and painting remain external and are not prerequisites for
  exercising the typed core contract.
- Retain empty cell groups and source identities. Suppression precedes visible
  shape checks; only collapsible interstitial whitespace disappears. No table
  fixup or split/hoist rescues unsupported cell content. Reject table nesting,
  block cell children, positioned/atomic ancestry and deferred dimensions.
- Distinguish invalid table structure/metadata (`ErrInvalidTable`) from valid
  unsupported semantics or pending execution stages (`ErrUnsupportedTable`).
  Preserve BuildError locations, fitting categories and callback causes. Until
  their implementing stage, all execution paths reject before callbacks.
- Measure all cells, aggregate columns, select widths, then call final layout
  once per cell. Shared tracks are authoritative cell border allocations;
  inward paragraph receivers do not determine their frames by recomposition.
  The published-grid enclosure is included in intrinsic bounds and checked
  again after allocation. Retain any actual finite overflow. No source-edge
  mutation, artificial auto margin, epsilon fit check or ordinary-flow
  arithmetic change is permitted. The precise equations and float32 oracles
  are in the target contract and fixtures.
- Cell content is top-aligned within the common row allocation; actual paragraph
  extent remains separate. Table/group/row/cell geometry uses structural
  parent-content references. Only the table's outer margins participate in
  surrounding collapse. The table is a barrier for outside-marker anchor search.
- BOX-TABLE-05 treats the table as one indivisible block operation, with only
  before/after cuts. Table roots and immediate whole-table child scopes work;
  row/cell/paragraph extraction from that operation does not. Rejected trials
  consume nothing; zero-height tables make structural progress. Source
  provenance inside a table never implies a legal fragmentation boundary.

The core delivery gate, BOX-TABLE-05, is complete. BOX-TABLE-06 completes the
real-GFM proof through tytui's continuous-flow document adapter. Goldmark owns
Markdown normalization; w3c-dom owns shared table/alignment grammar and defaults;
tytui owns source eligibility, explicit local typography, paragraph side-skip
alignment and retained table/cell decoration. No new core API or dependency is
needed. The consumer requires absolute spacing, px box edges, CSS alignment and
solid separate borders; authored spans must be absent or literal `1`. Source
coordinates address generated HTML. This does not enable pagelayout/content or
PDF table pagination. See [stage 06 evidence](Tables-Exec-Roadmap.md#table-stage-06).
Record future representation changes here rather than adding a decision log.

### Custom box composition — initial contracts frozen

[Box-Composition-Initial-Design.md](Box-Composition-Initial-Design.md) sketches a
shared Content/Box API, generated-text preparation and native custom-container
hooks (revised 2026-12-11). Its three stages cover standalone assembly/preparation,
scoped generation/formatting with indivisible flow integration, and optional
vertical/table fragmentation with repeated headers.
[Extension-Exec-Roadmap.md](Extension-Exec-Roadmap.md) specifies tasks and acceptance
criteria for BOX-EXT-00–08. The first-release gate is BOX-EXT-06; fragmentation
follows in BOX-EXT-07–08. BOX-EXT-00–08 contracts, construction, packing, native
adaptation, supplied-text preparation, scoped hooks, flow and shallow splitting
and repeated-header table fragmentation are complete. The implemented CSS
profile is unchanged. Record frozen implementation decisions here as packages land.

Naming decision (2026-12-11): keep `Content`, following the implemented
`pagelayout/extension.Content`, for prepared input and its exact remainders.
`Box` denotes a finished layout result. Extend the existing Content abstraction;
do not introduce a parallel `Material` type or an alias for the same concept.

<a id="extension-initial-decisions"></a>
### BOX-EXT-00 — frozen initial Content/Box contracts (2026-12-11)

These contracts govern BOX-EXT-01–06; neutral Box construction and packing are
implemented with native adaptation and supplied-text preparation; flow integration remains a target. The
[execution roadmap](Extension-Exec-Roadmap.md#ext-stage-00),
[core signatures](Pass-Signatures.md#extension-contract-signatures),
[numeric fixtures](../layout/testdata/extension/README.md) and
[pagelayout contract](../../pagelayout/doc/EXTENSION_API.md#box-ext-00-contract)
track their implementation and evidence. Later hook/split signatures remain open.

**Representation and dependency direction**

- The facade's module location is provisional. `pagelayout/extension` denotes
  its current home, distinct from root package `pagelayout`; BOX-EXT-00 freezes
  roles and dependency direction, not that import path. The facade may relocate
  while continuing to use public `pagelayout/content` and core APIs.
- Production pagelayout packages must not depend on the facade. Root, content,
  preparation, template and paint expose engine-owned interfaces and native/core
  values; facade adapters implement them and application code wires execution.
  Core never imports the facade either. The direction is facade -> content/core,
  with root pagelayout -> content; no engine hook or flow payload requires the
  facade's Content/Selection types. A relocation moves facade-dependent integration
  tests to the facade/consumer layer as needed, preserving one-way module requirements.
- `extension.Content` stays the prepared-input handle, covering whole, extracted,
  exact-remainder and exhausted scopes. Preparation state remains behind it;
  there is no new `prepared` package or parallel prepared-content type.
- The canonical finished value is an opaque `layout.Box`. Its zero value is
  invalid. `BoxInfo`, `OptionalBaseline`, `Placement` and `CompositionSpec` are
  copied geometry records. A valid empty Box is constructed explicitly; neither
  zero height nor an empty child list means invalid or logically exhausted.
- The facade, currently `pagelayout/extension`, exposes the same Box and geometry record types through
  type aliases, plus checked composition functions. These are namespace exports
  of one canonical representation, not producer-specific wrappers or compatibility
  aliases. Native layout, generated paragraphs and manual assembly use that same
  value. Clients perform no import/conversion step between them.
- Core owns geometry and neutral retained associations. `pagelayout/content`
  owns source/generated origins, retained paint/paragraph/image data and logical
  coverage witnesses. The native adapter attaches copied facts and an opaque
  payload using the existing `layout.FitPayload` clone contract. A composite
  retains its children; it need not merge payloads into a global lookup table.
  No new renderer, typography, DOM or pagelayout import enters core.
- The native attachment operation is a checked adapter boundary, not a way for
  ordinary composition to submit guessed aggregate bounds. `NewRetainedBox` accepts
  copied allocation/paragraph facts and cloneable payload; `Attachment` inspects
  them and `WalkBox` exposes ordered occurrences. Ownership and validation are
  frozen here. Ordinary `CompositionSpec` contains only dimensions, baseline and children.
- Existing `LayoutService.Layout` and `Fill` keep returning `Selection`, preserving
  exact input/output/rest association. The facade exposes `Selection.Box() Box`,
  with no obsolete Fragment accessor; invalid/no-fit/exhausted
  selections return an invalid Box. `Valid`, `Rest` and `Progress` keep their
  meanings. Native `content.FitFragment` remains an internal adapter input where
  needed by existing engines; it is not another extension result category.

**Packing allocation, native spacing and physical bounds**

- A Box's local allocation is `[0,0,Width,Height]`. `Compose` uses the declared
  dimensions; packing uses child allocation dimensions. Negative finite offsets
  and overlap are valid complete output. They do not imply clipping, source
  deletion, resizing or a fit certificate.
- Native selection adaptation uses its existing published `FitFragment.Extent()`
  as the Box allocation. Keep native receiver-relative geometry unchanged;
  do not move a negative left/top edge to zero. This extent includes nonnegative
  root spacing advances and positive structural/paragraph-allocation endpoints;
  it excludes permitted text overflow. Preserve the separate signed allocation
  and content bounds and each owner's actual fit facts. Do not equate extent with
  the root border size, the offered width or the full signed bounding rectangle.
- Root margins already participate in that native extent and geometry. Manual
  packing advances by the extent once and never reapplies or collapses those
  margins. Internal CSS layout keeps its native margin behavior. A later CSS
  wrapper applies its own edges once outside the finished Box. Extracted paragraph
  Content excludes its original owner's outer box edges, as it does today.
- Example: native A has frame `[3,5,20,10]` and right/bottom margins `7/11`, giving
  extent `30×26`; B has frame `[2,4,30,15]` and right/bottom margins `6/8`, giving
  extent `38×27`. `VBox(A,B)` is `38×53`; B's frame starts at `(2,30)`. The visible
  border gap is `11+4=15`, with no new margin collapse. `HBox(A,HSpace(12),B)` is
  `80×27`; B's frame starts at `(44,4)`.
- Aggregate `AllocationBounds` encloses the parent's allocation and all retained
  structural/atomic/paragraph allocations. `ContentBounds` additionally encloses
  retained text-layout bounds; neither is an ink bound. Ordinary spacer allocation
  participates even with a zero axis. Bounds retain negative edges. Native
  owner-specific horizontal text permission never authorises structural, atomic
  or vertical overflow, or another owner's text.
- Compute bounds from retained local facts and composed placements, with float64
  intermediates and outward float32 publication. Do not translate a previously
  rounded aggregate and use it as an exact fit certificate. Actual finite fitting
  uses retained per-owner facts and published geometry, without an epsilon.
- HBox/VBox have fixed top/left alignment, preserve argument/nesting order and
  never synthesize a parent baseline. An explicitly supplied baseline must be
  finite and within `[0,Height]`, including endpoints. An absent baseline is
  canonicalized to `Present=false,Y=0`; its ignored Y does not affect geometry.

**Numeric publication**

All inputs and public geometry are float32 CSS pixels. Validate dimensions as
finite and nonnegative; offsets may be signed. For each packing child, use the
current published cursor as its origin, add its allocation dimension in float64,
then publish the next cursor upward. The final cursor is the packed main-axis
allocation; the cross axis is the maximum child allocation. This prevents a
rounded-away positive child from overlapping the next one. It can introduce only
the required representational gap; no authored gap or tolerance is added.
A strictly positive operand can disappear even in the float64 intermediate when
magnitudes differ greatly. In that case publication must still advance one
float32 step beyond the larger operand. A zero operand requires no such step.

In particular, widths `1,2^-24,2^-24` publish origins
`0,1,1+2^-23` and final width `1+2^-22`. This pins operation order rather than
assuming associative float32 sums. Nested packing uses already published child
allocations and never flattens them to recover a different sum. Explicit Compose
dimensions are retained unchanged; physical bounds are outward summaries.
Nonfinite publication, including an outward step beyond the largest finite value,
fails the whole operation rather than saturating or dropping a child.

**Ownership, identity and acceptance**

- Box construction snapshots input placements. Inspection returns copied records
  and slices; child handles share only immutable storage. Retained payloads clone
  on admission/inspection according to `FitPayload`; an immutable payload may
  share storage. Retain copied source facts, opaque qualification tokens and
  immutable render resources, not source/layout nodes, preparation sessions,
  fitters, callbacks or trial scratch. Native adaptation must detach the facts it
  needs rather than retain an entire source tree through a source-handle wrapper.
- Every native result keeps its source/preparation qualification. Two local
  BoxID=7 values from different trees remain distinct. Presentation occurrences
  are qualified by the containing composition and ordered placement path; making
  an alternative assembly does not change the child identity or consume Content.
- Logical coverage is an adapter-owned immutable witness, separate from geometry
  and from a resumable checkpoint. Source IDs alone cannot detect overlap. The
  extension facade checks overlapping claims; core geometry may be reused without
  authorising repeated source consumption. Admission/acceptance revalidates the
  claims even if a Box was assembled through a lower-level core entry point.
- Reusing a Box in alternative trials is legal. Placing the same logical coverage
  twice in one accepted assembly requires explicit repetition authority, deferred
  to BOX-EXT-08. Source-less ordinary spacers carry no source claim and can be
  reused. Zero-height sourced/generated content may still consume one logical unit.
- Retaining a Box alone keeps no exact remainder or live execution. A Selection
  intentionally retains the Content association needed for resumption. Content
  inspection and frozen Box inspection/painting survive service closure; new
  execution still requires the compatible live serialized service. Borrowed fonts
  and other rendering resources must outlive painting. No new resource `Close`
  method or automatic re-preparation is introduced on Content/Box.
- Invalid input, numeric failure, callback failure and interruption publish no
  constructed Box/Selection and preserve previous input/output. A successful
  exhaustive no-fit has a valid Selection, invalid Box, unchanged Rest and no
  progress. An exhausted input behaves similarly with exhausted Rest. Already
  yielded immutable alternatives remain valid after interruption, but a selecting
  facade publishes no provisional best. Errors preserve causes and source or
  generated-origin context; unsupported capabilities do not fall back silently.

**Preparation and staging boundaries**

Supplied text uses one neutral preparation path owned by
the content/extension facade and implemented by `preparation/typography` over
existing typography/khipu services. Input is concrete UTF-8 text, one resolved
style, explicit language/direction, whitespace/line-height settings, generated
origin and configured resources. Validation/preprocessing precedes itemization
and paragraph preparation. No fake DOM, font discovery or page-number policy
enters that backend. BOX-EXT-04 implements `content.TextRequest`,
`content.PrepareText` and the facade text service; its frozen decisions follow below.

The current pagelayout source profile is not broadened by these contracts. Native
table/image admission and paint retention must be proved in their owning later
packages; fixtures describing retained geometry do not enable source loading.
BOX-EXT-01–02 implement neutral construction; 03–04 adapt native/generated Content;
05–06 bind hooks and flow. All new Boxes remain indivisible through 06. Split
builders, repetition authorisation and table continuations are reserved for 07–08.
Append, penalties and spacer disposal remain deferred.

### BOX-EXT-01 — neutral construction delivered (2026-12-11)

`layout.Box`, copied `Info`/`Children`, checked `Compose` and structured Box errors
implement the construction subset above. Bounds traverse retained local facts
and placements with the existing numeric helpers; the structural fitter keeps
its original error classification around that shared arithmetic. Private retained
facts snapshot cloneable output, owner metrics/permissions and source tokens.
Occurrences use the containing root plus the full ordered path, preserving
identity when a nested group is reused. No checkpoint, execution service or
concrete renderer type is added to the representation.

[Runtime evidence](Extension-Exec-Roadmap.md#ext-stage-01) includes literal fixture
expectations, fractional overflow/rounding, copied ownership, private payload
lifetime and concurrent reuse. Full core tests, race tests, build and vet pass.
Public attachment/inspection of native payloads and coverage acceptance remain
03 work; this private foundation does not enable native rendering or CSS flow
embedding. The facade's location stays provisional and engines do not depend on it.

### BOX-EXT-02 — ordinary spacers and fixed packing delivered (2026-12-11)

`EmptyBox`, `HSpace` and `VSpace` construct ordinary childless allocations through
`Compose`. Variadic `HBox`/`VBox` build ordered placements from published child
allocations with the frozen top/left alignment and per-addition upward rounding.
They retain nested groups, zero-size children, baselines, payloads and overflow
facts, without applying CSS edges or re-laying out children. Empty input is valid;
invalid arguments and unpublishable packed or aggregate geometry fail atomically.

[Runtime evidence](Extension-Exec-Roadmap.md#ext-stage-02) covers all packing and
grouping fixtures, invalid dimensions/children, retained native offsets and both
axes' fractional/subnormal arithmetic. It also distinguishes nested published
allocation from a flattened sum. Full core tests, race tests, build and vet pass.
This adds no fragmentation, spacer-disposal policy or public native adapter.

## 3) Define pass boundaries and signatures

Status: all three entry points exist in `layout/`. `doc/Pass-Signatures.md`
describes intended boundaries, but signatures and types need reconciliation
with the code and `doc/Tree-Type.md`.

Remaining:

- Resolve concrete `RenderNode` versus read-only adapter interfaces.
- Align broader options/context roles and geometry coverage. Current numeric
  boundaries and typed result ownership are settled above.
- Preserve implemented 2B/3B dependency resolution: select auto widths, privately
  re-resolve descendants, then expose only definite used values to final layout.

Success: explicit inputs/outputs, no hidden dependencies, and documented pass
ownership. The proposed package split is provisional; a package reorganization
is not a prerequisite for correcting behavior.

## 4) Algorithm sketches and test outlines

Status: `doc/Pass-Algorithms.md` contains sketches; tests already exist for tree
construction, used values, and flow layout. This is no longer a pre-code phase.

Remaining: update sketches as semantics are settled and add meaningful tests
for the acceptance targets in the current checklist, including integration
across passes. Existing tests do not establish full pipeline correctness.

## 5) Complete Pass 1: BuildLayoutTree

Display migration stages 3/4 (2026-11-16): typed `RenderNode.Display` replaces
string display input. All four block/inline, flow/flow-root combinations and
subtree suppression are supported. The entry point validates a non-replaced
block flow or block flow-root root instead of forcing BoxBlock; nil/display:none
produce no tree. `LayoutNode.EstablishesBFC` records independent flow-root
interiors separately from FCBlock and outer participation. It contains child
margins and blocks through-collapse without preventing a block flow-root's own
outer margins from collapsing. Ordinary/anonymous blocks do not inherit it;
supplied-root and inline-block behavior is retained. Numeric tests cover signed
margins, empty chains, parent/sibling adjacency, normal block sizing and nested
fixed/auto atomics. Core fixtures and tytui use typed display; tytui resolves normalized values
through w3c-dom GetDisplay. Unused string accessor/tree-view APIs are removed. Previous integration evidence below
predates this input-contract change. Floats/clearance remain outside the profile.

Status: anonymous wrapping and split/hoist logic are implemented with basic
tests. Mixed-run slice ownership and empty normalization are fixed. BoxIDs now
have collision protection and regression coverage for uniqueness and stability.

Typed style/source transport (task 1), empty normalization (task 4), identity
protection (task 5), and distinct mixed runs (task 8) have regression coverage.
Anonymous wrappers use auto width, zero edges, and inherited font size.
The external tytui adapter/source lookup is integrated and tested. Broader
supported behavior remains open.

Minimal source-reference plumbing and supported typed style transport are
implemented for task 1 / M1; `doc/Tree-Type.md` documents their input rules.
General CSSDOM adapter integration remains separate; selection/caret mapping is
still deferred. Separate tytui tests now establish the bounded actual wiring.

## 6) Complete Pass 2: ResolveUsedValues

Status: edge and width resolution, side-table output, and basic context tests
exist. Auto inline-block widths/edges use explicit pending flags until intrinsic
selection and private re-resolution; unresolved width is not a resolved zero.

Fixed-width descendant contexts and explicit zero behavior are tested (3A).
Late auto-width resolution (3B) and LTR horizontal block margin distribution
(task 6, 2026-11-15) are implemented. Block margins below pending auto widths are
also pending until private descendant re-resolution. Computed styles remain
unchanged; used right margins account for the LTR width constraint. Inline-block
and vertical auto margins remain zero. See the core contract and
`layout/auto_margins_test.go`; root origin and immutable-input contracts remain.

## 7) Complete Pass 3: FlowLayout

Status: block stacking, extent-and-placement inline delegation, and geometry tables are
implemented. Typed fake adapters verify group/owner requests, full extents,
trailing space, anonymous/empty groups, and input/output error handling.

Nested parent-content-relative coordinates are fixed and regression-tested with
three-level nesting and nonzero edges (task 10, 2026-11-13).
M4 removes all node geometry writes, including atomic callbacks. Resize/failure
and concurrent-read regressions pass, including full tests, vet, and race checks.
Fixed-width recursive atomic sizing, placement and descendant resolution are
implemented (2A/3A). Bounded auto/intrinsic sizing (2B/3B) is implemented. Broader geometry
coverage remains task 7.

## 8) Execution order and completion gate

The bounded document experiment is complete; see
[Document-Layout-Integration.md](Document-Layout-Integration.md#7-bounded-integration-evidence)
and the [checklist crosswalk](Current-Checklist.md#execution-order-and-integration-crosswalk).
The completed sequence is:

1. M1: preserve styles/source references and distinct runs, normalize empty
   containers and enforce identity; tytui extracts actual normalized groups.
2. M2: implement extent/placement callbacks, explicit unit conversion and typed
   invocation-local retention with transactional document publication.
3. M3-M4: verify fake-paragraph coordinates/snapshots, then actual nested geometry,
   resize, failure recovery, accessor detachment and retained-result lifetime.
4. M5-M6: exercise synthetic typography and real-font proofs without remeasurement,
   including independent glyph controls and unchanged paragraph replay evidence.
5. 2A/3A and 2B/3B: integrate fixed and bounded auto recursive atomics through
   actual measurement -> width selection -> resolution -> final layout. Verify
   preparation reuse, signed rounding and retained proofs under both breakers.

Validation on 2026-11-15: ordinary/race suites, build and vet passed in khipu,
typography, tytui and css-box-layout, including dependency audits and adapter/
proof/replay controls. No production changes were required for stage 5 verification.
The experiment uses explicit non-auto margins and normal line-height. Remaining
core geometry/validation/cleanup tasks stay unchecked; automatic intrinsic
hyphenation, speculative trials, cross-invocation caches, expanded percentage or
baseline policies, full painting, pagination, TUI wiring and document replay are
not part of that stage's completion. Subsequent horizontal auto-margin work is
implemented for LTR normal-flow blocks, with upstream and tytui regressions;
it does not broaden outer-direction or fragmentation policies.

Finishing the document experiment does not complete the broader core roadmap.

The current phase is complete when the agreed structural, identity, used-value,
geometry, and immutability acceptance criteria have tests; a styled end-to-end
pipeline is exercised; and docs describe implemented behavior and explicit
remaining deferrals. Run `go test ./...` when validating implementation changes.
Do not infer completion from the existence of pass entry points alone.

<a id="margin-collapse-review-groups"></a>
### Margin-collapse review groups

The six implementation steps form three logical review groups. They are still
working-tree changes, not three commits or independently applicable patches.

| Review group | Main code and evidence |
|---|---|
| 1. Eligibility, contracts, and immutable summaries | `layout/interfaces.go`, `box.go`, `margin_collapse.go`; eligibility and summary tests |
| 2. Collapsed placement and geometry | `layout/layout.go`, `atomic.go`; placement/regression tests and updated coordinate expectations |
| 3. Adapter integration and documentation | Tytui `documentlayout/layout.go`, `margin_collapse_test.go`, `margin_permission_test.go`, README; core contract, checklist and integration evidence |

Group 2 depends on group 1; group 3 depends on both. Existing unrelated tytui
tracing/workbench changes are outside these review groups. No Git history or
unrelated changes were staged or rewritten during this integration.

### BOX-EXT-03 — native retention and composition delivered (2026-12-11)

The neutral attachment/traversal bridge is public and checked; source-scope tokens
have no source-tree back-reference. Native allocations retain their original local
rectangles and float64 coordinate-parent offsets; descendants are never reduced to
rounded aggregate bounds. Content adapters own detached paint/source records,
qualified coverage and typed output. Engines use native/core types only.

`Selection.Box` and facade packing now share `layout.Box`. Detached inspection
uses `content.BoxFragment` and `content.Box.SourceIdentity`; raw source-handle
identity does not join original input to detached output. Coverage checks include
structural openings/closings, paragraph ranges/completion, markers and supplied
images even at zero size. Manual spacers make no source claim. Source repetition
still requires later authority; composition never advances Content.

Explicit image resources use `content.NewImageBox` with fixed dimensions and a
cloned or immutable borrowed payload. This does not broaden HTML admission.
Neutral/typography `paint.WalkBox` reuse retained paragraph/atomic playback.
See [stage evidence](Extension-Exec-Roadmap.md#ext-stage-03) for ownership tests,
closed-service text/image proof, dependency audit and both modules' checks.

### BOX-EXT-04 — supplied-text preparation delivered (2026-12-12)

The API accepts a concrete Go string, one resolved `textstyle.Style` and a named
`GeneratedOrigin` with an optional template identity token. The neutral content
adapter owns UTF-8/style validation and shared normal/pre whitespace processing;
the existing typography adapter owns itemization, configured-font selection and
paragraph preparation. Native paragraph scaffolding carries no DOM nodes or HTML
source IDs. Generated ranges refer to the supplied string; template association
does not claim substituted bytes or authorize repetition.

`extension.NewTextService` borrows a compatible Preparer/GroupFitter and returns
`LayoutService`; `PrepareText` yields ordinary paragraph Content. The service
owns these preparation sessions, releases them in reverse order, and preserves
cleanup causes. Existing `NewLayoutService` keeps its borrowed-session contract.
All shared execution remains serialized. Finished Boxes retain copied origin,
paint, coverage and borrowed fonts, without preparation or resumption authority.

The initial profile is single-style LTR/RTL, normal/isolate bidi, normal/pre
whitespace, normal line height and none/manual hyphenation through configured
services. Pre tabs expand to four spaces; no HTML parser preprocessing occurs.
Cord/styled text is internal to preparation. Placeholder resolution, page context,
mixed-style inputs remain later work; BOX-EXT-05 implements scoped hooks below. Core runtime and the dependency
direction are unchanged; the facade's module location stays provisional.
See [stage evidence](Extension-Exec-Roadmap.md#ext-stage-04).

### BOX-EXT-05 — placeholder support deferred (2026-12-12)

BOX-EXT-05 covers scoped Content producers, complete container formatters and
their execution/ownership contracts. Producers can reuse admitted Content or
prepare concrete strings with explicit styles through BOX-EXT-04. Placeholder
binding, interpolation, captured placeholder styling and page-context value
binding are excluded from this stage and the first extension release.

Revisit those features within the broader Typst-inspired concept requested by
the user. Its API and evaluation model remain open; no later BOX-EXT stage is
assigned implicitly. Track the work in the
[extension future tasks](Extension-Exec-Roadmap.md#future-tasks). Existing supplied
text preparation and the producer/formatter-to-flow dependency remain unchanged.

### BOX-EXT-05 — scoped producer/formatter execution delivered (2026-12-12)

Immutable producer/container declarations carry an opaque core Capability and
copied input associations. Names are diagnostic, not identity. Execution config
copies per-run bindings and borrows compatible layout/text services. Callback
objects live only in execution; produced Content records its immutable producer
capability, and finished Boxes retain no callback or executor.

Engine-facing contracts use core/native types: `layout.ContainerExecutor` and
`content.ProducerExecutor`, whose result is a snapshot/root/exact-checkpoint
`PreparedInput`. This is a data bridge, not another public Content abstraction.
The facade implements the contracts and application code injects it. No engine
imports the facade; its module placement remains provisional.

Each invocation reserves configured services, but holds no paragraph-session
borrow across callbacks. Scoped services admit exact inputs and extracted child
scopes, expire on return, and reject re-entry/cycles. Producers may prepare concrete
text or reuse admitted Content; string parameters are copied uninterpreted values.
Failed nested production rolls back only newly created preparations, in reverse
order, preserving cleanup causes. Successful preparation belongs to the host's
text service. Closing the executor never closes borrowed layout/text services.

A complete formatter must place an intact issued complete Box for every required
input, including empty inputs. Repeated trials are alternatives, not extra
consumption. Distinct occurrence matching and existing coverage checks reject
omissions, substitutions, unissued native output and undeclared duplication,
including assemblies made through lower-level APIs. This does not derive parent
Selections or advance flow. Intrinsic execution has measurement-only services,
requires a provider and validates finite min/max; fixed Boxes use allocation width.

One MaxWork budget spans each top-level invocation and its nested hook/service
calls, fitting steps and intrinsic checkpoints. Local MaxSteps remains separate.
Scoped errors are sticky; swallowing one cannot publish success. Cancellation is
cooperative, not preemption of arbitrary callback code or a CPU-time budget.
Placeholders remain deferred; CSS/flow integration follows in BOX-EXT-06.
See [evidence](Extension-Exec-Roadmap.md#ext-stage-05).

### BOX-EXT-06 — indivisible custom flow delivered (2026-12-12)

Core uses explicit CustomBlock descriptors and BoxCustom normalization, never a
replaced-image, table or ordinary-block disguise. Fixed geometry and formatter
capabilities stay immutable; logical child identities survive normalization.
CSS resolves the static wrapper; responsive output must match its interior width.
Containment prevents inner margin collapse. Each custom entry is one fitting
operation with frozen replay and exact zero-height progress. BoxFits restores
all structural bounds and exact-owner text exceptions without overflow tolerance.

Content owns Block admission, FitBlocks and detached wrapper paint/source facts.
The facade keeps Content/Box/Selection, adding NewBoxContent, NewContainerContent
and Execution.Layout/Fill. Content.FlowBlock exports only the native payload.
Root pagelayout owns a bounded BlockFlow over Register[content.Block], with
speculative prefix selection and exact-version Accept. Applying a selection to
an advanced state fails; branching again from the original immutable version is
legal. No generic-register policy or engine-to-facade import was added.

The bridge does not change source-document Pagination, spans, activation, search,
dynamic-template constraints or HTML loading. Prepared native input enters a
formatter, or is explicitly completed and admitted as fixed geometry. It never
gets a guessed continuation. New composites remain indivisible; placeholders,
penalties, spacer disposal and table-header repetition remain deferred.
See [stage evidence and rendering proof](Extension-Exec-Roadmap.md#ext-stage-06).

### BOX-EXT-07 — shallow fragmentation delivered (2026-12-12)

`WithVerticalBreaks` explicitly annotates undecorated vertical assemblies. The
built-in capability admits immediate-child boundaries without standalone spacers;
nested groups remain intact even when independently annotated. Checked opaque
cuts bind exact input, prefix, remainder and logical progress. The remainder Box
itself is continuation authority, retaining fixed width and child geometry but no
execution service. Arbitrary split callbacks and authorized table repetition are
BOX-EXT-08 work; no callback registry is introduced here.

Structural custom fitting uses actual local budgets, then checks final enclosing
geometry and first/last CSS edges. Exact custom remainders survive projection,
measurement and changed-width resumption without reformatting. Content exposes
all alternatives and selects only after exhaustive success. Persistent flow keeps
partial remainder entries at its head and checks exact-version acceptance.
Count means completed entries; Progress also includes partial/zero-height units.
Detached custom-unit claims reject duplicate middle fragments while allowing
adjacent fragments to compose. No placeholder, penalty or spacer-disposal policy
was added. See [tests and proof](Extension-Exec-Roadmap.md#ext-stage-07).

### BOX-EXT-08 — repeated-header tables delivered (2026-12-12)

Freeze native table inspection through `SnapshotTable` and retained `content.Table`:
whole-table column allocation, completed header/row/cell subtrees and original
source paint remain fixed. `NewTableContent` / `NewTableBlock` explicitly opt in;
ordinary tables stay indivisible. `TableBreakSpec.Groups` declares consecutive row
counts, independent of incidental thead/tbody wrappers. Initial admission requires
separate borders, top-aligned inline-only rectangular cells, auto layout and a
body row; row/group paint stays transparent/zero-edge. Spans/collapse remain deferred.

The generic `FragmentSequence` owns prefix, units, declared cuts, fixed tracks and
opaque identity. `SplitAt` seals exact prefix/remainder pairs. Per-run fragmenter
bindings implement an engine-owned interface; core checks ownership, fit and
exhaustion. No facade dependency or callback enters immutable output. Repeated
headers reuse the same Box subtree with fresh occurrence paths. Native authorization
binds the exact prefix to one sequence; only continuation presentation suppresses
its logical claims. Owning header events and undeclared duplication fail.

Spacing/header height counts on every fragment; CSS opening/closing edges follow
first/last fragments. Direct/flow paths retain exact grouped suffixes and can resume
after preparation closes without reflow. Numeric, fractional, interruption and
three-region real-font proofs pass, including source coverage, fixed columns and
paint after all services close. Both modules pass tests/race/build/vet and production
import inspection. [Stage evidence](Extension-Exec-Roadmap.md#ext-stage-08) records
APIs, cases and the inspected SVG. Design stage 3 is complete; source-document
pagination/activation/search and the deferred placeholder concept remain separate.

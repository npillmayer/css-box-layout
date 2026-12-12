# Current Checklist

Working implementation and validation checklist, reviewed against `layout/` on
2026-11-02; core M4 verified 2026-11-13; bounded cross-module integration
verified through stage 5 on 2026-11-15. See
[the evidence crosswalk](Document-Layout-Integration.md#7-bounded-integration-evidence).
This is a planning artifact, not the algorithm contract.
`doc/CSS-Algo-Overview.md` is authoritative; frozen decisions are recorded in
`doc/Exec-Roadmap.md`. Unchecked tasks below remain open.

- [x] BOX-EXT-00: shared Content/Box ownership, target signatures, native root
  allocation/spacing, copied inspection, input/lifetime matrices and independent
  fixture expectations frozen across core and pagelayout (2026-12-11). The checker
  passes 40 core and 22 adapter contract records; documentation checks pass.
  That stage changed no runtime API. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-00) and
  [fixture scope](../layout/testdata/extension/README.md).

- [x] BOX-EXT-01: immutable `layout.Box`, checked `Compose`, copied inspection,
  signed descendant bounds, structured failures and private retained payload/source
  qualification (2026-12-11). Composition/baseline/rejection fixtures, numeric
  edge cases, nested occurrence identity, ownership and concurrent reuse pass.
  Full tests, race tests, build and vet pass. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-01).

- [x] BOX-EXT-02: `EmptyBox`, `HSpace`, `VSpace` and fixed variadic `HBox`/`VBox`
  through checked composition (2026-12-11). Packing/grouping fixtures, atomic
  failures, fractional/subnormal publication on both axes, retained overflow,
  baselines, native offsets and input ownership pass. Full tests, race tests,
  build and vet pass. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-02).

- [x] BOX-EXT-03: public neutral retention/traversal, native `Selection.Box`, facade
  composition, qualified logical coverage, detached source/paint ownership and
  retained text/image painting (2026-12-11). Both modules pass full tests, race
  tests, build and vet; the closed-service SVG proof was visually inspected.
  Engine imports remain facade-independent. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-03).

- [x] BOX-EXT-04: string/resolved-style preparation into shared Content, explicit
  generated origins, owned text-service lifecycle and retained mixed SVG proof
  (2026-12-12). Real-font parity, two-width reuse, exact remainders and failure
  tests pass; full pagelayout tests/race/build/vet and core checks pass. Design
  stage 1 is complete. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-04).

- [x] BOX-EXT-05: immutable extension capabilities, native engine contracts,
  per-run producer/formatter bindings, temporary services, complete-child coverage,
  optional intrinsic sizing, shared work limits and producer rollback (2026-12-12).
  Core and pagelayout tests/race/build/vet pass, including real-font two-width
  execution and retained rendering after closure. Engine imports remain facade
  independent; placeholders are deferred. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-05).
- [x] BOX-EXT-06: typed custom block admission, CSS wrapper layout, whole-box
  fitting, shared Content/direct filling, native persistent flow acceptance and
  frozen two-width rendering proof (2026-12-12). First extension release complete;
  source-document span/search integration remains separate.
- [x] BOX-EXT-07: explicit shallow cuts, checked alternatives, fixed exact remainders,
  exhaustive direct/flow enumeration and three-region continuation (2026-12-12).
  Nested groups keep together; spacer-adjacent cuts stay excluded. Core and
  pagelayout tests/race/build/vet pass; the closed-service split rendering proof
  was inspected. See [stage evidence](Extension-Exec-Roadmap.md#ext-stage-07).

- [x] BOX-EXT-08: bounded native table admission/retention, copied row/column
  facts, client fragmenter binding and explicitly authorized repeated headers
  (2026-12-12). Fixed subtrees/columns survive exact multi-region continuation;
  groups keep together and owning header events fail. Both modules pass
  tests/race/build/vet; direct/flow and real-font proof agree, including spacing,
  split decoration and painting after closure. Design stage 3 is complete. See
  [stage evidence](Extension-Exec-Roadmap.md#ext-stage-08).

- [x] BOX-TABLE-00: frozen core table roles, spacing, allocation/publication,
  validation and stage gates; 70 acceptance cases and an independent checker
  (2026-12-10). This stage added no runtime API. See the
  [stage evidence](Tables-Exec-Roadmap.md#table-stage-00)
  and [fixtures](../layout/testdata/tables/README.md).
- [x] BOX-TABLE-01: typed table construction, strict shape/content validation,
  copied spacing metadata, cell groups, provenance and pending-execution gates
  (2026-12-10). Structural/rejection fixtures and manual-input regressions pass,
  along with full tests, race tests, build and vet. See
  [stage evidence](Tables-Exec-Roadmap.md#table-stage-01).
- [x] BOX-TABLE-02: recursive table intrinsics, resolved px/em edges/spacing and
  explicitly pending grid/cell widths (2026-12-10). Intrinsic portions of all
  width/content fixtures and all spacing fixtures pass, with resolution, failure,
  ownership and concurrent-reuse regressions. Full tests, race tests, build and
  vet pass. See [stage evidence](Tables-Exec-Roadmap.md#table-stage-02).
- [x] BOX-TABLE-03: private shared column allocation, inward cell receivers,
  descendant re-resolution and late table margins (2026-12-10). All width and
  receiver fixtures pass, with fractional enclosure/overflow, cache, failure,
  cancellation and ownership regressions. Full tests, race tests, build and vet
  pass. Public layout followed in BOX-TABLE-04 below. See
  [stage evidence](Tables-Exec-Roadmap.md#table-stage-03).
- [x] BOX-TABLE-04: whole-tree cell layout, shared row heights and structural
  geometry (2026-12-10). Complete table/geometry fixtures, margin and marker
  barriers, fractional publication, resize/failure and concurrent ownership
  regressions pass. Full tests, race tests, build and vet pass; public flow is
  enabled; fixed layout remains unsupported and fitting follows below. See
  [stage evidence](Tables-Exec-Roadmap.md#table-stage-04).
- [x] BOX-TABLE-05: indivisible core fitting, complete cell output and frozen
  geometry replay (2026-12-10). Before/after cuts, strict bounds, changed-width
  retries, whole-table scopes, exact remaining intrinsics, marker consumption,
  error/limit/cancellation and ownership regressions pass. The public core example,
  full tests, race tests, build, vet and fixture checker pass. See
  [stage evidence](Tables-Exec-Roadmap.md#table-stage-05).
- [x] BOX-TABLE-06: real GFM continuous-flow proof through w3c-dom and tytui
  (2026-12-10), with checked shared CSS values, adapter rejection, real fonts,
  cell alignment, retained decoration and inspected SVGs at two widths. Core/DOM
  full release checks and affected consumer ordinary/race tests, build and vet
  pass. Core gains no sibling dependency; consumer pagination remains outside
  this profile. See [stage evidence](Tables-Exec-Roadmap.md#table-stage-06).

- [x] BOX-SHIP-01: detached normalization boundaries and explicit omission dispositions; split/hoist, empty, suppressed, text and lifetime tests.
- [x] BOX-SHIP-02: structural finite-height alternatives and exact open-container/paragraph continuation; synthetic conservation, changed-width, zero-height, stop/limit/failure and payload-lifetime tests.
- [x] BOX-SHIP-03: used geometry, signed margin/edge handling, inline atomics and fragment paint in finite-height fitting.
- [x] BOX-LIST-00: accepted typed/geometry contract and numeric fixture data (2026-12-07).
- [x] BOX-LIST-01: markerless static block-flow items, validation and snapshot/control regressions.
- [x] BOX-LIST-02: outside marker identities, metrics and whole-tree geometry.
- [x] BOX-LIST-03: inside generated leaves, paragraph metrics/placements and intrinsics.
- [x] BOX-LIST-04: visible-marker fitting, exact consumption, scopes and replay.
- [x] BOX-LIST-05: consistency audit, public examples and release checks; see
  [the implementation gates](#unordered-list-checklist).

## Established requirements

- Identity: `BoxID` is unique per box, including anonymous boxes and split
  fragments; `NodeID` maps back to the source and may be shared by fragments.
  Side tables use `BoxID`. IDs remain stable across passes; dropping empty text
  must not destabilize other IDs.
- Structure: `LayoutNode` carries box kind, style, ordered children, and a text
  reference for text leaves. Typed style transport and anonymous style rules are
  implemented; see `doc/Tree-Type.md` for the adapter input contract.
- Text: stable `TextSourceID`, non-empty `[Start,End)` byte ranges with `uint64`
  offsets. Empty ranges are dropped during construction. Supplied source
  references are preserved; nonempty text without a reference is rejected.
  External source storage/lookup and selection/caret mapping remain separate.
- Used values: margins, padding, borders, and content widths live in
  `UsedValuesTable[BoxID]`, with resolved lengths in pixels. Percent values use
  0..1. Code and the refreshed signature documentation use `float32`; the integration
  conversion policy is settled: independently round CSS primitives to DU using
  round(px * 49152), check signed sums, retain paragraph float64 big points and
  preserve CSS-owned border dimensions. Task 9 has integration rounding tests.
- Results: `LayoutResult.Root` shares the immutable structural tree;
  `LayoutGeometryTable[BoxID]` is fresh per invocation and exclusively owns
  derived geometry. No node mirrors remain. Published trees, styles, and result
  tables are read-only by ownership contract, not enforced by Go.
- Coordinates: Frame is the border box, Content is the content box, both relative
  to the parent content box; root origin is (0,0). Margins are separate.
- Empty block containers receive one empty `BoxAnonymousInline` child. This is
  implemented by normalization and covered by empty-container regressions.
- Inline layout returns extent plus placements of core-owned atomic boxes, not
  lines. H sets consumed content height;
  paragraph lines/baselines/glyphs stay in an invocation-local typed adapter table
  keyed by group BoxID with owner BoxID, including anonymous owners. Core line
  storage and opaque payloads are removed; see task 9.
- Atomic sizing returns border-box dimensions. An inline-block participates as
  atomic inline content and establishes a block container internally.

## Execution order and integration crosswalk

Task numbers are stable references, not execution order. The bounded document
experiment in [Document-Layout-Integration.md](Document-Layout-Integration.md) is
complete, including the real adapter. The crosswalk distinguishes that evidence
from broader unchecked core tasks; it does not declare the entire core complete.

| Stage | Checklist tasks | Integration milestone | Gate / owner |
|---|---|---|---|
| Preserve document input and normalized groups | 1, 8, 4, 5 | M1 | Core fixes and tests; tytui supplies the adapter fixture |
| Implement paragraph boundary | 9 and relevant parts of 7 | M2 | Core and actual tytui conversion/publication verified |
| Implement accepted boundary and prove placement | 9, 10 | M2-M3 | Core fake controls plus independent tytui geometry oracles |
| Prove resize and snapshots | 11 | M4 | Core immutability plus tytui publication/retention checks |
| Connect paragraph implementations and proof | Accepted boundary, 7 follow-through | M5-M6 | Synthetic and real-font tytui integration verified; fixes stay upstream |
| Fixed-width recursive inline-block extension | 2A, 3A, relevant 7 | Separate core/adapter track | Core controls plus real fixed-width document proof verified |
| Bounded auto sizing | 2B, 3B | Implemented and integrated | Actual nested measurement, geometry, lifetime and retained proofs verified |
| Broader cleanup/policies | Remaining 6 and 7 | Deferred/open | No speculative-call or general CSS completion claim |

Task 9 core changes, real adapter conversion and publication are verified.
M3-M4 establish extent-based flow; task 2A adds atomic placements;
general dead-code cleanup did not block the original fixture with explicit
non-auto margins. LTR horizontal block margin distribution is now implemented
and covered by separate core and tytui regressions.

## Implementation tasks

### Completed display migration (2026-11-16)

- [x] Add typed Display input with explicit outer/inner axes and suppression.
- [x] Validate root and descendant input; reject legacy strings, missing/invalid
  display, and implicit root blockification. Nil/display:none yields no tree.
- [x] Migrate core fixtures; cover classification, error identity, root kinds,
  text display, replaced leaves, suppression, and block flow-root construction.
- [x] Stage 4: record `EstablishesBFC` independently of outer block participation
  and FCBlock. Contain descendant margins and prevent empty through-collapse;
  preserve outer parent/sibling collapse, internal sibling collapse, normal block
  sizing, supplied-root containment and inline-block behavior.
- [x] Cover positive/negative margins, empty descendant chains, nested flow-roots,
  split/hoist and anonymous wrappers, fixed/auto atomics, resize and failed-result
  isolation with numeric regressions. Floats and clearance remain deferred.
- [x] Migrate tytui to GetDisplay and typed display input. Its integration tests
  cover normalization, cascade errors, flow-root margins and retained proofs.

### 1. Preserve styles and source references - immediate / M1

- [x] Carry typed render styles into `LayoutNode.Style`, including split inline
  fragments; define anonymous-box style handling.
- [x] Accept and preserve adapter-supplied text-source IDs/ranges; define the
  supported typed-value subset and block-root input convention. NodeID and TextRef
  provide explicit keys into adapter-owned source/style storage.
- [x] Wire external source/style lookup in tytui; this integration work is not
  a new CSS parsing or text-storage subsystem in the core.
- Implemented: RenderNode.Style/Text are copied; source font-size inheritance
  survives hoisting; anonymous wrappers inherit font size but not edges/width.
  Own-font em resolution is corrected. Known string box values, invalid typed
  lengths, missing nonempty text references, and reversed ranges report errors.
- Verified: group widths 240/120/240px, preserved source ranges, split styles,
  anonymous defaults, input snapshot isolation, and error cases. Full tests and
  vet pass. General CSSDOM adapters and actual source storage stay external.
- Acceptance: build -> resolve tests preserve widths, margins, padding, and
  borders; split fragments retain their source style and anonymous boxes follow
  the documented style rules. Distinct text nodes remain identifiable through
  normalization; the shared sample resolves group widths 240/120/240px. No
  selection/caret subsystem or general CSSDOM adapter is required to prove this.

### 2. Recursive inline-block sizing and placement - fixed-width first

Core-owned atomic layout and the task-2A API are implemented and integrated with
tytui/typography. Bounded auto/intrinsic sizing is implemented under task 2B.

#### 2A. Fixed-width implementation sequence (with 3A) - core complete

1. [x] Implement RealizedAtomicsView.Lookup(BoxID), one view per group, and
   InlineResult{Extent, Atomics}; remove external AtomicSizer. Adapter-local whatsit
   handles map back to existing BoxID. Paragraph payloads remain adapter-owned.
2. [x] Test two nested atomic boundaries beneath ordinary inline spans, including
   internal block stacks, source separation, inner-before-outer calls, and no
   external reentrancy. Separate IsBlockLevel from IsBlockContainer.
3. [x] Recursively lay out fixed-pixel atomics, including zero, before delegation;
   use correct descendant widths/edges. BOX-SHIP-03 adds em and definite-basis
   percentages; unknown-auto percentage dependencies still fail explicitly.
   Definite widths require no intrinsic calls or line-width clamping.
4. [x] Apply validated placements using RelativeTo, preserving descendant-local
   rectangles and adding no second margin. Test local whatsit handles, lookup
   copies, missing/duplicate/foreign/unknown IDs, non-finite coordinates, valid
   negative positions, and zero-sized items. Existing extent tests use a test-only
   wrapper; production adapters must migrate to InlineResult.
5. [x] Verify composed origins, margin/border/padding accounting, sibling movement,
   fixed-width overflow on resize, inner failure suppressing outer delegation,
   unchanged inputs/old snapshots, and deterministic recovery. Full tests, vet,
   and race checks pass.

The fake P breaks between input items, never within whatsits; an oversized item
on an empty line overflows. Bottom margin edges align to the line baseline. Real
P encoding, source mapping, font layout and publication have separate tytui tests
and fixed/auto real-font proofs; the fake tests alone do not establish those facts.

#### 2B. Auto width through intrinsic bounds - core implemented

- [x] Implement MeasureInline, IntrinsicWidths, BoxID-keyed IntrinsicAtomicsView,
  and edges-only ResolvedEdgesView. Remove MaxContentWidth and InlineIntrinsic.
- [x] Measure nested atomic boundaries before outer groups; combine block child
  contributions by maximum. Fixed atomics have equal border bounds; auto bounds
  derive from content. Add borders/padding and margins once at their own boundary.
- [x] Select min(max(minContent, availableContent), maxContent) against containing
  block content width minus own horizontal edges/margins, clamped to zero.
- [x] Validate missing services, unresolved edges/percentage dependencies, invalid
  bounds, zero/empty content, min-content overflow, mandatory-break fake metrics,
  nested fixed/auto items and definite percentage bases.
- [x] Keep measurement separate from final layout and publication. Tests cover
  ordered measurement/final calls, view copies, errors before final delegation,
  snapshot preservation, resize, deterministic recovery, and concurrent read-only
  inputs. Full tests, vet and race checks pass.

Real typography measurement stays external to CSS core and is now connected in
tytui. Fake measurers define explicit metrics; separate scheduling/geometry and
real-font tests establish integration (pipeline stages 5A–5D).
No speculative layouts or cross-invocation cache is introduced. Keep the existing
bounded alignment policy; full baseline behavior remains separate work.

### 3. Resolve inline-block descendant widths - paired with task 2

#### 3A. Fixed-width prerequisite - implemented

- [x] Resolve descendants against each inline-block's content width, preserving
  that basis through ordinary inline wrappers.
- [x] Verify nested fixed widths, percentage block widths/edges, and explicit-zero
  containing width before inner paragraph calls, without mutating inputs.

#### 3B. Late width determination - core implemented

- [x] Add WidthPending/EdgesPending state to UsedValues; unresolved auto width and
  dependent percentages cannot masquerade as resolved zero.
- [x] Expose only independently resolved BoxEdges during measurement. Reject
  percentage edges or contributing widths needing an unknown auto basis. Do not
  solve cyclic percentages or silently evaluate them against zero.
- [x] Copy used values per invocation, choose auto width, and re-resolve descendants
  against the chosen width. All pending resolution completes before any final
  LayoutInline call; trees, caller tables and published snapshots remain unchanged.
- [x] Test nested auto/fixed boundaries, definite percentage bases, border/margin
  accounting, min-content overflow, zero width, resize and error recovery.
- Acceptance met for the bounded subset: measure bounds -> select width -> resolve
  descendants -> one final layout. Full CSS intrinsic/cyclic-percentage semantics,
  speculative acceptance and global caching remain deferred.

### 4. Enforce empty-container normalization - immediate / M1

- [x] Return an empty `BoxAnonymousInline` wrapper for empty block containers.
- Verified: block and inline-block containers with no children, empty text, or
  hidden children retain an empty wrapper with deterministic identity. A built
  empty root delegates inline layout at its content width and gets zero height
  from an empty result. `go test ./...` passes.
- Acceptance: empty elements, empty text, and children removed by `display:none`
  produce the required structure, including inside inline-blocks. Verify that
  an empty fake result produces zero height under the current contract. Task 9 now supports an explicit nonzero reserved extent for empty paragraphs.

### 5. Strengthen identity guarantees - immediate / M1

- [x] Safeguard arithmetic BoxID generation against collisions and counter
  wraparound; document which structural edits preserve identity.
- Implemented: a build-local allocated-ID set and deterministic linear probing
  protect parent/order-derived candidates; zero is reserved and allocation
  ordinals use uint64. Probe and ordinal wraparound cannot reuse an allocated ID.
- Verified: concrete tree collision, old uint32 boundary, uint64 wraparound,
  nested/split/anonymous boxes, identical rebuilds, omitted empty text, and
  pass-to-pass stability. `go test ./...` and `go vet ./...` pass.
- Scope: uniqueness is per build. Equal allocation sequences produce equal IDs;
  arbitrary insertions, removals, reordering, or display changes may change IDs.
  NodeID remains the source association; BoxID alone is not a cross-document key.
- Acceptance: unique IDs in nested trees and split fragments, deterministic
  rebuilds, stable IDs across passes, and unchanged IDs when empty text is
  omitted. Check anonymous identity derivation against the roadmap.

### 6. Resolve unused abstractions and incomplete behavior - scoped cleanup

- [x] Remove the unused `glyphing` package and its superseded line/glyph result
  sketches. No imports were found in this repository or the local Go repositories
  searched; unknown external consumers may need migration. Concrete paragraph
  results remain adapter-owned; no replacement core package is introduced.

- [ ] Audit repository-wide references to `BoxMetrics` before removing or integrating them. Lack of internal use alone
  does not establish that an exported API can be removed safely.
- [ ] Define the role of unused `BuildOptions`, `LayoutOptions`, and
  `LayoutContext`; remove unnecessary internal parameters where appropriate.
- [x] Implement horizontal auto-margin distribution for LTR normal-flow blocks.
  One/two auto margins absorb positive free space after widths and edges;
  auto-width margins stay zero, and overflow/all-fixed constraints resolve the
  right margin. Inline-block auto margins remain zero. Descendant block margins
  stay pending until the containing auto width is chosen, then resolve privately.
  `layout/auto_margins_test.go` covers units, signed margins, zero/overflow,
  fractional rounding, intrinsic sizing, callback values and snapshot lifetime.
  `tytui/documentlayout/auto_margin_test.go` exercises the same boundary through
  real paragraph layout under both breakers. Existing used-value tests now assert
  distributed margins and LTR right-margin correction rather than the old zeros.
- Acceptance: retained abstractions have documented purposes, removals account
  for callers, and focused tests specify auto-margin behavior. Record any new
  semantic deferral in the contract and roadmap.

### 7. Reconcile architecture documentation - alongside affected decisions

- [ ] Align actual signatures, adapter boundaries, numeric types, and result
  representation across the contract, signature sketches, and package README.
- [x] Document task 11 ownership: structural inputs remain read-only; fresh
  result tables exclusively own geometry, with no node mirrors.
- B3 wording is now clarified in the core contract. Remaining work:
- [x] Separate IsBlockLevel (outer block flow) from IsBlockContainer (including
  atomic inline-block interiors) in resolution and container dispatch.
- [ ] Define which nodes require geometry entries; inline delegation currently
  does not populate geometry for ordinary inline/text nodes or the inline root.
- Acceptance: one consistent description of the implemented pipeline, with
  explicit remaining deferrals. The proposed package split remains provisional;
  keeping the passes in `layout/` is not itself a correctness defect.

### 8. Preserve distinct mixed inline runs - immediate / M1

- [x] Fix retained child slices sharing storage with the reused inline-run buffer.
- [x] Add a regression for text / block / text and unequal-length multiple runs.
- Evidence: the integration probe produced source IDs 4/4 instead of 2/4.
- Completed: each retained run owns a copied child slice. Four table-driven
  BuildLayoutTree cases failed before the fix and pass after it; `go test ./...`
  passes. Style transport remains task 1.
- Acceptance: all runs retain their own ordered children and source/style data;
  no later construction changes an earlier group.

### 9. Paragraph collaboration boundary - core complete / M2

- [x] Return only finite nonnegative overall extent, including trailing space
  and optional empty-group height; distinguish layout height from ink bounds.
- [x] Select typed invocation-local adapter retention by Group.BoxID with OwnerID,
  including anonymous groups. Remove core line tables and opaque payloads.
- [x] Provide definite CSS-pixel ContentWidth and read-only used-values access;
  source/style lookup remains explicit adapter state; baselines stay in P.
- [x] Validate missing/invalid used values before callbacks, invalid extents,
  and wrapped adapter failures. Return nil LayoutResult on failure.
- [x] Update core contracts/signatures and prove behavior with typed fake adapters.
- [x] Implement real unit conversion/rounding and snapshot publication in tytui;
  core input immutability is implemented and tested under task 11.
- Acceptance: full extent flows without line summaries; typed results stay outside
  core. Fake tests pass for all three groups, trailing space, zero-width empty
  groups, and errors. The actual paragraph engine is wired and verified by
`geometry_test.go`, `nested_geometry_test.go` and `lifetime_test.go` in tytui.

### 10. Correct outer coordinates and prove fake-paragraph placement - M3

- [x] Fix child positions to be relative to parent content, without adding the
  parent's own Content offset again.
- [x] Test widths 240/120/240px and supplied heights 24/36/12px: origins
  (0,0), (0,24), (0,60), root content height 72px.
- [x] Add three-level nesting with padding, borders, and additive margins.
- Verified 2026-11-13: exact local Frame/Content rectangles, signed horizontal
  margins, sibling order, available widths, and once-only document transforms.
  Changing root edges leaves descendant local geometry unchanged. Regression
  failed before the fix; full tests and vet pass.
- Acceptance: independently specified positions match; paragraph-local lines
  are not restacked and parent transforms are applied exactly once.

### 11. Preserve snapshots through resize and errors - core complete / M4

- [x] Remove input-node geometry mutation, including atomic-sizing callbacks.
  Geometry lives only in fresh result tables; results share the structural root.
- [x] Recompute used values for a 120px -> 90px width change; use a fake whose
  height changes, and verify following siblings move by that height difference.
- [x] Verify a failed run leaves the previous successful result usable, including
  invocation-local typed paragraph retention and paint in a fake document adapter.
- [x] Exercise complete document publication with the actual tytui adapter
  through both breakers, nested resize/failure recovery and retained proofs.
- Verified 2026-11-13: root constraints 240px -> 180px change G2 width 120px ->
  90px, H2 36px -> 48px, G3 Y 60px -> 72px, and root height 72px -> 84px.
  Failure after an earlier successful callback preserves old results; a later
  successful rerun is deterministic. Shared read-only inputs support concurrent
  flows. Full tests, vet, and race checks pass.
- Ownership: caller and callbacks must not mutate shared trees/styles or published
  tables. New style/structure requires a new tree; resized constraints require
  fresh used values, not a new tree. No caching or defensive deep copy is added.
- Acceptance: old geometry and Root remain consistent; retained paragraph data
  stays valid. Core owns layout purity; tytui owns atomic publication of its
  complete document result. Separate tytui stage 5C/5D tests prove real wiring;
  shared resolvers/prepared owners still require serialized operations.

## Margin-collapse implementation

Accepted scope: [core contract](CSS-Algo-Overview.md#margin-collapse-contract).
This sequence tracks the margin-collapse plan separately from the numbered
pipeline tasks above; checked scope does not imply implemented behavior.

- [x] Step 1: define supported rules, examples, boundaries, and deferrals
  (2026-11-16; documentation only).
- [x] Step 2: make formatting-context and inline collapse eligibility explicit
  (2026-11-16). Core distinguishes supplied root/flow-root/inline-block boundaries from
  ordinary FCBlock containers; inline permission defaults conservatively and
  contradictory height/atomic declarations fail. Eligibility, nested barriers,
  collapsed stacking, and input preservation are covered by core tests. Actual
  consuming-adapter migration is verified under step 6.
- [x] Step 3: add immutable adjoining-margin summaries (2026-11-16). Pure strut
  operations retain signed extrema; recursive summaries include leading/trailing
  groups, eligibility, and completed border dimensions used by atomic realization.
  Tests cover merge grouping/order, nested through chains, internal-gap isolation,
  containment/edge barriers, unchanged inputs, and repeatability.
- [x] Step 4: replace additive stacking with deferred placement and correct
  content-height accounting (2026-11-16). Pending groups, through-box origins,
  edge containment, nonnegative heights, and coordinate overflow are implemented.
  Focused geometry tests and updated existing expectations pass; atomic sizing
  consumes collapsed dimensions without repeated inline callbacks.
- [x] Step 5: broaden the geometry regression audit (2026-11-16).
  `layout/margin_regression_test.go` covers anonymous inline-run owners with
  ignorable, zero-height separating, and reserved-space output; resolved
  auto/percent/em margins across resize; late intrinsic width selection; all
  open/padding/border parent edge combinations; and late failure followed by
  concurrent replay. Assertions include positions, parent heights, callback
  order/counts, coordinate ownership, input preservation, and retained snapshots.
  Step 4 covers empty-box origins and updated stacking expectations;
  `margin_summary_test.go` covers strut algebra and recursive groups. No runtime
  changes were needed for this audit. Ordinary/race suites, build, and vet pass.
- [x] Step 6: consuming adapter migrated and cross-module checks verified
  (2026-11-16). Tytui grants permission only for line-free, zero-height, atom-free
  results. Empty CSS-processed paragraphs now produce no separating line. Both breakers,
  synthetic/real fonts, auto atomic interiors, resize/replay and retained SVG
  proofs are covered. See [integration evidence](Document-Layout-Integration.md#7-bounded-integration-evidence)
  and the [three review groups](Exec-Roadmap.md#margin-collapse-review-groups).

<a id="fixed-layout-checklist"></a>
## Fixed-layout client branch — PRs 1/2/3 implemented

Scope and sequence: [roadmap](Exec-Roadmap.md#fixed-layout-plan).
PR 1 coverage: `position_test.go`, `position_flow_test.go`, and the external-package
`ExampleBuildLayoutTrees`. Full ordinary/race suites, build and vet passed.
PR 2 coverage: `fixed_sizing_test.go` and `fixed_validation_test.go`; full ordinary/
race suites, build and vet passed. PR 3 coverage: `fixed_layout_test.go`,
`fixed_layout_lifecycle_test.go`, and the external-package `ExampleFixedLayout`.
PR 3 full ordinary/race suites, build and vet passed on 2026-11-20.
Public API: [Pass-Signatures](Pass-Signatures.md#fixed-layout-api).

- [x] Typed fixed input, auto defaults and explicit unsupported-style errors;
  unchanged existing static/default behavior and display:none suppression.
- [x] One build returns disjoint normal/fixed branches with globally unique IDs.
  Check fixed children in blocks, inline runs and inline-blocks; nested fixed roots;
  inherited font/white-space; fixed-only, nil and suppressed roots. Fixed extraction
  must not split surrounding text into separate paragraphs or change normal-flow
  intrinsic widths, heights or margin adjacency. Compare geometry by source
  association rather than requiring unchanged IDs across structurally edited inputs.
- [x] Legacy builder reports fixed-branch loss; FlowLayout rejects leaked fixed
  nodes; normal-flow consumers never lay out/measure fixed material as atomics.
- [x] Fixed resolver covers left/top and right/bottom anchors, opposing insets,
  explicit zero, auto/stretch/shrink-to-fit dimensions, auto margins, negative
  insets, overflow and overconstraints. Use a non-square viewport to distinguish
  width and height percentage bases. Unsupported both-auto axes fail explicitly.
- [x] Private height completion preserves explicit/stretch height under natural
  overflow and solves bottom anchoring from content height, border/padding and
  margins. Invalid heights and arithmetic fail without mutating prior sizing.
- [x] Nested intrinsic measurement, missing/invalid/failed services, subtree input
  validation, resize/replay and concurrent sizing preserve the current contracts.
- [x] Integrate completed height with geometry and descendant preparation; reuse
  nested blocks and fixed/auto-width inline-blocks without duplicate final callbacks.
- [x] Validate fixed-root frames only after height completion. Regression
  `TestFixedLayoutNaturalFrameOverflow` covers prescribed/stretch heights with
  inline/block interiors and retains rejection of actual fixed/normal-flow overflow.
- [x] Result coordinates compose once with a nonzero viewport origin. Multiple
  roots and nested fixed roots all reference that viewport; ordinary descendants
  retain their content-coordinate parents. Verify empty/zero-size viewport and
  invalid/non-finite inputs and arithmetic.
- [x] External-package example builds branches and calls FixedLayout independently
  of FlowLayout. Confirm complete result publication, late callback failure,
  immutable input/result snapshots, resize/replay and concurrent independent calls.
- [x] Run ordinary/race suites, build and vet with local dependency wiring.
  Completion stops at the client API; no page-layout or paint behavior is required.

<a id="unordered-list-checklist"></a>
## Unordered-list implementation — planned, core only

Scope and accepted policies live in the
[roadmap](Exec-Roadmap.md#unordered-list-plan). Initial profile: static block-flow
items, LTR, `none`/`disc`/`circle`/`square`, outside/inside. BOX-LIST-00 is
complete as a contract/fixture stage; BOX-LIST-01 implements markerless items.
BOX-LIST-02/03 implement outside/inside whole-tree layout; BOX-LIST-04 adds
fitting and scopes. BOX-LIST-05 completes the audit and examples. CSS
parsing/cascade/defaults, sibling adapters and actual painting are not deliverables here.

### BOX-LIST-00 — contract and numeric fixtures — complete 2026-12-07

- [x] Pin typed item/style input, generated occurrence identity, separate marker
  geometry, measurement dependency and first-line geometry exchange. Document
  defaults, missing-value errors, service lifetime and supported display pairs.
- [x] Specify outside left-border gap, structural target selection and fallback
  with numeric empty, paragraph-first, nested-list-first and BFC cases. Include
  tall markers and nested-anchor isolation. The originally proposed shared-anchor
  case is unreachable under the accepted nested-item barrier policy.
- [x] Specify inside-marker break/height/intrinsic behavior, block-first
  normalization, and pending/consumed marker facts for paragraph alternatives.
- [x] Pin paragraph-scope exclusion of outside owner decoration and receiver
  overflow rules in the [contract](CSS-Algo-Overview.md#unordered-list-contract)
  and [typed signatures](Pass-Signatures.md#list-contract-signatures).

Evidence: [fixture data and fake-service rules](../layout/testdata/lists/README.md).
BOX-LIST-00 added numeric acceptance oracles for subsequent implementation,
not production tests or proof of rendering, and exported no runtime API.
Validation: 50 unique fixture cases; geometry/wrapping/intrinsic/bounds arithmetic,
local links and type-block syntax checked. Existing `go test ./... -count=1`,
`go test -race ./... -count=1`, `go build ./...` and `go vet ./...` pass.

### BOX-LIST-01 — markerless items — implemented 2026-12-07

- [x] Extend display/style construction and snapshots; preserve `BoxBlock`
  participation and normal BFC rules. Reject missing/unsupported item values and
  legacy list-style strings with source-aware `BuildError` causes.
- [x] Prove `none` equals an ordinary block through build, used values, flow,
  intrinsic measurement, fitting/completion and child/paragraph scopes. Preserve
  edges/indentation supplied by the caller; make no marker-service calls.
- [x] Cover root items, nested items with independently resolved styles,
  hidden subtrees, immutable input copies and handwritten-tree validation.

Evidence: `layout/list_test.go` and `layout/list_fit_test.go` compare ordinary
block controls with None/inside and None/outside items, including fixed/auto-atomic
interiors, source errors, hidden inputs, pointer isolation and exact continuations.
The markerless JSON oracle distinguishes content and border intrinsic widths;
`TestMarkerlessListContractFixture` executes it. BOX-LIST-01 added no marker
service API; that boundary arrived with BOX-LIST-02.
Validation: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass.

### BOX-LIST-02 — outside markers — implemented 2026-12-07

- [x] Add owned generated occurrences and metric validation; publish separate
  marker geometry only on success. Never allocate source text or recursive
  atomic interiors for bullets. `none` has no generated occurrence.
- [x] Propagate first eligible line anchors through ordinary block wrappers and
  collapsed offsets; stop at atomic/BFC/nested-item boundaries. Implement the
  agreed empty and no-eligible-line policies before claiming outside support.
- [x] Verify numeric position with borders/padding, margins, wrapped paragraphs,
  large/zero markers and source-font changes. Content width/intrinsic width must
  match markerless controls; physical overflow remains observable.
- [x] Verify missing service, nonfinite/invalid metrics, late errors, resize and
  unchanged old results. Initial fitting rejection is superseded by BOX-LIST-04.

Evidence: `TestOutsideMarkerContractFixtures` executes all eight stored outside
oracles. `marker_test.go` and `marker_lifecycle_test.go` additionally cover
source/provenance isolation, shared identity validation, nested targets, signed
collapsed offsets, zero/fallback collapse, width controls, resize/source fonts,
auto atomic interiors in flow/fixed forests, callback/protocol/arithmetic errors,
immutable earlier results. BOX-LIST-02 deferred inside APIs
to BOX-LIST-03 and fitting to BOX-LIST-04; outside-only measurement needs no service.
Validation: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass.

### BOX-LIST-03 — inside markers — implemented 2026-12-07

- [x] Insert the generated inline leaf before normalization; preserve it through
  whitespace suppression, anonymous wrappers, empty items and block-first items.
- [x] Extend group enumeration and measurement/final requests with markers
  distinct from atomics. Account for marker width/gap/height exactly once.
- [x] Validate missing/duplicate/foreign placements and unexpected markers on
  `none`. A visible marker line cannot certify margin collapse merely at zero
  height. Cover narrow/zero widths and the agreed overflow/break policy.
- [x] Prove intrinsic and final agreement for auto inline-block ancestors and
  nested list interiors without source-range changes or extra text reads.

Evidence: `TestInsideMarkerContractFixtures` executes all four stored inside
cases; `TestInsideMarkerBeforeBlockFixture` executes the block-first oracle.
`marker_inside_validation_test.go` covers generated identity, suppression/split
normalization, source/provenance isolation, malformed trees and placement errors.
`marker_inside_lifecycle_test.go` covers shared metric caches through auto atomics
and fixed roots, nested/mixed positions, source fonts, width-only shortcuts,
transactional failures.
`MeasureIntrinsic` now takes an explicit fourth MarkerMeasurer argument; all
in-module callers are migrated. BOX-LIST-04 supplies fitting service/consumption APIs.
Validation: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass.

### BOX-LIST-04 — fitting, continuation and replay — implemented 2026-12-07

- [x] Snapshot marker metadata and exact pending/consumed state; freeze copied
  anchors/placements on receipt. Replay without additional external callbacks.
- [x] Across every supported cut, conserve each marker exactly once. Cover cuts
  before/after the anchor, multiline/empty/block-first items, nested lists,
  changed-width retries, complete mode, zero-height progress and shorter choices.
- [x] Preserve marker geometry in consumed atomic interiors; remeasure pending
  occurrences only. Exact suffix measurement excludes consumed inside markers.
- [x] Test `BlockChild`, `ParagraphChild` and `NewParagraphContinuation` ownership,
  including exclusion of outside decoration from an independent paragraph scope.
- [x] Include marker rectangles in receiver fit checks; verify left overflow,
  vertical overhang, `DeferVerticalBounds`, `Complete`, and late fit failures.
  Rejected/aborted choices must not consume markers or mutate retained results.

Evidence: `layout/fit_marker_test.go` and its deterministic fake provider in
`fit_marker_service_test.go` execute all fit-trace and receiver-bound oracles.
Tests conserve markers across every offered cut in nested/empty/block-first
items, validate marker-only Step progress and suffix widths, and exercise
pending/consumed block and paragraph scopes. Source-font and descriptor snapshots,
borrowed input/output isolation, pending atomic remeasurement, locked interiors,
protocol errors, aborts and late failures preserve prior results.
`NewStructuralFitterFrom` now takes StructuralFitOptions; in-module callers are
migrated. Marker tables remain separate from Geometry/UsedValues, with copied
inspection and explicit coordinate parents.
Validation: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass.

### BOX-LIST-05 — consistency and release gate — complete 2026-12-07

- [x] Audit validators, provenance, source occurrences, ID collisions, group
  enumeration, fixed-container interiors and independent/concurrent invocations.
  Generated markers expose no fake source byte range or resumable source cut.
- [x] Add external-package examples using deterministic fake marker/paragraph
  services. Distinguish proven core geometry from downstream rendering work.
- [x] Update existing contract, signatures, tree types, layout README and these
  status entries together; remove only deferrals actually completed.
- [x] Run `go test ./... -count=1`, `go test -race ./... -count=1`,
  `go build ./...` and `go vet ./...` with local dependency wiring. Existing
  non-list, margin-collapse, atomic, fixed and fragment controls must still pass.

Evidence: `layout/list_audit_test.go` verifies build-local marker/box uniqueness,
fixed-forest collision rejection before callbacks, group/atomic separation,
source-zero and text-range preservation, and agreement between provenance and
fitting cuts. It exercises concurrent flow, intrinsic, fixed and fitting calls
with shared read-only input and services, checking fresh metric caches and
unchanged retained results. Existing malformed-marker suites now also cover
fitter construction and independent paragraph scopes. Prior fixed/atomic,
normalization, markerless, margin and fitting controls remain in the full suite.

The audit found and fixed inconsistent typed-nil marker services: the shared
metric-cache constructor now treats them as missing in every entry path, matching
fitting. `layout/list_example_test.go` adds executable external-package examples
for none/outside/inside geometry and marker-only fitting/resumption. Documentation
and stage status now describe the implemented bounded profile; parsing, shaping,
painting, images/counters/custom markers and other unsupported profiles remain
external or future work.

Validation: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass. No sibling modules were changed.

## Validation checklist

Checked entries have owning/integration evidence; unchecked broad invariant
targets remain open. Bounded pipeline completion does not check them implicitly.

- [ ] B1: block containers have block-only children or one anonymous inline root;
  empty containers follow the wrapper rule.
- [ ] B2: inline formatting begins at `BoxAnonymousInline`.
- [ ] B3: split and hoist block flow out of inline elements; validate atomic
  inline-block boundaries according to the clarification in task 7.
- [ ] B4: text boxes are leaves with non-empty ranges.
- [ ] Mixed inline runs retain distinct children in DOM order, including multiple
  runs separated by blocks; split fragments retain source identity and style.
- [ ] Used-values entries exist for every BoxID; geometry covers the agreed scope.
- [ ] Frame dimensions equal Content dimensions plus padding and border within
  epsilon; margins are excluded from Frame.
- [x] Nested coordinates are relative to parent content boxes, tested with
  nonzero padding, borders, and margins. The stacking helper no longer adds
  parent Content offsets to child positions.
- [x] Validate explicit extent and adapter-owned typed associations, including
  anonymous groups, trailing space, and empty results (core fake-adapter tests).
- [x] Atomic sizes match stored geometry in core recursive tests and actual
  tytui geometry tests, preserving CSS dimensions and precise paragraph origins.
- [x] Repeated layout preserves input immutability and identity, including
  resize, failure, atomic callbacks, and concurrent read-only runs (core tests).

Margin-collapse core placement is implemented under the accepted scope above;
the bounded core regression audit and consuming-adapter integration are complete.
Empty CSS-processed paragraphs have no line strut. Core derives anonymous
whitespace suppression from computed CSS values, text access and inline edges.
Floats/general positioning (apart from the implemented fixed branch), fine inline
metrics/fragments, outer RTL, vertical writing modes, selection/caret DOM mapping,
adjacent text merging, and global caching
remain deferred as described in the core contract.


Stage 5E validation (2026-11-15): ordinary/race suites, build and vet passed across
khipu, typography, tytui and css-box-layout. Dependency-boundary audits, backend
service regressions and fixed/auto proof plus replay controls passed unchanged.
Invocation-local paragraph preparation reuse is implemented; cross-invocation
caches, speculative callbacks and broader CSS policies remain deferred. Glyph
coverage is caller-owned; existing itemizer-check relocation remains future work.

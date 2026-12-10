# GFM tables: staged implementation roadmap

Status: BOX-TABLE-00–06 complete, 2026-12-10. The bounded GFM continuous-flow
consumer proof and release audit are complete. Typed construction, provenance,
enumeration, intrinsic measurement, preliminary used values, width finalization,
whole-tree geometry and indivisible structural fitting are implemented. The core
profile is complete. This document turns
[Tables-Initial-Design.md](Tables-Initial-Design.md) into staged work.

This is the table-specific task list, not a second decision log. Record frozen
representation choices in [Exec-Roadmap.md](Exec-Roadmap.md), signatures in
[Pass-Signatures.md](Pass-Signatures.md), and implemented behavior in the
authoritative [CSS-Algo-Overview.md](CSS-Algo-Overview.md). Update those documents
as stages land, without claiming later stages are already supported.

## Scope and delivery gates

Implement the agreed GFM profile: a static block-level table, one single-row
header group and an optional body group, rectangular rows, inline cell content,
explicitly sized images, auto widths, content-driven heights, top alignment,
separate borders and definite border spacing. Retain the existing horizontal
LTR profile, px/em edges, table margins and horizontal auto margins. Support a
table root and tables in ordinary block flow, including list-item bodies.

No nested tables, spans, block content or non-replaced inline-blocks inside
cells, collapsed borders, captions, footers, explicit table/column/cell widths,
percentage sizing/edges, specified heights, fixed table layout, inline tables,
baseline/middle/bottom alignment, or tables inside positioned/inline-atomic
subtrees. No row/group decoration or general anonymous-table fixup. Cell margins
and row/group layout edges are zero. The first fitting support is indivisible.

The HTML/CSS adapter owns unsupported-style and effective-span rejection before
typed projection. Core validates the roles, structure and values it receives,
including hand-built layout trees. Neither boundary silently drops unsupported
content. Existing suppressed-subtree behavior remains intact.

| Stage | Deliverable | Depends on | Public table capability after completion |
| --- | --- | --- | --- |
| BOX-TABLE-00 (complete) | Contracts and numeric acceptance fixtures | Design | None; documented expectations only |
| BOX-TABLE-01 (complete) | Typed structure, normalization and enumeration | 00 | Build, provenance and inline-group enumeration |
| BOX-TABLE-02 (complete) | Intrinsic measurement and pending used values | 01 | Standalone measurement and preliminary used-value resolution |
| BOX-TABLE-03 (complete) | Column allocation and final width resolution | 02 | Width helpers verified; `FlowLayout` still rejects tables |
| BOX-TABLE-04 (complete) | Whole-tree table layout and geometry | 03 | Complete layout, including finite overflowing results |
| BOX-TABLE-05 (complete) | Indivisible structural fitting | 04 | Finite fitting, completion, whole-table scopes and resumption |
| BOX-TABLE-06 (complete) | GFM integration and release audit | 05 | Initial profile validated through an owning consumer |

Execute core stages in order. BOX-TABLE-04 is a useful whole-tree milestone;
BOX-TABLE-05 completes the core profile. BOX-TABLE-06 separately validates the
owning continuous-flow consumer, without adding consumer dependencies to core.
During intermediate stages,
unimplemented entry points reject table-bearing input explicitly before service
callbacks or partial result publication. Adding enum values must not accidentally
enable generic block processing of table roles.

Core owns stages 00–05 and the core audit in 06. Markdown parsing, HTML/CSS
projection, real text layout and painting remain work in their owning modules;
stage 06 tracks their integration evidence separately.

<a id="table-stage-00"></a>
## BOX-TABLE-00 — contracts and numeric fixtures — complete 2026-12-10

**Tasks**

- [x] Pin the typed table/internal-role projection, spacing units, header/body
  metadata, required values, defaults and invalid-value handling. Use only fields
  needed by this profile. Specify adapter rejection of effective spans other
  than one, including `rowspan=0`; do not implement a dormant span solver.
- [x] Pin the single caption-free table-node representation, cell ownership,
  block-level versus block-container predicates, root eligibility and geometry
  coverage. Define cell allocation versus retained natural paragraph extent.
- [x] Specify the validation boundary, suppression/whitespace handling, error
  causes and source locations. Define temporary unsupported behavior for every
  public entry point and eventual eligibility of whole-table fitting scopes.
- [x] Specify float64 accumulation and float32 publication for shared tracks,
  cell receivers and edges, using the existing arithmetic policy. Resolve how
  differing cell insets retain aligned borders without enlarging receivers or
  introducing epsilon fit checks.
- [x] Add deterministic fixture data and fake-service rules under the
  `layout/testdata/tables/` directory, with independently calculated expected
  values. Record settled choices in the existing contract documents.

**Acceptance criteria**

1. The input/rejection matrix distinguishes source-adapter checks from core
   checks; malformed core inputs require no callback to diagnose.
2. The numeric oracles below cover width selection, spacing, row allocation,
   zero-width interpolation and source progress. Fractional cases additionally
   specify expected published values and strict enclosure comparisons.
3. Cell paragraphs retain their existing measurement/layout interfaces. No font,
   glyph, renderer or Markdown dependency is introduced into core.
4. The first-child table in a list item is an outside-marker anchor barrier:
   retain the existing item-start fallback instead of searching cell paragraphs.
5. This stage publishes documentation and fixture expectations only; runtime
   tests in later stages must execute them before they count as implementation
   evidence.

**Evidence:** [frozen choices](Exec-Roadmap.md#initial-table-decisions),
[target contract](CSS-Algo-Overview.md#initial-table-contract),
[typed signatures](Pass-Signatures.md#table-contract-signatures), and
[fixture data/checker](../layout/testdata/tables/README.md). There are 70 unique
cases: 23 numeric/geometry oracles verified independently of core, and 47
structural/protocol/ownership/gating scenarios. At stage 00 none executed through
core; stage 01 evidence below records the first runtime coverage. The independent
checker validates their schema/coverage, not runtime behavior.

The contract separates shared cell allocation from inward paragraph receivers;
it also includes published-grid enclosure in intrinsic sizing. This resolves the
initial sketch's ambiguous recomposition rule without changing ordinary-flow
arithmetic. Local links, fixture arithmetic and future Go type-block syntax were
checked. Existing `go test ./... -count=1`, `go test -race ./... -count=1`,
`go build ./...` and `go vet ./...` pass. No sibling module was changed.

### Required numeric oracles

Widths below already include cell padding and borders. `E` is table horizontal
padding/borders plus all horizontal spacing. `A` is the available border-box
budget after specified table margins, with auto margins treated as zero.

| Case | Inputs | Expected result |
| --- | --- | --- |
| Narrow auto width | `min=[40,80,30]`, `max=[80,240,30]`, `E=20`, `A=100` | Table width 170; columns `[40,80,30]`; real horizontal overflow |
| Intermediate width | Same bounds and edges, `A=270` | Table width 270; columns `[60,160,30]` |
| Wide receiver | Same bounds and edges, `A=500` | Table width 370; columns `[80,240,30]`; no forced stretch |
| Centering | Wide case in a 500px container with both horizontal margins auto | Table width 370; left/right margins 65 |
| Zero interpolation range | `min=max=[0,0]`, zero edges/spacing | Zero widths without division by zero; cells and groups retain identity |
| Spacing and heights | Two columns, two rows; `min=[40,60]`, `max=[80,100]`; table horizontal edges 10; `sx=3`; `A=159` | `E=19`; columns `[60,80]`; table width 159; cell x origins 3 and 66 in table-content coordinates |
| Same table vertically | Natural cell border heights `[12,20]` and `[30,10]`; table vertical edges 6; `sy=4` | Row heights `[20,30]`; table height 68; row y origins 4 and 28 in table-content coordinates |

The spacing example must retain exactly one gap between header and body, as well
as both outer gaps. Natural heights come from explicitly defined synthetic
paragraph extents and cell edges. Add header-only, fully empty, unequal-inset,
sized-image and late-widest-cell variants rather than deriving every expectation
from the implementation under test.

<a id="table-stage-01"></a>
## BOX-TABLE-01 — typed structure and normalization — complete 2026-12-10

**Main surfaces:** [display.go](../layout/display.go),
[render.go](../layout/render.go), [box.go](../layout/box.go),
[build_style.go](../layout/build_style.go), [build.go](../layout/build.go),
[flow.go](../layout/flow.go), [groups.go](../layout/groups.go),
[provenance.go](../layout/provenance.go), and public-entry validation.

**Tasks**

- [x] Add executable table, group, row and cell roles and typed spacing input.
  Snapshot their metadata with existing styles and retain source associations.
- [x] Dispatch table construction before ordinary child normalization. Preserve
  the group/row/cell tree, require equal positive column counts, and give every
  cell one inline group, including an empty cell.
- [x] Reject nested tables and unsupported cell content before split/hoist can
  move it out of the cell. Reject incompatible parents/roots and forbidden
  positioned or atomic ancestry. Preserve normal subtree suppression.
- [x] Extend inline-group enumeration and normalization provenance. Separate
  the table's outer block participation from its internal formatting rules;
  preserve cells as paragraph owners and containment boundaries.
- [x] Add explicit guards to unsupported measurement, flow, fixed-layout and
  fitting paths. Apply equivalent checks to manually constructed layout trees.

**Acceptance criteria**

1. Table-root, table-between-blocks, list-body, header-only and empty-cell fixtures
   build deterministically. Each cell has the expected group, source reference
   and unique build-local IDs; input styles and child slices are unchanged.
2. `InlineGroups` returns cell groups in structural order, with the cell as owner
   and only that group's immediate replaced atomics. Rows/groups/table create no
   synthetic paragraph. Repeated/early-stopped enumeration preserves input.
3. Source boundaries remain inspectable for all retained table roles; omitted
   whitespace/suppressed sources remain explicitly represented in provenance.
   A source boundary is not implicitly a legal finite-fit cut.
4. Invalid visible shape and content produce source-aware `BuildError` values
   with unwrap-compatible causes. No malformed subtree is repaired into a
   superficially supported table. Existing non-table construction still passes.
5. Unsupported execution paths fail before callbacks, including hand-built trees.

**Evidence:** [table construction](../layout/table_build.go),
[shared validation and execution gates](../layout/table.go),
[construction/fixture tests](../layout/table_test.go), and
[manual-input/gate tests](../layout/table_gates_test.go). All five structural
fixtures and 19 construction-time rejection fixtures execute; at this stage the
missing-font case remained reserved for BOX-TABLE-02 length resolution. Further regressions
cover source-aware errors, spacing/style snapshots, empty cells, ancestry before
split/diversion, whitespace and suppression provenance, stable identities,
repeatable/concurrent enumeration and the outside-marker barrier.

Used-value, intrinsic, flow/forwarding, fixed-forest and fit-construction gates
reject before callbacks and publish no partial result. Paragraph-scope creation
checks before stripping owner styles. Rebinding and child scopes can only use
programs from gated constructors; source edits cannot inject a table into their
owned snapshots. The style-only fixed-geometry API also rejects Table metadata.
`go test ./... -count=1`, `go test -race ./... -count=1`, `go build ./...` and
`go vet ./...` pass. No sibling-module or consumer changes were needed.

<a id="table-stage-02"></a>
## BOX-TABLE-02 — intrinsic measurement and pending widths — complete 2026-12-10

**Main surfaces:** [intrinsic.go](../layout/intrinsic.go),
[used_values.go](../layout/used_values.go),
[table_sizing.go](../layout/table_sizing.go), and shared table validation.

**Tasks**

- [x] Extend the existing recursive intrinsic pass with table aggregation:
  cell content bounds plus its edges, maxima per column, then summed columns
  plus table edges and `(columnCount + 1)` spacing gaps.
- [x] Expose these bounds through `MeasureIntrinsic` for a table root and for
  tables inside supported ordinary containers. Reuse invocation-local scratch;
  do not call the public measurement API afresh for every cell.
- [x] Resolve definite edges/spacing in `ResolveUsedValues`; leave table/cell
  widths and dependent descendant widths explicitly pending. Keep preliminary
  zero storage distinct from a resolved zero width.
- [x] Validate nonnegative finite spacing/edges, ordered finite intrinsic
  bounds, effective fonts for em lengths and required services. Preserve the
  existing prohibition on unknown-auto percentage dependencies.

**Acceptance criteria**

1. Standalone table measurement returns `170/370` for the first oracle family,
   excluding table margins and counting every edge and gap exactly once.
2. A wider last-row cell and a wider header independently change the appropriate
   column bounds. Sized images, empty groups and zero intrinsic ranges work.
3. Measurement performs no final paragraph layout, computes no heights, retains
   no paragraph output, and returns zero bounds with the original cause on error.
4. Pending values cannot be consumed as final receivers. Published input trees
   and earlier used-value/measurement results remain unchanged on later calls.
5. Complete `FlowLayout` and finite fitting still reject tables explicitly.

**Evidence:** [runtime sizing tests](../layout/table_sizing_test.go) execute the
intrinsic portions of all eight width and seven content fixtures, plus all three
spacing/font fixtures. The remaining resolution rejection fixture now executes
in [table_test.go](../layout/table_test.go). Bounds include the `170/370` family,
late/header column maxima, empty groups, images, cell/table edges and fractional
published-grid enclosure. Further tests cover font inheritance through groups
and rows, atomic margins once, ordinary/list/flow-root ancestry, cache reuse,
typed-nil services, invalid bounds, late callback failure, cancellation,
overflow, concurrent reuse and immutable earlier results.

Preliminary records retain resolved edges and private spacing while table/grid
and non-replaced inline widths remain pending. Sized replaced widths are
definite; horizontal auto table margins remain provisional with `EdgesPending`.
Resolution checks all table lengths before measurement, including below definite
ancestors. Pending tables still fail flow/fixed/fitting gates before callbacks.
No allocated column widths, heights, geometry or paragraph output are produced by this stage.
`go test ./... -count=1`, `go test -race ./... -count=1`, `go build ./...` and
`go vet ./...` pass. No sibling-module or consumer changes were needed.

<a id="table-stage-03"></a>
## BOX-TABLE-03 — column allocation and width finalization — complete 2026-12-10

**Main surfaces:** late resolution in [intrinsic.go](../layout/intrinsic.go),
[used_values.go](../layout/used_values.go),
[arithmetic.go](../layout/arithmetic.go), and [table_widths.go](../layout/table_widths.go).

**Tasks**

- [x] Implement the design's `T=max(MIN,min(A,MAX))` selection and interpolation
  between column min/max vectors. Handle equal sums directly; no binary search,
  speculative line layout or explicit-width distribution is needed.
- [x] Finalize a private copy of used values: choose table tracks, subtract each
  cell's own horizontal edges, then resolve its supported descendants against
  the assigned cell content width. Share the allocation across all rows.
- [x] Resolve outer table auto margins after choosing the table width, preserve
  root anchoring, and avoid the ordinary auto-block fill-width shortcut.
- [x] Implement the publication policy pinned in 00 and validate the resulting
  widths before any final callback. Retain true overflow and reject nonfinite
  arithmetic without clamping it to usable geometry.

**Acceptance criteria**

1. All three width-selection oracles and the 65px auto-margin oracle pass through
   the real helper and used-value machinery. The zero-range case stays finite.
2. Every row receives the same column allocation; different cell insets yield
   the correct individual content receivers. No cell receives the table width
   or a pending width, and no cell margin absorbs spacing or rounding residuals.
3. Fractional tests verify published track alignment, intrinsic lower bounds and
   total enclosure without epsilon fit checks. Insufficient space preserves
   overflow; excess space does not stretch auto columns beyond this profile.
4. Width finalization makes no final paragraph calls and mutates neither the
   input tree nor the supplied used-values table. Failures publish no partial
   finalized table. Public table `FlowLayout` remains gated until 04.

**Completion evidence:** [table_widths_test.go](../layout/table_widths_test.go)
executes all eight selected-width fixtures, all four scalar cell receivers and
the horizontal allocation/receiver portions of all seven content fixtures.
It checks shared tracks, structural origins, genuine finalized zero widths,
late margins against the allocated border width, and descendant receivers with
source-font inheritance and definite images. Additional regressions cover
finite enclosure overflow after interpolation, maximum-finite spacing, cache
reuse, late failure/cancellation, immutable inputs/results and concurrent calls.

Finalization uses the existing intrinsic pass and a private used-value copy.
Table/group/row/cell records retain value-only border widths and horizontal
origins; cell `ContentWidth` is the inward receiver, never the source of a
reconstructed track. Public `ResolveUsedValues` still publishes preliminary
pending widths. At this stage, finalized records could not bypass the public flow
gate; BOX-TABLE-04 below now enables complete layout.
No heights, final paragraphs or geometry are produced in this stage.
Full tests, race tests, build, vet and the independent fixture checker pass.
No sibling-module or consumer changes were needed.

<a id="table-stage-04"></a>
## BOX-TABLE-04 — whole-tree layout and geometry — complete 2026-12-10

**Main surfaces:** [layout.go](../layout/layout.go),
[geometry.go](../layout/geometry.go),
[margin_collapse.go](../layout/margin_collapse.go), marker boundary helpers,
and [table_layout.go](../layout/table_layout.go).

**Tasks**

- [x] Add table dispatch to normal flow. Finish all widths before final cell
  callbacks; realize supported images and lay out each cell group once.
- [x] Select row heights from maximum natural cell border heights. Expand cell
  allocation to its row height with top alignment, preserving actual paragraph
  extent and source styles; do not relayout to fill vertical space.
- [x] Publish table/group/row/cell geometry with parent-content-relative
  coordinates, one gap per adjacency and both outer spacing gaps. Keep cell
  descendants in cell-content coordinates and table painting external.
- [x] Integrate ordinary outer margin placement and list-item containment.
  Prevent collapse through tables/cells and prevent marker baseline searches
  from entering cell paragraphs.
- [x] Enable public whole-tree layout only after successful transactional
  publication and lifetime checks. Keep finite fitting explicitly unsupported.

**Acceptance criteria**

1. The two-row oracle produces a 159-by-68 table, with the specified cell and row
   origins. Group rectangles add no extra header/body spacing. Coordinate
   composition and `Frame`/`Content` edge relations are verified numerically.
2. Cells in each row share border height despite different content heights;
   retained paragraph output remains natural-height and top-aligned. Empty
   cells add no invented text strut. Zero spacing retains separate borders.
3. Every final cell group receives exactly one layout call per whole-tree
   invocation, after width finalization. A late widest cell affects earlier
   wrapping without speculative callbacks.
4. Table roots, preceding/following blocks and list-item bodies have correct
   placement, margin behavior and outside-marker fallback. Original block,
   list, inline-atomic and fixed-layout controls remain unchanged.
5. Layout at two widths and an injected later-cell failure leave previous
   results, source input and supplied used values unchanged. Complete layout
   retains finite overflow rather than claiming receiver fit.

**Milestone:** whole-tree table layout is usable with typed input. This is not
yet finite fitting or evidence of real GFM rendering.

**Completion evidence:** [table_layout_test.go](../layout/table_layout_test.go)
executes all seven complete table fixtures and the nine-record 159-by-68 geometry
oracle, including composed cell coordinates. It checks final callback ordering,
image realization/placement, equal row allocations with natural paragraph
extents, empty cells, separate borders at zero spacing and multiple body rows.
Additional regressions cover ordinary sibling margins, centered/root placement,
zero-height containment, direct/nested outside-marker fallback, fractional
vertical enclosure and placed content receivers, text-only overflow policy,
late service/protocol/arithmetic failure, resize and concurrent ownership.

`FlowLayout` and `ComputeLayoutWithConstraints` now accept the initial profile.
Every width is final before any final paragraph callback, including preceding
ordinary siblings. Table layout reuses the existing inline/image path, assigns
row heights once and publishes structural geometry without retained paragraph
payloads or source edits. Ordinary BFC rules supply the margin and marker
barriers. Finite overflow remains visible; nonfinite results fail transactionally.
Fixed layout remains gated; stage 05 below replaces the fitting gate. Full tests,
race tests, build, vet and the independent
fixture checker pass. No sibling-module or consumer changes were needed.

<a id="table-stage-05"></a>
## BOX-TABLE-05 — indivisible structural fitting — complete 2026-12-10

**Main surfaces:** [fit.go](../layout/fit.go),
[fit_snapshot.go](../layout/fit_snapshot.go),
[fit_enumerate.go](../layout/fit_enumerate.go),
[fit_geometry.go](../layout/fit_geometry.go),
[fit_intrinsic.go](../layout/fit_intrinsic.go),
[fit_child.go](../layout/fit_child.go), [fit_table.go](../layout/fit_table.go),
and paragraph completion/replay helpers.

**Tasks**

- [x] Add a dedicated indivisible table operation to the structural program.
  Snapshot the complete table but expose cuts only before and after it; internal
  source boundaries remain provenance, not fit opportunities.
- [x] Reuse table sizing and geometry with complete cell-paragraph requests.
  Collect frozen paragraph/atomic output and accept the operation only as a
  whole. Replay selected output without asking the backend to re-layout it.
- [x] Integrate outer margins, pending ancestor edges, receiver bounds and
  logical progress. Distinguish ordinary non-fit from callback/protocol errors,
  cancellation, work limits and interrupted enumeration.
- [x] Extend complete mode, table-root fitting, immediate table `BlockChild`
  projection/rebinding and scope intrinsic measurement. Prevent detached row,
  cell or cell-paragraph cuts from escaping this indivisible scope contract.
- [x] Preserve the existing text-overflow and `DeferVerticalBounds` contracts:
  neither grants ordinary acceptance to an oversized table allocation; deferred
  vertical checking remains subject to final composition validation.

**Acceptance criteria**

1. A fitting receiver offers a complete table alternative. A too-short or
   too-narrow receiver cannot consume any cell; an earlier document prefix can
   still end before the table. An over-tall table never produces a partial row.
2. Resuming before an unconsumed table at a new width recomputes all its columns;
   resuming after an accepted table neither repeats it nor re-realizes its
   retained interior. Prior alternatives and continuations stay reusable.
3. A zero-height table advances structural position exactly once. No internal
   paragraph, row or group boundary becomes an enumerable or selected cut.
4. `Complete` retains finite overflowing geometry; ordinary finite fitting
   checks physical table, image and unpermitted text bounds. Permitted text
   overflow cannot hide an oversized column allocation or border box.
5. Snapshot, inspection and rebinding copy mutable metadata/output correctly.
   Results retain no caller nodes, mutable callback scratch or execution services.
   Callback failure, missing completion and limit/cancellation paths preserve
   error categories and do not masquerade as exhaustive non-fit.
6. Table-root and whole-table child scopes agree with corresponding whole-tree
   sizing under deterministic services. Exact remaining-scope intrinsics include
   an unconsumed table and exclude it after consumption.

**Completion evidence:** [fit_table_test.go](../layout/fit_table_test.go) executes
all seven table fixtures through finite and complete fitting and covers the
`fit_traces`/`scope` scenarios: exact/too-small receivers, earlier prefixes,
changed-width retries, before/after cuts, zero-height progress, child rebinding
and exact remaining intrinsics. It verifies all structural paint records, image
placement, natural cell output, copied inspection, source mutation and concurrent
reuse. [fit_table_protocol_test.go](../layout/fit_table_protocol_test.go) checks
callback causes, missing completion, provider/visitor stops, cancellation, work
limits, marker fallback/consumption, em context and strict image/text/allocation
bounds, including deferred vertical composition.

The structural snapshot contains one table operation and no interior cuts.
Completion uses the existing paragraph protocol and the same stable first
complete choice as atomic interiors. Frozen used values and allocated geometry
are replayed without repeating measurements or cell callbacks. Results expose
existing paragraph, container and image facts; no public table-specific fitting
API or sibling-module dependency was added.

[table_example_test.go](../layout/table_example_test.go) is a runnable public
example covering unequal columns, wrapping at two widths, an empty header cell,
intrinsic measurement and an indivisible height retry. This delivers the core
example and core audit/release checks listed in stage 06. Full tests, race tests,
build, vet and the independent fixture checker pass. Real GFM projection,
typography and painting are validated separately in stage 06 below.

<a id="table-stage-06"></a>
## BOX-TABLE-06 — GFM integration and release audit — complete 2026-12-10

The owning consumer is tytui's existing continuous-flow `documentlayout` path.
BOX-TABLE-05 delivered the core example and audit; this stage connects real GFM,
checked DOM values, real fonts and retained SVG output. Pagelayout's content
loader and PDF pagination are not enabled by this proof.

**Main surfaces:** public examples and regressions in `layout/`, the owning
HTML/CSS and paragraph/painting adapters, and the existing contract documents.

**Tasks**

- [x] Add a runnable public core example using deterministic services and the
  actual public build/measurement/layout/fitting entry points.
- [x] In the owning consumer, add a real GFM source fixture through Markdown,
  HTML/CSS projection, typography, geometry and rendering. Supply the supported
  separate-border/top-alignment stylesheet; preserve header typography and
  left/center/right alignment. Size images before core projection.
- [x] Add adapter rejection examples for spans, collapsed borders and other
  deferred styles, plus core malformed-input examples. Prove neither adapter
  projection nor normalization quietly drops unsupported material.
- [x] Audit core public entry points and snapshot/replay paths for consistent
  eligibility. Reconcile implemented contracts, signatures, README usage,
  and roadmap evidence; remove intermediate rejection claims
  only where their replacement is implemented.
- [x] Reconcile consumer integration notes with the real-GFM proof.
- [x] Run the core release checks below; results are recorded in stage 05.
- [x] Run the release checks below and record core and consumer results
  separately, including the inspected rendering artifact and known limitations.

**Acceptance criteria**

1. The core example covers unequal columns, wrapping, header-only/empty cells,
   measurement, a changed receiver width and indivisible fitting without relying
   on renderer internals.
2. The real GFM fixture includes styled header text, links/emphasis/code within
   the existing text profile, aligned columns, a sized image, padded short body
   rows and discarded excess Markdown cells. Render at two widths and inspect
   column alignment, wrapping, top alignment, spacing, borders and cell backgrounds.
   Those parser behaviors are verified upstream, not reimplemented in core.
3. Cell paragraph ownership and source associations survive the complete path.
   A failing cell service cannot replace the last successful document result.
4. All core release commands pass with local dependency wiring:

   ```sh
   go test ./... -count=1
   go test -race ./... -count=1
   go build ./...
   go vet ./...
   ```

5. Relevant consumer checks and the inspected proof are recorded in the owning
   module. Core tests alone do not mark the GFM integration criterion complete.
6. Every completed stage has its concrete test/example evidence attached here;
   no deferred feature is advertised as supported.

**Completion evidence**

- [Consumer fixture and commands](../../tytui/demo/testdata/tables/README.md),
  [wide SVG](../../tytui/demo/testdata/tables/table-wide.svg) and
  [narrow SVG](../../tytui/demo/testdata/tables/table-narrow.svg): Goldmark GFM,
  explicit CSS and local fonts/images, inspected at 460px and 300px. The long cell
  wraps from two lines to four; all 15 cell owners, styled headers, alignment,
  separate borders/backgrounds and the sized image survive the complete path.
- [GFM integration tests](../../tytui/demo/tables_test.go) cover parser short/excess
  rows, links/emphasis/code, real font identities, source associations and frozen
  output across resize. [Adapter tests](../../tytui/documentlayout/table_test.go)
  cover both breakers, empty cells, unsupported spans/styles/ancestry, malformed
  structure and a later-cell failure that preserves the prior result.
- Shared [DOM grammar](../../w3c-dom/style/table.go) and
  [cascade/default tests](../../w3c-dom/style/css/table_test.go) supply checked
  spacing and table/alignment vocabulary. The adapter owns typed projection and
  rejection; core acquires no DOM, Markdown, font or painting dependency.
- Core and w3c-dom: full ordinary/race tests, build and vet pass. Tytui:
  `go test ./documentlayout ./htmlinput ./demo/... -count=1`, the same suite with
  `-race`, and `go build ./...` / `go vet ./...` pass. The independent core fixture
  checker verifies 70 cases, including 23 numeric/geometry oracles.

The consumer accepts absolute border spacing, its existing px box edges,
CSS cell alignment and separate solid borders. Legacy presentational attributes
and authored spans other than literal `1` fail explicitly. Source coordinates
refer to decoded generated HTML, not Markdown offsets. The explicit local font
fixtures are licensed and documented with hashes. Core finite fitting remains
covered by stage 05; consumer pagination, row splitting and repeated headers
remain future work.

## Validation and completion discipline

Use focused table tests while developing a stage, alongside affected ordinary
flow/list/atomic/fixed controls. Retain semantic and numerical fixtures, callback
traces, ownership checks and failure regressions rather than tests that merely
mirror helper implementations. Broaden to the full commands at the release gate
or when a shared change warrants it; do not add dependencies on a live browser
or real fonts to deterministic core tests.

Mark a stage complete only when its tasks and acceptance criteria pass. Record
evidence beside the stage, keeping unimplemented public entry points explicit.
The core gate is BOX-TABLE-05, including the core release checks; BOX-TABLE-06
certifies bounded continuous-flow real-GFM integration. Row-boundary pagination,
repeated headers, spans and border collapse remain separate future plans.

# Repository Guidelines

## API evolution and clients

These modules have no external clients. Tytui is an experimental application for
exercising individual stages, not a supported compatibility client. Do not keep
obsolete entry points, aliases or parallel implementations merely to preserve its
build or previous API. Update current library integrations directly; adapt a
Tytui experiment only when it serves the task. Preserve current behavior,
immutable ownership and useful regressions, rather than historical signatures.
Do not run git commands; the user handles commits and pushes.


## Project Structure & Module Organization
- `doc/` holds design and algorithm notes.
  - `doc/CSS-Algo-Overview.md`: single authoritative core algorithm contract.
  - `doc/Algo-Spine.md`: rationale + sequencing logic (why the pass order is fixed).
  - `doc/Functional.md`: functional-style constraints and memoization readiness.
- `doc/Exec-Roadmap.md`: execution roadmap with frozen decisions/checklists (no separate decision log).
- `doc/Current-Checklist.md`: working checklist for IR freeze and invariants (planning artifact).
- `doc/Pass-Signatures.md`: pass boundaries, signatures, and provisional package structure.
- `doc/Pass-Algorithms.md`: per-pass pseudocode sketches and test outlines.
- `doc/Tree-Type.md`: CSSDOM tree types and traversal interface.
- Core layout code lives under `layout/`; source-reference types live under `text/`.
- `BuildLayoutTree`/`BuildLayoutTrees` return `*layout.BuildError` with RootID,
  optional offending NodeID (HasNode), and an unwrapped cause. Preserve these
  source locations and errors.Is/errors.As compatibility without parsing prose.
  BoxIDs are scoped to a construction call; independent filtered projections
  preserve source IDs/styles/text ranges, not globally unique BoxIDs.
- Glyph representations and line breaking belong to external typography services.
- BOX-PREP-02 distinguishes realized atomic geometry from paragraph preparation.
  `RealizedAtomic` and `RealizedAtomicsView` expose copied border-box dimensions
  in CSS pixels for one layout invocation; margins and final placement remain
  separate. Private `layoutAtomicInteriors` recursively lays out those interiors
  before outer delegation. Keep input trees/used values immutable and publish
  only complete results. The previous prepared-atomic names have no aliases.
- `layout.MeasureIntrinsic` exposes the existing recursive intrinsic pass without
  final layout. Return border-box bounds excluding the root's margins; definite
  widths contribute their prescribed size and auto widths recurse. Each call has
  fresh scratch; preserve inputs, callback causes and zero output on failure.
  Keep unknown-auto percentage restrictions and the normal-flow atomic profile.
- Horizontal edge sums use float64 before narrowing. Available auto widths round
  inward, intrinsic contributions outward, and physical border widths once to
  nearest. Do not repair inconsistent geometry by relaxing finite fit checks or
  inventing residual auto margins. Keep fractional/nested/overflow regressions in
  `layout/fractional_width_test.go`. Private `layout/arithmetic.go` owns directed
  narrowing and finite-publication checks, without DOM/typography unit types.
  Preserve signed values, nonfinite rejection, operation order, fixed-axis
  nearest publication and fit comparisons in the published float32 domain.
- `layout.InlineGroups` enumerates normalized groups in structural preorder,
  including empty groups and atomic interiors. Descriptors borrow read-only
  nodes; each Atomics slice is caller-owned. Keep BoxIDs tree-local, and keep
  source interpretation, shaping and sizing out of enumeration.
- `registers` provides persistent `Register[T any]` and `RegisterBank[T any]`.
  Payloads need no identity/comparability interface; empty reads return zero T
  and false. Keep queue/map versions immutable, share only read-only referenced
  payload data, and release drained storage. No layout dependency or consumer
  box/preparation semantics belong in this package.

## Build, Test, and Development Commands
- Run `go test ./... -count=1`, `go test -race ./... -count=1`, `go build ./...`
  and `go vet ./...` with the local dependency wiring.
- Focused margin regressions: `go test ./layout -run 'TestBlockHorizontalMargins|TestAutoMarginsAfterIntrinsicWidthSelection' -count=1`.

## Coding Style & Naming Conventions
- No repository-specific style guide yet.
- If you add Go code, follow standard Go formatting (`gofmt`) and idiomatic naming (CamelCase for exported, lowerCamelCase for unexported).

## Testing Guidelines
- No test framework or coverage target is defined yet.
- If you add tests, prefer table-driven Go tests and locate them alongside code as `*_test.go`.

## Commit & Pull Request Guidelines
- Only an initial commit exists, so no commit message convention is established.
- For new work, use clear, imperative commit messages (e.g., “Add layout tree builder stub”).
- PRs should include: a short summary, rationale, and references to any design updates in `doc/`.

## Agent-Specific Instructions
- Keep the docs concise and aligned with the algorithm outline in `doc/CSS-Algo-Overview.md`.
- Focus on the core CSS layout algorithm described in the docs; do not let external interface shapes dictate signatures yet.
- Assume CSSDOM creation, line-breaking, and text shaping live in other repos and are integrated via interfaces defined here.
- Prefer functional-style design (pure transforms, explicit inputs/outputs), but defer `fp-go` adoption for now.
- It is acceptable to sketch logic in comments or Markdown and to design unit test cases up-front without implementing them.
- We are not optimizing for speed of delivery; correctness and clarity of the algorithm come first.
- Do not create or maintain a separate decision log; frozen decisions live in `doc/Exec-Roadmap.md`.

- BOX-SHIP-01 provides opt-in `BuildLayoutTreesWithProvenance`, using the same
  normalizer with private emitted-flow tracing. Keep records detached and copied;
  no markers, nodes, text processing or pagination semantics belong in them.
  Source IDs must be unique for this API, with zero allowed. Structural ordinals
  are root/build-local; source occurrences may split or disappear. Preserve
  explicit omitted/empty/suppressed endpoints without nearest-box guessing.
- BOX-SHIP-02 provides `NewStructuralFitter`/`Enumerate` for finite-height block
  fragments with a neutral `ParagraphFitter`. Snapshot structure; keep opaque
  continuations/stops fitter-qualified. Clone backend checkpoints/output at the
  service boundary and on inspection/resumption; never retain mutable scratch,
  caller nodes or services in results (private structural snapshots are retained). Enumerate shorter prefixes and distinguish
  exhaustion, voluntary stop and errors/limits. BOX-SHIP-03 extends the static
  profile to used widths/edges, signed margin collapse and inline atomics. Keep pending container
  facts and zero-height logical progress independent of occupied height. No
  channels, spans, scoring, fonts or typography dependencies enter this API.

- BOX-SHIP-03 resolves each receiver with existing used/intrinsic/flow machinery.
  Replay selected paragraphs on a private pruned fragment tree. Omit top edges
  only for continuing containers and bottom edges only for nonlast containers;
  source styles never change. Closing edges fit with the final content. Preserve
  within-frame signed/empty margin collapse; frames never collapse together.
  ParagraphAtomic inputs identify consumed occurrences with locked dimensions;
  output placements consume a source-order prefix of the remaining occurrences.
  Keep accepted atomic interiors frozen and re-realize only unconsumed atomics.
  UsedValues/Geometry/Containers expose copied fragment paint facts; no paint
  colors, glyphs, channels or page policy enter core. Auto atomics use an optional
  IntrinsicMeasurer; em requires a positive effective source font. Percentages
  with definite bases work; unknown-auto percentage dependencies still fail.

- `FitRequest.DeferVerticalBounds` supports intermediate composition of
  independently rooted fragments within one receiver. It retains finite geometry
  with negative/oversized vertical margins while preserving horizontal checks
  and paragraph height ceilings. It defaults to false. A caller using it must
  compose all selected roots and validate final physical bounds before accepting
  an arrangement; it is not permission to publish overflow as a fitted page.
  Root interiors remain contained; external sibling margins can collapse through
  ordinary FlowLayout. No channel, activation or scoring policy enters core.

- PRE-3 uses explicit `LayoutNode.AllowTextOverflow` on each normalized block owner;
  Build never infers it from styles or tags. Callback `Extent` is allocation;
  optional `TextBounds` is actual signed text layout bounds, copied before yield
  returns. Only that owner's text may overflow horizontally. Keep structural,
  atomic, marker and vertical checks strict, intrinsic widths unchanged, and
  preserve permission/bounds through atomic interiors, replay and continuation.
  FitAlternative exposes separate copied AllocationBounds/ContentBounds; permitted
  text does not grow allocation. Consumer projection/admission is separate work.

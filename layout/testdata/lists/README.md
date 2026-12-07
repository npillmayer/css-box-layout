# BOX-LIST-00 acceptance fixtures

Status: BOX-LIST-00 design data accepted 2026-12-07. BOX-LIST-01 executes the
`none-block-control` case through `TestMarkerlessListContractFixture`.
BOX-LIST-02 executes all eight `outside` cases through
`TestOutsideMarkerContractFixtures`; wider integration and failure regressions
live in marker_test.go/marker_lifecycle_test.go. BOX-LIST-03 executes the four
inside cases and block-first normalization case through
`TestInsideMarkerContractFixtures`/`TestInsideMarkerBeforeBlockFixture`, with
validation and lifecycle tests alongside. BOX-LIST-04 executes all `fit_traces`
and `receiver_bounds` cases in `fit_marker_test.go`, using the cloneable fake
provider in `fit_marker_service_test.go`. Scope/protocol scenarios have runtime
regressions for decoration removal, source identity, consumption and failures.
BOX-LIST-05 adds cross-entry validation, fixed-forest identity/provenance and
concurrent-invocation regressions in `list_audit_test.go`, plus executable
external-package examples in `list_example_test.go`. The bounded core sequence
is complete; these results do not prove downstream rendering or browser parity.
Expected results must remain independent of the code under test.

The authoritative rules are in [the core contract](../../../doc/CSS-Algo-Overview.md#unordered-list-contract),
with [typed API status](../../../doc/Pass-Signatures.md#list-contract-signatures)
and [delivery gates](../../../doc/Current-Checklist.md#unordered-list-checklist).

`box-list-00.json` uses CSS pixels and exact small integers. IDs are local to a
case, not global. Metric arrays are `[width,height,baseline,gap]`; rectangles are
`[x,y,width,height]`; line anchors are `[top,baseline,bottom]`; extents and intrinsic
bounds are `[width,height]` and `[min,max]` respectively. `expected` entries are
literal oracles. The markerless case separately names content intrinsic bounds
and border intrinsic bounds, the latter including the supplied 24px left padding.
Paths name normalized roles, with `item` meaning another list
item and `block` an ordinary non-BFC block. `paragraph` includes anonymous groups.
`outside` group offsets are final content-origin offsets, after margin collapse;
they do not independently test margin collapsing. Later integration tests must
construct source styles that yield those offsets as well.

Fake-service rules:

- Marker measurement returns the supplied metrics for the visible occurrence,
  asserts the source item and font size (16px unless a case says otherwise), and
  records calls. It returns no typography payload. None and outside-only
  intrinsic calls must not invoke it.
- Paragraph text comprises indivisible words, with a 4px space only between
  words on the same line. Natural text ascent/descent is 8/2. Empty paragraphs
  have no strut. An active outside request forces a first line, combining text
  and requested ascent/descent by maximum. Marker-only lines use marker metrics.
- An inside marker is the first indivisible item, with advance width+gap, a
  break after it and no preceding empty line. Overflow on an empty line is
  allowed. Gap stays in that line's advance; interword space at a wrap does not.
  Greedy fake wrapping supplies the numeric line results. Real break selection
  stays external; only advance/break opportunities/constraints are core policy.
- The fake fitter offers each complete-line prefix, retains its logical state
  in an independently cloneable checkpoint, and reports newly consumed inside
  placements. Marker-only progress uses Step without fabricated byte offsets.
  Outside marker consumption is a core fact associated with the selected line.

Fixture groups:

| Group | Test obligation |
| --- | --- |
| `outside` | Target selection, translated geometry, minima, fallback and zero-size lines |
| `nested` | Parent fallback and child anchor remain separate |
| `inside` | Wrapping, intrinsic bounds, marker-only and zero-size lines |
| `normalization` | Generated leaves survive before block children; none preserves ordinary structure |
| `fit_traces` | Rejected trials, exact suffix state, completion and locked atomic output |
| `scope` | Paragraph decoration removal and coordinate rebasing |
| `receiver_bounds` | Physical overflow, deferred vertical bounds and complete mode |
| `rejections` | Invalid typed input and provider protocol errors |

Rejection metrics can contain the strings `NaN` and `+Inf` to request IEEE
nonfinite inputs without invalid JSON numbers. `fit_traces` are scenario scripts,
not a backend checkpoint serialization format. Their widths/heights are receiver
bounds; the retry case uses a parent with 20px left padding and an unpadded item,
so line measure is receiver width minus 20. A non-fitting provider candidate is
distinct from an accepted fragment: its proposed marker consumption is discarded.
The runtime drivers validate
both callback requests and published output; arithmetic consistency of this file
alone does not prove pipeline behavior, source provenance or snapshot isolation.

# Structural fitting and exact resumption

Whole layout answers how large material becomes at a width. Fitting asks
which ordered prefixes fit a particular receiver and what remains after each.
The core enumerates. The [paginator](Page-Layout.md) chooses among arrangements.
Neither rejection nor inspection advances the input.

## Constructing a fitter

[`NewStructuralFitter`](../layout/fit.go) snapshots normalized static block
flow and binds a `ParagraphFitter`. `NewStructuralFitterWithOptions` also
accepts intrinsic, marker, container and fragmentation services and a fallback
font size. The fitter retains services. Continuations retain a private
structural program and immutable resume data. Each program has its own identity.
Use the same fitter across widths or bind the retained program explicitly
with `NewStructuralFitterFrom`.

The program orders block entry and exit, paragraph groups, tables and custom
entries. A block can be open at a break. Each `OpenContainer` records its next
child and whether opening or closing decoration is still owed. A structural
boundary from [normalization](Tree-Type.md) describes a position. Ask
`StructuralFitter.Boundary` for a legal stop. An unknown edge gives
`ErrInvalidFit` and a known edge inside indivisible material gives
`ErrUnsupportedFit`. A stop after a last child also closes ending ancestors.

### Paragraph keeps

Each `ParagraphKeep` covers a half-open interval `[Start, End)` of direct
paragraph ordinals within one host. Ranges must be nonempty, ordered and
disjoint. For example, `{Start: 0, End: 2}` keeps the first two paragraphs
together. Both wrap at the receiving width. A singleton range keeps one
paragraph whole. Adjacent ranges retain their common break. To keep
several groups together, supply the enclosing range alone. Overlapping
or nested ranges are invalid input. [`ValidateParagraphKeeps`](../layout/generated.go) checks
the ranges against the paragraph count. Construction and fitter snapshots
each copy the ranges they retain.

- For [generated paragraphs](Tree-Type.md#generated-paragraphs), supply
  `GeneratedContent.Keeps` when building the tree. Each owner is an
  anonymous block.
- For [authored paragraphs](../layout/README.md#keep-authored-paragraphs-together),
  use [`WithParagraphKeeps`](../layout/fit_keep.go) on a normalized
  host. The host and all direct owners must be static
  `BoxBlock` nodes with nonzero source IDs and no replacements or visible
  markers. Each owner has one anonymous inline group, which may be empty.
  The caller checks source membership and order. The returned host owns
  its child slice and shares the original owners and styles. Install it
  in a private tree for fitting. The original host remains unconstrained.
- For [one generated heading](../layout/README.md#keep-a-generated-heading-with-the-first-authored-paragraph)
  before authored paragraphs, use [`WithParagraphPrefix`](../layout/fit_keep.go).
  It copies the host and places the generated owner at ordinal 0.
  The first keep must start at 0 and include at least ordinal 1, even
  when that authored paragraph is empty. The heading's anonymous block,
  anonymous inline group and single generated text leaf have zero
  `NodeID` and distinct nonzero `BoxID` values. Construction checks for
  collisions throughout the host. Fitting checks the whole tree.
  The caller verifies the text source and its association with the host.

The snapshot rechecks the ranges and the declared owner shape. All
three paths use the same break rules. The snapshot takes its ordinals
from the final child list. A paragraph service can prepare H last and
still receive it first when fitting this section. The fitter uses the
group and owner IDs to request each paragraph. It never needs a marker
name or a preparation session.

A malformed declaration reports
`ErrInvalidFit` at the host. A second declaration cannot replace
existing ranges. The ordinals belong to this host alone. Two sections
with identical text may carry different keeps.

For four direct owners H, P1, P2 and P3, both policies below allow
a break before H and after P1. Neither allows a stop between H and P1
or partway through either paragraph.

| Keep ranges | After P2 | Inside P2 or P3 |
| --- | --- | --- |
| `[0,2)`, `[2,3)`, `[3,4)` | Allowed | Forbidden |
| `[0,2)` | Allowed | Allowed at a fitted line break |

The [fit snapshot](../layout/fit_snapshot.go) associates each kept owner
with the first owner of its range. A stop before the first owner or its
group leaves the opening edges pending. The end of the last group closes
its owner and any ending ancestors. Interior boundaries remain known for
inspection and return `ErrUnsupportedFit` as stops. Projecting the host
preserves its keeps. Projecting one owner out of the host drops its
obligations to siblings. The new checkpoint can resume only the
projected program.

For an authored section with P1, P2 and P3, `[0,2)` rules out a mandatory
stop before P2. Inserting H and applying `[0,2)` to the combined list
moves that restriction to the boundary before P1. A direct stop before
H leaves the top edge pending. A stop before P2 now follows a complete
opening. The [paginator](../../pagelayout/doc/API.md#authored-paragraphs-in-document-flow)
resolves authored forced breaks in its source plan and checks the
effective stops with `Boundary` before enumeration. It owns template
selection and scoring.

During [enumeration](../layout/fit_enumerate.go) every paragraph offer
still undergoes protocol and work checks. Only complete choices extend a
keep. The fitter checks the next operation and paragraph position before
publishing any prefix. If the range cannot fit, a prefix ending before it
remains eligible. A later receiver can try the pending range at a different
width. If no material before the range can fit either, exhaustive
enumeration yields no progressing prefix. A keep is never relaxed.
See the shared cases for [generated owners](../layout/fit_keep_test.go),
[authored owners](../layout/fit_keep_authored_test.go) and
[a generated opening](../layout/fit_keep_prefix_test.go).

In the [measured warning](../../tyse-api/doc/B1.4-PLAN.md#three-frames-with-real-fonts)
the opening fits on page 2 and P2 splits. From the same continuation,
238 px of inner width yields three more lines of P2 and 378 px yields
two. Both fragments retain the side edges. Only the fragment that
finishes P3 closes the section.

For a break within P3, the continuation retains both the paragraph
checkpoint and the open host. The next receiver resolves its own width.
Only the first fragment uses the host's opening edges and P3's top
margin appears once, where P3 starts. Compare the [selected frames](../../tyse-api/compose/testdata/proof/structured-document.svg)
with [declared cuts in finished geometry](API.md#declared-fragmentation).

## One enumeration

[`Enumerate`](../layout/fit_enumerate.go) takes a context, `FitRequest` and
synchronous visitor. Width is the containing width for block sizing. Width
and height are finite nonnegative CSS pixels.

1. Zero `Continuation` starts the program. Otherwise resume its exact cursor.
   Reject a foreign cursor, a foreign stop, a stop behind the cursor or a
   changed bound font context.
2. Resolve sizing at this width. Restore locked atomic values from the accepted
   prefix. Realize pending objects before requesting paragraph alternatives.
3. Try complete paragraph choices first, then descending logical endpoints,
   preserving provider order on ties. Explore extensions depth first before
   shorter block prefixes. Keep shorter choices even when a longer one fits.
4. Replay each proposed prefix and check physical bounds. Yield a snapshot
   pairing selected output with its exact continuation. `IncludeEmpty` offers
   the unchanged cursor last. A cursor already at the stop or end is reported
   even without that option.

`Complete` mode requires zero height, no stop, no empty option and no deferred
vertical bounds. It completes the available scope without physical rejection.
Numeric validation and work limits still apply. Atomic interiors and native
table cells use complete paragraph requests.

| Enumeration status | What a caller can conclude |
| --- | --- |
| `FitExhausted` | All alternatives were visited. With pending input and no progressing choice, no prefix fits under these constraints. |
| `FitStopped` | A visitor or provider stopped. Other choices may exist. |
| `FitFailed` | An error, cancellation or limit interrupted the call. Inspect the cause. |

`MaxSteps` bounds structural and atomic work, table cell measurement and
completion, and paragraph alternatives. Zero removes the local cap. Inspect
`*FitError` for the box and `errors.Is` for `ErrInvalidFit`, `ErrUnsupportedFit`,
`ErrFitProtocol`, `ErrFitLimit` or the backend cause. Previously yielded core
snapshots survive interruption. The higher-level
[`content.Fit`](../../pagelayout/content/fit.go) publishes a complete
alternative set only after successful enumeration. A provider stop without
exhaustion gives `content.ErrFitInterrupted`.

## Paragraph protocol

`ParagraphFitRequest.Width` is the resolved line measure. Height is a
conservative ceiling. The stack still has to account for margins and closing
edges. The provider yields each legal prefix with its extent, exact endpoint,
new object and marker placements, first-line facts and non-nil frozen output.
Calls to the visitor are synchronous. Stop yielding as soon as it returns false.

The `pagelayout/content.GroupFitter` contract makes height a limit on
acceptance. For a fixed width and checkpoint, raising the ceiling must preserve
the legal shorter prefixes and their continuation behavior. This lets
[content-height page trials](Frames.md) explore alternatives under a larger
ceiling and check them again at the actual receiving height.

- `ParagraphPosition` compares `Offset` then `Step`. A marker can advance
  the step at the same offset. A partial choice must advance and supply a
  checkpoint. A complete choice closes the group and has no checkpoint.
  In completion mode a complete suffix must be offered.
- `FitPayload.Clone` isolates backend data on receipt, inspection and resume.
  A clone may share immutable storage. Never capture callback scratch, nodes
  or live services. A position cannot reconstruct discretionary carry.
- [Atomic occurrences](../layout/fit_atomic.go) arrive in source order.
  Accepted objects carry their locked border dimensions. Return only newly
  consumed placements. Their identities must form a source-order prefix of
  pending objects even if physical order differs. Completion consumes all.
  The same accounting applies to [inside markers](Lists.md).
- A changed receiver can resize pending interiors. An accepted interior
  retains its geometry, used values, markers and paragraph output. It cannot
  be placed or measured again as part of the suffix.

## Replay and physical fit

[Replay](../layout/fit_geometry.go) builds a private tree containing only
selected material. Selected paragraph results act as leaves. Their interiors
are reused without repeating backend calls. The ordinary flow algorithm places
this fragment, including signed margins and empty-block collapse. The input
tree and computed styles stay untouched.

Opening edges appear only on the first piece, side edges on every piece and
closing edges on the last piece. The final content must fit **with** its
closing decoration. A later edge-only page cannot pay for it. Margins do not
collapse across receivers. `Containers()`, `UsedValues()` and `Geometry()`
expose selected facts for painting. Use `Paragraphs()` and `Atomics()` to
inspect the nested output.

[Bounds checking](../layout/fit_bounds.go) includes root margin advances,
translated frames, paragraph allocations, atomics, markers and custom
interiors. `Extent` is the nonnegative allocation advance. `AllocationBounds`
retains signed origins and `ContentBounds` also includes text. Only authorized
horizontal text overhang can cross a width limit. It does not increase advance.

`DeferVerticalBounds` is for intermediate composition of independently rooted
fragments in **one** receiver. Signed sibling margins may change the final
placement. Horizontal checks, paragraph ceilings and indivisible table height
remain active. The caller must [compose all selected roots](../../pagelayout/content/compose.go)
and verify final bounds before accepting the arrangement.

## Keeping the right state

| Question | Inspect or retain |
| --- | --- |
| Did material advance, possibly at zero height? | `Progress()` |
| Was the requested stop reached? Is the whole program drained? | `StopReached()` and `Complete()` separately |
| Which choice went further in this program? | `End().Compare`. Unrelated programs are incomparable. |
| How can the suffix execute at another width? | `Continuation()` itself, with matching services |
| What can be painted again? | Frozen output belonging to the selected occurrence |

The [executable example](../layout/fit_example_test.go) uses a one-unit line
height and one unit per ASCII byte. A 2 × 1 receiver takes `ab` from `abcd`.
Resuming in 1 × 2 lays out `c` and `d` on separate lines. The first output
remains `ab`. Restarting with a zero continuation would repeat the prefix.

[`BlockChild`](../layout/fit_child.go) and [`ParagraphChild`](../layout/fit_paragraph.go)
derive independent programs for available immediate children. They exclude
siblings and ancestor obligations. A detached paragraph takes the offered
line width directly. It keeps inline styles and inside markers and excludes
owner decoration. `NewParagraphContinuation` starts a whole such paragraph.
[Suffix measurement](../layout/fit_intrinsic.go) excludes consumed material.
See [API design](API.md#exact-child-scopes) for service and selection identity,
[Tables](Tables.md) for indivisible grids and [declared fragmentation](API.md#declared-fragmentation)
for finished boxes.

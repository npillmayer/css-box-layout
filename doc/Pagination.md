# Pagination, search and retry

[`pagelayout`](Page-Layout.md) asks three questions at different scopes.
What fits in a receiver? Which arrangement makes the best page on one
template? Which sequence of those pages completes the current span at the
lowest loss? Each choice must carry an exact successor. The same incoming
state can be tried against several templates.

## Ownership and page spans

A **span** contains the main material up to a forced break or the end of
main, plus all secondary targets owned by that interval, transitively.
It can require several physical pages. The [source ownership check](../../pagelayout/plan.go)
runs without fitting.

- `<a href="#n" data-flow-anchor>` must target one unique active secondary
  branch root in the same document. Each active routed root has exactly one
  such owner. Ordinary links do not activate content. Owners may themselves
  be secondary. Ownership must be acyclic and lead back to main.
- A target becomes eligible on the first selected fragment covering its owner.
  Coverage follows logical source and indivisible shaping clusters through
  bidi reordering, preserved whitespace and inline objects. An empty or omitted
  link attaches to following material in its block, otherwise preceding material,
  otherwise a structural boundary. At a break this affinity determines the span.
- Main block `break-before` values `page`, `left`, `right`, `recto` and `verso`
  all force a page boundary. There is no parity adjustment. Initial and
  coincident breaks coalesce. A first child's break carries the opening edges
  of its enclosing block. Inline, atomic and secondary break sites cannot
  supply a valid main stop.
- Queues keep author order. A later eligible target waits behind the head.
  A head belonging to a later span can make an otherwise valid document
  [impossible to drain](../../pagelayout/testdata/pagination/content/cross-span-fifo.html).

### Worked example

In the [source fixture](../../pagelayout/testdata/pagination/content/transitive.html),
chapter one owns a note which owns a figure. Chapter two starts with a forced
break and owns a second note. The [available templates](../../pagelayout/testdata/pagination/templates/receivers.html)
include main, notes and figures in different combinations.

![Three selected pages in two spans](diagrams/span-example.svg)

[Graphviz source](diagrams/span-example.dot) · [Executable assertions](../../pagelayout/document_test.go)

The first page uses `note-first`. Its notes receiver is above main, so the
note appears before the link visually. Actual source coverage on that page
activates it. The note activates a figure. The next page uses `figures-only`
while the main checkpoint stays at the forced break. Once the figure drains,
the next span starts. Page three uses `note-first` for chapter two and its note.

## State and local selection

[`State`](../../pagelayout/state.go) belongs to one `Pagination` context.
It combines a persistent bank, exact head continuations, activated and pending
targets, span and next page number. `Info()` returns inspection data. Taking
all of A and part of B from [A, B, C] leaves [B, C] with a checkpoint *inside*
B. Rejected trials leave the entry version intact.

[`PageAttempt`](../../pagelayout/page.go) takes an explicit template ID.
Eligibility callbacks apply to search only. For a fixed arrangement the
[enumerator](../../pagelayout/page_arrangements.go) performs these operations.

1. Visit main first and secondary channels in first-occurrence order. Within
   each chain follow frame source order. Try [legal prefixes](Fitting.md)
   and leaving a frame unused. A later wider frame may admit an object that
   the first cannot fit.
2. Resume the exact suffix at each new width. Compose roots sharing a receiver
   with normal sibling margin rules. Validate the complete composition,
   including decoration, signed bounds and terminal edges. Margins cannot
   collapse between frames.
3. Starting with activation at entry, follow owning events in the selected
   eligible material until the transitive set stops growing. Each placed
   secondary root must be active in the current span. A speculative placement
   can precede its owner in frame order. [Content-height frames](Frames.md)
   require this check after main is refitted at final geometry.
4. For each legal progressing page derive its successor and score. `CompareLocal`
   favors lower loss, then greater main progress, then greater progress in
   successive secondary channels, then earlier enumeration. Compare completed
   branches before the continuing position. Only the local winner enters search.

`Constructed` pairs the original state, frozen page, component score, progress
and successor. `NoFit` means this template cannot produce a progressing page
from the given state. Inspect `Obstructions()` for `AwaitingOwner`,
`FutureSpanHead` and `MissingReceiver`. `SpanComplete` means the input was
already drained. Operational errors give no candidate.

[Certified empty main intervals](../../pagelayout/empty.go) can advance to a
stop and process due ownership without manufacturing a page. An activated
target can still require a secondary-only page. Position metadata or page
numbering alone cannot justify a page.

## How page loss is calculated

[`AssessPage`](../../pagelayout/loss.go) scores validated facts. One point
equals 1,000,000 unsigned integer units. Round each weighted component once
to nearest with ties to even. Finite sums are checked for overflow. A distinct
blocked loss sorts after all finite scores and absorbs addition.

| Component | Default points | Charge |
| --- | ---: | --- |
| Page | 1 | Each physical page |
| Underfill | 0–1 | Area-weighted squared unused height |
| One-line split | 10 | Each single-line piece of a genuinely split paragraph. Adjacent pieces in a frame coalesce. |
| Carry | 1 | Each distinct active target still incomplete at page end, including on the page of activation |
| Missing main | 1 | Main remains in this span at entry but the template lacks a main receiver |

Underfill participants are fixed at entry. Include main receivers if main
remains in this span and receivers for already pending channels. Newly
activated targets can incur carry immediately. Their channels enter underfill
on a subsequent page if still pending.

For each participating frame, let A be its final content area and
`u = (height − occupied) / height`. Occupancy uses allocation, including
spacing and edges. The finishing main frame and later main frames contribute
zero to the numerator and keep their area in the denominator.

```text
underfill = roundEven(weight × sum(A × u² over nonexempt frames)
                             / sum(A over all participating frames))
```

With no participants the charge is zero. With two equal main frames, the
first half used and main ending in the second, the default is 125,000 units.
See the [numeric cases](../../pagelayout/testdata/pagination/scoring-expected.json).

## Search and completion

[`PaginationSearch`](../../pagelayout/search.go) explores one span. Each
round extends every retained unfinished path through each eligible template
in catalog order. A deterministic eligibility callback can restrict choices.
Keep the best completion separately. It consumes no beam slot.

- A path can safely be pruned if its accumulated loss plus the minimum page
  cost **exceeds** the best completed loss. Equality can still win on a tie.
- Rank survivors by accumulated loss, then the lexicographic sequence of
  zero-based catalog ordinals. Keep at most `BeamWidth` unfinished paths
  after the round. Zero selects 32. There is no state merging or automatic
  widening. Width cuts can discard the cheapest completion.
- `Stats()` distinguishes safe pruning and heuristic cuts. Even an untruncated
  result is optimal only within the configured eligibility and local one-winner
  policy. [Fixture comparisons](../../pagelayout/doc/PAGINATION-FIXTURES.md)
  illustrate this limit.

| Search result | Consequence |
| --- | --- |
| `SearchComplete` | `Selected()` covers the span. Check `HeuristicTruncated()` for discarded alternatives. |
| `SearchInfeasible` | Exhausted the configured choices without a completion or width cut. |
| `SearchHeuristicExhausted` | No retained path completed after width cuts. Feasibility is unknown. |
| `SearchCancelled`, `SearchLimited`, `SearchFailed` | Inspect the error. An `Incumbent()` may exist for inspection only. Shipout requires a selected sequence. |

The default work limits are 100,000 local steps per page attempt, 1,000,000
attempts per span and 10,000 depth rounds per span. An explicit `WorkLimits`
needs positive fields. Use a context for cancellation or deadlines.
`*PaginationError` preserves available template, channel, frame, box, position
and cause. Interruption supplies no partial local winner.

[`AdvanceSpan`](../../pagelayout/document.go) accepts an exact drained
nonterminal state. It preserves the main checkpoint, queues and page numbering.
`Paginate` repeats this transition until terminal main exhaustion and complete
transitive draining. A later failure leaves earlier selected spans available.

Check both the error and `DocumentResult.Complete()`. Infeasibility and
heuristic exhaustion can return an incomplete result with nil error.
`LastSearch()` explains the last attempt. A valid `State()` can support
explicit retry within the same live execution. A new configuration creates
another identity and cannot resume the old state. See
[delivery and painting](Page-Layout.md#5-deliver-and-paint).

# How pagelayout uses the box engine

The sibling Go module [`pagelayout`](../../pagelayout/README.md) takes two
independent HTML/CSS inputs. One defines available page designs. The other
contains styled source material. A **channel name** joins them. For example,
`flow-into: notes` creates a queue of notes and `flow-from: notes` identifies
a frame that can receive them. Placing text there preserves its original
computed styles.

![Template compilation and source preparation converge at pagination, followed by delivery](diagrams/page-layout.svg)

[Graphviz source](diagrams/page-layout.dot) · [Package guide](../../pagelayout/doc/README.md)

## Follow a document through the packages

The [complete Go example](../../pagelayout/shipout_example_test.go) uses a
local Gentium font, two paragraphs separated by a page break and a template
named `body`. From the `css-box-layout` checkout run

```sh
cd ../pagelayout
go test . -run '^ExamplePagination_Paginate$' -count=1 -v
```

Go checks that two spans complete and the consumer receives pages 1 and 2,
both using `body`. The example deliberately closes preparation before delivery.
The following steps explain the data that makes this possible.

### 1. Compile the available receivers

[`template.Load`](../../pagelayout/template/load.go) validates the collection
and returns an immutable catalog. The page in this example is 220 × 160 CSS
pixels. Its `main` frame starts at (10, 10) and offers 200 × 120. Template
frames have their own paint and box edges. They supply content rectangles for
layout, never a new CSS ancestor. [Frames](Frames.md) explains fixed defaults,
relationships and content-dependent heights.

### 2. Load and route source content

[`content.Load`](../../pagelayout/content/load.go) parses HTML, assigns source
identities in the repaired tree and computes styles in the original document
with `w3c-dom`. It audits author declarations, including losing declarations.
The loader neither fetches resources nor executes scripts. Readers supplied by
the caller remain caller-owned. A `*content.LoadError` exposes ordered source
and CSS diagnostics. See the [admitted HTML and CSS](../../pagelayout/doc/CONTENT-LOADING.md).

The body supplies the residual tree. [Routing](../../pagelayout/content/route.go)
extracts non-nested block branches before normalization. Each participating
source has one destination. Routes are case-sensitive. A route cannot begin
on the document or body root, under inline, atomic or table ancestry, or
inside another route. A valid explicit `flow-into: main` is redundant.
Suppressed content has source records but no flow material.

Before normalization the loader can [bind a fixed interior](../../pagelayout/doc/CONTENT-LOADING.md#fixed-box-bindings)
to an empty static block in the main tree. It sets `RenderNode.Custom` on
the original element. The resulting `BoxCustom` leaf keeps its place among
siblings. CSS fits the wrapper with its edges and the indivisible interior.
The [selected fragment](../../pagelayout/content/selected.go) retains the
matching entry from `CustomSelections()`.

The adapter calls [`BuildLayoutTreesWithProvenance`](Tree-Type.md) for each
projection, then [`InlineGroups`](Inline-Layout.md). Each group belongs to an
exact source snapshot and tree. Removing a routed branch can bring adjacent
text together. Ancestor decoration remains. An empty participating body can
own an empty group. A suppressed body has no main entry.

`Document.Bank()` is a persistent `registers.RegisterBank[content.Box]`.
Main holds the residual root, when present. Secondary entries are whole branch
roots in source order. The initial bank does not contain prepared handles or
mutable progress. [Registers](../registers/README.md) return new versions
on updates. They copy payload values, so referenced data must stay immutable.

### 3. Establish ownership and prepare text

[`pagelayout.Plan`](../../pagelayout/plan.go) validates owning links and
forced main-flow breaks. It relates source positions to spans without fitting
anything. [`content.Prepare`](../../pagelayout/content/prepare.go) separately
extracts every group and binds backend handles. Both operations use the same
source document. They can run in either order.

| Value | What it keeps | Owner |
| --- | --- | --- |
| `Document` and `SpanPlan` | Source styles, routes, structural positions and ownership | Caller retains immutable inputs |
| `PreparedSnapshot` | Group descriptions, coverage and preparation identity | Inspectable after closure |
| `PreparationSession` | Live handles to the matching backend | Caller closes it after execution |
| `Pagination` and `State` | Execution access and a persistent position within that run | Serialize use of shared services |
| Selected `Page` | Actual frame geometry, fragment placements and frozen output | Renderable while borrowed fonts and resources live |

The typography example supplies a style mapper, explicit local face and new
shaping stream per request. It uses `hyphens: none`. See
[paragraph preparation](Inline-Layout.md) for input mappings and the
[typography adapter](../../pagelayout/preparation/typography/README.md)
for backend setup.

### 4. Select pages

[`NewPagination`](../../pagelayout/state.go) checks the source, plan and
preparation identities. It copies options and borrows the session and fitter.
With loaded values and `prep` naming `pagelayout/preparation/typography`, the
central calls in a function returning `error` are

```go
run, err := pagelayout.NewPagination(pagelayout.PaginationConfig{
    Plan: plan, Catalog: catalog, Prepared: prepared, Session: session,
    Fitter: prep.FittingAdapter(),
})
if err != nil {
    return err
}
result, err := run.Paginate(ctx, run.InitialState())
if err != nil {
    return err
}
if !result.Complete() {
    return fmt.Errorf("pagination incomplete (%v)", result.LastSearch().Outcome())
}
```

Use [`PageAttempt`](../../pagelayout/page.go) to try one named template.
[`PaginationSearch`](../../pagelayout/search.go) chooses a complete sequence
for one span. [`Paginate`](../../pagelayout/document.go) repeats the search
across spans. The example's first break prevents the second paragraph from
entering the first page even when space remains. [Pagination](Pagination.md)
explains why a page containing only secondary material can also be necessary.

### 5. Deliver and paint

For each report in `result.Spans()`, call
[`span.Selected().Shipout(ctx, consumer)`](../../pagelayout/shipout.go).
The synchronous consumer receives each selected page in order. It may inspect
`Page.Frames()`, hand frozen fragments to `prep.InspectFragment`, or invoke
[`paint.WalkPage`](../../pagelayout/paint/paint.go) or its
[typed counterpart](../../pagelayout/paint/typography/README.md).

1. Draw the page and each frame, including unused frames, in catalog order.
   Use actual selected rectangles. Within a frame draw block decorations
   across all selected roots in structural preorder, background before borders.
2. Traverse content. At a custom wrapper, visit the retained box at the
   wrapper's content origin. Its decoration was drawn in step 1. Outside
   markers precede their item contents. Inside markers precede the selected
   paragraph. At each inline object, enter its
   frozen interior, draw its decorations and contents, then resume the outer
   paragraph. The neutral entry callback expires on return. Each immediate
   occurrence must be entered exactly once. Typed playback performs this join.
3. Draw only the supplied glyph ranges, in order, with the retained sized
   font. A paragraph can yield several ranges around atomic interiors.
   Sorting by x or walking the same text through its source nodes a second
   time would break bidi order or duplicate output.

Frame rectangles are page-local CSS pixels. A composed paragraph origin
already includes sibling placement. Add the frame content origin **once**.
For (20, 40) plus (4, 8), the page origin is (24, 48) px. The typed callback
uses (18, 36) big points because 1 CSS px equals 0.75 bp. Glyph coordinates
already include baseline and shaping offsets. See [paint order and units](../../pagelayout/doc/PAINT.md).

Delivery can fail after visible effects. `CompletedPages()`, `FailedPage()`
and `NextPage()` distinguish successful calls, a failing consumer and the
first undelivered page. Cancellation can arrive after the final successful
call. Check the report and error. The host owns recovery. Selection remains
unchanged and no automatic retry occurs.

## Choosing a smaller operation

| Need | Entry point |
| --- | --- |
| Inspect or preview a template | [`pgtmpl`](../../pagelayout/pgtmpl/README.md) |
| Measure or lay out a source subtree continuously | [`content.MeasureIntrinsic` or `content.Layout`](../../pagelayout/content/README.md) |
| Inspect fitting prefixes for one receiver | [`content.NewFitter` and `Fit`](Fitting.md) |
| Prepare a supplied caption or assemble finished boxes | [Extension API](API.md) and [usage examples](../../tyse-api/compose/README.md) |
| Fill an explicit queue of custom blocks independently of document ownership | [`tyse-api/flow`](../../tyse-api/flow/README.md) |

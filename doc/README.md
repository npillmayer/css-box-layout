# From CSS boxes to pages

Start with [**How pagelayout uses the box engine**](Page-Layout.md) to follow
one document from HTML to a drawing callback. To work on the layout engine
itself, start with the [**core algorithm**](CSS-Algo-Overview.md). To write a
custom formatter, read [**Extension API design**](API.md).

## Which package owns the decision?

| Question | Package | Guide |
| --- | --- | --- |
| Which boxes and anonymous paragraphs exist? | `css-box-layout/layout` | [Render input and normalization](Tree-Type.md) |
| What is the content width and where does a child start? | `css-box-layout/layout` | [Sizing, margin collapse and coordinates](CSS-Algo-Overview.md) |
| Which text bytes survive, and who lays out a line? | `css-box-layout/text`, `pagelayout/content`, `pagelayout/preparation/typography` | [Paragraphs and inline objects](Inline-Layout.md) |
| Where does a bullet, cell or fixed box go? | `css-box-layout/layout` | [Lists](Lists.md) · [Tables](Tables.md) · [Positioning](Positioning.md) |
| What fits, and how can the next frame resume? | `css-box-layout/layout`, `pagelayout/content` | [Structural fitting](Fitting.md) |
| How can a warning span frames? | `css-box-layout/layout`, `pagelayout/content` | [Generated paragraphs](API.md#generated-paragraphs-in-document-flow) · [Paragraph keeps](Fitting.md#paragraph-keeps) |
| What can a client generate, assemble or split? | `tyse-api/compose` and its engine interfaces | [API design and dependencies](API.md) · [Go examples](../../tyse-api/compose/README.md) |
| What receivers exist on a page? | `pagelayout/template`, `pagelayout/template/dsl` | [Templates and frame equations](Frames.md) |
| Which content waits, which template wins and when is a span complete? | `css-box-layout/registers` for queues, `pagelayout` for policy | [Pagination](Pagination.md) |
| What reaches my renderer? | `pagelayout/paint`, `pagelayout/paint/typography` | [Delivery and coordinates](Page-Layout.md#5-deliver-and-paint) |

## Run the examples

From the [`css-box-layout` root](../), run the deterministic core examples.
They need no font service.

```sh
go test ./layout -run '^Example(FlowLayout|InlineGroups|StructuralFitter)' -count=1 -v
go test ./text ./registers -run '^Example' -count=1 -v
```

Compare [continuous layout](../layout/flow_example_test.go) with the
[two-width fit](../layout/fit_example_test.go). The first produces one tree
of rectangles. The second keeps the prefix fixed and resumes the remainder.

Cross-module links assume sibling checkouts as in
[`pagelayout/go.mod`](../../pagelayout/go.mod). The font-backed examples use
`../opentype/testdata/fonts/GentiumPlus-R.ttf` relative to `pagelayout`.

```sh
cd ../pagelayout
go test . -run '^(ExamplePagination_Paginate|ExampleNewPagination_constrainedFrames|TestPaginateTwoSpansAndExactTransition)$' -count=1 -v
```

The three cases cover a forced page break, [content-sized notes](Frames.md)
and [a note that owns a figure](Pagination.md#worked-example). Go checks the
expected output. The [pagelayout documentation index](../../pagelayout/doc/README.md)
links to template collections, font setup, supported CSS and further fixtures.

## Terms that cross package boundaries

| Term | Meaning |
| --- | --- |
| Source box | A `content.Box` handle in a source snapshot. It can participate in more than one layout trial. |
| Layout node | A structural `layout.LayoutNode` with a build-local ID. Geometry lives in separate result tables. |
| Finished box | An immutable `layout.Box` with local placements and optional retained output. |
| Group | One normalized inline formatting context, even when empty. Its owner supplies the content origin. |
| Receiver | The area offered to a fit. A template frame's content box is one such area. |
| Continuation | An opaque executable position in one fitting program. A byte offset or a painted rectangle cannot replace it. |
| Channel | A named source-order queue matched to a chain of receiving frames. |
| Span | Main material up to a forced break or the end, together with every secondary target it owns transitively. |

## Trace a surprising result

- **Missing text or event.** Compare [source dispositions](Tree-Type.md#source-correspondence)
  with [processed byte mappings](Inline-Layout.md#bytes-styles-and-whitespace).
- **Correct width but no fit.** Inspect [signed bounds and closing edges](Fitting.md#replay-and-physical-fit),
  including outside markers and descendants.
- **A note never appears.** Inspect the [owner and queue head](Pagination.md#ownership-and-page-spans)
  and the final main geometry. An earlier unconsumed entry can block the queue.
- **No error and only part of a document.** Check [search outcome and truncation](Pagination.md#search-and-completion)
  before delivery.
- **Doubled offsets.** Follow the [content-origin chain](CSS-Algo-Overview.md#reading-a-result)
  once. Keep frame CSS pixels separate from typed glyph big points.

The diagrams have editable [Graphviz sources](diagrams/) and SVG previews.
For example, run `dot -Tsvg doc/diagrams/page-layout.dot -o /tmp/page-layout.svg`
from this module's root. The [external CSS book](reference/Mixu-Learn-CSS-Layout.txt)
provides general background. The guides above define the supported subset.

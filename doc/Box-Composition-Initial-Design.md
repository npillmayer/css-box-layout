# Initial design: custom box construction and composition

Status: initial proposal, 2026-12-10; revised throughout 2026-12-11 around the
shared Content and Box model, generated-text preparation, ordinary spacer boxes,
fixed packing defaults and semantic fragmentation, including repeated table
headers. Append, break penalties and spacer disposal at breaks are deferred.
BOX-EXT-00 freezes the initial construction, ownership and selection contracts;
BOX-EXT-01–02 implement neutral `layout.Box` construction, copied inspection,
ordinary spacers and fixed packing.
[The signatures](Pass-Signatures.md#extension-contract-signatures) distinguish
that implemented subset from later hooks. BOX-EXT-03 adds native adaptation,
facade composition and retained text/image painting; BOX-EXT-04 adds supplied-text
preparation (2026-12-12).
The facade's module location remains provisional. References to
`pagelayout/extension` identify its current home; they do not require it to remain
in that module. Production `pagelayout` packages must not depend on the facade.

Sections 1–4 describe the shared values and examples; sections 5–10 align the
extension contracts, ownership boundaries and three proposed implementation
stages. The first two stages keep new composites indivisible; stage 3 adds
declared vertical and table fragmentation. BOX-EXT-00–04 and design stage 1
are complete. BOX-EXT-05–06 complete design stage 2 with scoped execution and
indivisible custom flow/region placement. BOX-EXT-07 implements shallow vertical
splitting; BOX-EXT-08 table retention/repetition and client fragmenter binding
remain future work. The source-document pagination planner is unchanged.
Placeholder binding and interpolation are deferred (2026-12-12) to a broader
Typst-inspired concept. Placeholder examples below are future design sketches,
not BOX-EXT-05 or first-release requirements; see the
[future tasks](Extension-Exec-Roadmap.md#future-tasks).

[Extension-Exec-Roadmap.md](Extension-Exec-Roadmap.md) breaks these stages into
BOX-EXT-00–08 with concrete tasks and acceptance criteria. The first release ends
at BOX-EXT-06; BOX-EXT-07–08 add optional fragmentation.

This develops the composition boundary anticipated by
[pagelayout's extension discussion](../../pagelayout/doc/EXTENSION_API.md#proposed-package-structure).
The implemented CSS contract remains [CSS-Algo-Overview.md](CSS-Algo-Overview.md).
Record approved implementation decisions in [Exec-Roadmap.md](Exec-Roadmap.md),
actual signatures in [Pass-Signatures.md](Pass-Signatures.md), and completion
evidence in [Current-Checklist.md](Current-Checklist.md). This remains an initial
design, not another decision log.

## 1. Purpose and scope

Let clients construct larger boxes by arranging smaller boxes, including nested
horizontal and vertical assemblies and arbitrary calculated placements. Complex
tables, title blocks, parallel text, diagrams and annotations can then use
application-specific calculations without expressing their internal layout as
CSS box generation and placement rules.

The public model centers on two values: **Content**, which is prepared content
available for layout, and **Box**, which is a finished layout result. Content keeps
its existing abstraction and public name `Content`; the facade exposes core's canonical
`layout.Box` through a type alias, with no producer-specific result wrapper.
CSS layout produces boxes; manual composition accepts those boxes and produces more boxes
of the same type. Either kind of result can participate in further assembly or
be placed as a finished child by core layout.

The client owns its particular construction algorithm. Core supplies geometry,
checked assembly and immutable results. Source interpretation, preparation,
paragraph layout and drawing stay with their existing owners. A custom table
still needs a column/span algorithm; the API makes that algorithm possible
without implementing it in CSS core.

The first assembly profile is horizontal LTR, translation-only placement of
complete boxes, with fixed dimensions and ordinary empty boxes reserving space.
Variadic `hbox` packs boxes with their top edges aligned; variadic `vbox` packs
them with their left edges aligned. These defaults are fixed in the initial API.
Other arrangements use explicit placements. Append, elastic glue, stretch/shrink
optimization, arbitrary transforms and a TeX language interpreter are separate
work. The construction model is TeX-inspired; it does not promise TeX primitive
semantics. Shallow fragmentation is explicitly enabled on finished vertical
assemblies; ordinary construction remains indivisible by default.

### Topics for discussion

- **Generated content:** placeholders and supplied text share the preparation
  path below and produce Content. Generation context stays above typography;
  section 7 distinguishes authorised repetition from consumption, with broader
  owning-event behavior left for later discussion.
- **Vertical breaking (page breaking):** the direction below uses nesting as
  keep-together intent and lets an extension construct semantic fragments with
  exact remainders, both in flow content and when filling a region directly.
  Break penalties, discardable glue and spacer disposal remain undecided.

## 2. Shared Content and Box model

### Content: prepared content available for layout

Content can contain multiple paragraphs and nested structures. For HTML/CSS
input, source interpretation, box generation and the required preparation have
already taken place. Final width-dependent line breaks, dimensions and placements
have not necessarily been chosen. Clients need not decompose the content into
paragraphs to lay it out.

The liquid analogy is useful: the same content can be offered containers of
different widths without reconstructing it from HTML. It retains its source
styles and constraints, however. A fixed-width child or an unbreakable item can
exceed the available space. Flowable content is not a promise that every offered
container will fit it.

A Content value can describe either the whole available content or an exact
remainder after filling. Trying a layout does not mutate an earlier Content
value. The remainder preserves the information needed to continue; it cannot be
reconstructed merely from a text offset or a rectangle.

Keep the public name `Content`, currently defined as
[`pagelayout/extension.Content`](../../pagelayout/extension/content.go). It already
represents an immutable handle to prepared content, including whole scopes, exact
remainders and exhausted values. This design extends that abstraction for
supplied text and composition; it does not introduce another prepared-input type.
`Content` is prepared input available for layout; `Box` is a finished result.

Current flow registers contain `content.Box` source handles, while preparation
is associated separately through `content.PreparedSnapshot`. That snapshot is
preparation state behind the Content handle, not a competing public Content type.
The flow integration below carries the relevant scope, preparation and exact
remainder together through engine-owned contracts. Native flow payloads do not
require the facade's Content or Selection types; facade adapters preserve their
association with the public values.

### Generated text and prepared Content

Newly generated text enters the common model as prepared Content, available for
measurement, layout and filling. Generation chooses the content; preparation
turns concrete styled text into reusable paragraph content. An unresolved
placeholder remains a front-end recipe until its value is known. It is not a
prepared Content value whose text can change during layout.

There are two front ends to one preparation path:

- An HTML/CSS placeholder supplies a template, its captured resolved styling and
  source association. The document extension binds values from an explicit
  context, such as the number of the candidate page.
- Application code supplies a string and explicit typed styling, using the
  configured fonts and text services. It need not manufacture HTML or DOM nodes.

After binding and the required text preprocessing, both paths converge:

```text
concrete text + resolved styles + whitespace policy
    -> itemization and font selection
    -> bidi analysis and paragraph preparation
    -> prepared paragraph + retained paint/provenance
    -> Content
    -> layout(content, width) -> Box
```

The HTML/CSS front end captures styles during ordinary document processing;
binding a placeholder does not require repeating parsing, selector matching,
cascade or box generation. Supplied text enters at the text boundary. New text
still needs itemization and shaping, but this is a typed library operation, not
evaluation of markup or a scripting language. Applications choose the text and
when to prepare it; library services can perform the pipeline consistently.

#### Module boundaries and existing preparation services

| Owner | Generated-text responsibility |
| --- | --- |
| Application or document-level extension | Choose text and bind placeholders using explicit document/page context; formatting and generation policy live here |
| Document adapter (`pagelayout/content`, with `w3c-dom` for HTML/CSS interpretation) | Capture placeholder styling and provenance, perform text preprocessing and supply neutral text/style inputs |
| `typography/glyphing` and `glyphing/paragraph` | Itemize styled text, select among configured fonts, and prepare reusable paragraphs with injected services |
| `khipu` | Compile and retain paragraph content through its shaping/preparation machinery; no placeholder, page-number or scripting semantics |
| Preparation adapter (`pagelayout/preparation/typography`) and content/extension facade | Map neutral inputs to typography and present prepared paragraphs as shared Content with paint, origin, consumption and resource-lifetime associations |
| `css-box-layout` | Use neutral layout/fitting services and geometry; no dependency on concrete typography, DOM or generator implementations |

Typography is the home of the text-preparation service. The generation hook and
page context belong above it. The facade may expose a small text-to-Content
operation without requiring each application to implement the preparation steps.
Concrete typography binding stays in the preparation adapter; content and core
use neutral service contracts. Section 5 sketches the extension contracts;
exact registration and Go signatures remain provisional.

Most of the text machinery exists already:
[`StyleMapper.Itemize`](../../typography/glyphing/itemize.go) accepts a string and
style spans, and
[`paragraph.Prepare`](../../typography/glyphing/paragraph/prepared.go) resolves
bidi and prepares reusable content without a target width. It delegates to
[`Khipukamayuq.PrepareParagraph`](../../khipu/encoding.go). `paragraph.Prepare` does not
normalize whitespace, itemize again or parse CSS; front ends must provide
consistent processed text and whitespace facts before that boundary.

BOX-EXT-04 implements this front end as `content.PrepareText(TextRequest, Preparer)`
and `extension.NewTextService(...).PrepareText(ctx, request)`. The request accepts
`Text string`, a resolved `textstyle.Style` and `GeneratedOrigin{Name, Template}`.
The shared normal/pre whitespace processor runs before the existing typography
pipeline; it owns internal Cord/styled representations. One style, normal line
height and configured fonts define the initial profile. The facade service owns
the preparation sessions it creates; it returns ordinary paragraph Content for
measurement, layout and filling. Supplied text has no Document or HTML source
identity. Its retained origin and byte ranges describe the supplied string;
an optional template token associates the result without claiming HTML bytes.
Scoped hook execution is implemented in BOX-EXT-05. Placeholder binding is deferred
to the broader future concept and has no assigned implementation stage.

#### Binding values before layout

A footer template such as `Page {pageNumber}` can capture its style once. For a
candidate page, the extension binds the value and prepares the resulting text:

```text
label   = "Page " + formatPageNumber(context.pageNumber)
content = textService.prepare(label, footerStyle)
box     = layout(content, width=footerWidth)
```

`textService` denotes the content/extension facade backed by typography;
the names are illustrative. `footerStyle` includes the explicit text and layout
settings. Binding must happen before measurement of the affected candidate.
Generated Content is stable for that candidate, and retries must not mutate
earlier content or accepted output. Preparation can be reused when the text,
styles and preparation context are unchanged; different receiving widths reuse
the same preparation through existing layout operations. Painting consumes the
selected frozen result and does not generate or prepare text again.

An independent footer or label is the simplest case. Substitution within ordinary
paragraph text can affect neighbouring shaping, bidi analysis and line breaks;
the straightforward general approach prepares the resulting paragraph. Treating
a field as an isolated inline box would be a different typographic contract.
Neither arbitrary substitution into prepared knots nor reuse of all previous
shaping is implied.

A candidate's current page number can be known before its layout is accepted.
Total page counts and forward references may not be known then. Reserved geometry,
additional layout passes and convergence policy need separate design; accepted
frozen output cannot simply be rewritten to contain a wider replacement.

#### Minimal initial generated-text profile

- One plain-text paragraph per request, used as an independent label, footer or
  other ordinary Content leaf; no generated HTML or nested document parsing.
- One explicit resolved style with paragraph direction, language, whitespace and
  line-height policy, within the existing supported text profile. Font selection
  uses already configured resources and injected services, without implicit font
  discovery or loading.
- Requests contain concrete supplied strings and explicit styles. Placeholder
  binding/interpolation is deferred; a future front end may reuse this preparation
  path once it has produced concrete text and styling.
- The result is reusable prepared Content, with owned or stably retained text,
  styles, paint and origin associations. Existing resource-lifetime and serialized
  service-use contracts continue to apply.
- Preparation failure publishes no content; rejected layout trials consume
  nothing and leave earlier prepared values and selected boxes unchanged.

Mixed-style generated text, placeholder binding/interpolation, total
page counts, forward references and arbitrary markup generation remain later
extensions. Repeating an existing table header normally reuses prepared content
or a finished Box and does not require new text preparation. Its presentation
occurrences follow section 7; broader owning-event behavior remains deferred.
The text factory does not by itself authorise arbitrary source duplication.

### Box: one common finished result

A Box has known allocation dimensions, retained contents and determined child
placements. It can be positioned without laying out its contents again. A box
may represent a complete layout or the portion selected by a finite fill;
"fragment" can describe that portion without becoming another public box type.

| Producer | Result exposed to the client |
| --- | --- |
| CSS layout of prepared content | A Box containing the resulting laid-out structure |
| Horizontal or vertical assembly | A Box containing positioned child boxes |
| Arbitrary calculated placement | A Box containing explicitly positioned child boxes |
| Empty-box construction | A Box reserving fixed dimensions without painted content |
| Finite filling | A Box for the selected content, together with remaining Content |

All these boxes support the same inspection and composition operations.
CSS-produced children retain their geometry and source associations. A generated
wrapper or spacer need not originate in a DOM element. The producer's identity
must not require a separate client conversion before composition.

### Relationship to existing CSS boxes

A CSS-generated box initially describes structure and constraints: children,
formatting behavior and dimensions that may still be `auto` or percentages.
A finished box records the layout obtained under particular constraints. These
are related stages of the same content, but they serve different operations.

| Current native representation | Role |
| --- | --- |
| [`layout.LayoutNode`](../layout/box.go) | Structural input to the supported CSS algorithms; geometry is held separately |
| [`pagelayout/content.Box`](../../pagelayout/content/document.go) | An unsized source handle, qualified by snapshot/tree/ID; no used geometry or continuation |
| [`layout.LayoutResult`](../layout/layout.go) and content results | Existing native results whose geometry and retained content must be presented through the common Box model |

The proposed finished Box is not simply another name for an unsized CSS node.
Existing Go identifiers should not force an unfamiliar public term: source
handles can remain qualified/internal or be renamed when implementing the model.
No alias or conversion API is needed solely to preserve the current spelling.

Hand-building a current `LayoutNode` still invokes CSS layout rules. A writable
geometry map alone also lacks retained content and source ownership. The shared
Box API therefore needs checked construction and a consistent result view over
existing native outputs; that result view does not exist yet.

## 3. Operations and examples

The central operations are conceptually:

```text
layout(content, width)          → Box
fill(content, width, height)    → selected Box + remaining Content

emptyBox(width, height)         → Box
hbox(boxes...)                  → Box
vbox(boxes...)                  → Box
compose(positioned boxes, ...)  → Box
```

These sketches omit errors and progress reporting. The Go facade retains the
existing Selection result from Layout/Fill; its target Box accessor projects the
finished result while Rest preserves exact Content. See the
[frozen signatures](Pass-Signatures.md#extension-contract-signatures).
Complete layout may retain
finite overflow. A finite fill can report no fit, leaving the input unchanged
and producing no selected box. Exhausted content and an invalid value remain
distinct, and empty content can still have structural obligations.

### Ordinary spacer boxes and fixed packing defaults

`emptyBox` constructs an ordinary Box with finite, nonnegative allocation
dimensions and no painted content. A spacer is simply a use of this box; there
is no separate gap value, constraint object or glue type. Convenience constructors
make the intended dimensions explicit:

```text
hspace(12) = emptyBox(width=12, height=0)
vspace(8)  = emptyBox(width=0,  height=8)
```

The box has its dimensions before assembly. There is no context-sensitive
`gap(...)` that changes meaning according to its parent. Zero width or height is
valid: a horizontal spacer still contributes its width to packing and fitting,
even though it has zero height and no ink. Ordinary assembly must not discard it
as empty. This does not decide whether a spacer at a vertical break is retained
or discarded; that separate policy is deferred.

`hbox` and `vbox` accept only a variadic sequence of Boxes. In argument order,
`hbox` places each child immediately after the previous child's allocation width,
at `y=0`; `vbox` places each child immediately below the previous child's
allocation height, at `x=0`. Their allocation dimensions are:

```text
hbox: width = sum(child widths), height = max(child heights)
vbox: width = max(child widths), height = sum(child heights)
```

With no arguments, either operation returns a valid empty box of size `(0, 0)`.
There is no automatic separation, configurable alignment or child resizing.
Spacers contribute through exactly the same packing rules as every other Box.
Retained descendant overflow remains visible independently of these allocation
dimensions.

### Lay out general content, then assemble boxes

```text
title = layout(titleContent, width=312)
left  = layout(leftContent,  width=120)
right = layout(rightContent, width=180)

row    = hbox(left, hspace(12), right)
result = vbox(title, vspace(8), row)
```

`titleContent`, `leftContent` and `rightContent` are general prepared values.
Each can contain several paragraphs or nested boxes. `layout` delegates their
existing internal behavior to the appropriate services; it does not redo source
box generation. `hbox` and `vbox` assemble the finished results. Spacer boxes do
not invoke CSS margin collapsing, and assembly does not reflow the children.

For CSS-derived content, the offered width remains containing space: authored
source widths still apply. An extracted paragraph uses it as a line measure.
This preserves the existing layout contract rather than implicitly ignoring CSS.

A client can also calculate every `(box, x, y)` placement itself. Both packing
and explicit placement return the same Box type, which can be nested again.

### Further assembly; append deferred

Extend an arrangement by composing its finished box with further boxes:

```text
row  = hbox(a, hspace(12), b)
row2 = hbox(row, hspace(12), c)
```

`row2` contains `row` as one finished child. It does not reopen or flatten `row`,
repack its original children or modify an earlier result. Every separation is
explicit: `hbox(row, c)` adds no space between the two boxes. The chosen operation
supplies the direction; the result needs no retained gap or alignment policy.

There is no `Box.append` operation in the initial API. Its semantics are deferred,
including whether it would extend a child sequence or create another enclosing
box, and how its direction would be specified for a Box from any producer.
The shared Box model does not require distinct HBox/VBox result types or a
retained construction recipe to support ordinary nesting.

### Nesting expresses keep-together intent

When a vertical assembly is explicitly made available for breaking, its immediate
children are the units between which cuts may occur. Nested boxes remain whole:

```text
vbox(a, b, c)        // possible cuts: a | b | c
vbox(vbox(a, b), c)  // possible cut: (a, b) | c
```

The second form expresses the client's intent to keep `a` and `b` together.
Exposing the outer list does not recursively unpack the inner box. The two forms
have the same ordinary packing geometry but deliberately different break
opportunities. Neither nesting nor a later fitting operation may silently flatten
them. If a grouped child does not fit, the candidate makes no progress through it.

This gives a useful table model after column allocation: each row is an
indivisible horizontal assembly of cells, and a nested vertical group can keep
several rows together. An extension operates on these logical rows/groups.
Native table wrappers such as `thead` and `tbody` must not accidentally hide all
row boundaries merely because they occur in the implementation's tree structure;
the exposed break structure must express the intended grouping.

Arbitrary Boxes remain indivisible unless a breaking capability is explicitly
provided. Vertical-looking coordinates alone do not authorise cuts. Retained
child boundaries and break capability describe legal fragmentation; they do not
require a retained packing policy for append or a recipe for reflow.

### Reusing a box in CSS flow

Suppose `panel = hbox(left, hspace(12), right)`. Standalone placement can position
`panel` at an explicit page coordinate. Ordinary CSS flow could instead receive
it as one finished child between an introduction and a following paragraph:

```text
introduction
[ left | 12px gap | right ]   ← panel
following paragraph
```

CSS positions the panel as a unit. Its left/right arrangement stays intact; its
children do not become an ordinary vertical block-child sequence. An outer CSS
wrapper may contribute its own padding, border and margins around the panel.
Those edges are applied once, independently of the layout already inside it.
The mechanism for associating a panel with source content is left for the later
hook discussion; this example specifies the intended placement behavior.

Placing a finished Box again and reflowing its contents are different operations.
To obtain a new layout at another width, use the original Content, or an
explicitly retained construction recipe if such an operation is introduced.
The shared Box type does not cause already determined line breaks to change.

### Vertical breaking with semantic continuations

The same fragmentation contract should apply when a generated Box is inserted
into flow Content, including a flow register, and when it is filled into a page
region explicitly. The register stores remaining content; it does not determine
legal cuts. An extension supplies the content-specific splitting knowledge, core
checks the proposed fit and consumption, and page layout selects and commits a
candidate. Explicit filling can select a candidate without constructing a page.

Existing mechanisms provide a model: typography's
[`FitFragment`](../../typography/glyphing/paragraph/fragment_fit.go) selects the
longest fitting whole-line prefix of retained geometry, while
[`FitPrefixes`](../../typography/glyphing/paragraph/prefix_fit.go) and core's
[`StructuralFitter`](../layout/fit_enumerate.go) enumerate fitting alternatives
with exact continuations. A generic generated-box operation can reuse that
protocol; typography's paragraph-specific VList representation does not become
a dependency of core. The [current table fitter](../layout/fit_table.go) still
consumes a complete grid as one indivisible operation.

For a successful partial split, the conceptual interface is:

```text
split(box, availableWidth, availableHeight) -> placedBox, remainderBox
```

Both outputs are ordinary Boxes, associated with the exact input and its logical
consumption. This sketch omits status, errors and internal continuation metadata;
it does not define the hook registration API. Complete consumption has no
remainder. No fit has no placed prefix and leaves the input unchanged. Failure or
interrupted enumeration is distinct from exhaustive no-fit. The
`fill(Content, ...)` operation in this model still returns remaining Content;
the remainder Box and its continuation become the remaining entry in that content.

#### Example: a table with repeated headers

A table in the main flow contains one header and five data rows. At the bottom
of the receiving region, the available height accommodates the header and three
rows, including the required spacing and outer edges. A fitting hook delegates
to an extension, which constructs:

```text
input        = table(header, row1, row2, row3, row4, row5)
placedBox    = vbox(header, row1, row2, row3)
remainderBox = vbox(header, row4, row5)
```

These are composition sketches: the extension also constructs any required
fragment borders, spacing or other decoration. It decides which rows may be
separated and which header to repeat. Core checks the completed prefix's actual
physical bounds, including the header and decoration; clipping cannot make an
oversized prefix fit.

The two outputs are a speculative candidate. They do not mutate the input or
replace a flow-register entry on construction. Only acceptance advances the
flow to the exact remainder. Repeated trials, including rejected trials, must
leave the original and earlier accepted output unchanged.

The remainder retains immutable table semantics, resolved column widths and the
exact next data row, so the extension can split it again. If the next region
only fits one remaining row with its header, it can produce:

```text
nextPlaced    = vbox(header, row4)
nextRemainder = vbox(header, row5)
```

No additional public box type is required for this state. Library helpers can
retain the qualified consumption and continuation associations internally.
Frozen values must not retain live execution services merely to identify how
the remainder can be resumed.

A partial table fragment must advance the data-row cursor. A repeated header
alone is not progress while data rows remain. If the header plus the next
permitted row/group does not fit, return no-fit and the unchanged input.
Zero-height rows can still represent logical progress; painted height is not
the consumption measure.

Reuse column widths calculated from the whole table, along with completed cell
and row geometry. Independently laying out each fragment as a new table could
change column alignment and line breaks. Splitting translates and repackages
fixed geometry. A differently sized later region requires either fitting that
same geometry or explicitly requesting width-dependent layout from retained
Content; splitting alone never silently reflows it.

The repeated header shares immutable content but has a distinct presentation
occurrence. It must not consume the source header again or automatically repeat
one-time owning events. Section 7 distinguishes authorised repetition from
source consumption; the stage-3 proof uses event-free headers, with broader
repeated owning-event behavior deferred.

Treat the hook as part of speculative fitting. The example shows one selected
pair; the section-5 enumerator also offers shorter admitted alternatives. Direct
fill may select greatest progress, while page layout may choose another valid
candidate. Break penalties and the retention/disposal of spacers at a cut remain
separate, deferred decisions.

## 4. Proposed composition API and retained results

Keep native geometry operations near the existing `layout` machinery. At the
user-facing boundary, Content layout and composition must expose the same Box
value. BOX-EXT-00 freezes the following geometry model in `layout`, with namespace
exports in `extension`; the full core inspection/error signatures are in
[Pass-Signatures.md](Pass-Signatures.md#extension-contract-signatures).
BOX-EXT-01–02 implement the types and constructors below in `layout`.
BOX-EXT-03 implements facade namespace exports and native retention/traversal.

```go
type Box struct { /* opaque immutable layout and retained-content associations */ }

type OptionalBaseline struct {
    Present bool
    Y       float32 // offset from the box's top allocation edge
}

type Placement struct {
    Box  Box
    X, Y float32 // child's allocation origin in parent-local coordinates
}

type CompositionSpec struct {
    Width, Height float32
    Baseline      OptionalBaseline
    Children      []Placement
}

func Compose(spec CompositionSpec) (Box, error)

func EmptyBox(width, height float32) (Box, error)
func HSpace(width float32) (Box, error)
func VSpace(height float32) (Box, error)
func HBox(boxes ...Box) (Box, error)
func VBox(boxes ...Box) (Box, error)
```

`Compose` copies and validates the specification and returns a complete immutable
Box. Its own allocation is `(0, 0, Width, Height)`. Plain composite wrappers have
no implicit CSS padding, borders or margins; clients express insets as placements.
CSS-produced children keep their existing content/border geometry and root
spacing advances. Native adaptation uses the published FitFragment extent as Box
allocation and retains signed bounds separately, without shifting negative origins.
Packing must not apply source margins a second time or collapse them between
manual children; see the [root-spacing fixtures](../layout/testdata/extension/README.md).

`EmptyBox` is a checked childless composition. `HSpace` and `VSpace` construct
such boxes with the other dimension set to zero; they return the same Box type.
Zero dimensions are valid, while negative or nonfinite dimensions are invalid.
A valid empty box is distinct from an invalid/uninitialized value.

`HBox` and `VBox` use the same checked assembly operation with the fixed packing
rules above. Their arguments are only Boxes; there are no gap or alignment
options, and no policy is retained for a future append operation. Custom spacing
uses spacer boxes; custom alignment uses `Compose` with calculated placements.
Arbitrary placements also permit overlap.

Optional baseline metrics remain available for native results and explicit
composition. Initial `HBox`/`VBox` neither align baselines nor synthesize a parent
baseline; retained child metrics are unchanged. A baseline explicitly supplied
to `Compose` must be finite and inside the allocation, including endpoints. An
absent baseline's Y is ignored and canonicalized to zero. It is not inferred from
height.

Box inspection should return copied metrics and placements:

- Declared allocation width/height and optional baseline.
- Aggregate structural allocation bounds and content-layout bounds, including
  translated descendants. These are not exact glyph-ink bounds.
- Source associations, with explicit generated cases.
- Ordered child placements. Coordinates do not determine logical source order.

Core computes aggregate bounds from retained children; a small declared outer
allocation cannot hide overflow. Retain individual facts and owner-specific
text-overflow permissions as well as aggregate inspection bounds. Overlap does
not imply clipping or content deletion. Initial paint traversal follows declared
child order; rendering must not sort children by X/Y position.

### No client-facing import step

A client should be able to write:

```text
a = layout(contentA, width=120)
b = layout(contentB, width=180)
c = hbox(a, hspace(12), b)
```

There is no intervening "import CSS result as a composable box" operation.
Adapting today's native result structures is implementation work behind these
operations. That adaptation must preserve geometry, root offsets, spacing
advances, source links and retained contents. It does not create another public
category of box based on where the result originated.

A public Box represents its complete retained content, not just rectangles.
The native core remains concerned with geometry and neutral associations; the
content/typography adapters retain the corresponding paragraph, image and paint
payloads. Their implementation must keep those associations usable for the box's
lifetime without exposing bookkeeping tables or live preparation sessions to the
client. Core does not gain dependencies on DOM, glyph or painting types.
Custom border/rule geometry is retained with the drawing content so rendering
does not repeat the client's table calculations.

### Identity bookkeeping stays internal

Suppose two independent layouts each number an internal child `7`. When their
boxes `a` and `b` are assembled, the library must distinguish `(layout A, 7)` from
`(layout B, 7)`. It cannot concatenate their geometry maps by integer ID alone.
The existing source-qualified handles already demonstrate this distinction.

The client only needs the Box values `a` and `b`. The implementation preserves
source qualification and assigns identities to their placements automatically;
there is no namespace that the client must create or manage. Reusing the same
Box in alternative assemblies leaves it unchanged. Deliberately placing the
same source content more than once also requires occurrence and owning-event
semantics. The repeated-header example above requires an explicit distinction
between authorised presentation repetition and logical consumption. The
generated-text preparation path is defined above; general repetition and
owning-event extensions beyond the section-7 contract remain open.

## 5. Extension hooks and proposed fragmentation

The extension contracts use the same Content and Box values as direct calls.
A selected portion is still a Box; there is no separate public Fragment type or
client-facing import operation. The sketches below describe the content/extension
facade. BOX-EXT-05 implements producers and complete formatters through
`Producer`/`Container` declarations and per-run `Execution` bindings; see the
[implemented signatures](Pass-Signatures.md#extension-contract-signatures).
Fragmentation below remains a proposal. Core implements neutral geometry and fitting contracts beneath it; it
must not import the facade's concrete content or typography types.
The same rule applies to production `pagelayout` packages. Engine-facing hook
interfaces belong to the owning engine, using core/native request and result
types. Facade adapters implement those interfaces and the application wires them
into execution. The facade sketches below do not become engine import dependencies.

| Operation | Input | Result |
| --- | --- | --- |
| Produce prepared content | Explicit application inputs and scoped preparation services | Content |
| Compose at a width | Prepared child Content values and scoped layout services | Box |
| Fragment a completed box | Box, usable region dimensions and its declared breaking capability | Alternatives associating a placed Box with an exact remainder Box |

The host binds capabilities through explicit per-run configuration and immutable
source/box descriptors. There is no global mutable registry. A box can identify
its applicable fragmenter and retain immutable continuation data without retaining
a live callback, preparation session or page-search workspace. Reusing the box
requires compatible execution resources when further work is requested; inspecting
or painting accepted output does not invoke an extension.

### Generated content: producer inputs above preparation

The producer receives explicit immutable application inputs before affected
content is measured. It may use the text-preparation facade:

```text
produce(inputs, textService) -> Content
textService.prepare(concreteText, resolvedStyle) -> Content
```

Supplied strings use explicit resolved styling and the paragraph preparation path
from section 2. A producer may also reuse admitted existing Content. Repeated
presentation of an existing Box is a separate operation and need not prepare text
again. Placeholder syntax, interpolation, captured placeholder styling and
page-context value binding belong to the deferred broader concept.

Front ends preprocess text; the preparation adapter binds configured font
services and maps neutral inputs to typography. Generated content receives
explicit origin and lifetime associations. Generation failure publishes no
Content; retries cannot change earlier Content or selected Boxes. Producer
execution adds no page-number, total-page-count or forward-reference semantics.

### Width-dependent composition

A complete formatter lays out its prepared items and returns an ordinary Box,
using `HBox`, `VBox` or `Compose` from section 4:

```go
type ContainerFormatter interface {
    Compose(ComposeRequest) (Box, error)
}

type IntrinsicFormatter interface {
    Intrinsic(MeasureRequest) (IntrinsicWidths, error)
}

type MeasurementServices interface {
    Check() error
    Intrinsic(Content, IntrinsicRequest) (IntrinsicWidths, error)
    MeasureContainer(Container, layout.ContainerRequest) (IntrinsicWidths, error)
}

type LayoutServices interface {
    MeasurementServices
    Layout(Content, LayoutRequest) (Box, error)
    Compose(Container, layout.ContainerRequest) (Box, error)
}

type ComposeRequest struct {
    Context      context.Context
    Items        []Content
    ContentWidth float32
    Services     LayoutServices
}

type MeasureRequest struct {
    Context  context.Context
    Items    []Content
    Width    float32
    Services MeasurementServices
}
```

`NewExecution` binds these callbacks to immutable `Container` declarations and
borrows compatible layout services. Its configured MaxWork budget spans each
top-level invocation, nested hook/service calls, fitting steps and intrinsic
checkpoints. Measurement callbacks receive no final-layout capability. The scoped
service admits exact inputs and extracted child scopes, without exposing DOM or
mutable layout nodes. It expires on return and retains no execution/input reference
after expiry. Service errors remain failures even if a callback ignores them.

Complete output must place an intact complete issued trial for every required
input, including empty inputs. Discarded trials do not count as consumption.
Copied attachments or native Boxes from another invocation cannot stand in for
an issued child result. This checks supplied child scopes; it does not derive a
parent Selection or advance a flow register. Manual geometry/spacers remain
ordinary Box construction, and declared source duplication is still deferred.

`LayoutRequest.Width` retains its existing meaning in this design: containing
space for CSS-derived Content, line measure for an extracted or generated
paragraph. Returning a Box never erases source width constraints or silently
reflows an already finished child. `HBox`/`VBox` have their fixed top/left defaults;
custom alignment uses calculated placements through `Compose`.

The initial formatter requires definite width. Auto-width use additionally
requires `IntrinsicFormatter`; missing measurement is unsupported, not an
invented zero or unbounded size. A fixed Box has equal intrinsic allocation-width
endpoints, with descendant overflow retained separately. Measurements keep the
existing finite min/max contract and publish no final layout.

A successful complete formatter accounts for all required input content,
including empty children. Trials may lay out a child more than once, but only the
selected occurrence contributes to consumption. Checked assembly carries these
associations with the Box. Generated spacers add geometry without pretending to
consume source text; authorised repetitions follow section 7.

### Fragmentation: placed Box and exact remainder

Fragmentation is an optional capability on an otherwise indivisible Box. It
operates on completed geometry and declared logical units. BOX-EXT-07 implements
`WithVerticalBreaks`, `SplitCuts`, checked `SplitAt` and `EnumerateSplits`. The
initial descriptor carries a built-in shallow policy and immutable capability
identity. A `SplitCut` belongs to one exact Box; `SplitAlternative.Rest()` is the
exact fixed remainder and continuation. There is no separate public offset or
client callback in this stage. See the [implemented signatures](Pass-Signatures.md#extension-contract-signatures).

For BOX-EXT-08, the proposed client fragmenter contract builds on that boundary:

```go
type BoxFragmenter interface {
    Enumerate(SplitRequest, func(SplitAlternative) bool) (FitEnumeration, error)
}

type SplitRequest struct {
    Box           Box // exact currently available box, possibly a remainder
    Width, Height float32
}

type SplitAlternative struct {
    // Opaque association of input, optional placed/remainder Boxes,
    // exact logical consumption and immutable continuation data.
}
```

Checked construction helpers create alternatives; copied accessors expose their
boxes and progress facts. A caller must not be able to attach an unrelated
remainder to a prefix by supplying a guessed offset or a new bounding rectangle.
The ordinary `split(box, width, height)` example in section 3 shows one selected
pair. A convenience operation can choose greatest progress after enumeration.

Use the existing Exhausted/Stopped/Failed distinction. Enumeration offers all
admitted fitting prefixes, including shorter choices; returning one selected
pair alone does not establish exhaustion. A complete choice consumes all available
content and has no remainder. Exhaustive enumeration with no progressing choice
is no-fit and leaves the input unchanged. A false visitor stops immediately;
errors, cancellation and work limits cannot be reported as exhaustive no-fit or
publish a provisional best through a selecting facade.

The provider can be invoked during speculative fitting, not only after a page
has been committed or painted. A whole-box completion may be one alternative.
A request uses the usable local region budget; final admission still checks
actual geometry and enclosing edges. Returned remainders retain the capability
association and immutable data needed for another split.

For vertical assemblies, only declared immediate-child boundaries are exposed.
`vbox(vbox(a, b), c)` keeps `(a, b)` together; traversal must not recursively invoke
inner fragmentation to defeat that grouping. Table extensions operate on declared
rows/row groups, retain column allocation, and can add repeated header occurrences.
Core validates geometry and declared consumption; it does not choose which table
rows semantically belong together or which header should repeat.

### Execution and lifetime

BOX-EXT-05 supplies copied per-run bindings and native engine interfaces, with
no engine-to-facade dependency. Successful generated preparation remains owned by
the host text service. Failure rolls back preparations created by the invocation
and its nested producers, without closing borrowed host services.

Generation and preparation must be scheduled through compatible services before
a result is needed for fitting. Child layout runs through the scoped service;
an extension must not recursively reopen an already-borrowed public preparation
session. Adapter support is required: existing final inline callbacks are not
implicitly speculative composition or generation callbacks.

Services expire with their invocation and cannot be retained or used concurrently
without an explicit contract. Output owns copied placements and stable content
associations; continuations retain immutable data, not services or a history of
trials. Accepted output is frozen for replay. Standalone assembly does not advance
a flow register; only acceptance of its associated selection advances content.

Repeated trials share execution limits and cancellation accounting. Reject
recursive self-layout/dependency cycles and qualify all continuations to their
input and capability. Arbitrary client code must cooperate with cancellation;
the engine cannot forcibly bound a callback. Errors preserve causes and source
or generated-origin locations. Unsupported capability, invalid output, service
failure, interruption and exhaustive no-fit remain distinct; callback failure
never silently substitutes ordinary CSS layout.

## 6. CSS boundary and sizing policy

| Input kind | Sizing and placement contract |
| --- | --- |
| CSS-derived Content | Width is containing space; authored dimensions, edges and internal CSS behavior still apply |
| Extracted or generated paragraph Content | Width is its line measure; an extracted owner's outer box edges are excluded |
| Finished Box from any producer | Placement preserves its internal geometry; a new receiving width does not reflow it |
| Manual assembly | Fixed child allocations, explicit spacer Boxes and calculated placements; no implicit CSS margins, table fixup or gap policy |
| Responsive custom container | CSS resolves outer width/edges/margins; the formatter returns its interior as a Box |
| Fragmentation candidate | Extension supplies a placed Box and exact remainder; all repeated content and fragment decoration count toward fit |

There is no client-facing conversion between native CSS results and composable
Boxes. Adapters preserve source styles, root offsets, spacing advances and retained
contents internally. Composition does not reparent the DOM, rerun the cascade or
change font selection. Generated text uses explicit preparation; it is not an
instruction for core to parse or evaluate new HTML.

A responsive formatter's content allocation must agree with the resolved custom
container width. Finite child overflow stays visible; it cannot silently enlarge
that allocation. An already finished Box may be placed inside a CSS wrapper at
its fixed size. Outer wrapper edges apply once around it, independently of any
edges already retained in its children.

The source adapter preserves custom-container identity and logical child
boundaries before normalization can split or regroup them. Use explicit typed
admission and capability binding, not a disguised `BoxTable`, image or ordinary
block. Source-less Content likewise needs a supported content entry, not a
fabricated DOM node. Native tables remain tables; an optional fragmentation
adapter exposes their logical rows and retained geometry through the common model.

BOX-EXT-06 implements this boundary with `layout.CustomBlock` / `BoxCustom`,
`content.Block`, and facade `NewBoxContent` / `NewContainerContent`. The shared
Content operations remain transactional; `FlowBlock` exports a native entry.
`pagelayout.FillBlockFlow` fits a persistent FIFO prefix and returns an explicit
version-qualified acceptance. It is independent of source-document span planning.
The [roadmap evidence](Extension-Exec-Roadmap.md#ext-stage-06) records the current
API and proof. BOX-EXT-07 adds `EnumerateBlocks` / `EnumerateBlockFlow` and exact
partial remainder entries. Selection publishes only after exhaustion; `Progress`
includes partial units while `Count` counts completed flow entries. Static block embedding is the first CSS target. The custom interior forms a
containment boundary, so internal margins cannot collapse into outer flow.
For splitting, account for already placed content and applicable wrapper edges
when offering the usable budget and validating the final prefix. The extension
owns its fragment-specific header/border arrangement; CSS wrapper edges are not
applied again inside that arrangement. First/last fragment facts must remain
explicit for painting and continuation.

Fixed table fragments retain the whole table's column widths and completed cell
geometry. A narrower region can therefore yield no-fit. Reflow requires an
explicit Content/recipe operation and cannot modify already accepted fragments.
Inline embedding, baseline fallback and positioned ancestry remain separate
admission decisions.

## 7. Geometry, ownership and fitting invariants

### Geometry and immutable values

Use CSS pixels and the current float32 representation at the core boundary.
Accumulate in float64 where required, reuse directed publication and finite
checks, and compare fit in the published domain. Packing advances each published cursor
by a float64 addition followed by upward float32 publication; the final cursor
is allocation. This prevents a positive child from rounding away at a boundary.
A positive operand lost even in the float64 intermediate still requires one
outward float32 step beyond the larger operand; adding zero does not advance.
Conversion to typography or print units remains an adapter responsibility. No
overflow tolerance is added.

Content scopes, Boxes and selected continuations remain logically immutable;
inspection returns copied metrics and placements. A valid empty Box is distinct
from an invalid value. Zero dimensions do not erase content or logical progress.
`HBox` and `VBox` pack fixed allocations with top/left alignment, including
ordinary spacers, and retain nested boundaries. They neither align baselines nor
synthesize a parent baseline; explicit `Compose` uses checked supplied metrics.

Complete layout may retain finite overflow, negative placements and overlap.
Finite fitting checks structural/atomic bounds and the existing owner-specific
text exceptions. Small wrapper dimensions cannot conceal descendant overflow,
and clipping cannot turn an oversized composition into a fitting fragment.
Child order, not coordinate sorting, determines traversal order.

### Consumption, occurrences and repetition

Keep these facts separate:

- **Logical consumption:** selected source/generated content advances exactly
  once. A partial selection partitions the available scope into consumed content
  and an exact remainder, without omission or double consumption.
- **Presentation occurrences:** each placement has its own internal identity and
  retains its original source or generated origin. Independent local BoxIDs are
  qualified automatically. Reuse in alternative trials consumes nothing.
- **Authorised repetition:** a continuation header may share immutable content
  with the original header while creating a new presentation occurrence. It is
  explicitly identified as repetition, not a second consumption of that source.

Coverage checks use qualified occurrences and consumed ranges; sharing a source
NodeID alone does not establish duplicate consumption. A complete formatter must
account for all required logical inputs, but that is not a blanket prohibition
on declared presentation repetition. Ordinary composition cannot infer permission
to repeat merely because the same Box was passed twice.

The initial repeated-header proof uses headers without owning events. Repetition
must not automatically activate a footnote, route content or repeat another
one-time event. Unsupported repeated effects fail explicitly until their policy
is defined; retained source/paint associations are not deleted to conceal them.
Generated text receives its own origin association. Its preparation does not
consume unrelated HTML source or authorise repetition of existing content.

### Fitting and replay

New composites are indivisible in stages 1–2; existing CSS Content fitting keeps
its current behavior. A Box without a fragmentation capability remains indivisible
in stage 3. Oversized indivisible content consumes nothing. A zero-height child
can advance a logical cursor, but painting a repeated header alone cannot advance
a table's remaining data rows.

For shallow vertical breaking, retain the input identity and next child boundary;
for tables, retain exact remaining rows/groups, column allocation and repeatable
header associations. General Content continuation retains its existing opaque
checkpoint. No remainder is reconstructed from coordinates, line counts or an
unqualified source offset. Returning a remainder Box preserves its exact
continuation association without exposing bookkeeping to the client.

Freeze accepted geometry and content for replay. Painting or resuming past an
accepted prefix must not regenerate text, rerun its formatter or reshape its
accepted children. A compatible new request may lay out remaining Content at a
new width; a fixed Box remainder preserves its internal layout. Alternatives and
rejected trials leave input and earlier selections reusable.

Legal-cut discovery and candidate selection remain separate. Complete enumeration
is required before a facade reports exhaustive no-fit or selects a best candidate.
Already yielded immutable snapshots can remain valid after interruption, but do
not establish that the choice set is complete. Speculative selections advance no
register or page state until accepted.

Penalty values, discardable glue and spacer disposal at a cut remain undecided.
The first fragmentation profile admits boundaries without standalone spacers at
the cut; admitting cuts involving those spacers requires the deferred policy.
Ordinary assembly continues to retain spacer dimensions. Coordinated cuts inside
parallel columns or table cells are outside the initial profile.

## 8. Module and package boundaries

The facade's **module location is provisional**. Its current package is
`pagelayout/extension`, distinct from the root `pagelayout` package. It can move
to a separate module while retaining its dependency on public `pagelayout/content`
and core APIs. Relocation alone does not remove that content-engine dependency;
making the facade independent of the pagelayout module would require a separate
backend-boundary or module-extraction decision.

| Owner | Responsibility |
| --- | --- |
| `css-box-layout/layout` | Neutral Box geometry and content associations, checked composition, fixed packing, qualified fit/continuation facts, optional native fragmentation protocol and structural replay |
| `css-box-layout/registers` | Persistent generic storage; no generation, preparation, break selection or page policy |
| `w3c-dom` | HTML/CSS syntax, cascade and checked source values used by the document adapter; no manual packing or page-context evaluation |
| `pagelayout/content` | Content scopes and exact remainders, source/generated origins, coverage/events, retained payload associations and native-result adaptation behind the common Box view |
| Extension facade (currently `pagelayout/extension`; module location provisional) | Convenient Content/Box and text-preparation facade, scoped services and capability adapters over public engine contracts; eventual script binding |
| `pagelayout/preparation/typography` | Map neutral text/style inputs to concrete typography, retain paragraph/paint data, convert units and join prepared output to Content/Box ownership |
| `typography/glyphing` and `glyphing/paragraph` | Font/style itemization, reusable paragraph preparation, measurement, layout and retained paragraph geometry using configured services |
| `khipu` | Paragraph content, shaping/preparation and breaking machinery; no DOM, placeholder, page-number or generator policy |
| Root `pagelayout` | Engine-owned page/hook contracts, receiver/page choices, acceptance, activation, scoring and progression of document state |
| Application host | Supply explicit generation context and wire facade adapters, engine services and resource lifetimes |
| Client extension | Choose generated text, column widths, spacer Boxes, nesting, placements, legal row groups and repeated-header/fragment decoration |
| Painting and `docrender` adapters | Traverse accepted presentation occurrences and emit completed drawing without generation or layout work |

The public shared model is presented through content/extension adapters over
neutral core data. Core must not import `pagelayout` content types, typography,
a script runtime or `docrender`. Concrete typography dependencies stay in the
preparation adapter; content/extension consume injected neutral services. The
application wires implementations, configured font resources and their lifetimes.

Preserve this production dependency direction, independently of module placement:

```text
extension facade -> pagelayout/content -> css-box-layout/layout
extension facade --------------------> css-box-layout/layout
root pagelayout -> pagelayout/content
```

**Pagelayout must not depend on the facade.** Its root, content, preparation,
template and painting packages must not import the facade or expose facade-owned
Content/Selection types in engine contracts. The current facade package is an
outward-facing client of those engines even while it shares their module.
Applications may depend on both and install adapters through engine-owned hooks.
Core likewise never imports the facade. Relocation must preserve this direction
without an `internal`-package access dependency or a reverse facade requirement in
pagelayout's `go.mod`. Integration tests that import the facade move to the
facade/consumer test layer if needed to keep that module dependency one-way.

Keep the initial native geometry/fitting contracts near `layout`. Extract a
lower-level shared package only when dependency requirements justify it, without
copying geometry types or adding public conversions between producer-specific
boxes. Standalone construction and hook output use the same checked assembly and
ownership path. Stored capability descriptors retain no execution service.

A native-table adapter can expose immutable logical rows/cells and column results
without making header repetition a CSS-core policy. It must preserve explicit
row grouping rather than treat every internal `thead`/`tbody` wrapper as a
keep-together request. The extension supplies semantics; core and content adapters
validate the declared results and continuation. Rendering remains downstream.

## 9. Three implementation stages

BOX-EXT-00–06 and stages 1–2 are complete, including supplied-text preparation,
scoped execution and bounded indivisible flow integration. BOX-EXT-07 completes
the shallow vertical part of stage 3; BOX-EXT-08 remains unstarted. Reuse the implemented preparation, layout
and fitting paths; no parallel engine or compatibility-only import API is planned.
Construction and selection targets are frozen; later bridge/hook signatures follow
concrete ownership proofs in their assigned packages. [Extension-Exec-Roadmap.md](Extension-Exec-Roadmap.md) assigns
contract work to BOX-EXT-00 and tracks the three stages as BOX-EXT-01–04,
BOX-EXT-05–06 and BOX-EXT-07–08 respectively.

### Stage 1 — Shared values, text preparation and fixed composition

Introduce the Content/Box facade over existing native results and exact
remainders. Implement checked `Compose`, ordinary `EmptyBox`/`HSpace`/`VSpace`, and
variadic `HBox`/`VBox` with their fixed defaults. Add the minimal supplied-text
preparation service through the typography adapter. New composites remain
indivisible; responsive hooks, scoped producers and automatic CSS
embedding follow in stage 2.

Acceptance criteria:

- CSS-derived Content and a generated single-paragraph Content both lay out to
  the same Box API, usable directly in nested assembly without client conversion.
  Existing Content filling preserves its exact remainder and source constraints.
- Numeric examples verify summed/max dimensions, top/left alignment, nested child
  identity, explicit spacers and empty argument lists. Zero-height horizontal
  spacers retain width; no gap option, baseline inference or append is introduced.
- Manual placements retain negative offsets, overlap and honest descendant
  bounds; nonfinite coordinates and negative dimensions fail atomically. Invalid
  values remain distinct from valid empty Boxes.
- Colliding native IDs are qualified internally. Inspection and alternative
  assemblies cannot mutate earlier values; no selection consumes content merely
  because it was constructed.
- Supplied text uses one explicit style and whitespace/line-height policy with
  configured fonts. It produces reusable Content with a generated origin and
  retained paint; invalid input or preparation failure publishes no result.
- A bounded adapter proof renders mixed text/image assemblies from retained
  resources after preparation closes, without reshaping or source reopening.
  Borrowed font/resource lifetimes remain explicit.

### Stage 2 — Scoped generation, formatters and indivisible integration

Bind Content producers and width-dependent formatters through explicit
execution configuration. Producers use admitted Content or concrete strings and
styles through the existing text service. Implement scoped
Content measurement/layout, optional intrinsic sizing, typed source admission,
static block embedding and indivisible custom-box fitting with frozen replay.
Start at definite width; admit auto-width only with a valid intrinsic provider.

Acceptance criteria:

- A producer prepares a concrete label or reuses admitted Content, preserving
  origin and the ordinary measurement/layout/fill API. Different explicit inputs
  in a new invocation cannot mutate earlier Content or selected Boxes.
- Production completes before affected measurement; stable Content does not
  regenerate on reuse. No font discovery, HTML reparsing or paint-time generation
  is hidden in the service. Placeholder support remains on the future-tasks list.
- A formatter lays out unequal child Content values at two widths and returns ordinary
  Boxes; earlier geometry/content remain unchanged. Missing intrinsic capability
  fails explicitly when auto-width measurement is requested.
- CSS-derived Content honors source widths and edges; generated/extracted
  paragraphs use their line measure. Fixed Boxes preserve interiors, and CSS
  wrapper edges apply exactly once around the returned content allocation.
- Foreign/stale scopes, invalid coverage, recursive layout, service re-entry and
  unsupported duplication fail without changing input or publishing partial output.
  Generated inputs are explicitly admitted and not fabricated source consumption.
- Direct filling and the flow bridge consume an indivisible custom Box wholly or
  not at all. Zero-height logical progress survives. Rejected trials change no
  register; accepted output replays without generation or layout callbacks.
- Cancellation, limits and service failures preserve causes and exact retry state;
  ordinary CSS block/table/list behavior remains covered by regression checks.

### Stage 3 — Shallow vertical breaking and repeated-header tables

BOX-EXT-07 implements the declared shallow capability, checked alternatives,
immediate-child cuts, explicit keep-together grouping and exact remainder Boxes.
The table portion remains BOX-EXT-08: extend native-table retention/adaptation to expose logical
rows/groups and resolved column/cell geometry. Implement the repeated-header
example as a client extension, with explicit presentation-repetition accounting.
Use the same protocol in direct region filling and the flow bridge; do not
silently enable breaking for all existing Boxes or tables.

Acceptance criteria:

- `vbox(a, b, c)` exposes admitted child boundaries; `vbox(vbox(a, b), c)` keeps
  `(a, b)` intact. No recursive flattening, cell cut or clipping invents a prefix.
  Initial cut fixtures have no standalone spacers at their boundaries.
- All admitted fitting prefixes, including shorter alternatives, are available.
  Exhausted, stopped, failed and exhaustive no-fit remain distinct; a selecting
  facade publishes no provisional best after interruption.
- A header plus five rows splits into header+3 and header+2 when that is the
  available fit. The remainder can split again into header+1 and header+1 without
  re-consuming accepted rows or reopening their layout.
- Every candidate counts its repeated header and decoration toward actual fit.
  Header-only partial output makes no row progress; an oversized next row/group
  returns no-fit with unchanged input. Zero-height rows can still advance once.
- Both fragments retain whole-table column widths and cell layout. Source
  `thead`/`tbody` wrappers do not hide admitted row cuts. Changed receiving widths
  do not silently reflow fixed remainders or alter already accepted output.
- The first repetition proof uses an event-free header with fresh presentation
  occurrences and shared retained content. Data-row consumption remains exact;
  undeclared duplication and unsupported repeated owning events fail explicitly.
- Selected Boxes and remainder checkpoints retain qualified input/capability
  associations and survive rejected alternatives. Direct fill and flow insertion
  agree on progress and remaining rows; accepted rendering needs no live hook.
- Native tables without the capability remain indivisible. Regression and rendered
  proofs cover source/paint retention, fragment edges and resumption. Row/column
  spans, collapsed borders and coordinated cell/column splitting remain outside
  this first table-fragmentation profile.

For each stage, use deterministic core services and numeric oracles plus
owning-module integration/proof evidence. Run core test/race/build/vet release
checks and the relevant adapter/typography checks for implementation changes.
Core-only tests cannot certify generated-text lifetime, source retention,
repeated-header painting or consumer pagination integration. These stages do not
require penalty scoring, spacer disposal, append or a scripting interpreter.

## 10. Questions to settle before implementation

- Whether the extension facade stays in its current module or moves to another.
  Its ownership and outward dependency direction are fixed; its module location
  remains provisional and does not block neutral Box construction. Any relocation
  updates imports and integration-test ownership without reverse engine dependencies.
- Broader source-document pagination integration beyond BOX-EXT-06’s typed
  custom blocks and bounded register bridge. Existing source routing, span
  ownership and search remain separate; Boxes retain no callbacks.
- Checked construction of split alternatives: how declared logical coverage,
  progressing endpoints, exact remainders and authorised repetitions are bound
  to one input and verified without exposing client bookkeeping.
- The broader Typst-inspired concept that will include placeholders/interpolation:
  its context access, evaluation timing and style/origin associations remain open.
  BOX-EXT-04 already supplies concrete text preparation; placeholder support has
  no assigned BOX-EXT stage and is not required for scoped producer execution.
- Native-table exposure of logical rows, declared row groups and fixed column
  results, plus the division of fragment decoration and enclosing CSS edges.
- The explicit initial repetition contract and rejection of unsupported owning
  events; broader repetition/activation behavior needs a later extension.
- Intrinsic sizing under unknown dimensions and the existing source-context
  requirements when an auto-width formatter requests child measurement.

Append, configurable HBox/VBox alignment, penalty values, discardable glue,
spacer disposal at vertical cuts, transforms, arbitrary stacking and broader
inline/positioned embedding remain deferred. Later generated-text profiles may
add mixed styles, inline substitution, total page counts or forward references.
Later fragmentation may add spans, collapsed borders, reflowing table continuations
and coordinated parallel-column/cell cuts. None is implied by permission to
compose Boxes or repeat a declared header.

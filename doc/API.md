# Extension API design

The extension API lets a client generate prepared material, try different
layouts, and assemble finished results. The engine owns source accounting and
validates each proposed fragment. The client owns its formatting policy.
A trial can be discarded without moving a cursor in the source document.

Three independent questions govern the interface.

1. **What is still available?** A Content value identifies an exact scope and
   the state needed to resume it.
2. **What would this trial place?** A Selection pairs the result with progress
   and an exact remainder. A Box alone carries only finished output.
3. **Who can accept it?** The owner of a flow or pagination state decides
   whether to advance that state. Measuring, composing and painting have no
   such authority.

## Current package dependencies

The middle column lists **direct production imports** within the two engines.
Paths omit `github.com/npillmayer/` and abbreviate `golang.org/x/` as `x/`.
The last column groups other dependencies. Standard-library packages are omitted.

| Importer | Imports within the two engines | Other dependencies |
| --- | --- | --- |
| `css-box-layout/text`, `css-box-layout/registers` | None | None |
| [`css-box-layout/layout`](../layout/) | `css-box-layout/text` | `x/net/html` |
| [`tyse-api/compose`](../../tyse-api/compose/) | `css-box-layout/layout`, `pagelayout/content` | None |
| [`tyse-api/flow`](../../tyse-api/flow/) | `css-box-layout/{layout,registers}`, `pagelayout/content` | None |
| [`pagelayout/content`](../../pagelayout/content/) | `css-box-layout/{layout,registers,text}`, `pagelayout/internal/generatedstyle` | `w3c-dom` styles, dimensions and styled trees, `x/net/html` and `atom` |
| `pagelayout/internal/generatedstyle` | None | `w3c-dom` and `x/text/language` |
| [`pagelayout/preparation/typography`](../../pagelayout/preparation/typography/) | `css-box-layout/{layout,text}`, `pagelayout/content`, `pagelayout/internal/generatedstyle` | `cords/styled`, `khipu`, `typography`, `uax/bidi`, `w3c-dom`, `x/text/unicode/bidi` |
| [`pagelayout`](../../pagelayout/) | `css-box-layout/{layout,registers}`, `pagelayout/{content,template}` | `x/net/html` |
| `pagelayout/template` | `css-box-layout/layout`, `pagelayout/template/dsl` | Constraint algebra, DOM and HTML packages |
| `pagelayout/paint` | `css-box-layout/layout`, `pagelayout`, `pagelayout/{content,template}` | None |
| `pagelayout/paint/typography` | `css-box-layout/layout`, `pagelayout`, `pagelayout/{content,paint,preparation/typography}` | `khipu/contracts`, `typography/render`, `x/text/unicode/bidi` |

The two `tyse-api` packages import only core packages and the content adapter.
Neither engine imports them. A host selects the typography and paint adapters. In
particular, finished geometry in `layout` can retain opaque output without
knowing a font, page template, scripting language or document register.

The [production import diagram](../../pagelayout/doc/API.md#current-package-dependencies)
shows both ways of filling an empty block. The content adapter can attach
paragraph data for native layout or a custom interior for separate formatting.
Only the responsive interior needs a formatter callback at trial time.

**Runtime calls go through interfaces owned by the caller.** A bound
[`*compose.Execution`](../../tyse-api/compose/execution.go) implements
the following contracts. This direction keeps executors out of immutable values.

| Interface | Operation and result |
| --- | --- |
| `content.ProducerExecutor` | `ProduceContent` returns `content.PreparedInput` with the preparation, root and continuation associations needed by the adapter. |
| [`layout.ContainerExecutor`](../layout/extension.go) | `MeasureContainer` returns intrinsic widths. `ComposeContainer` returns the finished interior at the requested content width. |
| [`layout.FragmenterExecutor`](../layout/fragment_executor.go) | `EnumerateFragments` yields alternatives for one exact finished input and local receiver. |

## Identity and the unit of work

| Value | Identity and ownership |
| --- | --- |
| `layout.LayoutNode` | Structural input. A numeric `BoxID` is local to the build. |
| `content.Box` | Source handle qualified by an immutable snapshot, tree and occurrence. |
| [`compose.Content`](../../tyse-api/compose/content.go) | A prepared block, isolated paragraph, admitted custom entry or its exact remaining scope. Copies preserve qualifications. |
| `compose.Item` | An immediate remaining child of a particular Content, at its original ordinal. |
| `compose.Selection` | A trial from a particular input. Its Box can be retained separately from its Rest. |
| `compose.Box` | Alias of [`layout.Box`](../layout/composition.go). Native results and manual assemblies share one immutable representation. |
| `content.SelectedBox` | An occurrence in a selected native fragment, with access to its structural and paragraph facts. |

`NewContent` requires a covered normal-flow block. Construction and inspection
need no live session. Zero Content is invalid and reports `Empty() == false`.
A valid empty paragraph may still owe a structural step, a marker or an event.
Only an exhausted scope reports `Empty() == true`.

### Exact child scopes

For a parent containing A, B and C, a cut inside B leaves B at ordinal 1
with `Continued` set and C at ordinal 2 with it clear. A cut between two
grandchildren of B still continues B. Merely opening the parent does not start C.

- [`Content.Items`](../../tyse-api/compose/items.go) uses the normalized
  structure. A `BlockItem` may be anonymous. A `ParagraphItem` is a leaf
  including its styled runs and inline objects. Inspection returns copies.
  `ItemInfo.Box` still describes the original source on a suffix.
- `Item.Content` projects the exact available child. Filling that projection
  ends at the child boundary and leaves the parent untouched. Starting again
  from its original source box would replay already consumed material.
- `PreparedSnapshot.Children`, `BlockChild` and `ParagraphChild` project
  the structural program. `NewFitterFrom` binds that program to the matching
  preparation. Each extraction has its own scope identity. A root ID alone
  cannot key a fitter cache.
- A continued block retains pending edges, inherited font context, discretionary
  carry and consumed atomic interiors. Pending objects can resolve at a new
  width. An isolated paragraph takes its line measure from the receiver.
  Its owner's width, margins, border, padding and background stay outside.

A logical endpoint orders alternatives. It cannot reconstruct a checkpoint.
Two breaks at the same byte may carry different discretionary material.
A marker can advance a step at byte zero. Resumption requires the exact Rest.

## Text and preparation

Source and supplied paragraphs use the same preparation protocol. Preparation
resolves styles and reusable typography. Receiver-dependent line breaks and
placement remain undecided. Some discretionary shaping can be lazy. Finished
output never needs reshaping for assembly or painting.

### Concrete text and styled runs

- [`PrepareText`](../../tyse-api/compose/text.go) accepts literal UTF-8,
  one resolved `textstyle.Style` and a `GeneratedOrigin` with a nonblank
  name and optional template association. Each construction gives the text
  fresh generated identity. Markup, U+FFFC and `Page {pageNumber}` are literal.
  The caller supplies any already bound value. No HTML offsets are invented.
- `content.NewGeneratedGroup` accepts an owner and optional `GeneratedRun`
  values. Without runs the owner's style applies throughout. Explicit runs
  form a gapless, ordered partition of the original bytes with nonempty,
  UTF-8-aligned ranges. Each run has its own source leaf. Direction, bidi,
  whitespace and hyphenation agree with the owner. The owner supplies defaults
  even for an empty paragraph.
- The resolved profile admits normal line height, normal or preformatted
  whitespace, LTR or RTL direction, normal or isolate bidi, matching foreground
  and color, and disabled or manual hyphenation with the required services.
  Paint spans are separate so a color change alone need not split shaping.
- [`GroupFromStyledText`](../../pagelayout/preparation/typography/styled_text.go)
  maps `cords/styled` byte ranges using concrete `typography/style.Style`.
  `StyledTextRequest` supplies the owner and origin even for empty input.
  The adapter checks every style, including text that would disappear during
  whitespace processing. Missing or foreign styles fail. This mapping admits
  normal bidi and line height and disabled hyphenation. `style.Initial` supplies
  regular black serif text at 12 big points (16 CSS px), LTR and language `und`.
  The adapter checks that physical sizes survive the conversion exactly.
  Flat runs lack the structural boundaries required for isolates.

Whitespace processing spans run boundaries. For example, the middle spaces
in `"a "` followed by `" b"` can become one byte. Its first contributor owns
the visible style and hyphenation. Both contributors retain source mappings.
An omitted range maps to an empty interval. A preserved tab maps four spaces
back to one original byte.

### Reusing an existing paragraph

[`content.GroupInput`](../../pagelayout/content/group_input.go) is inspectable
by value. Processed offsets and original source offsets occupy different byte
domains. A copied slice can be edited by its recipient, so isolated preparation
requires [`content.AdmitGroup`](../../pagelayout/content/admission.go) to
re-extract and compare against the original. This includes text, style, paint,
whitespace ancestry, bidi, hyphenation, events, overflow policy and source maps.
Removing an event from the copy cannot make the source eligible.

`PrepareGroup` accepts one whole, unchanged group that is the owner's only
child. Inline objects and their interiors, markers and owning events (including
empty links) depend on context and are excluded. The extension requires a
normal-flow owner and excludes table cells. Source extraction remains possible
after the original session closes.

Neutral `content.PrepareText` and `content.PrepareGroup` use the same backend
driver and publish a snapshot/session pair with no document. The generated tree
retains source leaves. Isolated preparation limits coverage to the owner and
group. Each preparation is independent. Repreparing a group preserves its
source identity, so two such trials can still claim the same material.
The text service and producer preparation services enforce the same boundary.
Validation precedes publication and failure releases any new resources.

## Measurement, layout and finite filling

All requests use finite nonnegative CSS pixels. Zero is definite. A block
receives containing space and follows CSS sizing. An isolated paragraph receives
the line width directly. In 200 px of space, a 100% content width plus 10 px
of padding on each side yields a 220 px border box. Complete layout can
represent that geometry. Finite fitting must check it.

- [`Intrinsic`](../../tyse-api/compose/intrinsic.go) returns finite
  `0 ≤ MinContent ≤ MaxContent`. Root border and padding count, root margins
  stay outside, and child and atomic margins count once. Paragraphs contribute
  natural inline widths. Measurement skips consumed children and objects,
  accounts for pending carry and the minimum imposed by a pending marker and
  gap, and gives zero on a valid exhausted scope. A percentage requiring an
  indefinite auto base can fail. Measurement leaves unbound input unbound.
- [`Layout`](../../tyse-api/compose/layout.go) completes the available
  scope without a height cut. It preserves finite overflow.
- `Fill` takes a finite receiver and an explicit policy. `MostProgress` needs
  exhaustive enumeration. It chooses the furthest logical endpoint and keeps
  the first exact alternative on a tie. Neither height nor paint area ranks
  candidates. `MaxSteps` limits structural work on layout and fill, with zero
  for unlimited. Intrinsic measurement has no step parameter.

| Outcome | Progress | Box | Rest |
| --- | --- | --- | --- |
| Proper prefix | Yes | Selected prefix | Exact suffix |
| Completion, including zero-height consumption | Yes | Finished output | Valid exhausted value |
| Exhaustive no-fit | No | Invalid | Original input |
| Valid exhausted input | No | Invalid | Same exhausted input |
| Invalid request, unavailable service, cancellation, limit or backend failure | No | Invalid | Invalid |

The last row returns an error and an invalid Selection. An interrupted search
cannot promote an interim candidate. `*compose.Error` retains the operation,
available source root and cause.

## Finished boxes

### Geometry and packing

`Compose(CompositionSpec)` declares an allocation at local (0, 0), an optional
baseline and ordered child placements. Width and height must be finite and
nonnegative. A present baseline lies in `[0, Height]`. An absent baseline
has canonical ordinate zero. A valid zero allocation differs from a zero Box.
Child origins can be signed. Overlap and finite overflow are representable.
Composition copies placements and implies no clipping, resizing or CSS margin
collapse. `Info` and `Children` expose independent inspection results.
`*layout.BoxError` locates an offending immediate child when possible.
Construction errors yield no partial result.

[`HBox` and `VBox`](../layout/packing.go) align tops and left edges respectively.
Each advance uses the allocation and rounds the running sum outward, including
when a tiny positive addition would disappear. The cross size is the maximum.
Packing preserves nesting and infers no baseline. `EmptyBox`, `HSpace`,
`VSpace` and empty packs are ordinary geometry. Stacking 30×26 and 38×27
allocations gives 38×53. A border at (2, 4) in the second starts at (2, 30).

Native allocation comes from `FitFragment.Extent`, including positive endpoints
and root margin advances. `AllocationBounds` includes the signed extents of
structural, atomic and paragraph allocations. `ContentBounds` also includes
signed text layout bounds. Neither measures glyph ink. Parent bounds use
translated underlying facts, avoiding cumulative rounding of child bounds.
`BoxFits` checks descendants even inside a smaller declared wrapper. Permission
for horizontal text overflow stays with the exact paragraph owner. Structural,
marker, atomic and vertical limits remain strict.

### Retention, coverage and painting

[`NewRetainedBox`](../layout/retained_box.go) combines neutral facts with
cloneable output. [`content.FitAlternative.Box`](../../pagelayout/content/finished_box.go)
freezes a native choice. `BoxOutputRetainer` detaches backend source associations.
Copied facts or immutable storage preserve placements, consumed atomic interiors
and paint without retaining source trees, executors, mutable scratch, live
sessions or resume checkpoints.

`layout.WalkBox` visits the assembly in preorder, following declaration order.
A path relative to the assembly root identifies a placement occurrence.
A `BoxSourceRef` qualified by a `BoxSourceScope` identifies source material.
A different path, coordinate, preparation or local numeric ID cannot authorize
a second consumption of the same range.

- `content.ValidateBox` checks nested claims, including opening and closing
  edges, paragraph completion, marker, image and partial custom coverage.
  Disjoint fragments of one input can coexist. Independent documents may reuse
  local IDs. Source-free spacers can occur repeatedly.
- Duplicate claims conflict even at zero height. `content.ErrOverlappingContent`
  and `*content.CoverageError` identify overlap and its path. Native admission
  rechecks assemblies made through the lower-level geometry API.
- `content.BoxFragment` inspects a detached native attachment. A manual parent
  can have none while its children retain theirs. `SourceIdentity()` joins
  detached handles to source facts. `content.NewImageBox` gives explicit
  dimensions and fresh identity to a named, cloneable image resource supplied
  by the host. `BoxImage` exposes the retained image.
- `paint.WalkBox` and the typography adapter preflight coverage, attachment
  kinds and callbacks. They visit occurrences including atomic interiors.
  Geometry uses CSS pixels and typed glyph origins use big points. A failed
  callback can leave external drawing effects.

## Scoped execution

[`NewLayoutService`](../../tyse-api/compose/service.go) borrows a matching
prepared snapshot, session and compatible `content.GroupFitter`. It owns
lazy, scope-specific fitters. Compatible services can use a whole unbound
native input. A selected native remainder belongs to the originating service
even when exhausted. Extracting from a bound parent passes that qualification
to every child, including untouched siblings.

`NewTextService` borrows preparation and fitting backends and owns the sessions
it creates. Close releases these in reverse order and preserves cleanup errors.
Closing a document service releases its cache and references. The host still
owns the borrowed session. Copies share closure. Shared use and idempotent
close are serialized. Inspection survives closure. Further execution checks
availability. Fonts and images borrowed by output must outlive painting.

### Declarations and callbacks

[`NewProducer` and `NewContainer`](../../tyse-api/compose/hooks.go) capture
ordered, valid, unexhausted inputs. An empty paragraph counts. A declaration
can have no inputs. Each `layout.Capability` has fresh identity, preserved by
copy. Its nonblank UTF-8 name is diagnostic. `NewExecution` binds capabilities
to callbacks for one run and borrows configured services. There is no global
registry.

| Callback | Scope and obligation |
| --- | --- |
| `ContentProducer` | Receives copied inputs and string parameters. May extract admitted scopes, prepare text or groups, and call nested producers. Returns stable prepared content. `Producer()` records the capability. Measurement and layout never rerun the recipe. |
| `IntrinsicFormatter` | Optional measurement only. Can measure admitted children and nested containers. Returns ordered finite bounds. Missing support gives `layout.ErrUnsupportedCapability`. `FixedBoxIntrinsic` uses the allocation width for both endpoints. |
| `ContainerFormatter` | Receives the available content width. Can measure, lay out complete children and compose nested containers. Returns finished geometry. Has no production, partial child consumption or page-state authority. |
| `Fragmenter` | Enumerates checked choices for an exact finished input and its local budget. |

`content.ValidateComposition` requires one distinct intact occurrence of a
complete trial issued for each required input, including empty inputs. A client
can try several widths, discard alternatives, nest results and add source-free
geometry. Copying an attachment, omitting a child or inserting unrelated output
fails. `*content.CompositionCoverageError` locates missing inputs or unissued
output. Ordinary overlap checks still apply.

[Callback services](../../tyse-api/compose/hook_run.go) expire on return.
Only authorized inputs and derived scopes are usable. Reentry into a reserved
service, cycles and foreign values fail. Nested work shares cancellation and
`MaxWork`. Zero removes the local cap. `WithWorkLimit` and `ChargeWork` respect
outer budgets. `Check` lets a callback cooperate inside its own loops. These
checks cannot preempt arbitrary code. Synchronous preparation is checked on
both sides of the call. A service failure aborts the invocation even if the
callback ignores it. Failure rolls back preparations created by that invocation
and preserves earlier values and cleanup errors. `*layout.ExtensionError`
associates a cause with the operation and capability.

## Generated paragraphs in document flow

Use [`RenderNode.Generated`](Tree-Type.md#generated-paragraphs) when the
extension knows the paragraph text and break constraints before layout.
The adapter supplies a `TextRef` and resolved font size, whitespace,
overflow permission and spacing for each paragraph. It retains the strings
and full typography separately. A `GeneratedContent` value can also specify
ordered [paragraph keeps](Fitting.md#paragraph-keeps). The host remains a
`BoxBlock`, with ordinary children available to `InlineGroups`.

The [HTML adapter](../../pagelayout/doc/CONTENT-LOADING.md#structured-paragraph-bindings)
uses `ResolveStructure` for this path. It allocates text references and
joins the builder's `GeneratedParagraphs()` records to the supplied styles.
The [Go example](../../tyse-api/compose/structure_example_test.go) uses the
same document session for HTML and generated groups. A continuation can
resume inside an unkept paragraph at a different width. There is no
container capability, finished interior or custom fragment enumeration.

## Custom blocks and persistent flows

A [custom interior](../layout/custom.go) enters CSS through an explicit
`BoxCustom` static block leaf establishing a block formatting context.
It has no ordinary CSS children, replacement, list marker or text-overflow
permission. Inline, positioned and table embedding are outside this profile.

The [HTML loader](../../pagelayout/doc/CONTENT-LOADING.md#fixed-box-bindings)
uses `layout.FixedBlock` for a finished, indivisible box supplied by
`content.LoadOptions.ResolveBox`. For a [responsive host](../../pagelayout/doc/CONTENT-LOADING.md#responsive-box-bindings),
`ResolveContainer` supplies a declaration built with `layout.FormattedBlock`.
The document fitter borrows the executor and rejects declared cuts before
split enumeration. The chosen source element supplies the
outer style. For both interiors CSS sees `RenderNode.Custom` and the ordinary typed style.
Attribute interpretation, source validation and page selection stay outside
the CSS engine.

For caller-managed regions, `tyse-api/compose` offers two declarations.

| Declaration | Sizing rule |
| --- | --- |
| `NewBoxContent` wraps `layout.FixedBlock` | Retain the finished allocation across receiver changes. |
| `NewContainerContent` wraps `layout.FormattedBlock` | Copy ordered logical references. CSS resolves the interior width. The bound formatter must return that exact allocation width. |

`BlockOptions` copies outer style and paint, defaulting to auto width and zero
edges. Only the wrapper participates in external margin collapse. Its content
origin locates the interior. Inner margins stay inside. `FitAlternative.Custom`
and `CustomSelections` expose frozen interiors and checked split associations.

`Execution.Layout` and `Execution.Fill` serve native scopes and custom entries.
`Content.FlowBlock` exposes an available custom `content.Block`. Source
paragraphs can enter as formatter inputs or as explicitly finished boxes.
`content.MeasureBlock`, `FitBlocks` and `EnumerateBlocks` operate at this boundary.

[`flow.NewBlockFlow`](../../tyse-api/flow/block_flow.go) holds a persistent
FIFO of uniquely identified entries. `EnumerateBlockFlow` exposes alternatives.
`FillBlockFlow` selects a prefix. `Count()` counts completed entries, whereas
`Progress()` includes a partial entry or a zero-height completion.
`BlockFlowSelection.Accept` requires the exact tried version and returns a new
version with any partial remainder at the front. The original remains reusable.
This flow cannot advance document channels or a source pagination state.

## Declared fragmentation

### Vertical assemblies

A plain finished box is indivisible. [`WithVerticalBreaks`](../layout/fragmentation.go)
admits a nonempty vertically packed assembly with no baseline or retained facts
on the outer box. Only immediate child boundaries can split. A nested group
therefore stays together. A standalone childless box without retention acts as
a spacer. Neither adjacent boundary is eligible. Completion preserves all
spacers. Three eligible units of heights 20, 30 and 40 in 55 px admit prefixes
of 50 and 20 px, even if a policy prefers 50.

`SplitCuts` yields exact-input handles longest first, including completion.
`SplitAt` seals a placed box, logical progress and an exact Rest. Completion
has no remaining box. `EnumerateSplits` offers fitting cuts. A handle from
another input, including the original before a split, cannot resume a suffix.

The [structural fitter](../layout/fit_custom.go) accounts for earlier siblings
and wrapper opening edges when computing the local offer. Closing edges must
fit with the last unit. A selected prefix freezes the interior even when a
formatter created it. The fixed suffix needs no reformatting. A wider receiver
can change the outer wrapper and a narrower receiver can fail.

### Fixed sequences and repeated table headers

[`NewFragmentSequence`](../layout/fragment_sequence.go) declares a fixed width,
one repeated `Prefix`, body `Units` and optional tracks. `Cuts` are strictly
increasing unit counts ending at the body length. An empty slice admits every
unit boundary. `InsetX` applies on both sides. `SpacingY` applies before the
prefix, between boxes and after the last unit. Inspection preserves sequence
identity and first-occurrence status. Group sizes and cuts describe the units
remaining in that view. Core callers own permission to repeat the prefix.

`layout.SnapshotTable` reads final used values and geometry. Inspection alone
confers no split rights. [`content.BoxTable`](../../pagelayout/content/table_box.go)
exposes a finished native table. `content.NewTableBlock` and `NewTableContent`
require a complete table with header and body. `TableBreakSpec` names a
capability and optional positive group sizes partitioning the body. Every
fragment pays for the header, spacing and decoration and consumes at least
one body group. Rows, cells and tracks keep their original layout.

Permission to present the exact header subtree again belongs to this sequence.
Only body groups advance. Repeated presentation cannot create new ownership
events. Headers with owning events are ineligible.

Direct extension fitting supplies the bound fragmenter. Flow callers supply
`content.BlockRequest.Fragments` per call. A fresh execution can resume with
the same capability. Exhaustion requires every fitting declared choice,
including shorter prefixes and distinct cuts at equal height. Foreign, stale,
duplicate, missing or nonfitting results fail validation. A visitor stop is
distinct from exhaustion. An arbitrary pair of boxes cannot prove a legal cut.

## Open design questions

These questions describe unresolved contracts. They grant no additional
operations or permissions.

### Semantic inputs and context

- Where should semantic wrappers, transformations and interpolation run
  relative to style resolution and preparation? Which origin and style belongs
  to a placeholder? Joining text across input boundaries can require fresh
  whitespace processing, bidi resolution and shaping. Sequencing blocks instead
  preserves paragraph boundaries.
- What page context can be observed? A page number changing from 9 to 10 can
  change breaks and therefore pagination. Reserved space needs an overflow
  rule. Trial-dependent text, total counts, counters and forward references
  need document-order semantics, cycle detection and a convergence bound.
- How should repeated insertion, inline substitution or a richer repeated
  header distinguish presentation occurrences from anchors and ownership?

### Measurement, composition and selection

- Which translation, inset, containment, intersection and enclosing-bounds
  helpers should be public? How should coordinate parents and touching edges
  interact with strict receiver checks?
- What is natural size under an unknown containing dimension, a fixed width
  or a cyclic percentage? What source context must an auto-width formatter
  supply? General flex sizing would also need property admission, anonymous
  item generation and explicit main-axis sizing rules.
- Should clients see all native alternatives or fill an occupied receiver?
  This requires origins, remaining area, exclusions, prior margins, stable
  ties, exact checkpoints and explicit stop and work-limit behavior.
- What semantics would append, configurable alignment, transforms, stacking,
  inline or positioned embedding, break penalties and discardable glue have?
  How could spans, collapsed borders, reflowing tables or coordinated parallel
  cuts preserve the geometry and logical commitments of earlier fragments?

### Parent progress from child choices

Can a client return a parent Selection after independently laying out children?
An ordered-prefix rule could accept complete A followed by partial B, leaving
the exact B suffix and untouched C. It would reject B without A, or B after
partial A. A complete-only rule would require every remaining child, including
empty structural items. An empty prefix cannot establish progress.

Either rule needs a checked join of the exact parent, ordinal, scope, child
trial, checkpoint, preparation and service. Each child can contribute once.
Visual placement cannot change source order. The join must recover open
ancestors, consumed objects, edge and event obligations, translate origins once
and include closing decoration in the physical check. A child checkpoint
belongs to another program. Several parallel partial children would require
a richer state than a single ordered suffix.

### Page arrangements and host boundaries

- Could a client propose private receiver geometry using copied template and
  activation facts? A row reserved above main with a gap shrinks main. The
  engine must refit main and recheck the owning anchor. A lost anchor makes
  the row ineligible unless active on entry. The unchanged template can still
  defer an eligible row at its usual cost.
- Such a proposal needs trial-qualified receivers, exact selections, legal
  constraints, positive in-page nonoverlapping geometry, source order,
  complete coverage and physical fit. Which edits are admissible? Declining
  to propose, invalid input, interrupted search and proven infeasibility need
  distinct outcomes. Scoring and successor construction belong to the host.
- Where should a page-arrangement protocol live? A scripting
  host such as Starlark would have to preserve opaque identity, scope, limits
  and errors. Print rewriting can act on finished operations independently
  of live layout. A shared language surface need not couple rendering to core.

# Paragraphs and inline objects

An inline group is the unit of text work. The core finds that group and
resolves CSS box dimensions. The paragraph backend measures text, chooses
breaks, shapes glyphs and positions inline objects. The adapter connects the
two by source identity. The block stack consumes the paragraph height once.

## Finding and preparing groups

[`InlineGroups`](../layout/groups.go) walks a normalized tree in structural
preorder. The descriptor identifies the anonymous `Group`, its block `Owner`,
immediate `Atomics`, inside `Markers` and nearest `ParentAtomic`. It includes
empty groups, anonymous owners and table cells. It visits an outer paragraph
before entering its inline-block interiors. Ordinary spans stay in their group.
A replaced leaf has no interior. Node pointers borrow the read-only tree.
The atomic and marker slices belong to the caller.

[`content.Prepare`](../../pagelayout/content/prepare.go) extracts one
`GroupInput` per group. It preflights the document before acquiring backend
handles. An immutable `PreparedSnapshot` identifies material and coverage.
The associated `PreparationSession` owns the live handles. A failed operation
releases acquired handles in reverse order. Sessions and shared borrowed
services require serialized access, including closure.

Preparation retains reusable paragraph input and base typography. The same
group can be measured and laid out at several widths. The chosen line breaks,
realized atomic dimensions, paragraph extent and positions belong to a trial.
A [typography backend](../../pagelayout/preparation/typography/README.md)
requires an explicit font resolver and fresh shaper streams. The default manual
hyphenation policy also needs a marker hyphenator. A uniform `hyphens: none`
paragraph needs no such service.

## Bytes, styles and whitespace

[`text.PrepareInline`](../text/inline.go) processes one decoded UTF-8 group.
Its scope tree starts at the owner. Nonempty runs partition the input in
source order. Processing each DOM node separately would lose spaces at joins.
`GroupInput` keeps shaping and paint spans independent, plus hyphenation,
bidi isolates, whitespace ancestry, source mappings, events and object
occurrences. A foreground change need not break a shaping run.

| Input | Processing and source mapping |
| --- | --- |
| Normal whitespace | Collapse eligible runs across inline boundaries. The first contributor supplies the style. Keep every contributor, including omitted intervals at zero output length. |
| Preformatted text | Preserve spaces and trailing whitespace. LF forces a break. Soft wrapping is suppressed inside the run. The adapter opts into four spaces per tab. The core default rejects a preserved tab. |
| Inline object | Insert a placeholder with an explicit occurrence and byte interval. Literal U+FFFC in source text remains text. |
| Inside marker | A generated leading item can occupy space without owning any text bytes. |

For a preserved tab followed by `é`, processed bytes 0–3 represent one source
tab. The half-open range [4, 6) represents the two bytes of `é`. Processed
offsets do not index the HTML input. Use the retained source spans to go back
to decoded text. HTML parsing handles newline preprocessing once. Supplied
text retains an initial LF in preformatted mode.

`Preserve` controls line-edge trimming. `Wrap` permits consideration of soft
breaks within a run. At a join following a space or soft hyphen, its own scope
controls wrapping. Other joins use the nearest common ancestor. Permission
alone cannot create a break opportunity, split a shaping cluster or override
a mandatory LF. Atomic occurrences stop whitespace collapse.
[Whitespace examples](../../pagelayout/doc/WHITESPACE.md) cover mixed runs,
mandatory breaks and event ownership.

## Three different requests

The [service interfaces](../layout/interfaces.go) use CSS pixels and borrow
their views only for the call.

| Service | Input | Output |
| --- | --- | --- |
| `IntrinsicMeasurer.MeasureInline` | Group, resolved edges, intrinsic border widths of pending objects and any exact suffix | Content width bounds without owner edges, line layout or retained results |
| `InlineLayouter.LayoutInline` | Group, owner ID, definite line width, used values, realized objects and marker constraints | One `InlineResult` for whole layout |
| `ParagraphFitter.EnumerateParagraph` | Exact checkpoint, width, finite height ceiling or completion mode, and consumed object facts | [Alternatives](Fitting.md) with separate checkpoints and frozen output |

For measurement, add each atomic margin once to its border contribution.
Never use a pending content width as a definite constraint. The typography
adapter narrows finite receiving widths inward to its dimension units and
intrinsic bounds outward. Complete layout uses nearest units for its receiving
width and can retain overflow.

## Realizing an inline-block

![Inner paragraph layout precedes placement in the outer paragraph](diagrams/inline-block-sequence.svg)

[Graphviz source](diagrams/inline-block-sequence.dot) · [Atomic layout code](../layout/atomic.go)

For an outer group G at 200 px, suppose inline-block A has box ID 42, content
width 40 px, no edges and one inner group H. The final calls run in the
opposite order to group discovery.

1. Complete H at 40 px. If it returns 24 px of height, A's border size is
   40 × 24. A nested inline-block would finish first. A replaced inline leaf
   instead uses an explicit px content width and `ReplacedContent.Height`,
   both finite and nonnegative. It has no children or paragraph strut.
2. Submit G with `RealizedAtomicsView.Lookup(42)` supplying those dimensions.
   The adapter treats A as a single object and never reshapes H into G.
   Margins remain separate from the realized border box.
3. Return exactly one `AtomicPlacement` for each realized item, even a
   zero-sized one. Coordinates are signed border origins relative to G's
   owner's content. They already include alignment and margin effects.
4. Validate IDs, counts, coordinates and extents. Place A by setting its
   frame and content relative to the outer owner. Descendant geometry stays
   local. H's retained lines still belong to A.

## The result boundary

`Extent.H` includes paragraph-owned trailing space and excludes the owner's
box edges. `Extent.W` can exceed the offered line width in complete layout
without resizing the owner. Empty groups may reserve space. Both dimensions
must be finite and nonnegative. Only an explicit `AllowsMarginCollapse` can
certify a nonseparating group. [Marker constraints](Lists.md) can require a
first-line anchor even for an empty paragraph.

Optional signed `TextBounds` describes actual text layout, including preserved
spaces. Nil means the allocation. Vertical text always stays within the
allocated height. In finite fitting only the exact normalized block owner's
`AllowTextOverflow` can permit horizontal text overhang. Core never infers
the flag. The source adapter grants it to preformatted owners, including
the corresponding anonymous blocks. A preformatted span in a normal owner
can suppress wrapping while still failing physical fit. Nested block and
atomic owners have independent policy.

Whole layout retains typed paragraph results by group ID with owner ID in
invocation-local adapter storage. Publish them together with successful
geometry. Discard local results on failure. In finite layout several choices
can exist for the same group. Retain the output attached to the exact selected
alternative. At paint time add the owner's content origin once. See
[page delivery](Page-Layout.md) for units and traversal.

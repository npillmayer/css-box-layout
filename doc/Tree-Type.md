# Render input and normalized trees

[`layout.RenderNode`](../layout/render.go) is the typed boundary between a
source adapter and the [layout passes](CSS-Algo-Overview.md). The adapter
computes styles in the original ancestry, expands shorthands and converts units.
`ChildrenNodes` supplies source order. The builder does no CSS parsing.

## Projecting a source

| Field | Contract |
| --- | --- |
| `ID` | Caller-supplied `NodeID`. Zero is valid. Use unique IDs throughout the projection for provenance, including suppressed descendants. |
| `HTML` | An element or text node. Filter comments and the HTML document wrapper outside core. |
| `Display` | Explicit [typed display](../layout/display.go) on elements. Text leaves it zero. `DisplayNone` suppresses the subtree. |
| `Style` | Complete [`ComputedStyle`](../layout/used_values.go). Nil selects defaults with inherited font and whitespace. `DefaultComputedStyle()` gives auto width and zero edges. A non-nil zero style specifies **0 px** width and normal whitespace. |
| `Styles` | Adapter metadata. Raw display, box dimensions, font size, list and table layout strings are rejected where typed fields are required. Keep typography and paint indexed externally. |
| `Text` | A [`text.TextRef`](../text/) addressing a half-open UTF-8 byte interval in caller-owned storage. Source ID zero is valid. |
| `Replaced`, `Custom` | Explicit leaves for [sized inline objects](Inline-Layout.md) and [custom block interiors](API.md). |
| `Generated` | [Typed paragraph children](#generated-paragraphs) of an otherwise empty static block. |

Lengths use `LenPx`, `LenEm`, `LenPercent` or `LenAuto`. A percentage is a
fraction, so 1.5 means 150%. Width, padding and borders are nonnegative.
Margins may be signed. Only width and margins can be auto in ordinary flow.
All numeric inputs must be finite. `FontSizePx == 0` means inherit or use the
resolution fallback. It cannot express a literal zero-sized font. Source font
inheritance is captured before structural changes. Anonymous wrappers for
authored inline runs inherit font and whitespace and receive auto width and zero edges.

Nonempty text requires a reference. Empty ranges disappear and reversed ranges
fail. `BuildOptions.ReadText` supplies exactly the referenced UTF-8 bytes during
construction. Without it, `HTML.Data` must contain precisely that range.
The adapter owns storage, range bounds and byte-boundary checks. The builder
checks the bytes it reads, including length and UTF-8 validity. It never derives
a text source ID from a node ID.

## Generated paragraphs

[`GeneratedContent`](../layout/generated.go) supplies one or more paragraphs
on a static, non-list block flow or flow-root element. Leave `ChildrenNodes`,
`Text`, `Replaced` and `Custom` empty. The host can be the root. Inline,
atomic, fixed, table and visibly marked list ancestry are unsupported.
The host retains its source ID, computed style and formatting context.

Each `GeneratedParagraph` supplies one nonempty `TextRef` and requires
`BuildOptions.ReadText`. The usual length and UTF-8 checks apply. Supply a
positive font size and a nonnegative `SpaceBefore`, both finite CSS pixels.
Normal whitespace must leave some material after collapse. Preserved
whitespace under `pre` counts as material. Explicitly set `AllowTextOverflow`
to false for normal and true for pre.

The builder issues `BoxAnonymousBlock → BoxAnonymousInline → BoxText` in
paragraph order with the same allocator as authored siblings. All three
boxes receive the paragraph's font size and whitespace. Only the block
owner receives its top margin and overflow permission. The host keeps a
copy of any [paragraph keep ranges](Fitting.md#paragraph-keeps).

`NormalizationProvenance.GeneratedParagraphs()` returns detached records in
host and paragraph order. Each record identifies the host's source and box,
the zero-based paragraph ordinal and the owner, group and leaf IDs.
All three descendants have structural boundaries. None creates a source
occurrence. `LayoutNode.GeneratedText` distinguishes a generated text leaf
from an authored leaf whose source ID is zero. Its `TextRef` still addresses
the adapter's decoded bytes.

For example, a heading and two paragraphs under one host create three
records with ordinals 0, 1 and 2. Join each record to its declaration by
`Host` and `Ordinal`, and to the actual tree by `HostBox`, `Owner`,
`Group` and `Leaf`. The IDs belong to this build. Equal strings, a shared
`TextSourceID` or consecutive box numbers cannot establish membership.
The [mixed-source tests](../layout/generated_test.go) include a source
with node ID zero.

If a host, paragraph or keep fails the generated content checks, construction
returns a `BuildError` locating the host and wrapping `ErrInvalidGeneratedContent`.
Reader failures also preserve the original cause. No paragraph, tree or
provenance from a failed build is published.

## Display and root selection

| Display | Structural result |
| --- | --- |
| Block flow | `BoxBlock` participating in a vertical stack |
| Block flow-root | `BoxBlock` with independent internal block formatting context |
| Inline flow | Structural `BoxInline` wrappers around inline runs |
| Inline flow-root | Atomic `BoxInlineBlock` with its own interior |
| Block table and `DisplayInternal` roles | [Table, groups, rows and cells](Tables.md) |
| `Display.ListItem` on block flow | Principal block with explicit [list style](Lists.md) |

A static root must be a non-replaced block flow, block flow-root or block
table. Internal roles are never independent roots. Nil and suppressed roots
give no normal tree. `BuildLayoutTree` rejects a result that would lose a
fixed participant. [`BuildLayoutTrees`](Positioning.md) returns `Flow` and
`Fixed` with a shared box-ID allocator.

## Splitting, hoisting and grouping

[Normalization](../layout/flow.go) emits flow items in source order. An
ordinary inline wrapper containing a block splits around it. The block moves
into the surrounding block stack. Consider one inline node S containing text
A, block B and text C. The normalized shape is

```text
block owner
├─ anonymous block
│  └─ anonymous inline group → inline S₁ → text A
├─ block B
│  └─ its own normalized children
└─ anonymous block
   └─ anonymous inline group → inline S₂ → text C
```

S₁ and S₂ retain the same source ID and style, with distinct box IDs. Wrapping
each maximal inline run preserves source order. A purely inline owner needs
only its group. An explicit empty block still owns an empty group. An atomic
boundary stops hoisting from its interior.

In mixed content a collapsible whitespace-only run can disappear when its
inline wrappers have no significant edges. Preserved text, nonzero inline
edges, atomic objects and generated inside markers remain significant.
This structural test is separate from processing paragraph bytes and
breaking lines. A new owner is never inferred from an HTML tag name.

## Source correspondence

[`BuildLayoutTreesWithProvenance`](../layout/provenance.go) runs the same
normalizer and returns detached records. `Sources()` follows source preorder.
`Occurrences` lists retained boxes carrying that source ID. A hoisted-only
inline may have no occurrences while its before/after boundaries still enclose
the emitted block.

| Endpoint disposition | Meaning |
| --- | --- |
| `BoundaryRetained` | A normalized structural position exists |
| `BoundaryOmitted` | The endpoint was lost, for example in discarded inter-block whitespace |
| `BoundaryEmpty` | The source emitted no box, for example a zero-length text range |
| `BoundarySuppressed` | The source was hidden by suppression |

`Boundaries()` visits flow first, then fixed roots. `Order` is a one-based
depth-first enter/exit ordinal restarting within each root. `Group` identifies
the containing inline group when present. Generated markers create no source
endpoints. A structural ordinal is neither a byte offset nor evidence of a legal
[fit cut](Fitting.md). Preserve missing endpoints explicitly. Choosing event
affinity belongs to [the content adapter](Page-Layout.md).

Qualify every `BoxID` by its build and tree when joining independent projections.
[`*BuildError`](../layout/build_error.go) preserves `RootID`, an optional
`NodeID` guarded by `HasNode`, and the underlying cause. Use `errors.As` for the
location and `errors.Is` for categories such as `ErrInvalidDisplay`,
`ErrInvalidRoot` or `ErrFixedLayoutRequired`. Failed construction publishes
neither partial trees nor provenance.

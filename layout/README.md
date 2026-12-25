# layout

Import `github.com/npillmayer/css-box-layout/layout`. Use CSS pixels for
dimensions. The [complete flow example](flow_example_test.go) builds a
paragraph, supplies its measured line and reads the resulting rectangles.

## Build a layout tree

Give elements a typed `Display` and text nodes a `text.TextRef`. Start with
`DefaultComputedStyle()` for automatic width. A zero-valued `Length` means
zero pixels. This paragraph uses `golang.org/x/net/html` and the module's
[`text` package](../text/README.md).

```go
style := layout.DefaultComputedStyle()
style.Padding.Left = layout.Length{Value: 4}
source := &layout.RenderNode{
	ID: 1, HTML: &html.Node{Type: html.ElementNode, Data: "p"},
	Display: layout.Display{Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerFlow},
	Style: &style,
	ChildrenNodes: []*layout.RenderNode{{
		ID: 2, HTML: &html.Node{Type: html.TextNode, Data: "hello"},
		Text: &text.TextRef{Source: 7, Range: text.TextRange{Start: 100, End: 105}},
	}},
}
tree, err := layout.BuildLayoutTree(source, layout.BuildOptions{})
if err != nil {
	panic(err)
}
```

Supply the exact referenced UTF-8 bytes in `HTML.Data` or provide
`BuildOptions.ReadText`. Set `Style.WhiteSpace` to the computed mode.
A nil style inherits the parent's whitespace and font size.

### Supply generated paragraphs

An empty static block can receive [generated paragraph data](generated.go)
in `RenderNode.Generated`. Supply a `BuildOptions.ReadText` reader for all
text in that build. The host retains its edges and produces ordinary block
children. Use `BuildLayoutTreesWithProvenance` and
`provenance.GeneratedParagraphs()` to join each host and paragraph ordinal
to the new box IDs. See the [tree contract](../doc/Tree-Type.md#generated-paragraphs)
and [comparison with authored blocks](generated_test.go).

To keep a heading with the entire first body paragraph, set
`Keeps: []layout.ParagraphKeep{{Start: 0, End: 2}}`. Both paragraphs
wrap at the current width. The structural fitter can stop before the pair
or after it. Use separate adjacent ranges to permit a break between them.
See [paragraph keeps](../doc/Fitting.md#paragraph-keeps).

### Construction diagnostics and independent trees

Use `errors.As(err, &buildErr)` with `var buildErr *layout.BuildError`.
Report `buildErr.NodeID` when `HasNode` is true, otherwise report `RootID`.
Zero is a valid source ID. See the [error example](build_error_test.go).

Keep the normalized tree read-only. Key cached results by build and `BoxID`.
Use `NodeID` and `TextRef` to associate content across independent builds.

## Enumerating normalized groups

Prepare a paragraph for each group, including empty groups and those inside
inline blocks. Use `group.Atomics` and `group.Markers` for the immediate
objects in that paragraph. See the [nested group example](groups_example_test.go).

```go
for group := range layout.InlineGroups(tree) {
	fmt.Println(group.Group.BoxID, group.Owner.BoxID, len(group.Atomics))
}
```

## Measure and lay out a complete tree

Here `inline` implements `layout.InlineLayouter` for each group. Supply an
`IntrinsicMeasurer` as `intrinsic` for auto-width inline blocks and tables,
and a `MarkerMeasurer` as `markers` for visible list markers. Both can be nil
for the simple paragraph above.
To get width bounds alone, call `layout.MeasureIntrinsic(tree, resolve, intrinsic, markers)`.

```go
resolve := layout.ResolveContext{ContainingBlock: layout.Rect{W: 140}, FontSizePx: 16}
used, err := layout.ResolveUsedValues(tree, resolve)
if err != nil {
	panic(err)
}
result, err := layout.FlowLayout(tree, used, inline, intrinsic,
	layout.LayoutContext{}, layout.LayoutOptions{Markers: markers})
if err != nil {
	panic(err)
}
g := result.Geometry[tree.BoxID]
fmt.Println(g.Frame, g.Content)
```

With a 16px line, the example above produces a 140 × 16 frame and a
136 × 16 content rectangle starting at x = 4. For descendants, add the
content origin of `RelativeTo` until you reach zero.

- **Inline objects** — Read border sizes from `InlineRequest.Atomics` and
  margins from `Used`. Return one `AtomicPlacement` per object relative to
  the owner's content origin. Include margins in the placement exactly once.
- **Lists** — Set `Display.ListItem` and supply `Style.List`. Use
  `DefaultListStyle()` for an outside disc. Return a first-line anchor when
  requested and place inside markers in the paragraph. The
  [list examples](list_example_test.go) also show how to resume after a marker.
- **Fixed elements** — Set `PositionFixed` and at least one inset on each
  axis. Use `BuildLayoutTrees` and pass `trees.Fixed` to `FixedLayout` with
  the viewport. See [fixed positioning](position_example_test.go) and
  [resolving geometry alone](fixed_geometry_example_test.go).

## Inspect normalized source boundaries

When a source inline may split around a block, build with provenance.
Give every source node a unique ID, including those under `display:none`.

```go
trees, trace, err := layout.BuildLayoutTreesWithProvenance(source, layout.BuildOptions{})
if err != nil {
	panic(err)
}
for _, record := range trace.Sources() {
	if record.Before.Disposition == layout.BoundaryRetained {
		fmt.Println(record.Source, record.Before.Position.Box, record.Occurrences)
	}
}
fmt.Println(trees.Flow.BoxID)
```

Check both endpoints before using their positions. Omitted, empty and
suppressed endpoints have no position. Compare `Order` only within one root.

## Fit a structural fragment and resume

Supply a context `ctx` and a `ParagraphFitter` named `paragraphs` that yields
complete and shorter whole-line choices.
Give each partial choice a strictly advancing `End` and a cloneable
`Checkpoint`. Include a cloneable `Output` with every choice. The
[changed-width example](fit_example_test.go) supplies a minimal service.

```go
fitter, err := layout.NewStructuralFitter(tree, paragraphs)
if err != nil {
	panic(err)
}
var cursor layout.FitContinuation
for _, width := range []float32{320, 240} {
	req := layout.FitRequest{Width: width, Height: 480, Continuation: cursor}
	var best layout.FitAlternative
	status, err := fitter.Enumerate(ctx, req, func(a layout.FitAlternative) bool {
		if !best.Progress() {
			best = a
		} else if cmp, ok := a.End().Compare(best.End()); ok && cmp > 0 {
			best = a
		}
		return true
	})
	if err != nil {
		panic(err)
	}
	if status != layout.FitExhausted {
		break // The search was interrupted.
	}
	if !best.Progress() {
		continue // Retry the same material in the next rectangle.
	}
	fmt.Println(best.Extent())
	cursor = best.Continuation()
	if best.Complete() {
		break
	}
}
```

Use `best.Geometry()`, `best.Containers()`, `best.Paragraphs()` and
`best.Markers()` for placement. A zero-height choice can still advance.
Pass the saved cursor to `fitter.MeasureIntrinsic` to measure just the
remainder. For a single child, obtain `cursor.BlockChild(id)` or
`cursor.ParagraphChild(id)`, bind it with `NewStructuralFitterFrom`, and
pass that child cursor in the new request.

Set `Complete: true` with zero height to lay out all remaining material,
including overflow. Use `DeferVerticalBounds` only for intermediate
composition and check the final positions and extent before accepting it.

### Keep authored paragraphs together

Suppose `section` is a normalized block with three direct paragraph
owners. To require every line of the first two paragraphs to fit in
one receiver, use a private copy as the fitting root.

```go
kept, err := layout.WithParagraphKeeps(section, []layout.ParagraphKeep{
	{Start: 0, End: 2},
})
if err != nil {
	panic(err)
}
fitter, err := layout.NewStructuralFitter(kept, paragraphs)
if err != nil {
	panic(err)
}
```

For a section inside a larger tree, install `kept` in a private copy
of its ancestor path before constructing the fitter. Copy the child
slices along that path. The section and its owners must be static
`BoxBlock` nodes with nonzero source IDs and no replacements or visible
markers. Each owner has one anonymous inline group. Empty groups count.
For [generated paragraphs](#supply-generated-paragraphs), declare ranges
in `GeneratedContent.Keeps` during construction.

The range `[0,2)` still lets each paragraph wrap. The fitter can stop
before the pair, after it or inside the third paragraph. A requested stop
before the second owner returns `ErrUnsupportedFit`. For two independent
whole paragraphs use `[0,1)` and `[1,2)`, which allow their shared break.
If the pair alone is too tall, enumeration from its start offers no
progress. Retry in a larger receiver with the same cursor.
See [paragraph keeps](../doc/Fitting.md#paragraph-keeps) and the
[copy and fitting tests](fit_keep_authored_test.go).

### Keep a generated heading with the first authored paragraph

Given the same section and a generated paragraph owner `heading`, use
the combined order H, P1, P2, P3 when declaring ranges.

```go
kept, err := layout.WithParagraphPrefix(section, heading, []layout.ParagraphKeep{
	{Start: 0, End: 2},
})
if err != nil {
	panic(err)
}
fitter, err := layout.NewStructuralFitter(kept, paragraphs)
if err != nil {
	panic(err)
}
```

The first keep must cover H and at least P1. Here the first possible
break is after P1. P2 can split across receivers. Fitting the original
`section` still starts with P1. In a larger tree, install `kept` on
a private ancestor path as for [authored keeps](#keep-authored-paragraphs-together).

Supply a static anonymous block containing one anonymous inline group
with a single nonempty generated text leaf. All three boxes use the same
positive font size and otherwise default style. Give each a zero `NodeID`
and a distinct nonzero `BoxID` unused anywhere in the fitting tree,
including descendants and other headings. The paragraph service must
recognize both the generated group and the authored groups.

If you use [`pagelayout/content`](../../pagelayout/content/README.md#bind-a-prepared-heading),
declare the title before document preparation. That package assigns
the IDs, checks the section's source and installs the private copy.
The [three-frame example](../../tyse-api/compose/admonition_example_test.go)
shows the result. In either API, resume a split P2 with the exact
continuation and the next receiver's width. The opening stays on the
first fragment. See the [prefix tests](fit_keep_prefix_test.go).

<a id="scoped-horizontal-text-overflow-pre-3"></a>
### Scoped horizontal text overflow

To allow a long line, set `AllowTextOverflow` on its exact normalized
owner before fitting. For a 520px line in a 400px allocation, report
`Extent.W = 400` and `TextBounds.W = 520`. Keep text within the allocated
height. Use `AllocationBounds()` for allocation and `ContentBounds()` to
include the extra text. Check atomics and markers separately.

## Compose boxes and embed them in flow

Use [`HBox` and `VBox`](packing_example_test.go) to pack finished boxes.
For explicit offsets, including overlap or negative coordinates, use
[`Compose`](composition_example_test.go). Check the result with `BoxFits`
when the receiving rectangle is finite.

```go
left, err := layout.EmptyBox(20, 10)
if err != nil {
	panic(err)
}
gap, err := layout.HSpace(4)
if err != nil {
	panic(err)
}
panel, err := layout.HBox(left, gap, left)
if err != nil {
	panic(err)
}
info, _ := panel.Info()
fmt.Println(info.Width, info.Height) // 44 10
```

When building a render tree directly, call `layout.FixedBlock(panel)` and
check its error. Set `RenderNode.Custom`
to the returned block on a static element without children. For a
responsive block, use `FormattedBlock` with a `Capability` and supply a
`ContainerExecutor` in the layout or fit options.
Return a box whose width equals the requested content width. Inspect
`result.Custom` or `best.CustomSelections()` at the wrapper's content origin.

When loading HTML through `pagelayout`, return `panel` from
[`content.LoadOptions.ResolveBox`](../../pagelayout/content/README.md#insert-a-fixed-box-between-paragraphs).
The loader sets `RenderNode.Custom` on the chosen main-flow element.
For a responsive interior, use
[`ResolveContainer`](../../pagelayout/content/README.md#declare-a-responsive-host)
and pass the executor through `PaginationConfig.Containers`. Both document
bindings require indivisible interiors. The
[page walker](../../pagelayout/paint/README.md#order-and-placement) handles placement.

## Split finished boxes and repeat headers

For a vertical stack, call `WithVerticalBreaks` on an undecorated `VBox`.
Keep each nested group whole. A childless box without retained content is
a spacer and prevents cuts on both sides.

For a repeating header, use `NewFragmentSequence` with a `Prefix` and
`Units`. For three rows, `Cuts: []int{2, 3}` keeps the first two together.
Call `EnumerateSplits` and pass the chosen `Rest()` to the next request.
The [runnable sequence example](fragment_sequence_example_test.go) fits
two rows on the first fragment and repeats the header over the final row.

The [native table example](table_example_test.go) fits an entire grid or
retries it at a different width. To reuse its finished columns and row
identities, call `layout.SnapshotTable(table, best.UsedValues(), best.Geometry())`
on a fit containing that table. Use the resulting `Columns()` as `Tracks`
when assembling a separate fixed sequence from finished header and row boxes.

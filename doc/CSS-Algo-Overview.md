# CSS box layout algorithm

This is the core contract for [`layout`](../layout/). It covers horizontal,
left-to-right outer flow in CSS pixels. A paragraph service can lay out
bidirectional text. The core accepts computed styles, supplies each paragraph
with a definite width and receives its allocated height. It produces geometry.
The host owns the cascade, font selection, line breaking, rendering and page
selection.

![Width resolution, recursive flow and separate finite fitting](diagrams/layout-process.svg)

[Graphviz source](diagrams/layout-process.dot) · [Guide to the modules](README.md)

## Order of evaluation

A paragraph's line breaks depend on its content width. That width depends on
box edges, the containing block, and sometimes the intrinsic widths of nested
paragraphs. Heights and vertical placement follow the breaks. This explains
why the three public passes include a private width-finalization step.

| Call | Input | Result |
| --- | --- | --- |
| [`BuildLayoutTree`](../layout/layout.go) | Styled render subtree and source reader | Normalized read-only boxes, with no measurements |
| [`ResolveUsedValues`](../layout/used_values.go) | Tree and `ResolveContext` | Fresh `UsedValuesTable` with resolved edges, widths and explicit pending flags |
| [`FlowLayout`](../layout/layout.go) | Same tree, matching used values and services | `LayoutResult` sharing the root, with fresh `Geometry`, `Markers` and `Custom` tables |

Use [`BuildLayoutTrees` for fixed roots](Positioning.md). For finite height,
the [structural fitter](Fitting.md) selects and replays prefixes using the same
sizing and flow rules. Running whole-tree layout and slicing its rectangles
would lose breaks, pending edges and exact resume state.

## Structure

[Tree construction](Tree-Type.md) establishes these invariants before sizing.

1. An ordinary block container contains block-level children or exactly one
   `BoxAnonymousInline` group, even when empty. Mixed runs acquire anonymous
   block owners. Tables have their own hierarchy. Replaced and custom leaves
   have no paragraph.
   [Generated paragraphs](Tree-Type.md#generated-paragraphs) are ordinary
   descendants of a `BoxBlock`. Each has an anonymous block owner, one
   inline group and one text leaf. They participate in the same intrinsic
   measurement, width resolution and vertical flow as authored paragraphs.
2. Each inline formatting context starts at an anonymous inline group. A cell
   has exactly one such group. An ordinary inline span creates no new context.
3. Blocks interrupting inline content are hoisted and the inline wrappers
   split around them. An inline-block participates as one atomic item in the
   outer group. Its interior forms an independent block context.
4. Text and generated marker leaves have no children. Only text carries a
   source byte range.

The [builder's provenance](../layout/provenance.go) records each generated
paragraph by host, ordinal and the three box IDs. These boxes contribute
structural positions without creating source nodes. A [paragraph keep](Fitting.md#paragraph-keeps)
constrains where a finite prefix can end. It adds no geometry and changes
neither line wrapping nor whole-tree layout. At a new width, fit the
unconsumed material from the retained continuation. A selected prefix
keeps its existing geometry.

## Horizontal sizing

`ResolveContext.ContainingBlock.W` supplies the initial width. A child of a
block container uses its owner's content width. Normal percentage widths and
edges, including vertical percentage margins and padding, have a width basis.
An `em` uses the effective source font size. `LayoutContext` does not override
the used-values table.

For an ordinary block the [LTR equation](../layout/used_values.go) is

```text
left margin + left border + left padding + content width
  + right padding + right border + right margin = containing width
```

- Auto width uses the nonnegative space after subtracting specified margins,
  padding and borders. Auto margins count as zero. If edges alone overflow,
  solve the right margin with content width zero.
- For definite width, give positive free space to one auto margin or split it
  equally between two. On overflow, or when all terms are specified, preserve
  the left side and solve the right margin. It can become negative.
- Vertical auto margins and auto margins of inline and inline-block boxes
  resolve to zero. A supplied root stays at (0, 0). A child is placed at its
  used left margin.

For example, put a child with 10 px of left and right padding in a 200 px
container. With auto width and no other edges it receives 180 px of content
width. Give it a 100 px width and two auto margins and it receives 40 px of
margin on each side. See the [CSS block width equation](https://www.w3.org/TR/CSS22/visudet.html#blockwidth).

### Intrinsic widths and pending values

[`MeasureIntrinsic`](../layout/intrinsic.go) returns border-box bounds
`0 ≤ MinContent ≤ MaxContent`, excluding the measured root's margins.
A definite width contributes its prescribed width plus padding and borders.
An auto width uses the maximum child contribution in a vertical stack or the
[measured group](Inline-Layout.md) in a paragraph. Child margins enter once,
before free space is distributed. A child with a definite width can still
overflow at final layout. Intrinsics provide no height or fit guarantee.

An auto inline-block needs its contents' intrinsic bounds to choose a width,
but descendants need that width to resolve their own margins. `WidthPending`
and `EdgesPending` keep this dependency visible. A stored zero with a pending
flag is unusable, whereas a resolved zero is a valid receiver.

1. Resolve what is known without invoking paragraph services.
2. Measure unknown auto interiors recursively, caching within this invocation.
   A percentage requiring an unknown auto base fails. Percentages under a
   definite base can resolve.
3. Select `min(max(minContent, available), maxContent)` for the auto
   inline-block's content width. Available space excludes its own margins,
   padding and borders. A minimum wider than the receiver causes real overflow.
4. Re-resolve dependent descendants in private storage, including auto margins
   on definite-width blocks. [Tables](Tables.md) finalize shared tracks here.
   All final widths must be ready before final paragraph layout.

### Arithmetic and publication

[Horizontal sums](../layout/width.go) use float64 intermediates in the stated
operation order. [Directed conversion](../layout/arithmetic.go) narrows available
widths toward negative infinity and intrinsic contributions toward positive
infinity. Clamp to nonnegative only where the sizing equation requires it.
Publish an ordinary physical border width once to nearest after adding both
edges. A rounding remainder cannot become a new auto margin. Fixed-axis
equations and table allocations have their own publication rules.

Reject nonfinite geometry. Keep signed margins and offsets. Respect the
published coordinate domain when checking bounds. An epsilon allowance can
make a genuinely oversized fragment appear to fit. The
[fractional-width cases](../layout/fractional_width_test.go) exercise this
distinction.

## Vertical flow and margin collapse

After width finalization, recurse into each block, or delegate its one inline
group. A paragraph's allocated height counts once, including any paragraph-owned
trailing space. Add vertical padding and borders to obtain the border height.
Normal blocks use natural height with zero minimum. The outer flow has no floats,
clearance, explicit normal-flow heights, min/max sizing or vertical writing mode.

[Adjoining vertical margins](https://www.w3.org/TR/CSS22/box.html#collapsing-margins)
in one formatting context form a group. The [collapse calculation](../layout/margin_collapse.go)
keeps the largest positive and most negative values to
the end. Its advance is `max(0, margins…) + min(0, margins…)`. Thus 13, −8
and 10 contribute 5 px. Combining the first two as a single 5 before seeing
10 would incorrectly give 10.

- Sibling bottom and top margins can adjoin. So can a parent's top and first
  child's top, and its bottom and last child's bottom. A border or padding on
  the relevant parent edge separates it. Sibling borders lie inside the margins.
- An empty ordinary block can collapse through when its vertical edges and
  descendants allow it. `InlineResult.AllowsMarginCollapse` certifies the
  absence of separating lines. Zero height alone is insufficient. Positive
  reserved height, atomics or an active marker line prevent through-collapse.
- The supplied root, flow roots and inline-blocks contain descendant margins
  and cannot collapse through. Siblings inside can still collapse. A block
  flow root's own margins participate outside. `EstablishesBFC` expresses
  containment separately from the `FCBlock` classification.

Each child returns leading and trailing groups, a through flag and border
dimensions. The stack carries a pending group across through children.
Their border origins use the hypothetical bottom-border rule without advancing
the cursor. At an open parent top their origins coincide. The next separating
child consumes the pending group once. Groups escaping an open parent edge
stay outside content height. Signed advances can overlap boxes. Clamp final
content height at zero and preserve the original used margins.

## Reading a result

[`LayoutGeometry`](../layout/geometry.go) contains a border `Frame` and an
inner `Content` rectangle. **Both origins** are relative to the content origin
of `RelativeTo`. Zero identifies the receiver. To find a frame in document
coordinates, start with its frame origin and add each ancestor's content origin
once, then add the receiver origin. If parent content starts at (10, 8) and the
child frame and content start at (3, 5) and (5, 6), their receiver positions
are (13, 13) and (15, 14). Moving the parent leaves child-local values intact.

Ordinary inline spans and glyphs have no independent core geometry table.
[Markers](Lists.md) have a separate coordinate parent. [Custom interiors](API.md)
start at their wrapper's content origin. Line and glyph payloads remain with
the adapter.

Treat the tree, shared styles and published tables as read-only. Each pass owns
its scratch. Publish retained paragraphs and geometry together only after
success. A resize reuses structure with fresh constraints. Style or structural
edits require a new tree. Reuse across calls requires the full input identity,
constraints, policy and backend context. Numeric box IDs alone are insufficient.

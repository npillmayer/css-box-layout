# Page templates and receiving frames

[`pagelayout/template`](../../pagelayout/template/README.md) compiles page
definitions to an immutable catalog. A template describes one possible page.
A frame is a rectangle on that page. Its `flow-from` names a content channel.
Several frames for the same channel form a chain in **HTML source order**,
even if their visual order differs.

## A fixed receiver

The [minimal example](../../pagelayout/examples/01-minimal.html) has this shape.

```html
<template id="note" data-type="page">
  <div style="width:300px;height:200px">
    <div style="position:fixed;left:20px;top:20px;width:260px;height:160px;flow-from:main"></div>
  </div>
</template>
```

The definition is a direct body child. It contains one page DIV whose direct
children are empty frame DIVs. Each definition gets an isolated styling context.
The storage template drops out of selector ancestry. HTML and body attributes
remain available. The frame receives a 260 × 160 px content rectangle starting
at (20, 20). Its page is 300 × 200 px.

Run from the [`pagelayout` checkout](../../pagelayout/).

```sh
go run ./pgtmpl load examples/01-minimal.html
go run ./pgtmpl load examples/constraints/stacked.html
```

`Load` accepts a reader, `LoadFS` opens an exact filesystem path and `LoadFile`
uses the configured search order. Appended stylesheets follow head CSS.
The loader validates all retained declarations, even those that lose the
cascade. [Compilation](../../pagelayout/template/compile.go) obtains each
frame's CSS preference with [`layout.ResolveFixedGeometry`](Positioning.md)
using the page as viewport. It then validates the complete default arrangement.
A frame must have positive content area, stay inside the page and avoid border
box overlap. Touching edges are legal. One bad definition prevents publication
of the collection.

## Linking frame edges

The [stacked example](../../pagelayout/examples/constraints/stacked.html)
has a 500 px page, 380 px main frame and 120 px notes frame. Its direct head
child supplies an inert equation.

```html
<script type="application/x-pagelayout-constraints" data-template="stacked">
main.bottom = notes.top
</script>
```

Here `main` and `notes` are exact frame HTML IDs. They happen to match flow
names. Frame IDs are optional and match `[A-Za-z]+[0-9]*` when present.
`data-template` selects the template ID. A template may have at most one
nonempty equation block.

- [`template/dsl`](../../pagelayout/template/dsl/README.md) parses one
  equality or chain per line. Terms can use sums, literal scaling, absolute
  lengths, page constants and frame top, bottom and height. These are border
  coordinates and dimensions. In particular, `bottom` is a coordinate measured
  from page top. The equations hold simultaneously.
- Mentioning a vertical edge releases its CSS anchor. Mentioning height
  releases both vertical anchors, even in a cancelling expression.
  Unmentioned edges and horizontal geometry retain their CSS positions.
  Missing constraints and conflicting equations fail validation.
- A Go `ConstraintLoader` can supply a system in place of a declaration.
  The loader borrows source handles and receives copied preferences. Its
  system supplies its own anchors. The catalog snapshots the equations.
  A non-nil system and a declaration for the same template conflict.

In this example main top and notes bottom stay fixed. Marking the notes
frame with `data-frame-sizing="content-height"` lets its occupied content
height determine the shared edge. With zero edges and 80 px of notes the
boundary is at 420 px. Main grows by 40 px. The catalog's defaults stay at
380 and 120 px.

## Default geometry and a page trial

`Template.Sizing` exposes CSS preferences and bounds. `Template.Frames`
exposes validated defaults. [`Template.ResolveHeights`](../../pagelayout/template/geometry.go)
solves on independent copies for a vector of occupied **content** heights.
Padding and borders count once. Marking a frame alone never releases pinned
edges. Zero occupancy uses a positive minimum if present or the preferred
height otherwise. Bounds constrain the solution. A rejected vector differs
from an execution error. Selected `Page.Frames()` records the actual result.

Content-height [page attempts](../../pagelayout/page_constraints.go) admit a
narrower set than catalog loading or fixed-template pagination.

| Dimension | Dynamic pagination profile |
| --- | --- |
| Receivers | One or two unmarked main frames. One frame for each of one or two secondary channels. At least one secondary frame uses content height. |
| Source | Nonempty ASCII paragraphs, normal whitespace, no soft hyphens, tables or atomics. Main is one root paragraph or direct non-nested `p` children. Each routed branch has one root-owned paragraph. |
| Edges | Static auto-width content with zero horizontal edges and margins. Main vertical edges are zero. Secondary vertical edges may be nonnegative absolute values. |
| Ownership | Acyclic, rooted in main. Transitive and carried targets retain source order. Forced main paragraph breaks delimit spans. |

Horizontal geometry stays fixed within a template. A trial explores possible
owners under conservative height ceilings, enumerates secondary queue prefixes,
then solves the occupied heights of all marked frames together. It recomposes
secondary choices in their final receivers and refits the entire main chain
from its original cursor. Only actual selected fragments can activate targets.

Suppose a 600 px allocation reserves 120 px for notes and 10 px for a gap.
Main now ends at 470 px. A link at 500 px can no longer activate a note on
that page. Unless the note was already active, the arrangement fails even
if all rectangles fit. This is why the [page search](Pagination.md) needs
the final placement and the exact source checkpoint.

See [constraint authoring](../../pagelayout/doc/CONSTRAINT-AUTHORING.md),
[solver rules and diagnostics](../../pagelayout/doc/FRAME-CONSTRAINTS.md) and
the [runnable constrained example](../../pagelayout/frame_constraints_example_test.go).

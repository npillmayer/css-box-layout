# Fixed positioning and containing rectangles

There are two ways to solve the same fixed-box equations. Use
[`ResolveFixedGeometry`](../layout/fixed_geometry.go) for a single box whose
dimensions follow entirely from constraints, such as a template frame. Use
[`FixedLayout`](../layout/fixed_layout.go) when a tree supplies content or
intrinsic sizing. The caller supplies the viewport and owns page assignment,
repetition, clipping and painting.

## Diverting a fixed subtree

`ComputedStyle.Position` is static by default. `PositionFixed` takes optional
[`FixedStyle`](../layout/position.go) insets and height. Width and ordinary
edges remain on `ComputedStyle`. Nil `Fixed` and `DefaultFixedStyle()` give
auto constraints. A non-nil zero record specifies explicit zeros. A static
participant must leave `Fixed` nil. Position is never inherited.

`BuildLayoutTrees` diverts fixed elements before grouping or splitting inline
runs. Each becomes a contained `BoxBlock`. A non-replaced ordinary inline
element can therefore be a fixed root. Its interior normalizes independently.
Nested fixed roots become separate entries in source preorder, using the same
viewport. Source identity, inherited font and whitespace survive diversion.
The flow and fixed branches share one box-ID namespace. Fixed participants
contribute no normal-flow width, height or margins. Fixed replaced roots,
tables, custom interiors and other positioning schemes are excluded.

## Axis equations

The [solver](../layout/fixed_sizing.go) applies the CSS equations for
[width](https://www.w3.org/TR/CSS22/visudet.html#abs-non-replaced-width) and
[height](https://www.w3.org/TR/CSS22/visudet.html#abs-non-replaced-height)
to a viewport. It uses each viewport dimension for the
corresponding insets and size. Percentage margins, padding and borders always
use viewport width. Em units require an effective positive font size.

```text
start inset + start margin + start edge + content size
  + end edge + end margin + end inset = containing size
```

Here an edge combines padding and border. Each axis needs at least one definite
inset. Two auto insets depend on an unavailable static position.

| Content size | Insets | Resolution |
| --- | --- | --- |
| Definite | One auto | Solve that inset with auto margins zero |
| Definite | Both definite | Assign residual to auto margins, or solve the end inset if neither margin is auto |
| Auto | Both definite | Stretch. If the tentative size is negative, solve again at definite zero |
| Auto width | One auto | Shrink to fit from intrinsic widths, then solve the missing inset |
| Auto height | One auto | Use natural content height, then solve the missing inset |

Two auto margins split the residual equally except on horizontal overflow,
where the left margin is zero and the right takes the negative remainder.
Use float64 intermediates and publish solved values to nearest finite float32.

For a 600 px viewport with left/right insets of 40/60, zero margins and 10 px
padding at each side, an auto width resolves to 480 px. The frame starts at
40 and the content at 50. Viewport origin is external to both coordinates.

## Execution and coordinates

The tree-free call rejects content-dependent sizes with
`ErrFixedContentDependency`, non-fixed or both-auto positioning with
`ErrUnsupportedPosition`, and invalid values or overflow with
`ErrInvalidFixedGeometry`. Zero sizes and finite external overflow are
representable. [Page templates](Page-Layout.md) impose stricter receiver rules.

The tree path validates the whole forest, including IDs, before measurement.
One intrinsic cache serves roots and descendants. Resolve every width before
final inline callbacks. Lay out interiors once, containing child margins but
permitting internal sibling collapse. Finish pending heights and bottom
anchoring from the resulting content height. Preserve prescribed heights even
when natural content overflows. Failure publishes no partial forest.

`FixedLayoutResult.Roots` follows input order. Each root has `RelativeTo == 0`
and viewport-local frame and content coordinates. Add `Viewport.X/Y` once.
Descendants retain ordinary content-relative coordinates. See the
[constraint example](../layout/fixed_geometry_example_test.go) and
[forest example](../layout/position_example_test.go).

## Why general absolute positioning is outside this contract

A common viewport removes several dependencies that absolute positioning
would have to represent.

- The containing block can be an ancestor's padding box. A 200 px content
  width with 20 px padding on both sides supplies a 240 px basis. Half of it
  is 120 px. Expressing the solved position in content coordinates would
  require accounting for the leading padding.
- Source parentage, formatting-context containment and containing-block
  ownership can differ. Split inline ancestors may have several fragments.
  A source ID or `EstablishesBFC` flag cannot identify the required rectangle.
- A containing block's auto height can depend on its completed in-flow
  contents. Two auto insets can require a static anchor from another context.
  The diverted forest has no such insertion point and the paragraph interface
  supplies no arbitrary inline-fragment rectangles.

The [positioning model](https://www.w3.org/TR/css-position-3/#def-cb) and
[static positions](https://www.w3.org/TR/css-position-3/#static-position)
explain these distinctions. The public position kinds are static and fixed.

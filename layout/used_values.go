package layout

import "github.com/npillmayer/css-box-layout/text"

// UsedValuesTable maps a tree’s box IDs to their resolved layout constraints.
type UsedValuesTable map[BoxID]UsedValues

// UsedValues holds CSS-pixel widths and edges for one box. Check WidthPending
// and EdgesPending before using the corresponding values for placement.
type UsedValues struct {
	Margin  Edges
	Padding Edges
	Border  Edges
	// ContentWidth is in CSS pixels. Available auto widths round inward, so a
	// small representational remainder can remain. Consult WidthPending before
	// using this value as a final constraint.
	ContentWidth float32
	// Pending values must not be consumed as final layout constraints.
	WidthPending    bool
	EdgesPending    bool
	containingWidth float32
	fontSizePx      float32
	tableSpacing    tableSpacing          // Private, resolved only on a table principal.
	tableAllocation tableInlineAllocation // Definite table-role widths; not reconstructed from ContentWidth.
}

// ResolvePolicy is reserved for resolution options. Use its zero value.
type ResolvePolicy struct{}

// ResolveContext supplies the containing block in CSS pixels and the
// fallback font size for em lengths. ContainingBlock.W is the percentage
// basis for the root in normal flow.
type ResolveContext struct {
	widthUnresolved bool
	ContainingBlock Rect
	FontSizePx      float32
	Policy          ResolvePolicy
}

// EdgeLengths supplies the computed lengths for the four physical sides.
type EdgeLengths struct {
	Top, Right, Bottom, Left Length
}

// ComputedStyle supplies typed values for box construction. Start with
// [DefaultComputedStyle] for automatic width. A zero FontSizePx inherits
// the source parent’s size or uses the resolution fallback.
type ComputedStyle struct {
	Table *TableStyle // Required only on a table principal; copied, not inherited.
	// List is required for list items and nil otherwise. It is resolved by the
	// adapter, copied during construction, and never inherited by core.
	List       *ListStyle
	Position   PositionKind    // zero is static; not inherited
	Fixed      *FixedStyle     // fixed-root constraints only; nil means auto insets/height
	WhiteSpace text.WhiteSpace // computed inherited value; zero is normal
	Width      Length
	Margin     EdgeLengths
	Padding    EdgeLengths
	Border     EdgeLengths
	FontSizePx float32
}

// DefaultComputedStyle returns auto width and zero edges. Set fields on this
// value before passing it to RenderNode.Style; a zero Width means explicit 0px.
func DefaultComputedStyle() ComputedStyle {
	return ComputedStyle{
		Width:   Length{Kind: LenAuto},
		Margin:  EdgeLengths{},
		Padding: EdgeLengths{},
		Border:  EdgeLengths{},
	}
}

func defaultComputedStyle() ComputedStyle { return DefaultComputedStyle() }

func resolveLength(l Length, ctx ResolveContext) (px float32, isAuto bool) {
	switch l.Kind {
	case LenPx:
		return l.Value, false
	case LenPercent:
		return ctx.ContainingBlock.W * l.Value, false
	case LenEm:
		return ctx.FontSizePx * l.Value, false
	case LenAuto:
		return 0, true
	default:
		return 0, true
	}
}

type marginAutoFlags struct {
	Left  bool
	Right bool
}

func resolveEdges(style ComputedStyle, ctx ResolveContext) (margin, padding, border Edges, marginAuto marginAutoFlags) {
	var auto bool

	margin.Left, marginAuto.Left = resolveLength(style.Margin.Left, ctx)
	margin.Right, marginAuto.Right = resolveLength(style.Margin.Right, ctx)
	margin.Top, _ = resolveLength(style.Margin.Top, ctx)
	margin.Bottom, _ = resolveLength(style.Margin.Bottom, ctx)

	padding.Left, auto = resolveLength(style.Padding.Left, ctx)
	if auto {
		padding.Left = 0
	}
	padding.Right, auto = resolveLength(style.Padding.Right, ctx)
	if auto {
		padding.Right = 0
	}
	padding.Top, auto = resolveLength(style.Padding.Top, ctx)
	if auto {
		padding.Top = 0
	}
	padding.Bottom, auto = resolveLength(style.Padding.Bottom, ctx)
	if auto {
		padding.Bottom = 0
	}

	border.Left, auto = resolveLength(style.Border.Left, ctx)
	if auto {
		border.Left = 0
	}
	border.Right, auto = resolveLength(style.Border.Right, ctx)
	if auto {
		border.Right = 0
	}
	border.Top, auto = resolveLength(style.Border.Top, ctx)
	if auto {
		border.Top = 0
	}
	border.Bottom, auto = resolveLength(style.Border.Bottom, ctx)
	if auto {
		border.Bottom = 0
	}

	return margin, padding, border, marginAuto
}

func resolveContentWidth(kind BoxKind, style ComputedStyle, ctx ResolveContext, margin, padding, border Edges) float32 {
	if !IsBlockContainer(kind) {
		return 0
	}

	width, isAuto := resolveLength(style.Width, ctx)
	if isAuto {
		if kind == BoxInlineBlock {
			return 0
		}
		return availableWidth(ctx.ContainingBlock.W, margin, padding, border)
	}
	if width < 0 {
		return 0
	}
	return width
}

func styleOrDefault(s *ComputedStyle) ComputedStyle {
	if s == nil {
		return defaultComputedStyle()
	}
	return *s
}

func childResolveContext(node *LayoutNode, parent ResolveContext, used UsedValues) ResolveContext {
	ctx := parent
	if node != nil && IsBlockContainer(node.Box) {
		ctx.ContainingBlock.W = used.ContentWidth
		ctx.widthUnresolved = used.WidthPending
	}
	if node != nil && node.Style != nil && node.Style.FontSizePx > 0 {
		ctx.FontSizePx = node.Style.FontSizePx
	}
	return ctx
}

func resolveUsedValues(node *LayoutNode, ctx ResolveContext, table UsedValuesTable) error {
	if node == nil || node.Box == BoxMarker {
		return nil
	}
	if node.Box == BoxTable {
		return resolveTableUsedValues(node, ctx, table)
	}
	style := styleOrDefault(node.Style)
	// em lengths use this element's computed font size, not its parent's.
	if style.FontSizePx > 0 {
		ctx.FontSizePx = style.FontSizePx
	}

	margin, padding, border, auto := resolveEdges(style, ctx)
	contentW := resolveContentWidth(node.Box, style, ctx, margin, padding, border)

	used := UsedValues{
		Margin:       margin,
		Padding:      padding,
		Border:       border,
		ContentWidth: contentW,
		WidthPending: node.Box == BoxInlineBlock && style.Width.Kind == LenAuto ||
			IsBlockContainer(node.Box) && ctx.widthUnresolved && (style.Width.Kind == LenAuto || style.Width.Kind == LenPercent),
		EdgesPending:    ctx.widthUnresolved && (percentEdges(style) || IsBlockLevel(node.Box)),
		containingWidth: ctx.ContainingBlock.W,
		fontSizePx:      ctx.FontSizePx,
	}
	// Block margins depend on the containing width even when this box has a
	// definite width. Keep them pending below an auto inline-block until its
	// final width triggers private descendant re-resolution.
	if IsBlockLevel(node.Box) && !ctx.widthUnresolved {
		used.Margin = resolveBlockMargins(style.Width.Kind == LenAuto, auto, ctx.ContainingBlock.W, used)
	}
	table[node.BoxID] = used

	childCtx := childResolveContext(node, ctx, used)
	for _, child := range node.Children {
		if err := resolveUsedValues(child, childCtx, table); err != nil {
			return err
		}
	}
	return nil
}

// resolveBlockMargins applies the CSS normal-flow width equation for the current
// LTR outer-flow contract. Inline-blocks are intentionally excluded: their auto
// margins resolve to zero, independently of their shrink-to-fit width.
func resolveBlockMargins(widthAuto bool, auto marginAutoFlags, containing float32, u UsedValues) Edges {
	m := u.Margin // auto margins already have zero provisional values
	// Accumulate in float64 so finite signed edges do not overflow intermediate
	// float32 sums. The final used values remain subject to flow validation.
	available := float64(containing) - float64(u.ContentWidth) -
		float64(u.Padding.Left) - float64(u.Padding.Right) -
		float64(u.Border.Left) - float64(u.Border.Right)
	remaining := available - float64(m.Left) - float64(m.Right)
	// A positive auto width is the inward-rounded available space. Do not
	// turn the representational remainder into a nonzero auto margin.
	if widthAuto && (u.ContentWidth > 0 || remaining >= 0) {
		return m
	}
	if !widthAuto && remaining >= 0 {
		switch {
		case auto.Left && auto.Right:
			m.Left, m.Right = float32(remaining/2), float32(remaining/2)
			return m
		case auto.Left:
			m.Left = float32(remaining)
			return m
		case auto.Right:
			m.Right = float32(remaining)
			return m
		}
	}
	// If an auto width was clamped to zero and the edges still overflow, or a
	// definite box overflows, preserve the left edge and solve the right margin.
	// The same LTR rule resolves fixed margins when no value is auto, even when
	// the residual is positive.
	m.Right = float32(available - float64(m.Left))
	return m
}

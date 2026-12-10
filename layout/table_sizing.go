package layout

import "fmt"

// tableSpacing and all grid sizing scratch remain invocation-local values.
// Neither resolution nor intrinsic measurement edits ComputedStyle.Table.
type tableSpacing struct{ x, y float32 }

func tableFont(s ComputedStyle, inherited float32) float32 {
	if s.FontSizePx > 0 {
		return s.FontSizePx
	}
	return inherited
}

// This resolver is shared by preflight, preliminary used values and intrinsics.
// Cell content has an unresolved auto-width basis; even zero percentage edges
// retain that dependency. Zero em, in contrast, needs no positive font scale.
func resolveTableNode(n *LayoutNode, inherited float32) (BoxEdges, tableSpacing, float32, error) {
	s := styleOrDefault(n.Style)
	font := tableFont(s, inherited)
	fail := func(err error) (BoxEdges, tableSpacing, float32, error) {
		return BoxEdges{}, tableSpacing{}, font, fmt.Errorf("box %d: %w", n.BoxID, err)
	}
	if !finite(font) || font < 0 {
		return fail(fmt.Errorf("%w: invalid table font context", ErrInvalidTable))
	}
	if percentEdges(s) {
		return fail(fmt.Errorf("%w: percentage edges depend on unresolved table widths", ErrUnsupportedTable))
	}
	for _, edges := range []EdgeLengths{s.Margin, s.Padding, s.Border} {
		for _, l := range []Length{edges.Top, edges.Right, edges.Bottom, edges.Left} {
			if l.Kind == LenEm && l.Value != 0 && font == 0 {
				return fail(fmt.Errorf("%w: nonzero em edge requires a positive font", ErrInvalidTable))
			}
		}
	}
	ctx := ResolveContext{FontSizePx: font, widthUnresolved: true}
	e, _, err := resolveStyleEdges(s, ctx)
	if err != nil {
		return fail(fmt.Errorf("%w: %w", ErrInvalidTable, err))
	}
	// An unpublishable horizontal edge contribution cannot be repaired by any
	// paragraph answer. Check it before invoking even an earlier cell's service.
	extra := horizontal(e.Padding) + horizontal(e.Border)
	if n.Replaced != nil {
		extra += float64(s.Width.Value)
	}
	if !finite(widthUp(extra)) {
		return fail(fmt.Errorf("%w: table horizontal edges/atomic size overflow", ErrInvalidTable))
	}
	spacing := tableSpacing{}
	if s.Table != nil {
		for i, l := range []Length{s.Table.BorderSpacingX, s.Table.BorderSpacingY} {
			if l.Kind == LenEm && l.Value != 0 && font == 0 {
				return fail(fmt.Errorf("%w: nonzero em spacing requires a positive font", ErrInvalidTable))
			}
			v, auto := resolveLength(l, ctx)
			if auto || !finite(v) || v < 0 {
				return fail(fmt.Errorf("%w: invalid resolved table spacing", ErrInvalidTable))
			}
			if i == 0 {
				spacing.x = v
			} else {
				spacing.y = v
			}
		}
		// Even zero-width tracks must fit the published gap enclosure. Use the
		// same origin rounding as the grid oracle, not the ideal gap sum.
		columns := len(n.Children[0].Children[0].Children)
		lastOrigin := float32(float64(columns-1) * float64(spacing.x))
		gaps := widthUp(float64(spacing.x) + float64(lastOrigin) + float64(spacing.x))
		if !finite(widthUp(float64(gaps) + extra)) {
			return fail(fmt.Errorf("%w: table spacing/edges overflow", ErrInvalidTable))
		}
	}
	return e, spacing, font, nil
}

// Validate every table subtree before any measurement, including below definite
// ordinary ancestors whose intrinsic shortcut would otherwise skip descendants.
// Structural validation must already have succeeded. Ordinary trees keep their
// existing resolution policy; only table nodes and cell contents are resolved here.
func validateTableResolution(root *LayoutNode, ctx ResolveContext) error {
	var visit func(*LayoutNode, float32, bool) error
	visit = func(n *LayoutNode, font float32, inside bool) error {
		if n == nil {
			return nil
		}
		s := styleOrDefault(n.Style)
		font = tableFont(s, font)
		inside = inside || n.Box == BoxTable
		if inside {
			if !finite(ctx.ContainingBlock.W) || ctx.ContainingBlock.W < 0 || !finite(ctx.FontSizePx) || ctx.FontSizePx < 0 {
				return fmt.Errorf("%w: invalid table resolution context", ErrInvalidTable)
			}
			if _, _, _, err := resolveTableNode(n, font); err != nil {
				return err
			}
		}
		for _, child := range n.Children {
			if err := visit(child, font, inside); err != nil {
				return err
			}
		}
		return nil
	}
	return visit(root, ctx.FontSizePx, false)
}

// The table coordinator, not ordinary auto-block fill, owns these widths.
// All grid and paragraph receiver widths remain pending; a sized replaced leaf
// already has its definite content width. Auto table margins also await sizing.
func resolveTableUsedValues(n *LayoutNode, ctx ResolveContext, used UsedValuesTable) error {
	if !finite(ctx.ContainingBlock.W) || ctx.ContainingBlock.W < 0 {
		return fmt.Errorf("box %d: %w: invalid containing width for table resolution", n.BoxID, ErrInvalidTable)
	}
	e, spacing, font, err := resolveTableNode(n, ctx.FontSizePx)
	if err != nil {
		return err
	}
	u := UsedValues{
		Margin: e.Margin, Padding: e.Padding, Border: e.Border,
		WidthPending: true, containingWidth: ctx.ContainingBlock.W, fontSizePx: font,
		tableSpacing: spacing,
	}
	if n.Box == BoxTable {
		s := styleOrDefault(n.Style)
		u.EdgesPending = ctx.widthUnresolved || s.Margin.Left.Kind == LenAuto || s.Margin.Right.Kind == LenAuto
	}
	if n.Replaced != nil {
		u.ContentWidth = styleOrDefault(n.Style).Width.Value
		u.WidthPending = false
	}
	used[n.BoxID] = u
	childCtx := ResolveContext{FontSizePx: font, widthUnresolved: true, Policy: ctx.Policy}
	for _, child := range n.Children {
		if err := resolveTableUsedValues(child, childCtx, used); err != nil {
			return err
		}
	}
	return nil
}

// tableContent uses the same recursive cell/atomic pass and cache as ordinary
// flow. Group and row fonts participate in inheritance, but those structural
// nodes never invoke paragraph measurement or add their own width contribution.
func (p *intrinsicPass) tableContent(n *LayoutNode, font float32) (IntrinsicWidths, error) {
	_, spacing, font, err := resolveTableNode(n, font)
	if err != nil {
		return IntrinsicWidths{}, err
	}
	columns, err := p.tableColumns(n, font)
	if err != nil {
		return IntrinsicWidths{}, err
	}
	return tableGridIntrinsic(columns, spacing.x)
}

// Reusing the pass's cell cache also reuses measurements when intrinsic sizing
// precedes final allocation. No table-sized paragraph request is introduced.
func (p *intrinsicPass) tableColumns(n *LayoutNode, font float32) ([]IntrinsicWidths, error) {
	columns := make([]IntrinsicWidths, len(n.Children[0].Children[0].Children))
	for _, group := range n.Children {
		groupFont := tableFont(styleOrDefault(group.Style), font)
		for _, row := range group.Children {
			rowFont := tableFont(styleOrDefault(row.Style), groupFont)
			for j, cell := range row.Children {
				w, _, err := p.border(cell, ResolveContext{FontSizePx: rowFont, widthUnresolved: true})
				if err != nil {
					return nil, err
				}
				columns[j].MinContent = max(columns[j].MinContent, w.MinContent)
				columns[j].MaxContent = max(columns[j].MaxContent, w.MaxContent)
			}
		}
	}
	return columns, nil
}

// Enclose the published cell origins and track widths, then include both outer
// gaps. This is the BOX-TABLE-00 float32 oracle, not simply a rounded column sum.
// Table border/padding is added once by the caller's ordinary border pass.
func tableGridIntrinsic(columns []IntrinsicWidths, spacing float32) (IntrinsicWidths, error) {
	var prefixMin, prefixMax, farMin, farMax float64
	for j, w := range columns {
		xMin := float32(prefixMin + float64(j)*float64(spacing))
		xMax := float32(prefixMax + float64(j)*float64(spacing))
		farMin = max(farMin, float64(xMin)+float64(w.MinContent))
		farMax = max(farMax, float64(xMax)+float64(w.MaxContent))
		prefixMin += float64(w.MinContent)
		prefixMax += float64(w.MaxContent)
	}
	w := IntrinsicWidths{
		widthUp(float64(spacing) + float64(widthUp(farMin)) + float64(spacing)),
		widthUp(float64(spacing) + float64(widthUp(farMax)) + float64(spacing)),
	}
	if !validIntrinsic(w) {
		return IntrinsicWidths{}, fmt.Errorf("%w: table intrinsic grid overflow", ErrInvalidTable)
	}
	return w, nil
}

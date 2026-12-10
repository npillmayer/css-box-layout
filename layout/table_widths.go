package layout

import "fmt"

// Stored by value in the private finalized UsedValuesTable. x and contentX are
// relative to the structural parent's content origin; root x stays zero. width
// is the authoritative border allocation, even when inward ContentWidth would
// recompose to a smaller border box. Table layout adds heights and final geometry.
type tableInlineAllocation struct {
	width, x, contentX float32
}

type tableWidthPlan struct {
	columns, origins      []float32
	rowWidth, borderWidth float32
}

// allocateTableColumns implements the frozen GFM profile and float32 publication
// policy. All scratch is local; neither the bounds nor a used-value input changes.
func allocateTableColumns(bounds []IntrinsicWidths, spacing float32, edges BoxEdges, containing float32) (tableWidthPlan, error) {
	fail := func() (tableWidthPlan, error) {
		return tableWidthPlan{}, fmt.Errorf("%w: invalid table width allocation", ErrInvalidTable)
	}
	if len(bounds) == 0 || !finite(containing) || containing < 0 || !finite(spacing) || spacing < 0 {
		return fail()
	}
	var lo, hi float64
	for _, w := range bounds {
		if !validIntrinsic(w) {
			return fail()
		}
		lo += float64(w.MinContent)
		hi += float64(w.MaxContent)
	}
	intrinsic, err := tableGridIntrinsic(bounds, spacing)
	if err != nil {
		return tableWidthPlan{}, err
	}
	extra := horizontal(edges.Padding) + horizontal(edges.Border)
	intrinsic, err = addIntrinsic(intrinsic, extra)
	if err != nil {
		return fail()
	}
	available := widthDown(max(0, float64(containing)-horizontal(edges.Margin)))
	if !finite(available) {
		return fail()
	}
	target := max(intrinsic.MinContent, min(available, intrinsic.MaxContent))
	weight := float64(0)
	if hi != lo {
		// MIN/MAX enclose published origins, so their rounding can put this
		// scalar just outside [0,1]. Clamp only that interpolation parameter.
		gapsAndEdges := extra + float64(len(bounds)+1)*float64(spacing)
		weight = max(0, min(1, (float64(target)-gapsAndEdges-lo)/(hi-lo)))
	}
	plan := tableWidthPlan{columns: make([]float32, len(bounds)), origins: make([]float32, len(bounds))}
	var prefix, far float64
	for j, w := range bounds {
		width := widthDown(float64(w.MinContent) + weight*(float64(w.MaxContent)-float64(w.MinContent)))
		x := float32(prefix + float64(j)*float64(spacing))
		if !finite(width) || !finite(x) || width < w.MinContent || width > w.MaxContent {
			return fail()
		}
		plan.columns[j], plan.origins[j] = width, x
		far = max(far, float64(x)+float64(width))
		prefix += float64(width)
	}
	plan.rowWidth = widthUp(far)
	content := widthUp(float64(spacing) + float64(plan.rowWidth) + float64(spacing))
	plan.borderWidth = max(target, widthUp(extra+float64(content)))
	if !finite(plan.rowWidth) || !finite(plan.borderWidth) {
		return fail()
	}
	return plan, nil
}

// Narrow against both the local edge budget and the published far edge. The
// latter matters when adding a small inset to a larger column origin rounds up.
// Keep the remainder inside the allocation, never in margins/padding or text.
func tableContentReceiver(origin, width float32, padding, border Edges) (contentX, contentWidth float32, err error) {
	left := float64(padding.Left) + float64(border.Left)
	right := float64(padding.Right) + float64(border.Right)
	return tableAxisReceiver(origin, width, left, right)
}

// The same publication rule applies to the inline and block axes.
func tableAxisReceiver(origin, width float32, left, right float64) (contentX, contentWidth float32, err error) {
	contentX = float32(float64(origin) + left)
	far := float32(float64(origin) + float64(width))
	contentWidth = min(widthDown(float64(width)-right-left), widthDown(float64(far)-float64(contentX)-right))
	if !finite(origin) || !finite(width) || width < 0 || !finite(contentX) || !finite(far) || !finite(contentWidth) || contentWidth < 0 {
		return 0, 0, fmt.Errorf("%w: invalid table content receiver", ErrInvalidTable)
	}
	return contentX, contentWidth, nil
}

func (p *intrinsicPass) finalizeTableWidths(n *LayoutNode, ctx ResolveContext, used UsedValuesTable) error {
	if ctx.widthUnresolved {
		return fmt.Errorf("box %d: %w: unresolved table containing width", n.BoxID, ErrInvalidTable)
	}
	// Start from specified margins, not any previous auto-margin distribution.
	// This also refreshes source-font inheritance through every structural role.
	if err := resolveTableUsedValues(n, ctx, used); err != nil {
		return err
	}
	u := used[n.BoxID]
	columns, err := p.tableColumns(n, u.fontSizePx)
	if err != nil {
		return err
	}
	plan, err := allocateTableColumns(columns, u.tableSpacing.x, BoxEdges{u.Margin, u.Padding, u.Border}, ctx.ContainingBlock.W)
	if err != nil {
		return err
	}
	x, receiver, err := tableContentReceiver(0, plan.borderWidth, u.Padding, u.Border)
	if err != nil {
		return err
	}
	u.ContentWidth, u.WidthPending, u.EdgesPending = receiver, false, false
	u.tableAllocation = tableInlineAllocation{width: plan.borderWidth, contentX: x}
	s := styleOrDefault(n.Style)
	// Reuse the known-width LTR margin equation with the allocated border width
	// as its entire box. Recomposition from inward content would lose precision.
	u.Margin = resolveBlockMargins(false, marginAutoFlags{s.Margin.Left.Kind == LenAuto, s.Margin.Right.Kind == LenAuto}, ctx.ContainingBlock.W, UsedValues{ContentWidth: plan.borderWidth, Margin: u.Margin})
	if !finite(u.Margin.Left) || !finite(u.Margin.Right) {
		return fmt.Errorf("box %d: %w: table margin overflow", n.BoxID, ErrInvalidTable)
	}
	used[n.BoxID] = u
	for _, group := range n.Children {
		g := used[group.BoxID]
		g.ContentWidth, g.WidthPending = plan.rowWidth, false
		g.containingWidth = receiver
		g.tableAllocation = tableInlineAllocation{width: plan.rowWidth, x: u.tableSpacing.x, contentX: u.tableSpacing.x}
		used[group.BoxID] = g
		for _, row := range group.Children {
			r := used[row.BoxID]
			r.ContentWidth, r.WidthPending = plan.rowWidth, false
			r.containingWidth = plan.rowWidth
			r.tableAllocation = tableInlineAllocation{width: plan.rowWidth}
			used[row.BoxID] = r
			for j, cell := range row.Children {
				c := used[cell.BoxID]
				x, receiver, err := tableContentReceiver(plan.origins[j], plan.columns[j], c.Padding, c.Border)
				if err != nil {
					return fmt.Errorf("box %d: %w", cell.BoxID, err)
				}
				c.ContentWidth, c.WidthPending = receiver, false
				c.containingWidth = plan.rowWidth
				c.tableAllocation = tableInlineAllocation{width: plan.columns[j], x: plan.origins[j], contentX: x}
				used[cell.BoxID] = c
				childCtx := ResolveContext{ContainingBlock: Rect{W: receiver}, FontSizePx: c.fontSizePx, Policy: ctx.Policy}
				for _, child := range cell.Children {
					if err := resolveUsedValues(child, childCtx, used); err != nil {
						return err
					}
				}
			}
		}
	}
	return p.canceled()
}

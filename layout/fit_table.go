package layout

import (
	"fmt"
	"maps"
)

// One complete table, retained only while exploring a fragment. No source nodes,
// services, partial checkpoints or table-internal fit operations are stored here.
type fitTableFragment struct {
	box        BoxID
	used       UsedValuesTable
	geometry   LayoutGeometryTable
	paragraphs []ParagraphFragment
	containers []ContainerFragment
}

func (r *fitRun) exploreTable(base, s fitState, op fitOp, offer bool) {
	table, err := r.completeTable(s, op.box)
	if err != nil {
		r.fail(op.box, err)
		return
	}
	if r.status != FitExhausted {
		return
	}
	frame := table.geometry[op.box].Frame
	// Deferred composition can defer outside vertical placement/margins, but
	// cannot remove the indivisible material's own height ceiling.
	if r.req.Complete || frame.W <= r.req.Width && frame.H <= r.req.Height {
		next := s.fork()
		consumeOpenContainers(&next)
		next.tables = append(next.tables, table)
		next.paragraphs = append(next.paragraphs, table.paragraphs...)
		next.containers = append(next.containers, table.containers...)
		if next.cursor.consumedMarkers == nil {
			next.cursor.consumedMarkers = map[BoxID]bool{}
		}
		for _, p := range table.paragraphs {
			for _, m := range p.outside {
				next.cursor.consumedMarkers[m.occurrence.ID] = true
			}
		}
		next.progress = true // Even a zero-height table consumes its single op.
		if !r.finishChild(&next) {
			return
		}
		_, fits, err := r.fragmentGeometry(next)
		if err != nil {
			r.fail(op.box, err)
			return
		}
		if fits || r.req.Complete {
			r.explore(next, true)
		}
	}
	if offer && r.status == FitExhausted {
		r.publish(base)
	}
}

func (r *fitRun) completeTable(s fitState, id BoxID) (*fitTableFragment, error) {
	node := r.fitter.program.nodes[id]
	measure := r.fitter.options.Intrinsic
	if measure != nil {
		measure = fitTableMeasurer{r, measure}
	}
	pass := intrinsicPass{call: r.ctx, measure: measure, markers: r.metrics, bounds: map[BoxID]IntrinsicWidths{}}
	used, err := pass.finalizeAutoWidths(node, r.used)
	if err != nil {
		return nil, fmt.Errorf("%w: table %d: %w", ErrInvalidFit, id, err)
	}
	// A first-child table consumes its item's fallback marker as part of this
	// operation. No cell paragraph is asked to supply the item's first line.
	markerReq := ParagraphFitRequest{Group: id}
	outside, err := r.paragraphMarkers(&markerReq, s.cursor.consumedMarkers)
	if err != nil {
		return nil, err
	}
	markers := newMarkerPass(node) // The supported table interior has no markers.
	markers.metrics = r.metrics
	collector := fitCompleteInline{run: r, used: used, geometry: LayoutGeometryTable{}, markers: markers, tableCells: true}
	_, err = layoutBlockContainer(node, used, collector.geometry, &collector, r.fitter.options.Intrinsic, true, markers)
	if err != nil {
		return nil, fmt.Errorf("%w: table %d: %w", ErrInvalidFit, id, err)
	}
	table := &fitTableFragment{box: id, used: UsedValuesTable{}, geometry: collector.geometry, paragraphs: collector.paragraphs}
	table.paragraphs[0].outside = outside // There is always at least one cell/group.
	var retain func(*LayoutNode)
	retain = func(n *LayoutNode) {
		table.used[n.BoxID] = used[n.BoxID]
		if isTableBox(n.Box) {
			table.containers = append(table.containers, ContainerFragment{Box: n.BoxID, First: true, Last: true})
		}
		for _, child := range n.Children {
			retain(child)
		}
	}
	retain(node)
	return table, nil
}

// Count cell measurements and cooperate with cancellation before/after each
// service boundary, including before any final cell completion starts.
type fitTableMeasurer struct {
	run   *fitRun
	inner IntrinsicMeasurer
}

func (m fitTableMeasurer) MeasureInline(req InlineMeasureRequest) (IntrinsicWidths, error) {
	if !m.run.check(req.OwnerID, true) {
		return IntrinsicWidths{}, m.run.err
	}
	w, err := m.inner.MeasureInline(req)
	if !m.run.check(req.OwnerID, false) {
		return IntrinsicWidths{}, m.run.err
	}
	return w, err
}

func (p fitReplay) replayTable(n *LayoutNode, used UsedValuesTable, geometry LayoutGeometryTable) (blockMarginSummary, error) {
	table := p.tables[n.BoxID]
	if table == nil {
		return blockMarginSummary{}, fmt.Errorf("%w: missing completed table", ErrFitProtocol)
	}
	maps.Copy(geometry, table.geometry)
	return summarizeBlockMargins(used[n.BoxID], collapseEligibility{}, childMarginSummary{}, geometry[n.BoxID].Frame), nil
}

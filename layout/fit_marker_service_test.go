package layout

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"
)

// A deterministic whole-line provider. Word offsets exclude generated material;
// Step counts logical items, so a marker-only prefix advances at offset zero.
// Metrics/text facts are shared with the whole-tree list fixtures.
type listFitPayload struct {
	Point            ParagraphPosition
	Markers, Atomics []BoxID
}

func (p *listFitPayload) Clone() FitPayload {
	q := *p
	q.Markers, q.Atomics = slices.Clone(p.Markers), slices.Clone(p.Atomics)
	return &q
}

type listFitParagraphs struct {
	*listParagraphs
	groups   map[BoxID]*LayoutNode
	requests []ParagraphFitRequest
}

func newListFitParagraphs(t *testing.T, root *LayoutNode, words map[NodeID][]float32) *listFitParagraphs {
	p := &listFitParagraphs{listParagraphs: newListParagraphs(t, words), groups: map[BoxID]*LayoutNode{}}
	for g := range InlineGroups(root) {
		p.groups[g.Group.BoxID] = g.Group
	}
	return p
}
func (p *listFitParagraphs) EnumerateParagraph(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
	p.requests = append(p.requests, req)
	consumed := map[BoxID]bool{}
	for _, id := range req.ConsumedMarkers {
		consumed[id] = true
	}
	var atoms []BoxID
	byID := map[BoxID]ParagraphAtomic{}
	for _, a := range req.Atomics {
		byID[a.BoxID] = a
		if a.Consumed {
			consumed[a.BoxID] = true
			atoms = append(atoms, a.BoxID)
		}
	}
	if req.From != (ParagraphPosition{}) {
		cp, ok := req.Checkpoint.(*listFitPayload)
		if !ok || cp.Point != req.From || !slices.Equal(cp.Markers, req.ConsumedMarkers) || !slices.Equal(cp.Atomics, atoms) {
			p.t.Fatal("checkpoint/consumed association", req, cp)
		}
		cp.Point.Step++ // mutation of the borrowed checkpoint cannot change retained state
	}
	var prune func(*LayoutNode) *LayoutNode
	prune = func(n *LayoutNode) *LayoutNode {
		if consumed[n.BoxID] {
			return nil
		}
		q := *n
		q.Children = nil
		for _, c := range n.Children {
			if kept := prune(c); kept != nil {
				q.Children = append(q.Children, kept)
			}
		}
		return &q
	}
	group := prune(p.groups[req.Group])
	items := p.items(group, req.Markers, func(id BoxID) (float32, float32, float32) {
		a := byID[id]
		return a.BorderWidth, a.BorderWidth, a.BorderHeight
	}, func(id BoxID) bool { _, ok := req.Used.Lookup(id); return ok })
	items = listFitSuffix(items, req.From.Offset)
	point := req.From
	consumedMarkers := slices.Clone(req.ConsumedMarkers)
	var a ParagraphAlternative
	var line []listInlineItem
	var xs []float32
	var x, y, above, below float32
	lines := 0
	emit := func(complete bool) bool {
		if lines == 0 && req.FirstLine.Active {
			above = max(above, req.FirstLine.Above)
			below = max(below, req.FirstLine.Below)
			a.FirstLine = FirstLineAnchor{true, y, y + above, y + above + below}
		}
		for i, it := range line {
			point.Step++
			if it.word {
				point.Offset++
			}
			if it.marker != 0 {
				a.Markers = append(a.Markers, MarkerPlacement{it.marker, xs[i], y + above - it.above})
				consumedMarkers = append(consumedMarkers, it.marker)
			}
			if it.atomic != 0 {
				a.Atomics = append(a.Atomics, AtomicPlacement{it.atomic, xs[i], y + above - it.above})
				atoms = append(atoms, it.atomic)
			}
		}
		a.Extent.W = max(a.Extent.W, x)
		y += above + below
		a.Extent.H = y
		if len(line) > 0 || req.FirstLine.Active {
			lines++
		}
		a.Complete, a.End, a.AllowsMarginCollapse = complete, point, lines == 0
		payload := &listFitPayload{point, slices.Clone(consumedMarkers), slices.Clone(atoms)}
		a.Output = payload
		a.Checkpoint = nil
		if !complete {
			a.Checkpoint = payload.Clone()
		}
		sent := a
		sent.Markers = slices.Clone(a.Markers)
		sent.Atomics = slices.Clone(a.Atomics)
		ok := true
		if !req.Complete || complete {
			ok = yield(sent)
		}
		// Callback scratch is deliberately overwritten immediately on return.
		for i := range sent.Markers {
			sent.Markers[i].X = 999
		}
		payload.Point.Step = 999
		line = nil
		xs = nil
		x, above, below = 0, 0, 0
		return ok
	}
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return FitFailed, err
		}
		space := float32(0)
		if len(line) > 0 && it.word && line[len(line)-1].word {
			space = 4
		}
		if len(line) > 0 && x+space+it.max > req.Width {
			if !emit(false) {
				return FitStopped, nil
			}
			space = 0
		}
		x += space
		xs = append(xs, x)
		line = append(line, it)
		x += it.max
		above = max(above, it.above)
		below = max(below, it.below)
	}
	if !emit(true) {
		return FitStopped, nil
	}
	return FitExhausted, nil
}
func listFitSuffix(items []listInlineItem, offset uint64) []listInlineItem {
	out := make([]listInlineItem, 0, len(items))
	for _, it := range items {
		if it.word && offset > 0 {
			offset--
			continue
		}
		out = append(out, it)
	}
	return out
}
func (p *listFitParagraphs) MeasureInline(req InlineMeasureRequest) (IntrinsicWidths, error) {
	items := p.items(req.Group, req.Markers, func(id BoxID) (float32, float32, float32) {
		a, _ := req.Atomics.Lookup(id)
		return a.BorderWidths.MinContent, a.BorderWidths.MaxContent, 0
	}, func(id BoxID) bool { _, ok := req.Edges.Lookup(id); return ok })
	if req.From != (ParagraphPosition{}) {
		cp := req.Checkpoint.(*listFitPayload)
		if cp.Point != req.From || !slices.Equal(cp.Markers, req.ConsumedMarkers) {
			p.t.Fatal("intrinsic checkpoint", req)
		}
	}
	var w IntrinsicWidths
	prev := false
	for _, it := range listFitSuffix(items, req.From.Offset) {
		w.MinContent = max(w.MinContent, it.min)
		if prev && it.word {
			w.MaxContent += 4
		}
		w.MaxContent += it.max
		prev = it.word
	}
	return w, nil
}
func listFitOptions(p IntrinsicMeasurer) StructuralFitOptions {
	return StructuralFitOptions{FontSizePx: 16, Intrinsic: p, Markers: markerMeasureFunc(testMarkerService)}
}
func listFixture(t *testing.T, section, id string, out any) {
	t.Helper()
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err = json.Unmarshal(data, &sections); err != nil {
		t.Fatal(err)
	}
	var cases []json.RawMessage
	if err = json.Unmarshal(sections[section], &cases); err != nil {
		t.Fatal(err)
	}
	for _, v := range cases {
		var key struct{ ID string }
		_ = json.Unmarshal(v, &key)
		if key.ID == id {
			if err = json.Unmarshal(v, out); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("missing fixture", section, id)
}
func markerAbsolute(g MarkerGeometry, geometry LayoutGeometryTable) Rect {
	x, y := fitContentOrigin(g.RelativeTo, geometry)
	g.Rect.X += x
	g.Rect.Y += y
	return g.Rect
}

package layout

import (
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"testing"
)

func insideItem(id NodeID, children ...*RenderNode) *RenderNode {
	n := outsideItem(id, children...)
	n.Style.List.Position = ListPositionInside
	return n
}

// Deterministic paragraph provider for the accepted list fixtures. Text widths
// are external facts keyed by source ID, not text fabricated for marker leaves.
type listParagraphs struct {
	t                 *testing.T
	words             map[NodeID][]float32
	results           map[BoxID]InlineResult
	wordOrigins       map[BoxID][][2]float32
	lines             map[BoxID][][3]float32
	measures, layouts int
}

func newListParagraphs(t *testing.T, words map[NodeID][]float32) *listParagraphs {
	return &listParagraphs{t: t, words: words, results: map[BoxID]InlineResult{}, wordOrigins: map[BoxID][][2]float32{}, lines: map[BoxID][][3]float32{}}
}

type listInlineItem struct {
	marker, atomic         BoxID
	min, max, above, below float32
	word                   bool
}

func (p *listParagraphs) items(group *LayoutNode, markers []InlineMarker, atomic func(BoxID) (float32, float32, float32), hasEdges func(BoxID) bool) []listInlineItem {
	p.t.Helper()
	byID := map[BoxID]InlineMarker{}
	for _, m := range markers {
		byID[m.Marker.ID] = m
	}
	var out []listInlineItem
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		switch n.Box {
		case BoxMarker:
			m, ok := byID[n.BoxID]
			if !ok || m.Marker != *n.Marker {
				p.t.Fatal("missing/wrong generated metric", n.BoxID)
			}
			if hasEdges(n.BoxID) {
				p.t.Fatal("marker has ordinary edges")
			}
			v := m.Metrics
			out = append(out, listInlineItem{marker: n.BoxID, min: v.Width + v.Gap, max: v.Width + v.Gap, above: v.Baseline, below: v.Height - v.Baseline})
			delete(byID, n.BoxID)
			return
		case BoxInlineBlock:
			lo, hi, h := atomic(n.BoxID)
			out = append(out, listInlineItem{atomic: n.BoxID, min: lo, max: hi, above: h})
			return
		case BoxText:
			for _, w := range p.words[n.NodeID] {
				out = append(out, listInlineItem{min: w, max: w, above: 8, below: 2, word: true})
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(group)
	if len(byID) != 0 {
		p.t.Fatal("foreign marker metrics", byID)
	}
	return out
}

func (p *listParagraphs) MeasureInline(req InlineMeasureRequest) (IntrinsicWidths, error) {
	p.measures++
	items := p.items(req.Group, req.Markers, func(id BoxID) (float32, float32, float32) {
		a, ok := req.Atomics.Lookup(id)
		if !ok {
			p.t.Fatal("missing intrinsic atomic")
		}
		return a.BorderWidths.MinContent, a.BorderWidths.MaxContent, 0
	}, func(id BoxID) bool { _, ok := req.Edges.Lookup(id); return ok })
	var w IntrinsicWidths
	prevWord := false
	for _, it := range items {
		w.MinContent = max(w.MinContent, it.min)
		if it.word && prevWord {
			w.MaxContent += 4
		}
		w.MaxContent += it.max
		prevWord = it.word
	}
	return w, nil
}

func (p *listParagraphs) LayoutInline(req InlineRequest) (InlineResult, error) {
	p.layouts++
	items := p.items(req.Group, req.Markers, func(id BoxID) (float32, float32, float32) {
		a, ok := req.Atomics.Lookup(id)
		if !ok {
			p.t.Fatal("missing realized atomic")
		}
		return a.BorderWidth, a.BorderWidth, a.BorderHeight
	}, func(id BoxID) bool { _, ok := req.Used.Lookup(id); return ok })
	var result InlineResult
	type placed struct {
		item listInlineItem
		x    float32
	}
	var line []placed
	var x, y, a, d float32
	lineCount := 0
	var origins [][2]float32
	var anchors [][3]float32
	flush := func() {
		if lineCount == 0 && req.FirstLine.Active {
			a = max(a, req.FirstLine.Above)
			d = max(d, req.FirstLine.Below)
		}
		anchor := [3]float32{y, y + a, y + a + d}
		anchors = append(anchors, anchor)
		if lineCount == 0 && req.FirstLine.Active {
			result.FirstLine = FirstLineAnchor{true, anchor[0], anchor[1], anchor[2]}
		}
		for _, v := range line {
			if v.item.marker != 0 {
				result.Markers = append(result.Markers, MarkerPlacement{v.item.marker, v.x, y + a - v.item.above})
			}
			if v.item.atomic != 0 {
				result.Atomics = append(result.Atomics, AtomicPlacement{v.item.atomic, v.x, y + a - v.item.above})
			}
			if v.item.word {
				origins = append(origins, [2]float32{v.x, y})
			}
		}
		result.Extent.W = max(result.Extent.W, x)
		y += a + d
		lineCount++
		line = nil
		x, a, d = 0, 0, 0
	}
	for _, it := range items {
		space := float32(0)
		if len(line) > 0 && it.word && line[len(line)-1].item.word {
			space = 4
		}
		if len(line) > 0 && x+space+it.max > req.ContentWidth {
			flush()
			space = 0
		}
		x += space
		line = append(line, placed{it, x})
		x += it.max
		a = max(a, it.above)
		d = max(d, it.below)
	}
	if len(line) > 0 || req.FirstLine.Active {
		flush()
	}
	result.Extent.H = y
	result.AllowsMarginCollapse = lineCount == 0
	p.results[req.Group.BoxID] = result
	p.wordOrigins[req.Group.BoxID] = origins
	p.lines[req.Group.BoxID] = anchors
	return result, nil
}

func TestInsideMarkerContractFixtures(t *testing.T) {
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Inside []struct {
			ID       string
			Metrics  [4]float32
			Measure  float32
			Words    []float32
			Expected struct {
				Extent, Intrinsic [2]float32
				MarkerRect        [4]float32   `json:"marker_rect"`
				WordOrigins       [][2]float32 `json:"word_origins"`
				LineAnchors       [][3]float32 `json:"line_anchors"`
			}
		}
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, f := range fixtures.Inside {
		t.Run(f.ID, func(t *testing.T) {
			var content []*RenderNode
			if len(f.Words) > 0 {
				content = []*RenderNode{newRenderText(2, "external text")}
			}
			root := buildGroupFixture(t, insideItem(1, content...))
			before := copyTestTree(root)
			used := markerUsed(t, root, f.Measure, 16)
			usedBefore := maps.Clone(used)
			p := newListParagraphs(t, map[NodeID][]float32{2: f.Words})
			calls := 0
			service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
				calls++
				if req.Marker != *root.Marker || req.FontSizePx != 16 {
					t.Fatal("wrong source context", req)
				}
				return MarkerMetrics{f.Metrics[0], f.Metrics[1], f.Metrics[2], f.Metrics[3]}, nil
			})
			w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: f.Measure}, FontSizePx: 16}, p, service)
			if err != nil || w != (IntrinsicWidths{f.Expected.Intrinsic[0], f.Expected.Intrinsic[1]}) {
				t.Fatal("intrinsics", w, err)
			}
			result, err := FlowLayout(root, used, p, p, LayoutContext{}, LayoutOptions{Markers: service})
			if err != nil {
				t.Fatal(err)
			}
			group := root.Children[0].BoxID
			got := p.results[group]
			want := f.Expected.MarkerRect
			if calls != 2 || got.Extent != (InlineExtent{f.Expected.Extent[0], f.Expected.Extent[1]}) || got.AllowsMarginCollapse {
				t.Fatal("extent/metric lifetime", calls, got)
			}
			if len(result.Markers) != 1 || result.Markers[root.Marker.ID] != (MarkerGeometry{root.BoxID, root.BoxID, Rect{want[0], want[1], want[2], want[3]}}) {
				t.Fatal("marker rectangle", result.Markers)
			}
			// Empty slices are equivalent, but every nonempty coordinate is literal
			// fixture data, independent of fake-service layout arithmetic.
			if len(p.wordOrigins[group]) != len(f.Expected.WordOrigins) || len(f.Expected.WordOrigins) > 0 && !reflect.DeepEqual(p.wordOrigins[group], f.Expected.WordOrigins) || !reflect.DeepEqual(p.lines[group], f.Expected.LineAnchors) {
				t.Fatal("line policy", p.wordOrigins[group], p.lines[group])
			}
			if result.Geometry[root.BoxID].Content.W != f.Measure || result.Geometry[root.BoxID].Content.H != f.Expected.Extent[1] {
				t.Fatal("marker treated as indentation/extra height", result.Geometry)
			}
			if _, ok := result.Geometry[root.Marker.ID]; ok {
				t.Fatal("ordinary marker geometry")
			}
			if _, ok := used[root.Marker.ID]; ok {
				t.Fatal("ordinary marker used values")
			}
			if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, usedBefore) {
				t.Fatal("mutated inputs")
			}
		})
	}
}

func TestInsideMarkerBeforeBlockFixture(t *testing.T) {
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures struct {
		Normalization []struct {
			ID    string
			Input struct {
				Metrics     [4]float32
				BlockWidth  float32 `json:"block_width"`
				BlockHeight float32 `json:"block_height"`
			}
			Expected struct {
				ContentHeight float32 `json:"content_height"`
				Intrinsic     [2]float32
				MarkerRect    [4]float32 `json:"marker_rect"`
			}
		}
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range fixtures.Normalization {
		if f.ID != "inside-before-block" {
			continue
		}
		found = true
		block := newRenderElement(2, blockDisplay, newRenderText(3, "word"))
		s := DefaultComputedStyle()
		s.Width = lenPx(f.Input.BlockWidth)
		block.Style = &s
		root := buildGroupFixture(t, insideItem(1, block))
		if len(root.Children) != 2 || root.Children[0].Box != BoxAnonymousBlock || root.Children[1].NodeID != 2 || root.Children[0].Children[0].Children[0].Box != BoxMarker {
			t.Fatal("marker paragraph missing", root)
		}
		p := newListParagraphs(t, map[NodeID][]float32{3: {24}})
		service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
			v := f.Input.Metrics
			return MarkerMetrics{v[0], v[1], v[2], v[3]}, nil
		})
		w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}, p, service)
		if err != nil || w != (IntrinsicWidths{f.Expected.Intrinsic[0], f.Expected.Intrinsic[1]}) {
			t.Fatal(w, err)
		}
		res, err := FlowLayout(root, markerUsed(t, root, 100, 16), p, nil, LayoutContext{}, LayoutOptions{Markers: service})
		if err != nil {
			t.Fatal(err)
		}
		g := res.Markers[root.Marker.ID]
		r := f.Expected.MarkerRect
		if g.RelativeTo != root.Children[0].BoxID || g.Rect != (Rect{r[0], r[1], r[2], r[3]}) || res.Geometry[root.BoxID].Content.H != f.Expected.ContentHeight || res.Geometry[root.Children[1].BoxID].Frame.Y != 6 || res.Geometry[root.Children[1].BoxID].Content.H != f.Input.BlockHeight {
			t.Fatal("block-first geometry", res)
		}
	}
	if !found {
		t.Fatal("missing fixture")
	}
}

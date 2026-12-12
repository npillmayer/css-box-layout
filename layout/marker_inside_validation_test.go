package layout

import (
	"errors"
	"maps"
	"math"
	"reflect"
	"testing"

	"github.com/npillmayer/css-box-layout/text"
)

func TestInsideMarkerNormalizationAndProvenance(t *testing.T) {
	for _, tc := range []struct {
		name     string
		children func() []*RenderNode
		reads    int
	}{
		{"empty", func() []*RenderNode { return nil }, 0},
		{"hidden", func() []*RenderNode {
			hidden := newRenderElement(2, noneDisplay, newRenderText(3, "hidden"))
			hidden.Style = &ComputedStyle{List: &ListStyle{}}
			return []*RenderNode{hidden}
		}, 0},
		{"empty-inline", func() []*RenderNode { return []*RenderNode{newRenderElement(2, inlineDisplay)} }, 0},
		{"whitespace-before-block", func() []*RenderNode {
			return []*RenderNode{newRenderText(2, " \n "), newRenderElement(3, blockDisplay)}
		}, 1},
		{"split-inline", func() []*RenderNode {
			return []*RenderNode{newRenderElement(2, inlineDisplay, newRenderText(3, "a"), newRenderElement(4, blockDisplay, newRenderText(5, "b")), newRenderText(6, "c"))}
		}, 3},
		{"nested", func() []*RenderNode { return []*RenderNode{insideItem(2, newRenderText(3, "nested"))} }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := insideItem(0, tc.children()...)
			content := map[text.TextSourceID]string{}
			refs := map[text.TextSourceID]text.TextRef{}
			var gather func(*RenderNode)
			gather = func(n *RenderNode) {
				if n.Text != nil {
					content[n.Text.Source] = n.HTML.Data
					refs[n.Text.Source] = *n.Text
				}
				for _, c := range n.Children() {
					gather(c)
				}
			}
			gather(input)
			reads := 0
			trees, provenance, err := BuildLayoutTreesWithProvenance(input, BuildOptions{ReadText: func(ref text.TextRef) (string, error) {
				reads++
				if refs[ref.Source] != ref {
					t.Fatal("fabricated source range", ref)
				}
				return content[ref.Source], nil
			}})
			if err != nil {
				t.Fatal(err)
			}
			root := trees.Flow
			if reads != tc.reads {
				t.Fatal("extra/missing text reads", reads, tc.reads)
			}
			if err := validateMarkerTrees(root); err != nil {
				t.Fatal(err)
			}
			leaf := firstInsideLeaf(root)
			if leaf == nil || leaf.Box != BoxMarker || leaf.Marker != root.Marker || leaf.BoxID != root.Marker.ID || leaf.Style != nil || leaf.Text != (text.TextRef{}) {
				t.Fatal("generated leaf ownership")
			}
			markers := map[BoxID]bool{}
			for g := range InlineGroups(root) {
				for _, m := range g.Markers {
					markers[m.ID] = true
					if m.Position != ListPositionInside {
						t.Fatal("wrong group occurrence")
					}
				}
				if len(g.Atomics) != 0 {
					t.Fatal("marker became atomic")
				}
				if len(g.Markers) > 0 {
					g.Markers[0].Source = 999
					g.Markers[0].ID = 999
				}
			}
			for g := range InlineGroups(root) {
				for _, m := range g.Markers {
					if m.Source == 999 || m.ID == 999 {
						t.Fatal("enumeration aliases descriptor")
					}
				}
			}
			for _, b := range provenance.Boundaries() {
				if markers[b.Box] {
					t.Fatal("synthetic boundary", b)
				}
			}
			for _, s := range provenance.Sources() {
				for _, id := range s.Occurrences {
					if markers[id] {
						t.Fatal("synthetic source occurrence", s)
					}
				}
				if s.Source == 0 && (len(s.Occurrences) != 1 || s.Occurrences[0] != root.BoxID) {
					t.Fatal("zero source confused with generated leaf", s)
				}
			}
			var checkText func(*LayoutNode)
			checkText = func(n *LayoutNode) {
				if n.Box == BoxText && n.Text != refs[n.Text.Source] {
					t.Fatal("changed source range")
				}
				for _, c := range n.Children {
					checkText(c)
				}
			}
			checkText(root)
			again := buildGroupFixture(t, input)
			if !reflect.DeepEqual(root, again) || root.Marker == again.Marker {
				t.Fatal("unstable IDs or shared build descriptors")
			}
			if f, err := NewStructuralFitter(root, fitTestParagraphs(nil)); f == nil || err != nil {
				t.Fatal("inside fitter snapshot", err)
			}
		})
	}
	for _, kind := range []ListMarkerType{ListMarkerDisc, ListMarkerCircle, ListMarkerSquare} {
		r := insideItem(1)
		r.Style.List.Type = kind
		n := buildGroupFixture(t, r)
		if n.Marker.Type != kind || validateMarkerTrees(n) != nil {
			t.Fatal("visible type rejected", kind)
		}
	}
}

func TestInsideMarkerMalformedTrees(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*LayoutNode, *LayoutNode)
	}{
		{"missing", func(n, l *LayoutNode) { n.Children[0].Children = n.Children[0].Children[1:] }},
		{"duplicate", func(n, l *LayoutNode) { c := *l; n.Children[0].Children = append(n.Children[0].Children, &c) }},
		{"late", func(n, l *LayoutNode) { c := n.Children[0].Children; c[0], c[1] = c[1], c[0] }},
		{"detached-descriptor", func(n, l *LayoutNode) { m := *l.Marker; l.Marker = &m }},
		{"different-id", func(n, l *LayoutNode) { l.BoxID++ }},
		{"box-collision", func(n, l *LayoutNode) { n.Children[0].BoxID = l.BoxID }},
		{"leaf-style", func(n, l *LayoutNode) { s := DefaultComputedStyle(); l.Style = &s }},
		{"leaf-text", func(n, l *LayoutNode) { l.Text = text.TextRef{Source: 123} }},
		{"leaf-source", func(n, l *LayoutNode) { l.NodeID = 123 }},
		{"leaf-child", func(n, l *LayoutNode) { l.Children = []*LayoutNode{{BoxID: 123, Box: BoxText}} }},
		{"leaf-replaced", func(n, l *LayoutNode) { l.Replaced = &ReplacedContent{} }},
		{"leaf-bfc", func(n, l *LayoutNode) { l.EstablishesBFC = true }},
		{"none-with-leaf", func(n, l *LayoutNode) { n.Style.List.Type = ListMarkerNone; n.Marker = nil }},
		{"outside-with-leaf", func(n, l *LayoutNode) {
			n.Style.List.Position = ListPositionOutside
			n.Marker.Position = ListPositionOutside
		}},
		{"orphan", func(n, l *LayoutNode) { n.Style.List = nil; n.Marker = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := buildGroupFixture(t, insideItem(1, newRenderText(2, "word")))
			used := markerUsed(t, root, 100, 16)
			tc.edit(root, firstInsideLeaf(root))
			calls := 0
			inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
			service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return MarkerMetrics{}, nil })
			if got, err := ResolveUsedValues(root, ResolveContext{}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("used", got, err)
			}
			if got, err := FlowLayout(root, used, inline, measure, LayoutContext{}, LayoutOptions{Markers: service}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("flow", got, err)
			}
			if got, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}, measure, service); got != (IntrinsicWidths{}) || !errors.Is(err, ErrInvalidList) {
				t.Fatal("intrinsic", got, err)
			}
			if got, err := NewStructuralFitterWithOptions(root, fitTestParagraphs(nil), StructuralFitOptions{Markers: service}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("fitting accepted malformed marker", got, err)
			}
			if got, err := NewParagraphContinuation(root); got.Valid() || !errors.Is(err, ErrInvalidList) {
				t.Fatal("paragraph scope hid malformed marker", got, err)
			}

			fixed := buildGroupFixture(t, newRenderElement(10, blockDisplay))
			fixed.Style.Position = PositionFixed
			fixed.Children = []*LayoutNode{root}
			if got, err := FixedLayout([]*LayoutNode{fixed}, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{FontSizePx: 16, Markers: service}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("fixed", got, err)
			}
			if calls != 0 {
				t.Fatal("malformed tree reached callbacks", calls)
			}
		})
	}
}

func TestInsideMarkerPlacementProtocol(t *testing.T) {
	root := buildGroupFixture(t, insideItem(1))
	u := markerUsed(t, root, 100, 16)
	service := markerMeasureFunc(testMarkerService)
	good := InlineResult{Extent: InlineExtent{W: 10, H: 6}, Markers: []MarkerPlacement{{Marker: root.Marker.ID}}}
	first, err := FlowLayout(root, u, resultFunc(func(InlineRequest) (InlineResult, error) { return good, nil }), nil, LayoutContext{}, LayoutOptions{Markers: service})
	if err != nil {
		t.Fatal(err)
	}
	before := maps.Clone(first.Markers)
	for _, tc := range []struct {
		name string
		edit func(*InlineResult)
	}{
		{"missing", func(r *InlineResult) { r.Markers = nil }},
		{"duplicate", func(r *InlineResult) { r.Markers = append(r.Markers, r.Markers[0]) }},
		{"foreign", func(r *InlineResult) { r.Markers[0].Marker++ }},
		{"nan", func(r *InlineResult) { r.Markers[0].X = float32(math.NaN()) }},
		{"infinite", func(r *InlineResult) { r.Markers[0].Y = float32(math.Inf(1)) }},
		{"negative", func(r *InlineResult) { r.Markers[0].Y = -1 }},
		{"gap-excluded", func(r *InlineResult) { r.Extent.W = 6 }},
		{"height-excluded", func(r *InlineResult) { r.Extent.H = 5 }},
		{"outside-extent", func(r *InlineResult) { r.Markers[0].X = 1 }},
		{"collapse", func(r *InlineResult) { r.AllowsMarginCollapse = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			bad.Markers = append([]MarkerPlacement(nil), good.Markers...)
			tc.edit(&bad)
			if res, err := FlowLayout(root, u, resultFunc(func(InlineRequest) (InlineResult, error) { return bad, nil }), nil, LayoutContext{}, LayoutOptions{Markers: service}); res != nil || !errors.Is(err, ErrMarkerProtocol) {
				t.Fatal("bad placement accepted", res, err)
			}
			if !reflect.DeepEqual(before, first.Markers) {
				t.Fatal("previous result changed")
			}
		})
	}
	for _, outside := range []bool{false, true} {
		input := markerlessItem(1, ListPositionInside)
		if outside {
			input = outsideItem(1)
		}
		r := buildGroupFixture(t, input)
		if res, err := FlowLayout(r, markerUsed(t, r, 100, 16), resultFunc(func(req InlineRequest) (InlineResult, error) {
			out := markerLine(req, 8, 2)
			out.Markers = []MarkerPlacement{{Marker: 999}}
			return out, nil
		}), nil, LayoutContext{}, LayoutOptions{Markers: service}); res != nil || !errors.Is(err, ErrMarkerProtocol) {
			t.Fatal("unexpected placement", res, err)
		}
	}
	zero := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, nil })
	if res, err := FlowLayout(root, u, resultFunc(func(req InlineRequest) (InlineResult, error) {
		return InlineResult{Markers: []MarkerPlacement{{Marker: root.Marker.ID}}, AllowsMarginCollapse: true}, nil
	}), nil, LayoutContext{}, LayoutOptions{Markers: zero}); res != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("zero marker certified collapse", res, err)
	}
	// Retained provider data cannot alter published value geometry.
	good.Markers[0].X = 999
	if !reflect.DeepEqual(first.Markers, before) {
		t.Fatal("retained placement alias")
	}
	// Public float32 advances may round: .1 + .4 is a valid .5px advance.
	fractional := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
		return MarkerMetrics{Width: .1, Height: .1, Baseline: .1, Gap: .4}, nil
	})
	if _, err := FlowLayout(root, u, newListParagraphs(t, nil), nil, LayoutContext{}, LayoutOptions{Markers: fractional}); err != nil {
		t.Fatal("fractional advance", err)
	}
}

func TestInsideMarkerTranslatedBounds(t *testing.T) {
	item := insideItem(3)
	item.Style.Width = lenPx(0)
	block := newRenderElement(2, blockDisplay, item)
	s := DefaultComputedStyle()
	s.Width, s.Margin.Left = lenPx(0), lenPx(math.MaxFloat32)
	block.Style = &s
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, block))
	service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
		return MarkerMetrics{Width: math.MaxFloat32 / 2}, nil
	})
	// Each local box, marker and paragraph extent is finite, but translating
	// the marker's right edge through its parent exceeds the coordinate domain.
	if got, err := FlowLayout(root, markerUsed(t, root, 0, 16), newListParagraphs(t, nil), nil, LayoutContext{}, LayoutOptions{Markers: service}); got != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("translated marker overflow", got, err)
	}
}

package layout

import (
	"errors"
	"maps"
	"reflect"
	"testing"
)

func TestInsideMarkerAutoAtomicAndFixedLifecycle(t *testing.T) {
	for _, fixed := range []bool{false, true} {
		inner := insideItem(3, newRenderText(4, "word"))
		inner.Style.FontSizePx = 26
		item := insideItem(1, newRenderText(2, "word word"), inner)
		item.Style.Padding.Left = lenPx(2)
		item.Style.FontSizePx = 18
		atomic := newRenderElement(10, inlineBlockDisplay, item)
		as := DefaultComputedStyle()
		as.Padding.Left = lenPx(2)
		atomic.Style = &as
		input := newRenderElement(11, blockDisplay, atomic)
		rs := DefaultComputedStyle()
		input.Style = &rs
		if fixed {
			rs.Position = PositionFixed
			f := DefaultFixedStyle()
			f.Insets.Top, f.Insets.Left = lenPx(0), lenPx(0)
			rs.Fixed = &f
		}
		trees, err := BuildLayoutTrees(input, BuildOptions{})
		if err != nil {
			t.Fatal(err)
		}
		root := trees.Flow
		if fixed {
			root = trees.Fixed[0]
		}
		nodes := map[NodeID]*LayoutNode{}
		var walk func(*LayoutNode)
		walk = func(n *LayoutNode) {
			if n.NodeID != 0 {
				nodes[n.NodeID] = n
			}
			for _, c := range n.Children {
				walk(c)
			}
		}
		walk(root)
		// A normalized wrapper's typography must not replace its item's marker
		// source context, including during intrinsic-only traversal.
		nodes[1].Children[0].Style.FontSizePx = 99
		before := copyTestTree(root)
		calls := map[BoxID]int{}
		service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
			calls[req.Marker.ID]++
			want := float32(18)
			if req.Marker.Source == 3 {
				want = 26
			}
			if req.FontSizePx != want {
				t.Fatal("anonymous/source font confusion", req, want)
			}
			return testMarkerService(req)
		})
		p := newListParagraphs(t, map[NodeID][]float32{2: {24, 24}, 4: {24}})
		if fixed {
			sizing, err := resolveFixedSizing(root, Rect{W: 200, H: 200}, 16, p, service)
			if err != nil || sizing.Used.ContentWidth != 66 {
				t.Fatal("fixed intrinsic sizing", sizing, err)
			}
		} else {
			w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 200}, FontSizePx: 16}, p, service)
			if err != nil || w != (IntrinsicWidths{28, 66}) {
				t.Fatal("recursive intrinsic bounds", w, err)
			}
		}
		for _, n := range []*LayoutNode{nodes[1], nodes[3]} {
			if calls[n.Marker.ID] != 1 {
				t.Fatal("intrinsic marker duplication", calls)
			}
		}
		var oldMarkers MarkerGeometryTable
		var oldGeom LayoutGeometryTable
		var oldMarkersCopy MarkerGeometryTable
		var oldGeomCopy LayoutGeometryTable
		for _, width := range []float32{200, 40} {
			calls = map[BoxID]int{}
			var geom LayoutGeometryTable
			var markers MarkerGeometryTable
			if fixed {
				res, err := FixedLayout(trees.Fixed, Rect{W: width, H: 200}, p, p, FixedLayoutOptions{FontSizePx: 16, Markers: service})
				if err != nil {
					t.Fatal(err)
				}
				geom, markers = res.Geometry, res.Markers
			} else {
				res, err := FlowLayout(root, markerUsed(t, root, width, 16), p, p, LayoutContext{}, LayoutOptions{service})
				if err != nil {
					t.Fatal(err)
				}
				geom, markers = res.Geometry, res.Markers
			}
			wantW, wantH := float32(66), float32(20)
			if width == 40 {
				wantW, wantH = 40, 30
			}
			if len(markers) != 2 || geom[nodes[10].BoxID].Frame.W != wantW || geom[nodes[10].BoxID].Frame.H != wantH {
				t.Fatal("atomic marker sizing", fixed, width, geom, markers)
			}
			for _, n := range []*LayoutNode{nodes[1], nodes[3]} {
				if calls[n.Marker.ID] != 1 {
					t.Fatal("intrinsic/final metric cache not shared", calls)
				}
			}
			g := markers[nodes[1].Marker.ID]
			if g.RelativeTo != nodes[1].Children[0].BoxID || g.Rect != (Rect{0, 3, 6, 6}) || g.Item != nodes[1].BoxID {
				t.Fatal("anonymous geometry parent", g)
			}
			if width == 200 {
				oldMarkers, oldGeom = markers, geom
				oldMarkersCopy, oldGeomCopy = maps.Clone(markers), maps.Clone(geom)
			}
		}
		boom := errors.New("late paragraph failure")
		bad := resultFunc(func(req InlineRequest) (InlineResult, error) {
			if req.OwnerID == nodes[3].BoxID {
				return InlineResult{}, boom
			}
			return p.LayoutInline(req)
		})
		if fixed {
			if res, err := FixedLayout(trees.Fixed, Rect{W: 100, H: 100}, bad, p, FixedLayoutOptions{FontSizePx: 16, Markers: service}); res != nil || !errors.Is(err, boom) {
				t.Fatal("partial fixed output", res, err)
			}
		} else {
			if res, err := FlowLayout(root, markerUsed(t, root, 100, 16), bad, p, LayoutContext{}, LayoutOptions{service}); res != nil || !errors.Is(err, boom) {
				t.Fatal("partial flow output", res, err)
			}
		}
		if !reflect.DeepEqual(before, root) || !reflect.DeepEqual(oldMarkers, oldMarkersCopy) || !reflect.DeepEqual(oldGeom, oldGeomCopy) {
			t.Fatal("input/earlier output mutated")
		}
		if !fixed {
			if f, err := NewStructuralFitter(root, fitTestParagraphs(nil)); f != nil || !errors.Is(err, ErrUnsupportedList) {
				t.Fatal("atomic interior bypassed fitting rejection", err)
			}
		}
		// Extracting the generated paragraph must not make its marker disappear.
		if c, err := NewParagraphContinuation(nodes[1].Children[0]); c.Valid() || !errors.Is(err, ErrUnsupportedList) {
			t.Fatal("anonymous paragraph bypassed fitting rejection", err)
		}
	}
}

func TestInsideMarkerMeasurementDependencies(t *testing.T) {
	for _, position := range []ListMarkerPosition{ListPositionInside, ListPositionOutside} {
		input := insideItem(1, newRenderText(2, "word word"))
		input.Style.List.Position = position
		root := buildGroupFixture(t, input)
		p := newListParagraphs(t, map[NodeID][]float32{2: {24, 24}})
		calls := 0
		service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
			calls++
			return testMarkerService(MarkerMeasureRequest{})
		})
		w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}, p, service)
		want := IntrinsicWidths{24, 62}
		wantCalls := 1
		if position == ListPositionOutside {
			want = IntrinsicWidths{24, 52}
			wantCalls = 0
		}
		if err != nil || w != want || calls != wantCalls {
			t.Fatal("position width dependency", position, w, calls, err)
		}
		// A prescribed border width bypasses all content/marker measurement.
		root.Style.Width = lenPx(17)
		calls = 0
		if w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}}, nil, service); err != nil || w != (IntrinsicWidths{17, 17}) || calls != 0 {
			t.Fatal("definite width requested metrics", w, calls, err)
		}
	}
	root := buildGroupFixture(t, insideItem(1, newRenderText(2, "word")))
	boom := errors.New("marker failed")
	for _, tc := range []struct {
		name    string
		font    float32
		service MarkerMeasurer
		cause   error
	}{
		{"missing", 16, nil, ErrMarkerServiceRequired},
		{"font", 0, markerMeasureFunc(testMarkerService), ErrInvalidList},
		{"bad-metric", 16, markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{Height: 1, Baseline: 2}, nil }), ErrMarkerProtocol},
		{"failure", 16, markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, boom }), boom},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newListParagraphs(t, map[NodeID][]float32{2: {24}})
			if w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: tc.font}, p, tc.service); w != (IntrinsicWidths{}) || !errors.Is(err, tc.cause) {
				t.Fatal("measurement failure", w, err)
			}
			if res, err := FlowLayout(root, markerUsed(t, root, 100, tc.font), p, p, LayoutContext{}, LayoutOptions{tc.service}); res != nil || !errors.Is(err, tc.cause) {
				t.Fatal("layout failure", res, err)
			}
			if p.layouts != 0 || p.measures != 0 {
				t.Fatal("bad marker reached paragraph provider")
			}
		})
	}
	// Each independent call needs a new source-context metric; nothing is kept
	// in the tree or in previous result tables between font/width changes.
	for _, font := range []float32{10, 20} {
		p := newListParagraphs(t, map[NodeID][]float32{2: {24}})
		calls := 0
		service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
			calls++
			if req.FontSizePx != font {
				t.Fatal("stale font")
			}
			return MarkerMetrics{Width: font, Height: 6, Baseline: 5, Gap: 4}, nil
		})
		res, err := FlowLayout(root, markerUsed(t, root, 100, font), p, nil, LayoutContext{}, LayoutOptions{service})
		if err != nil || calls != 1 || res.Markers[root.Marker.ID].Rect.W != font {
			t.Fatal("font metric lifetime", res, calls, err)
		}
	}
}

func TestInsideMarkerMixedWithOutside(t *testing.T) {
	for _, parentInside := range []bool{false, true} {
		child := insideItem(2, newRenderText(3, "word"))
		parent := outsideItem(1, child)
		if parentInside {
			parent = insideItem(1, child)
			child.Style.List.Position = ListPositionOutside
		}
		root := buildGroupFixture(t, parent)
		p := newListParagraphs(t, map[NodeID][]float32{3: {24}})
		res, err := FlowLayout(root, markerUsed(t, root, 100, 16), p, p, LayoutContext{}, LayoutOptions{markerMeasureFunc(testMarkerService)})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Markers) != 2 {
			t.Fatal("mixed-position markers lost")
		}
		if parentInside {
			if res.Geometry[root.BoxID].Content.H != 16 || res.Markers[root.Marker.ID].RelativeTo != root.Children[0].BoxID {
				t.Fatal("inside parent before outside child", res)
			}
		} else if res.Geometry[root.BoxID].Content.H != 10 || res.Markers[root.Marker.ID].Rect != (Rect{-10, 0, 6, 6}) {
			t.Fatal("outside parent fallback changed", res)
		}
	}
}

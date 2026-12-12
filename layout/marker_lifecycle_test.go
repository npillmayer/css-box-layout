package layout

import (
	"errors"
	"maps"
	"math"
	"reflect"
	"testing"
)

func TestOutsideMarkerWidthsResizeAndFailures(t *testing.T) {
	input := outsideItem(1, newRenderText(2, "word word"))
	input.Style.Padding.Left = lenPx(24)
	root := buildGroupFixture(t, input)
	plainInput := markerlessItem(1, ListPositionOutside, newRenderText(2, "word word"))
	plainInput.Style.Padding.Left = lenPx(24)
	plain := buildGroupFixture(t, plainInput)
	before := copyTestTree(root)
	measureCalls, markerCalls, inlineCalls := 0, 0, 0
	measure := measureFunc(func(req InlineMeasureRequest) (IntrinsicWidths, error) {
		measureCalls++
		return IntrinsicWidths{24, 52}, nil
	})
	// Outside width measurement has no font/service dependency and is identical
	// to None. It does not impose a line minimum or read bullet glyphs.
	for _, r := range []*LayoutNode{root, plain} {
		w, err := MeasureIntrinsic(r, ResolveContext{ContainingBlock: Rect{W: 100}}, measure, nil)
		if err != nil || w != (IntrinsicWidths{48, 76}) {
			t.Fatal("outside widths", w, err)
		}
	}
	if measureCalls != 2 {
		t.Fatal("intrinsic calls", measureCalls)
	}
	var fonts []float32
	service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		markerCalls++
		fonts = append(fonts, req.FontSizePx)
		return MarkerMetrics{req.FontSizePx / 2, 6, 5, 4}, nil
	})
	inline := resultFunc(func(req InlineRequest) (InlineResult, error) {
		inlineCalls++
		out := markerLine(req, 8, 2)
		out.Extent.W = 52
		if req.ContentWidth < 52 {
			out.Extent.W = 24
			out.Extent.H += 10
		}
		return out, nil
	})
	u := markerUsed(t, root, 100, 16)
	first, err := FlowLayout(root, u, inline, nil, LayoutContext{}, LayoutOptions{Markers: service})
	if err != nil {
		t.Fatal(err)
	}
	oldMarkers, oldGeometry := maps.Clone(first.Markers), maps.Clone(first.Geometry)
	for _, tc := range []struct{ width, font, height, x float32 }{{60, 16, 20, -36}, {100, 20, 10, -38}} {
		values := markerUsed(t, root, tc.width, tc.font)
		res, err := FlowLayout(root, values, inline, nil, LayoutContext{}, LayoutOptions{Markers: service})
		if err != nil {
			t.Fatal(err)
		}
		if res.Geometry[root.BoxID].Content.W != tc.width-24 || res.Geometry[root.BoxID].Content.H != tc.height || res.Markers[root.Marker.ID].Rect.X != tc.x || res.Markers[root.Marker.ID].Rect.Y != 3 {
			t.Fatal("resize/font geometry", res)
		}
	}
	if markerCalls != 3 || inlineCalls != 3 || !reflect.DeepEqual(fonts, []float32{16, 16, 20}) {
		t.Fatal("invocation metrics", markerCalls, inlineCalls, fonts)
	}
	// Explicit source typography overrides the containing context independently
	// of a descendant paragraph's style.
	styled := outsideItem(10, newRenderText(11, "word"))
	styled.Style.FontSizePx = 18
	styled.Children()[0].Style = &ComputedStyle{Width: lenAuto(), FontSizePx: 32}
	sr := buildGroupFixture(t, styled)
	if _, err := FlowLayout(sr, markerUsed(t, sr, 100, 12), inline, nil, LayoutContext{}, LayoutOptions{Markers: service}); err != nil || fonts[len(fonts)-1] != 18 {
		t.Fatal("source font", fonts, err)
	}
	// The supplied service is unused for markerless items.
	prev := markerCalls
	if res, err := FlowLayout(plain, markerUsed(t, plain, 100, 0), inline, nil, LayoutContext{}, LayoutOptions{Markers: service}); err != nil || len(res.Markers) != 0 || markerCalls != prev {
		t.Fatal("none requested metrics", err)
	}
	boom := errors.New("provider failed")
	for _, markerFailure := range []bool{false, true} {
		in := inline
		ms := service
		if markerFailure {
			ms = markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, boom })
		} else {
			in = resultFunc(func(InlineRequest) (InlineResult, error) { return InlineResult{}, boom })
		}
		if res, err := FlowLayout(root, u, in, nil, LayoutContext{}, LayoutOptions{Markers: ms}); res != nil || !errors.Is(err, boom) {
			t.Fatal("lost callback cause/partial result", res, err)
		}
	}
	if !reflect.DeepEqual(first.Markers, oldMarkers) || !reflect.DeepEqual(first.Geometry, oldGeometry) || !reflect.DeepEqual(root, before) {
		t.Fatal("previous result or tree mutated")
	}
}

func TestOutsideMarkerFixedAtomicForest(t *testing.T) {
	// Auto atomics measure their list content without marker callbacks. Final
	// layout measures each occurrence once, including multiple fixed roots.
	item := outsideItem(4, newRenderText(5, "words"))
	item.Style.Padding.Left = lenPx(12)
	atomic := newRenderElement(3, inlineBlockDisplay, item)
	as := DefaultComputedStyle()
	as.Padding.Left = lenPx(2)
	atomic.Style = &as
	fixed := newRenderElement(2, blockDisplay, atomic)
	fs := DefaultComputedStyle()
	fs.Position = PositionFixed
	fs.Width = lenPx(100)
	f := DefaultFixedStyle()
	f.Insets.Left, f.Insets.Top = lenPx(10), lenPx(20)
	fs.Fixed = &f
	fixed.Style = &fs
	second := newRenderElement(6, blockDisplay, outsideItem(7, newRenderText(8, "tail")))
	ss := cloneComputedStyle(fs)
	ss.Fixed.Insets.Top = lenPx(60)
	second.Style = &ss
	input := newRenderElement(1, blockDisplay, fixed, second)
	trees, err := BuildLayoutTrees(input, BuildOptions{})
	if err != nil {
		t.Fatal(err)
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
	for _, root := range trees.Fixed {
		walk(root)
	}
	calls := map[BoxID]int{}
	service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		calls[req.Marker.ID]++
		if req.FontSizePx != 16 {
			t.Fatal("fixed font context", req)
		}
		return testMarkerService(req)
	})
	measure := measureFunc(func(req InlineMeasureRequest) (IntrinsicWidths, error) {
		if len(calls) != 0 {
			t.Fatal("metrics before width measurement")
		}
		return IntrinsicWidths{24, 52}, nil
	})
	inline := resultFunc(func(req InlineRequest) (InlineResult, error) {
		if a, ok := req.Atomics.Lookup(nodes[3].BoxID); ok {
			if a.BorderWidth != 66 || a.BorderHeight != 10 || req.FirstLine.Active {
				t.Fatal("atomic realization/constraint", a, req.FirstLine)
			}
			return InlineResult{Extent: InlineExtent{W: 66, H: 14}, Atomics: []AtomicPlacement{{BoxID: a.BoxID, X: 5, Y: 4}}}, nil
		}
		return markerLine(req, 8, 2), nil
	})
	res, err := FixedLayout(trees.Fixed, Rect{1000, 2000, 200, 200}, inline, measure, FixedLayoutOptions{FontSizePx: 16, Markers: service})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Markers) != 2 {
		t.Fatal("lost forest/atomic markers", res.Markers)
	}
	for _, n := range []*LayoutNode{nodes[4], nodes[7]} {
		if calls[n.Marker.ID] != 1 {
			t.Fatal("remeasured marker", calls)
		}
	}
	m := res.Markers[nodes[4].Marker.ID]
	if m.RelativeTo != nodes[4].BoxID || m.Rect != (Rect{-22, 3, 6, 6}) {
		t.Fatal("atomic marker local geometry", m)
	}
	// Fixed origin (10,20), atomic placement (5,4), atomic padding (2,0),
	// item padding (12,0), marker (-22,3) => viewport-local (7,27).
	rc, ac, ic := res.Geometry[nodes[2].BoxID].Content, res.Geometry[nodes[3].BoxID].Content, res.Geometry[nodes[4].BoxID].Content
	if rc.X+ac.X+ic.X+m.Rect.X != 7 || rc.Y+ac.Y+ic.Y+m.Rect.Y != 27 {
		t.Fatal("coordinate parent lost in atomic", res)
	}
	old := maps.Clone(res.Markers)
	boom := errors.New("late paragraph failure")
	bad := resultFunc(func(req InlineRequest) (InlineResult, error) {
		if req.OwnerID == nodes[7].BoxID {
			return InlineResult{}, boom
		}
		return inline(req)
	})
	calls = map[BoxID]int{}
	if got, err := FixedLayout(trees.Fixed, Rect{W: 200, H: 200}, bad, measure, FixedLayoutOptions{FontSizePx: 16, Markers: service}); got != nil || !errors.Is(err, boom) {
		t.Fatal("partial fixed forest", got, err)
	}
	if !reflect.DeepEqual(res.Markers, old) {
		t.Fatal("earlier result changed")
	}
	// The same atomic subtree also runs under normal flow and can be snapshotted
	// for fitting without invoking services.
	flow := buildGroupFixture(t, newRenderElement(20, blockDisplay, atomic))
	calls = map[BoxID]int{}
	flowInline := resultFunc(func(req InlineRequest) (InlineResult, error) {
		for _, c := range req.Group.Children {
			if c.Box == BoxInlineBlock {
				a, _ := req.Atomics.Lookup(c.BoxID)
				return InlineResult{Extent: InlineExtent{W: a.BorderWidth, H: a.BorderHeight}, Atomics: []AtomicPlacement{{BoxID: c.BoxID}}}, nil
			}
		}
		return markerLine(req, 8, 2), nil
	})
	if got, err := FlowLayout(flow, markerUsed(t, flow, 100, 16), flowInline, measure, LayoutContext{}, LayoutOptions{Markers: service}); err != nil || len(got.Markers) != 1 {
		t.Fatal("flow atomic marker", got, err)
	}
	if f, err := NewStructuralFitter(flow, fitTestParagraphs(nil)); f == nil || err != nil {
		t.Fatal("atomic fitting snapshot", err)
	}
}

func TestOutsideMarkerZeroLineAndFallbackCollapse(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		for _, height := range []float32{0, 6} {
			var content []*RenderNode
			if fallback {
				content = []*RenderNode{markerlessItem(2, ListPositionOutside)}
			}
			root := buildGroupFixture(t, outsideItem(1, content...))
			used := markerUsed(t, root, 100, 16)
			pass := newMarkerPass(root)
			if err := pass.measure(used, markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{Height: height}, nil })); err != nil {
				t.Fatal(err)
			}
			inline := resultFunc(func(req InlineRequest) (InlineResult, error) { return markerLine(req, 0, 0), nil })
			summary, err := layoutBlockContainer(root, used, LayoutGeometryTable{}, inline, nil, false, pass)
			if err != nil {
				t.Fatal(err)
			}
			wantThrough := fallback && height == 0
			if summary.Through != wantThrough || summary.BorderHeight != height {
				t.Fatal("zero/fallback collapse", fallback, height, summary)
			}
		}
	}
	// A zero-height active target still requires a real line certificate.
	root := buildGroupFixture(t, outsideItem(1))
	if got, err := FlowLayout(root, markerUsed(t, root, 0, 16), resultFunc(func(req InlineRequest) (InlineResult, error) {
		out := markerLine(req, 0, 0)
		out.AllowsMarginCollapse = true
		return out, nil
	}), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, nil })}); got != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("zero-line collapse certificate accepted", err)
	}
}

func TestOutsideMarkerCoordinateOverflow(t *testing.T) {
	// Every individual metric and used dimension is finite; only the marker's
	// left-coordinate sum overflows. Do not publish even the completed boxes.
	input := outsideItem(1)
	input.Style.Padding.Left = lenPx(math.MaxFloat32 / 2)
	root := buildGroupFixture(t, input)
	if got, err := FlowLayout(root, markerUsed(t, root, math.MaxFloat32/2, 16), resultFunc(func(r InlineRequest) (InlineResult, error) { return markerLine(r, 0, 0), nil }), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
		return MarkerMetrics{Width: math.MaxFloat32, Height: 6, Baseline: 5}, nil
	})}); got != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("local marker overflow", got, err)
	}
	// Marker bounds must also remain finite after translating through parents,
	// even though each local rectangle and content origin is finite.
	leaf := outsideItem(3)
	block := newRenderElement(2, blockDisplay, leaf)
	s := DefaultComputedStyle()
	s.Margin.Left = lenPx(-math.MaxFloat32)
	block.Style = &s
	root = buildGroupFixture(t, newRenderElement(1, blockDisplay, block))
	if got, err := FlowLayout(root, markerUsed(t, root, 0, 16), resultFunc(func(r InlineRequest) (InlineResult, error) { return markerLine(r, 0, 0), nil }), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) {
		return MarkerMetrics{Width: math.MaxFloat32 / 2}, nil
	})}); got != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("translated marker overflow", got, err)
	}
}

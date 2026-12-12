package layout

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
)

type markerMeasureFunc func(MarkerMeasureRequest) (MarkerMetrics, error)

func (f markerMeasureFunc) MeasureMarker(r MarkerMeasureRequest) (MarkerMetrics, error) { return f(r) }

func outsideItem(id NodeID, children ...*RenderNode) *RenderNode {
	n := markerlessItem(id, ListPositionOutside, children...)
	n.Style.List.Type = ListMarkerDisc
	return n
}

func markerLine(r InlineRequest, ascent, descent float32) InlineResult {
	a, d := ascent, descent
	if r.FirstLine.Active {
		a, d = max(a, r.FirstLine.Above), max(d, r.FirstLine.Below)
	}
	out := InlineResult{Extent: InlineExtent{H: a + d}, AllowsMarginCollapse: a+d == 0 && !r.FirstLine.Active}
	if r.FirstLine.Active {
		out.FirstLine = FirstLineAnchor{true, 0, a, a + d}
	}
	return out
}

func testMarkerService(r MarkerMeasureRequest) (MarkerMetrics, error) {
	return MarkerMetrics{6, 6, 5, 4}, nil
}

func markerUsed(t *testing.T, root *LayoutNode, width, font float32) UsedValuesTable {
	t.Helper()
	u, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: width}, FontSizePx: font})
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestOutsideMarkerContractFixtures(t *testing.T) {
	var fixtures struct {
		Outside []struct {
			ID          string
			Metrics     [4]float32
			LeftEdge    float32 `json:"left_edge"`
			Path        []string
			NaturalLine []float32 `json:"natural_line"`
			Expected    struct {
				FirstLine     []float32 `json:"first_line"`
				Rect          [4]float32
				AbsoluteRect  [4]float32 `json:"absolute_rect"`
				ContentHeight *float32   `json:"content_height"`
			}
		}
	}
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &fixtures); err != nil {
		t.Fatal(err)
	}
	for _, f := range fixtures.Outside {
		t.Run(f.ID, func(t *testing.T) {
			var content []*RenderNode
			if f.NaturalLine != nil || f.Path[0] == "bfc" {
				content = []*RenderNode{newRenderText(3, "word")}
			}
			if f.Path[0] != "paragraph" {
				display := blockDisplay
				if f.Path[0] == "bfc" {
					display = flowRootDisplay
				}
				child := newRenderElement(4, display, content...)
				s := DefaultComputedStyle()
				child.Style = &s
				if f.ID == "outside-paragraph-first-edges" {
					s.Margin.Left, s.Padding.Top = lenPx(12), lenPx(7)
				}
				if f.ID == "outside-collapsed-negative-offset" {
					s.Margin.Top, s.Padding.Top = lenPx(-8), lenPx(1)
				}
				content = []*RenderNode{child}
			}
			if f.ID == "outside-first-empty-block" {
				content = append(content, newRenderElement(5, blockDisplay, newRenderText(6, "later")))
			}
			item := outsideItem(2, content...)
			item.Style.Border.Left, item.Style.Padding.Left = lenPx(f.LeftEdge/2), lenPx(f.LeftEdge/2)
			input := newRenderElement(1, blockDisplay, item)
			s := DefaultComputedStyle()
			s.Padding.Left, s.Padding.Top = lenPx(40-f.LeftEdge), lenPx(20)
			if f.ID == "outside-collapsed-negative-offset" {
				item.Style.Border.Top, s.Padding.Top = lenPx(1), lenPx(19)
			}
			input.Style = &s
			root := buildGroupFixture(t, input)
			li := root.Children[0]
			before := copyTestTree(root)
			used := markerUsed(t, root, 200, 16)
			usedBefore := maps.Clone(used)
			calls, active := 0, 0
			service := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
				calls++
				if req.Marker != *li.Marker || req.FontSizePx != 16 {
					t.Fatal("wrong source context", req)
				}
				return MarkerMetrics{f.Metrics[0], f.Metrics[1], f.Metrics[2], f.Metrics[3]}, nil
			})
			inline := resultFunc(func(req InlineRequest) (InlineResult, error) {
				var a, d float32
				if len(req.Group.Children) > 0 {
					a, d = 8, 2
				}
				if f.Path[0] == "bfc" {
					a, d = 3, 1
				}
				out := markerLine(req, a, d)
				if req.FirstLine.Active {
					active++
					if f.Expected.FirstLine == nil || out.FirstLine != (FirstLineAnchor{true, f.Expected.FirstLine[0], f.Expected.FirstLine[1], f.Expected.FirstLine[2]}) {
						t.Fatal("wrong first line", out)
					}
				}
				return out, nil
			})
			result, err := FlowLayout(root, used, inline, nil, LayoutContext{}, LayoutOptions{Markers: service})
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 || active != len(f.Expected.FirstLine)/3 || len(result.Markers) != 1 {
				t.Fatal("wrong call/marker count", calls, active, result.Markers)
			}
			got := result.Markers[li.Marker.ID]
			want := f.Expected.Rect
			if got.Item != li.BoxID || got.RelativeTo != li.BoxID || got.Rect != (Rect{want[0], want[1], want[2], want[3]}) {
				t.Fatal("marker geometry", got, want)
			}
			// This fixture has two coordinate parents; independently compose them.
			rc, ic := result.Geometry[root.BoxID].Content, result.Geometry[li.BoxID].Content
			abs := got.Rect
			abs.X += rc.X + ic.X
			abs.Y += rc.Y + ic.Y
			w := f.Expected.AbsoluteRect
			if abs != (Rect{w[0], w[1], w[2], w[3]}) {
				t.Fatal("absolute marker", abs, w)
			}
			if f.Expected.ContentHeight != nil && ic.H != *f.Expected.ContentHeight {
				t.Fatal("fallback/minimum height", ic.H, *f.Expected.ContentHeight)
			}
			if _, ok := result.Geometry[li.Marker.ID]; ok {
				t.Fatal("marker leaked into box geometry")
			}
			if _, ok := used[li.Marker.ID]; ok {
				t.Fatal("marker leaked into used values")
			}
			if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(used, usedBefore) {
				t.Fatal("mutated inputs")
			}
		})
	}
}

func TestOutsideMarkerBuildIdentityAndFittingBoundary(t *testing.T) {
	child := outsideItem(2, newRenderText(3, "word"))
	child.Style.List.Type = ListMarkerCircle
	rootInput := outsideItem(0, child, markerlessItem(4, ListPositionInside), newRenderElement(5, noneDisplay, outsideItem(6)))
	rootInput.Style.List.Type = ListMarkerSquare
	trees, provenance, err := BuildLayoutTreesWithProvenance(rootInput, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := trees.Flow
	if root.Marker.Source != 0 || root.Marker.Type != ListMarkerSquare || root.Children[0].Marker.Type != ListMarkerCircle || root.Children[1].Marker != nil {
		t.Fatal("wrong generated occurrences")
	}
	if err := validateMarkerTrees(root); err != nil {
		t.Fatal(err)
	}
	for _, b := range provenance.Boundaries() {
		if b.Box == root.Marker.ID || b.Box == root.Children[0].Marker.ID {
			t.Fatal("synthetic structural cut")
		}
	}
	for _, source := range provenance.Sources() {
		if slices.Contains(source.Occurrences, root.Marker.ID) || slices.Contains(source.Occurrences, root.Children[0].Marker.ID) {
			t.Fatal("synthetic source occurrence")
		}
	}
	for group := range InlineGroups(root) {
		if len(group.Atomics) != 0 {
			t.Fatal("marker became atomic")
		}
	}
	before := copyTestTree(root)
	again := buildGroupFixture(t, rootInput)
	if root.Marker == again.Marker || !reflect.DeepEqual(root, again) {
		t.Fatal("non-owned/nondeterministic marker")
	}
	rootInput.Style.List.Type = ListMarkerNone
	if !reflect.DeepEqual(root, before) {
		t.Fatal("source edit escaped build")
	}
	if fit, err := NewStructuralFitter(root, fitTestParagraphs(nil)); fit == nil || err != nil {
		t.Fatal("visible fitter snapshot", err)
	}
	if c, err := NewParagraphContinuation(root.Children[0]); !c.Valid() || err != nil {
		t.Fatal("outside paragraph projection", err)
	}
}

func TestOutsideMarkerNestedIsolationAndCollapse(t *testing.T) {
	child := outsideItem(2, newRenderText(3, "word"))
	child.Style.Margin.Left = lenPx(20)
	parent := outsideItem(1, child)
	parent.Style.Padding.Left, parent.Style.Padding.Top = lenPx(40), lenPx(20)
	root := buildGroupFixture(t, parent)
	active := 0
	result, err := FlowLayout(root, markerUsed(t, root, 200, 16), resultFunc(func(r InlineRequest) (InlineResult, error) {
		if r.FirstLine.Active {
			active++
		}
		if r.OwnerID != root.Children[0].BoxID {
			t.Fatal("barrier produced extra paragraph")
		}
		return markerLine(r, 8, 2), nil
	}), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(testMarkerService)})
	if err != nil {
		t.Fatal(err)
	}
	if active != 1 || result.Geometry[root.BoxID].Content.H != 10 {
		t.Fatal("shared target/fallback", active)
	}
	if got := result.Markers[root.Marker.ID].Rect; got != (Rect{-50, 0, 6, 6}) {
		t.Fatal("parent fallback", got)
	}
	if got := result.Markers[root.Children[0].Marker.ID].Rect; got != (Rect{-10, 3, 6, 6}) {
		t.Fatal("child anchor", got)
	}

	// An ordinary ancestor's collapsed top margin must still escape. The item
	// marker is translated from the final child content origin, not raw margins.
	leaf := newRenderElement(13, blockDisplay, newRenderText(14, "word"))
	ls := DefaultComputedStyle()
	ls.Margin.Top = lenPx(9)
	leaf.Style = &ls
	item := outsideItem(12, leaf)
	item.Style.Margin.Top = lenPx(5)
	outer := newRenderElement(11, blockDisplay, item)
	r := buildGroupFixture(t, outer)
	res, err := FlowLayout(r, markerUsed(t, r, 100, 16), resultFunc(func(req InlineRequest) (InlineResult, error) { return markerLine(req, 8, 2), nil }), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(testMarkerService)})
	if err != nil {
		t.Fatal(err)
	}
	li, block := r.Children[0], r.Children[0].Children[0]
	if res.Geometry[li.BoxID].Frame.Y != 9 || res.Geometry[block.BoxID].Content.Y != 0 || res.Markers[li.Marker.ID].Rect.Y != 3 {
		t.Fatal("marker disabled collapse or used uncollapsed offset", res)
	}
}

func TestOutsideMarkerValidationBeforeCallbacks(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*LayoutNode)
	}{
		{"missing", func(n *LayoutNode) { n.Marker = nil }},
		{"zero", func(n *LayoutNode) { n.Marker.ID = 0 }},
		{"item-id", func(n *LayoutNode) { n.Marker.ID = n.BoxID }},
		{"child-id", func(n *LayoutNode) { n.Marker.ID = n.Children[0].BoxID }},
		{"owner", func(n *LayoutNode) { n.Marker.Item++ }},
		{"source", func(n *LayoutNode) { n.Marker.Source++ }},
		{"type", func(n *LayoutNode) { n.Marker.Type = ListMarkerSquare }},
		{"position", func(n *LayoutNode) { n.Marker.Position = ListPositionInside }},
		{"none-with-marker", func(n *LayoutNode) { n.Style.List.Type = ListMarkerNone }},
		{"nonitem-with-marker", func(n *LayoutNode) { n.Style.List = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := buildGroupFixture(t, outsideItem(1, newRenderText(2, "word")))
			u := markerUsed(t, root, 100, 16)
			tc.edit(root)
			calls := 0
			inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
			service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return MarkerMetrics{}, nil })
			if got, err := ResolveUsedValues(root, ResolveContext{}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("used", got, err)
			}
			if got, err := FlowLayout(root, u, inline, measure, LayoutContext{}, LayoutOptions{Markers: service}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("flow", got, err)
			}
			if got, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}}, measure, nil); got != (IntrinsicWidths{}) || !errors.Is(err, ErrInvalidList) {
				t.Fatal("intrinsics", got, err)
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
			if got, err := FixedLayout([]*LayoutNode{fixed}, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{Markers: service}); got != nil || !errors.Is(err, ErrInvalidList) {
				t.Fatal("fixed", got, err)
			}
			if calls != 0 {
				t.Fatal("invalid descriptor reached callbacks", calls)
			}
		})
	}
}

func TestOutsideMarkerServiceFailures(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, metrics := range []MarkerMetrics{{-1, 6, 5, 4}, {6, -1, 0, 4}, {6, 6, -1, 4}, {6, 6, 7, 4}, {6, 6, 5, -1}, {nan, 6, 5, 4}, {6, inf, 5, 4}, {6, 6, nan, 4}, {6, 6, 5, inf}, {math.MaxFloat32, 6, 5, math.MaxFloat32}} {
		root := buildGroupFixture(t, outsideItem(1))
		calls := 0
		got, err := FlowLayout(root, markerUsed(t, root, 100, 16), resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil }), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return metrics, nil })})
		if got != nil || !errors.Is(err, ErrMarkerProtocol) || calls != 0 {
			t.Fatal("bad metrics", metrics, err, calls)
		}
	}
	root := buildGroupFixture(t, outsideItem(1))
	for _, font := range []float32{0, 16} {
		want := ErrMarkerServiceRequired
		if font == 0 {
			want = ErrInvalidList
		}
		if got, err := FlowLayout(root, markerUsed(t, root, 100, font), nil, nil, LayoutContext{}, LayoutOptions{}); got != nil || !errors.Is(err, want) {
			t.Fatal("missing dependency", err)
		}
	}
	// An invalid explicit source font must not silently use a valid fallback.
	for _, font := range []float32{-1, nan, inf} {
		r := buildGroupFixture(t, outsideItem(1))
		used := markerUsed(t, r, 100, 16)
		r.Style.FontSizePx = font
		if got, err := FlowLayout(r, used, nil, nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(testMarkerService)}); got != nil || !errors.Is(err, ErrInvalidList) {
			t.Fatal("invalid source font used fallback", got, err)
		}
	}
	for _, tc := range []struct {
		name string
		edit func(*InlineResult)
	}{
		{"absent", func(r *InlineResult) { r.FirstLine = FirstLineAnchor{} }},
		{"negative", func(r *InlineResult) { r.FirstLine.Top = -1 }},
		{"nonfinite", func(r *InlineResult) { r.FirstLine.Baseline = nan }},
		{"ascent", func(r *InlineResult) { r.FirstLine.Baseline = 4 }},
		{"descent", func(r *InlineResult) { r.FirstLine.Bottom = 5 }},
		{"beyond-extent", func(r *InlineResult) { r.Extent.H = 5 }},
		{"collapse", func(r *InlineResult) { r.AllowsMarginCollapse = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FlowLayout(root, markerUsed(t, root, 100, 16), resultFunc(func(req InlineRequest) (InlineResult, error) {
				out := markerLine(req, 0, 0)
				tc.edit(&out)
				return out, nil
			}), nil, LayoutContext{}, LayoutOptions{Markers: markerMeasureFunc(testMarkerService)})
			if got != nil || !errors.Is(err, ErrMarkerProtocol) {
				t.Fatal("bad anchor", got, err)
			}
		})
	}
	plain := buildGroupFixture(t, newRenderElement(1, blockDisplay))
	if got, err := FlowLayout(plain, markerUsed(t, plain, 100, 16), resultFunc(func(InlineRequest) (InlineResult, error) {
		return InlineResult{FirstLine: FirstLineAnchor{Present: true}}, nil
	}), nil, LayoutContext{}, LayoutOptions{}); got != nil || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal("unsolicited anchor", got, err)
	}
}

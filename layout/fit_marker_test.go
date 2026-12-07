package layout

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestFitOutsideMarkerRetryResume(t *testing.T) {
	var fixture struct {
		Words             []float32
		ParentPaddingLeft float32 `json:"parent_padding_left"`
		Steps             []struct {
			Width, Height float32
			Expected      struct {
				AbsoluteMarkerRect [4]float32 `json:"absolute_marker_rect"`
			}
		}
	}
	listFixture(t, "fit_traces", "outside-retry-resume", &fixture)
	item := outsideItem(2, newRenderText(3, "external words"))
	input := newRenderElement(1, blockDisplay, item)
	s := DefaultComputedStyle()
	s.Padding.Left = lenPx(fixture.ParentPaddingLeft)
	input.Style = &s
	root := buildGroupFixture(t, input)
	li := root.Children[0]
	before := copyTestTree(root)
	p := newListFitParagraphs(t, root, map[NodeID][]float32{3: fixture.Words})
	calls := 0
	options := listFitOptions(p)
	options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return testMarkerService(req) })
	f, err := NewStructuralFitterWithOptions(root, p, options)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := f.Boundary(li.Children[0].BoxID, BoundaryBefore)
	if err != nil {
		t.Fatal(err)
	}
	cut := collectFits(t, f, FitRequest{Width: 80, Height: 10, Stop: stop})[0]
	if cut.Progress() || len(cut.Markers()) != 0 || calls != 0 {
		t.Fatal("cut before marker consumed material")
	}
	first := fixture.Steps[0]
	got := collectFits(t, f, FitRequest{Width: first.Width, Height: first.Height, Continuation: cut.Continuation(), IncludeEmpty: true})
	if len(got) != 1 || got[0].Progress() || len(got[0].Markers()) != 0 {
		t.Fatal("rejected prefix", got)
	}
	next := fixture.Steps[1]
	got = collectFits(t, f, FitRequest{Width: next.Width, Height: next.Height, Continuation: got[0].Continuation()})
	if len(got) != 1 || got[0].Complete() || len(got[0].Markers()) != 1 {
		t.Fatal("first prefix", got)
	}
	accepted := got[0]
	rect := next.Expected.AbsoluteMarkerRect
	if markerAbsolute(accepted.Markers()[li.Marker.ID], accepted.Geometry()) != (Rect{rect[0], rect[1], rect[2], rect[3]}) || !p.requests[len(p.requests)-1].FirstLine.Active {
		t.Fatal("first anchor", accepted.Markers())
	}
	frozen := accepted.Markers()
	mutated := accepted.Markers()
	delete(mutated, li.Marker.ID)
	calls = 0
	p.requests = nil
	last := fixture.Steps[2]
	suffix := collectFits(t, f, FitRequest{Width: last.Width, Height: last.Height, Continuation: accepted.Continuation()})
	if len(suffix) != 1 || !suffix[0].Complete() || len(suffix[0].Markers()) != 0 || calls != 0 || p.requests[0].FirstLine.Active {
		t.Fatal("repeated outside marker", calls, suffix)
	}
	if !reflect.DeepEqual(frozen, accepted.Markers()) || !reflect.DeepEqual(root, before) {
		t.Fatal("changed retained facts")
	}
	// The child program retains consumption even after removing its parent indent.
	child, err := accepted.Continuation().BlockChild(li.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := NewStructuralFitterFrom(child, p, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	a := collectFits(t, cf, FitRequest{Width: 40, Height: 10, Continuation: child})[0]
	if !a.Complete() || len(a.Markers()) != 0 {
		t.Fatal("block scope repeated marker")
	}
}

func TestFitInsideMarkerOnlyPrefix(t *testing.T) {
	for _, id := range []string{"inside-marker-only-prefix", "inside-marker-only-fitting-prefix"} {
		t.Run(id, func(t *testing.T) {
			var fixture struct {
				Width, Height float32
				Words         []float32
				Expected      struct {
					To                [2]uint64
					FiniteReceiverFit bool       `json:"finite_receiver_fit"`
					SuffixIntrinsic   [2]float32 `json:"suffix_intrinsic"`
				}
			}
			listFixture(t, "fit_traces", id, &fixture)
			root := buildGroupFixture(t, insideItem(1, newRenderText(2, "words")))
			p := newListFitParagraphs(t, root, map[NodeID][]float32{2: fixture.Words})
			calls := 0
			options := listFitOptions(p)
			options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return testMarkerService(req) })
			f, err := NewStructuralFitterWithOptions(root, p, options)
			if err != nil {
				t.Fatal(err)
			}
			a := collectFits(t, f, FitRequest{Width: fixture.Width, Height: fixture.Height, IncludeEmpty: true})
			if a[0].Progress() != fixture.Expected.FiniteReceiverFit {
				t.Fatal("incorrect physical fit", a)
			}
			if !fixture.Expected.FiniteReceiverFit {
				if len(a) != 1 || len(a[0].Markers()) != 0 {
					t.Fatal("overflow consumed marker")
				}
				a = collectFits(t, f, FitRequest{Width: 10, Height: 6, Continuation: a[0].Continuation()})
			}
			prefix := a[0]
			pos := prefix.End().Info().Paragraph
			if pos != (ParagraphPosition{fixture.Expected.To[0], fixture.Expected.To[1]}) || len(prefix.Markers()) != 1 || prefix.Extent() != (InlineExtent{10, 6}) {
				t.Fatal("marker-only progress", pos, prefix.Markers())
			}
			if _, ok := prefix.Geometry()[root.Marker.ID]; ok {
				t.Fatal("marker has principal geometry")
			}
			if _, ok := prefix.UsedValues()[root.Marker.ID]; ok {
				t.Fatal("marker has used values")
			}
			calls = 0
			widths, err := f.MeasureIntrinsic(context.Background(), IntrinsicRequest{Width: 50, Continuation: prefix.Continuation()}, p)
			if err != nil || widths != (IntrinsicWidths{fixture.Expected.SuffixIntrinsic[0], fixture.Expected.SuffixIntrinsic[1]}) || calls != 0 {
				t.Fatal("suffix marker advance", widths, err, calls)
			}
			suffix := collectFits(t, f, FitRequest{Width: 50, Height: 20, Continuation: prefix.Continuation()})[0]
			if !suffix.Complete() || len(suffix.Markers()) != 0 || calls != 0 {
				t.Fatal("inside marker repeated", suffix.Markers(), calls)
			}
			last := p.requests[len(p.requests)-1]
			if len(last.Markers) != 0 || !slices.Equal(last.ConsumedMarkers, []BoxID{root.Marker.ID}) {
				t.Fatal("core consumption", last)
			}
			child, err := prefix.Continuation().ParagraphChild(root.Children[0].BoxID)
			if err != nil {
				t.Fatal(err)
			}
			cf, err := NewStructuralFitterFrom(child, p, StructuralFitOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if a := collectFits(t, cf, FitRequest{Width: 50, Height: 20, Continuation: child})[0]; !a.Complete() || len(a.Markers()) != 0 {
				t.Fatal("paragraph repeated marker")
			}
		})
	}
}

func TestFitMarkerParagraphScopes(t *testing.T) {
	for _, inside := range []bool{false, true} {
		for _, anonymous := range []bool{false, true} {
			item := outsideItem(1, newRenderText(2, "word"))
			if inside {
				item.Style.List.Position = ListPositionInside
			}
			item.Style.FontSizePx = 23
			if anonymous {
				item.ChildrenNodes = append(item.ChildrenNodes, newRenderElement(3, blockDisplay))
			}
			root := buildGroupFixture(t, item)
			owner := root
			if anonymous {
				owner = root.Children[0]
				owner.Style.FontSizePx = 99
			}
			p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24}})
			options := listFitOptions(p)
			calls := 0
			options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
				calls++
				if req.FontSizePx != 23 || req.Marker.Item != root.BoxID {
					t.Fatal("lost source typography", req)
				}
				return testMarkerService(req)
			})
			f, err := NewStructuralFitterWithOptions(root, p, options)
			if err != nil {
				t.Fatal(err)
			}
			stop, err := f.Boundary(root.BoxID, BoundaryBefore)
			if err != nil {
				t.Fatal(err)
			}
			parent := collectFits(t, f, FitRequest{Width: 80, Stop: stop})[0].Continuation()
			if anonymous {
				parent, err = parent.BlockChild(owner.BoxID)
				if err != nil {
					t.Fatal(err)
				}
			}
			projected, err := parent.ParagraphChild(owner.Children[0].BoxID)
			if err != nil {
				t.Fatal(err)
			}
			direct, err := NewParagraphContinuation(owner)
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range []FitContinuation{projected, direct} {
				cf, err := NewStructuralFitterFrom(c, p, StructuralFitOptions{Markers: options.Markers})
				if err != nil {
					t.Fatal(err)
				}
				a := collectFits(t, cf, FitRequest{Width: 50, Height: 10, Continuation: c})[0]
				if len(a.Geometry()) != 0 || len(a.Containers()) != 0 || p.requests[len(p.requests)-1].FirstLine.Active {
					t.Fatal("paragraph retained outside decoration")
				}
				if inside {
					if a.Markers()[root.Marker.ID] != (MarkerGeometry{root.BoxID, 0, Rect{0, 3, 6, 6}}) {
						t.Fatal("inside scope marker", a.Markers())
					}
				} else if len(a.Markers()) != 0 {
					t.Fatal("outside paragraph marker")
				}
			}
			// Projecting does not consume the parent. Complete retains its outside overhang.
			a := collectFits(t, f, FitRequest{Width: 80, Complete: true})[0]
			if len(a.Markers()) != 1 {
				t.Fatal("projection consumed parent marker")
			}
			want := 1
			if inside {
				want = 3
			}
			if calls != want {
				t.Fatal("scope metric requests", calls, want)
			}
		}
	}
}

func TestFitMarkerReceiverFixtures(t *testing.T) {
	var cases []struct {
		ID            string
		Rect          [4]float32
		Receiver      [2]float32
		Complete      bool
		DeferVertical bool  `json:"defer_vertical"`
		ExpectedFit   *bool `json:"expected_fit"`
	}
	data, err := os.ReadFile("testdata/lists/box-list-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	_ = json.Unmarshal(data, &sections)
	if err = json.Unmarshal(sections["receiver_bounds"], &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			item := outsideItem(1, newRenderText(2, "word"))
			item.Style.Margin.Left = lenPx(tc.Rect[0] + 10)
			// 6px metrics align at y=3; 20px metrics align at y=0.
			naturalY := float32(3)
			metrics := MarkerMetrics{6, 6, 5, 4}
			if tc.Rect[3] == 20 {
				metrics = MarkerMetrics{6, 20, 15, 4}
				naturalY = 0
			}
			item.Style.Margin.Top = lenPx(tc.Rect[1] - naturalY)
			root := buildGroupFixture(t, item)
			p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24}})
			options := listFitOptions(p)
			options.Markers = markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return metrics, nil })
			f, err := NewStructuralFitterWithOptions(root, p, options)
			if err != nil {
				t.Fatal(err)
			}
			got := collectFits(t, f, FitRequest{Width: tc.Receiver[0], Height: tc.Receiver[1], Complete: tc.Complete, DeferVerticalBounds: tc.DeferVertical})
			want := tc.Complete || tc.ExpectedFit != nil && *tc.ExpectedFit
			if (len(got) > 0) != want {
				t.Fatal("receiver fit", got, want)
			}
			if want {
				rect := markerAbsolute(got[0].Markers()[root.Marker.ID], got[0].Geometry())
				if rect != (Rect{tc.Rect[0], tc.Rect[1], tc.Rect[2], tc.Rect[3]}) {
					t.Fatal("retained rectangle", rect)
				}
			}
		})
	}
}

func TestFitMarkerAtomicRetention(t *testing.T) {
	var fixture struct {
		AcceptedRelativeRect [4]float32 `json:"accepted_relative_rect"`
		ResumedOuterWidth    float32    `json:"resumed_outer_width"`
	}
	listFixture(t, "fit_traces", "locked-atomic-interior", &fixture)
	item := insideItem(3, newRenderText(4, "word"))
	item.Style.FontSizePx = 21
	atomic := newRenderElement(2, inlineBlockDisplay, item)
	s := DefaultComputedStyle()
	s.Padding.Left = lenPx(fixture.AcceptedRelativeRect[0])
	atomic.Style = &s
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, atomic, newRenderText(5, "after")))
	p := newListFitParagraphs(t, root, map[NodeID][]float32{4: {24}, 5: {24}})
	options := listFitOptions(p)
	calls := 0
	options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		calls++
		if req.FontSizePx != 21 {
			t.Fatal("atomic font", req)
		}
		return testMarkerService(req)
	})
	f, err := NewStructuralFitterWithOptions(root, p, options)
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, f, FitRequest{Width: 40, Height: 10})[0]
	if prefix.Complete() || len(prefix.Atomics()) != 1 || len(prefix.Markers()) != 1 || calls != 1 {
		t.Fatal("atomic prefix", prefix.Markers(), calls)
	}
	saved := prefix.Atomics()[0]
	var markerID BoxID
	for id := range saved.Markers() {
		markerID = id
	}
	rect := markerAbsolute(saved.Markers()[markerID], saved.Geometry())
	want := fixture.AcceptedRelativeRect
	if rect != (Rect{want[0], want[1], want[2], want[3]}) {
		t.Fatal("atomic local rectangle", rect)
	}
	before := saved.Markers()
	mutated := saved.Markers()
	delete(mutated, markerID)
	calls = 0
	p.requests = nil
	suffix := collectFits(t, f, FitRequest{Width: fixture.ResumedOuterWidth, Height: 10, Continuation: prefix.Continuation()})[0]
	if !suffix.Complete() || len(suffix.Markers()) != 0 || calls != 0 || len(p.requests) != 1 || len(p.requests[0].Atomics) != 1 || !p.requests[0].Atomics[0].Consumed {
		t.Fatal("atomic re-realized", calls, p.requests)
	}
	if !reflect.DeepEqual(before, saved.Markers()) || !reflect.DeepEqual(prefix.Markers(), before) {
		t.Fatal("atomic markers changed")
	}
}

func TestFitMarkersConservedAtEveryCut(t *testing.T) {
	for _, inside := range []bool{false, true} {
		t.Run(map[bool]string{true: "inside", false: "outside"}[inside], func(t *testing.T) {
			mk := outsideItem
			if inside {
				mk = insideItem
			}
			rootInput := newRenderElement(1, blockDisplay,
				mk(2, newRenderText(3, "several words")), mk(4),
				mk(5, newRenderElement(6, blockDisplay, newRenderText(7, "paragraph first"))),
				mk(8, mk(9, newRenderText(10, "nested"))),
				mk(11, newRenderElement(12, flowRootDisplay, newRenderText(13, "barrier"))))
			s := DefaultComputedStyle()
			s.Padding.Left = lenPx(20)
			rootInput.Style = &s
			root := buildGroupFixture(t, rootInput)
			before := copyTestTree(root)
			p := newListFitParagraphs(t, root, map[NodeID][]float32{3: {24, 24, 24}, 7: {24, 24}, 10: {24}, 13: {24}})
			f, err := NewStructuralFitterWithOptions(root, p, listFitOptions(p))
			if err != nil {
				t.Fatal(err)
			}
			all := collectFits(t, f, FitRequest{Width: 70, Height: 200, IncludeEmpty: true})
			if len(all) < 7 || !all[0].Complete() || len(all[0].Markers()) != 6 {
				t.Fatal("missing structural alternatives", len(all), all[0].Markers())
			}
			for _, prefix := range all {
				retained := prefix.Markers()
				suffix := collectFits(t, f, FitRequest{Width: 90, Height: 200, Continuation: prefix.Continuation()})[0]
				if !suffix.Complete() {
					t.Fatal("suffix incomplete")
				}
				for id := range suffix.Markers() {
					if _, exists := retained[id]; exists {
						t.Fatal("repeated marker", id)
					}
					retained[id] = suffix.Markers()[id]
				}
				if len(retained) != 6 {
					t.Fatal("lost marker", retained)
				}
			}
			if !reflect.DeepEqual(before, root) {
				t.Fatal("mutated source")
			}
			// No generated marker can be used as an independently selectable source cut.
			for id := range all[0].Markers() {
				if _, err := f.Boundary(id, BoundaryBefore); err == nil {
					t.Fatal("generated source cut")
				}
			}
		})
	}
}

func TestFitZeroMarkerProgressAndFallback(t *testing.T) {
	var fixture struct {
		Width, Height float32
		Metrics       [4]float32
	}
	listFixture(t, "fit_traces", "zero-sized-empty-item", &fixture)
	for _, inside := range []bool{false, true} {
		for _, fallback := range []bool{false, true} {
			var content []*RenderNode
			if fallback {
				content = append(content, newRenderElement(2, flowRootDisplay))
			}
			input := outsideItem(1, content...)
			if inside {
				input.Style.List.Position = ListPositionInside
			}
			root := buildGroupFixture(t, input)
			p := newListFitParagraphs(t, root, nil)
			options := listFitOptions(p)
			options.Markers = markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, nil })
			f, err := NewStructuralFitterWithOptions(root, p, options)
			if err != nil {
				t.Fatal(err)
			}
			all := collectFits(t, f, FitRequest{Width: fixture.Width, Height: fixture.Height, IncludeEmpty: true})
			a := all[0]
			if !a.Complete() || !a.Progress() || len(a.Markers()) != 1 || a.Markers()[root.Marker.ID].Rect != (Rect{}) {
				t.Fatal("zero-size logical progress", a.Markers())
			}
			if !fallback && a.Paragraphs()[0].allowsMarginCollapse {
				t.Fatal("marker line collapsed")
			}
			suffix := collectFits(t, f, FitRequest{Width: 0, Height: 0, Continuation: a.Continuation()})[0]
			if suffix.Progress() || len(suffix.Markers()) != 0 {
				t.Fatal("zero marker repeated")
			}
		}
	}
}

func TestFitMarkerProtocolAndAborts(t *testing.T) {
	boom := errors.New("marker failed")
	for _, tc := range []struct {
		name   string
		inside bool
		edit   func(*ParagraphAlternative)
		cause  error
	}{
		{"missing", true, func(a *ParagraphAlternative) { a.Markers = nil }, ErrMarkerProtocol},
		{"duplicate", true, func(a *ParagraphAlternative) { a.Markers = append(a.Markers, a.Markers[0]) }, ErrMarkerProtocol},
		{"foreign", true, func(a *ParagraphAlternative) { a.Markers[0].Marker = 9999 }, ErrMarkerProtocol},
		{"outside-absent", false, func(a *ParagraphAlternative) { a.FirstLine = FirstLineAnchor{} }, ErrMarkerProtocol},
		{"outside-small", false, func(a *ParagraphAlternative) { a.FirstLine.Baseline = 1 }, ErrMarkerProtocol},
		{"unexpected-anchor", true, func(a *ParagraphAlternative) { a.FirstLine = FirstLineAnchor{true, 0, 8, 10} }, ErrMarkerProtocol},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := outsideItem(1, newRenderText(2, "word"))
			if tc.inside {
				input.Style.List.Position = ListPositionInside
			}
			root := buildGroupFixture(t, input)
			p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24}})
			bad := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				return p.EnumerateParagraph(ctx, req, func(a ParagraphAlternative) bool { tc.edit(&a); return yield(a) })
			})
			f, err := NewStructuralFitterWithOptions(root, bad, listFitOptions(p))
			if err != nil {
				t.Fatal(err)
			}
			published := 0
			status, err := f.Enumerate(context.Background(), FitRequest{Width: 80, Complete: true}, func(FitAlternative) bool { published++; return true })
			if status != FitFailed || !errors.Is(err, ErrFitProtocol) || !errors.Is(err, tc.cause) || published != 0 {
				t.Fatal("invalid placement published", status, err, published)
			}
		})
	}
	root := buildGroupFixture(t, insideItem(1, newRenderText(2, "words")))
	p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24, 24}})
	f, err := NewStructuralFitterWithOptions(root, p, listFitOptions(p))
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, f, FitRequest{Width: 10, Height: 6})[0]
	frozen := prefix.Markers()
	// Already consumed markers must be rejected even if a checkpoint places them again.
	bad := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		return p.EnumerateParagraph(ctx, req, func(a ParagraphAlternative) bool {
			a.Markers = []MarkerPlacement{{Marker: root.Marker.ID}}
			return yield(a)
		})
	})
	bound, err := NewStructuralFitterFrom(prefix.Continuation(), bad, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	status, err := bound.Enumerate(context.Background(), FitRequest{Width: 50, Height: 20, Continuation: prefix.Continuation()}, func(FitAlternative) bool { t.Fatal("repeated marker published"); return true })
	if status != FitFailed || !errors.Is(err, ErrMarkerProtocol) {
		t.Fatal(status, err)
	}
	for _, kind := range []string{"metric-error", "protocol-late", "cancel", "limit", "stop"} {
		t.Run(kind, func(t *testing.T) {
			options := listFitOptions(p)
			service := ParagraphFitter(p)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			request := FitRequest{Width: 50, Height: 30}
			switch kind {
			case "metric-error":
				options.Markers = markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { return MarkerMetrics{}, boom })
			case "protocol-late":
				service = fitTestService(func(ctx context.Context, r ParagraphFitRequest, y func(ParagraphAlternative) bool) (FitEnumeration, error) {
					return p.EnumerateParagraph(ctx, r, func(a ParagraphAlternative) bool {
						if a.Complete {
							a.Markers = nil
						}
						return y(a)
					})
				})
			case "cancel":
				cancel()
			case "limit":
				request.MaxSteps = 2
			}
			trial, err := NewStructuralFitterWithOptions(root, service, options)
			if err != nil {
				t.Fatal(err)
			}
			status, err := trial.Enumerate(ctx, request, func(FitAlternative) bool { return kind != "stop" })
			if kind == "stop" {
				if status != FitStopped || err != nil {
					t.Fatal(status, err)
				}
			} else if status != FitFailed || err == nil {
				t.Fatal(status, err)
			}
			// An aborted trial never consumes anything in an independent retry.
			if a := collectFits(t, f, FitRequest{Width: 50, Height: 30})[0]; len(a.Markers()) != 1 || !a.Complete() {
				t.Fatal("trial consumed marker")
			}
			if !reflect.DeepEqual(frozen, prefix.Markers()) {
				t.Fatal("aborted trial mutated accepted prefix")
			}
		})
	}
}

func TestFitPendingAtomicMarkersRemeasured(t *testing.T) {
	makeAtomic := func(id NodeID) *RenderNode {
		return newRenderElement(id, inlineBlockDisplay, insideItem(id+1, newRenderText(id+2, "word")))
	}
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, makeAtomic(2), makeAtomic(5)))
	p := newListFitParagraphs(t, root, map[NodeID][]float32{4: {24}, 7: {24}})
	options := listFitOptions(p)
	calls := map[BoxID]int{}
	options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		calls[req.Marker.ID]++
		return testMarkerService(req)
	})
	f, err := NewStructuralFitterWithOptions(root, p, options)
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, f, FitRequest{Width: 40, Height: 10})[0]
	if prefix.Complete() || len(prefix.Markers()) != 1 || len(calls) != 2 {
		t.Fatal("atomic prefix", prefix.Markers(), calls)
	}
	var first BoxID
	for id := range prefix.Markers() {
		first = id
	}
	calls = map[BoxID]int{}
	suffix := collectFits(t, f, FitRequest{Width: 25, Height: 20, Continuation: prefix.Continuation()})[0]
	if !suffix.Complete() || len(suffix.Markers()) != 1 || len(calls) != 1 || calls[first] != 0 || len(suffix.Atomics()) != 1 || suffix.Atomics()[0].Item().BorderHeight != 16 {
		t.Fatal("pending atomic not remeasured", calls, suffix.Markers())
	}
	if prefix.Atomics()[0].Item().BorderHeight != 10 {
		t.Fatal("accepted interior changed")
	}
}

func TestFitParagraphMarkerFallbackContext(t *testing.T) {
	item := insideItem(1, newRenderText(2, "words"), newRenderElement(3, blockDisplay))
	root := buildGroupFixture(t, item)
	owner := root.Children[0]
	owner.Style.FontSizePx = 99
	p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24, 24}})
	c, err := NewParagraphContinuation(owner)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	options := listFitOptions(p)
	options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		calls++
		if req.FontSizePx != 16 {
			t.Fatal("anonymous font used as source", req)
		}
		return testMarkerService(req)
	})
	f, err := NewStructuralFitterFrom(c, p, options)
	if err != nil {
		t.Fatal(err)
	}
	// An empty stop still retains source context for later bindings.
	stop, err := f.Boundary(owner.Children[0].BoxID, BoundaryBefore)
	if err != nil {
		t.Fatal(err)
	}
	atStart := collectFits(t, f, FitRequest{Width: 10, Height: 6, Stop: stop})[0].Continuation()
	rebound, err := NewStructuralFitterFrom(atStart, p, StructuralFitOptions{Markers: options.Markers})
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, rebound, FitRequest{Width: 10, Height: 6, Continuation: atStart})[0]
	if len(prefix.Markers()) != 1 || calls != 1 {
		t.Fatal("lost fallback", prefix.Markers(), calls)
	}
	if _, err := NewStructuralFitterFrom(prefix.Continuation(), p, StructuralFitOptions{FontSizePx: 17}); !errors.Is(err, ErrInvalidFit) {
		t.Fatal("changed source font accepted", err)
	}
}

func TestFitMarkerSnapshotAndBorrowIsolation(t *testing.T) {
	root := buildGroupFixture(t, insideItem(1, newRenderText(2, "word")))
	original := *root.Marker
	p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24}})
	options := listFitOptions(p)
	options.Markers = markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) {
		if req.Marker != original {
			t.Fatal("borrowed source descriptor", req)
		}
		return testMarkerService(req)
	})
	service := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		status, err := p.EnumerateParagraph(ctx, req, func(a ParagraphAlternative) bool {
			// Mutating borrowed inputs must not corrupt core's validation copy.
			req.Markers[0].Metrics.Width = 999
			return yield(a)
		})
		return status, err
	})
	f, err := NewStructuralFitterWithOptions(root, service, options)
	if err != nil {
		t.Fatal(err)
	}
	// The fake provider owns independent source lookup, like an adapter would.
	p.groups[root.Children[0].BoxID] = copyTestTree(root.Children[0])
	root.Marker.Type = ListMarkerCircle
	root.Style.List.Type = ListMarkerCircle
	a := collectFits(t, f, FitRequest{Width: 80, Height: 10})[0]
	if len(a.Markers()) != 1 || a.Markers()[original.ID].Rect != (Rect{0, 3, 6, 6}) {
		t.Fatal("snapshot corruption", a.Markers())
	}
}

func TestFitOutsideMarkerCompleteFixture(t *testing.T) {
	var fixture struct {
		Width    float32
		Words    []float32
		Expected struct {
			MarkerRect [4]float32 `json:"marker_rect"`
		}
	}
	listFixture(t, "fit_traces", "outside-complete-overflow", &fixture)
	root := buildGroupFixture(t, outsideItem(1, newRenderText(2, "word")))
	p := newListFitParagraphs(t, root, map[NodeID][]float32{2: fixture.Words})
	f, err := NewStructuralFitterWithOptions(root, p, listFitOptions(p))
	if err != nil {
		t.Fatal(err)
	}
	a := collectFits(t, f, FitRequest{Width: fixture.Width, Complete: true})[0]
	r := fixture.Expected.MarkerRect
	if !a.Complete() || a.Markers()[root.Marker.ID].Rect != (Rect{r[0], r[1], r[2], r[3]}) || a.Extent().W <= fixture.Width {
		t.Fatal("complete overflow", a.Markers(), a.Extent())
	}
}

func TestFitMarkerLateFailureRetainsPublishedAlternative(t *testing.T) {
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, insideItem(2, newRenderText(3, "a")), insideItem(4, newRenderText(5, "b"))))
	p := newListFitParagraphs(t, root, map[NodeID][]float32{3: {24}, 5: {24}})
	groups := slices.Collect(InlineGroups(root))
	calls := 0
	boom := errors.New("late paragraph failure")
	service := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if req.Group == groups[1].Group.BoxID {
			calls++
			if calls == 2 {
				return FitFailed, boom
			}
		}
		return p.EnumerateParagraph(ctx, req, func(a ParagraphAlternative) bool {
			if !yield(a) {
				return false
			}
			if req.Group == groups[0].Group.BoxID {
				return yield(a)
			}
			return true
		})
	})
	f, err := NewStructuralFitterWithOptions(root, service, listFitOptions(p))
	if err != nil {
		t.Fatal(err)
	}
	var saved []FitAlternative
	status, err := f.Enumerate(context.Background(), FitRequest{Width: 80, Height: 30}, func(a FitAlternative) bool { saved = append(saved, a); return true })
	if status != FitFailed || !errors.Is(err, boom) || len(saved) == 0 || !saved[0].Complete() || len(saved[0].Markers()) != 2 {
		t.Fatal("late failure destroyed output", status, err, saved)
	}
	m := saved[0].Markers()
	for id := range m {
		delete(m, id)
	}
	if len(saved[0].Markers()) != 2 {
		t.Fatal("inspection mutated retained output")
	}
}

func TestFitMarkerBlockScopeInheritedFont(t *testing.T) {
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, insideItem(2, newRenderText(3, "words"))))
	// A normalized handwritten descendant may still rely on its parent's font.
	root.Style.FontSizePx = 28
	p := newListFitParagraphs(t, root, map[NodeID][]float32{3: {24, 24}})
	options := listFitOptions(p)
	f, err := NewStructuralFitterWithOptions(root, p, options)
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, f, FitRequest{Width: 10, Height: 6})[0]
	child, err := prefix.Continuation().BlockChild(root.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	bound := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		u, _ := req.Used.Lookup(req.Owner)
		if u.fontSizePx != 28 {
			t.Fatal("projection lost inherited source font", u.fontSizePx)
		}
		return p.EnumerateParagraph(ctx, req, yield)
	})
	cf, err := NewStructuralFitterFrom(child, bound, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if a := collectFits(t, cf, FitRequest{Width: 50, Height: 20, Continuation: child})[0]; !a.Complete() {
		t.Fatal("continued child incomplete")
	}
}

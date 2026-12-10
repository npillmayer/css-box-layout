package layout

import (
	"context"
	"errors"
	"math"
	"testing"
)

func TestTableFitInterruptionsAndFailures(t *testing.T) {
	boom := errors.New("last cell service failure")
	for _, mode := range []string{"service", "no-completion", "provider-stopped", "bad-extent", "cancel-before", "cancel-measure", "cancel-cell", "limit-measure", "limit-cell", "visitor-stopped"} {
		t.Run(mode, func(t *testing.T) {
			input, _ := tableSizingInput([][]tableCellFixture{{{}, {}}}, [2]Length{}, [4]float32{})
			root := buildGroupFixture(t, input)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			measures, calls, yields := 0, 0, 0
			measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
				measures++
				if mode == "cancel-measure" && measures == 2 {
					cancel()
				}
				return IntrinsicWidths{}, nil
			})
			backend := fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				calls++
				if !r.Complete {
					t.Fatal("partial cell request")
				}
				a := ParagraphAlternative{Complete: true, Output: &fitTestPayload{Bytes: []byte("ok")}}
				if calls == 2 {
					switch mode {
					case "service":
						return FitFailed, boom
					case "no-completion":
						a.Complete = false
						a.End = ParagraphPosition{Offset: 1}
						a.Checkpoint = &fitTestPayload{}
					case "provider-stopped":
						return FitStopped, nil
					case "bad-extent":
						a.Extent.H = float32(math.NaN())
					}
				}
				ok := yield(a)
				if mode == "cancel-cell" && calls == 2 {
					cancel()
				}
				if !ok {
					return FitStopped, nil
				}
				return FitExhausted, nil
			})
			f, err := NewStructuralFitterWithOptions(root, backend, StructuralFitOptions{Intrinsic: measure})
			if err != nil {
				t.Fatal(err)
			}
			req := FitRequest{Width: 100, Height: 100, IncludeEmpty: true}
			var want error
			wantStatus := FitFailed
			switch mode {
			case "service":
				want = boom
			case "no-completion", "bad-extent":
				want = ErrFitProtocol
			case "cancel-before":
				cancel()
				want = context.Canceled
			case "cancel-measure", "cancel-cell":
				want = context.Canceled
			case "limit-measure":
				req.MaxSteps = 2
				want = ErrFitLimit
			case "limit-cell":
				req.MaxSteps = 5
				want = ErrFitLimit
			case "provider-stopped", "visitor-stopped":
				wantStatus = FitStopped
			}
			var retained FitAlternative
			status, err := f.Enumerate(ctx, req, func(a FitAlternative) bool { yields++; retained = a; return mode != "visitor-stopped" })
			if status != wantStatus || want != nil && !errors.Is(err, want) || want == nil && err != nil {
				t.Fatal(status, err, want)
			}
			if mode == "visitor-stopped" {
				if yields != 1 || !retained.Complete() || len(retained.Paragraphs()) != 2 {
					t.Fatal("visitor stop lost table", retained)
				}
			} else if yields != 0 {
				t.Fatal("failed/stopped operation published cells", yields)
			}
			if mode == "cancel-before" && (calls != 0 || measures != 0) || mode == "cancel-measure" && calls != 0 || mode == "limit-measure" && (calls != 0 || measures != 1) || mode == "limit-cell" && calls != 1 {
				t.Fatal("work after interruption", mode, measures, calls)
			}
		})
	}
}

func TestTableFitPhysicalImageAndTextBounds(t *testing.T) {
	for _, mode := range []string{"image", "unpermitted-text", "permitted-text", "allocation-overflow"} {
		t.Run(mode, func(t *testing.T) {
			cell := tableCellFixture{Words: []float32{10}}
			if mode == "image" {
				cell = tableCellFixture{Image: []float32{10, 10}}
			}
			input, cells := tableSizingInput([][]tableCellFixture{{cell}}, [2]Length{}, [4]float32{})
			root := buildGroupFixture(t, input)
			owner := root.Children[0].Children[0].Children[0]
			owner.AllowTextOverflow = mode == "permitted-text" || mode == "allocation-overflow"
			s := newTableFitServices(t, root, cells)
			backend := fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				return s.EnumerateParagraph(ctx, r, func(a ParagraphAlternative) bool {
					if mode == "image" {
						a.Atomics[0].X = 100
					} else {
						a.TextBounds = &Rect{X: -5, W: 200, H: 10}
					}
					if mode == "allocation-overflow" {
						a.Extent.W = 11
					}
					return yield(a)
				})
			})
			f, err := NewStructuralFitterWithOptions(root, backend, StructuralFitOptions{Intrinsic: s})
			if err != nil {
				t.Fatal(err)
			}
			got := collectFits(t, f, FitRequest{Width: 100, Height: 10})
			if mode == "permitted-text" {
				if len(got) != 1 || got[0].ContentBounds().X != -5 || got[0].ContentBounds().W != 200 || got[0].Geometry()[root.BoxID].Frame.W != 10 {
					t.Fatal("text-only overflow", got)
				}
			} else if len(got) != 0 {
				t.Fatal("physical/unpermitted overflow fit", got)
			}
			complete := collectFits(t, f, FitRequest{Width: 100, Complete: true})
			if len(complete) != 1 || !complete[0].Complete() {
				t.Fatal("complete must retain finite overflow")
			}
		})
	}
}

func TestTableFitOutsideMarkerFallback(t *testing.T) {
	table, cells := tableSizingInput([][]tableCellFixture{{{}}}, [2]Length{}, [4]float32{})
	after := newRenderElement(2, blockDisplay, newRenderText(3, "a"))
	item := outsideItem(1, table, after)
	item.Style.Margin.Left = lenPx(10) // Reserve the outside marker inside the receiver.
	root := buildGroupFixture(t, item)
	tableNode := root.Children[0]
	s := newTableFitServices(t, tableNode, cells)
	ordinary := fitTestParagraphs(map[BoxID]string{root.Children[1].Children[0].BoxID: "a"})
	backend := fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if r.FirstLine.Active {
			t.Fatal("fallback marker entered a paragraph", r)
		}
		if _, ok := s.groups[r.Owner]; ok {
			return s.EnumerateParagraph(ctx, r, yield)
		}
		return ordinary(ctx, r, yield)
	})
	markerCalls := 0
	f, err := NewStructuralFitterWithOptions(root, backend, StructuralFitOptions{Intrinsic: s, FontSizePx: 16, Markers: markerMeasureFunc(func(r MarkerMeasureRequest) (MarkerMetrics, error) { markerCalls++; return testMarkerService(r) })})
	if err != nil {
		t.Fatal(err)
	}
	stop, _ := f.Boundary(tableNode.BoxID, BoundaryAfter)
	if got := collectFits(t, f, FitRequest{Width: 100, Height: 5, Stop: stop}); len(got) != 0 {
		t.Fatal("marker bounds ignored")
	}
	acceptedFits := collectFits(t, f, FitRequest{Width: 100, Height: 6, Stop: stop})
	if len(acceptedFits) != 1 {
		t.Fatal("missing table/marker alternative", acceptedFits)
	}
	accepted := acceptedFits[0]
	if accepted.Complete() || len(accepted.Markers()) != 1 || accepted.Extent().H != 6 || accepted.Geometry()[tableNode.BoxID].Frame.H != 0 {
		t.Fatal("fallback marker/table", accepted.Markers(), accepted.Geometry())
	}
	m := accepted.Markers()[root.Marker.ID]
	if m.RelativeTo != root.BoxID || m.Rect != (Rect{X: -10, W: 6, H: 6}) {
		t.Fatal("marker fallback", m)
	}
	count := markerCalls
	suffix := collectFits(t, f, FitRequest{Width: 100, Height: 1, Continuation: accepted.Continuation()})[0]
	if !suffix.Complete() || len(suffix.Markers()) != 0 || markerCalls != count {
		t.Fatal("marker repeated after table", suffix.Markers(), markerCalls, count)
	}
}

func TestTableFitFontsAndMissingServices(t *testing.T) {
	root := manualTable()
	cell := root.Children[0].Children[0].Children[0]
	root.Style.Table = &TableStyle{lenEm(0), lenEm(0)}
	s := DefaultComputedStyle()
	s.Padding.Left = lenEm(0)
	cell.Style = &s
	f, err := NewStructuralFitterWithOptions(root, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })})
	if err != nil {
		t.Fatal("zero em acquired a font dependency", err)
	}
	if out := collectFits(t, f, FitRequest{Complete: true}); len(out) != 1 {
		t.Fatal(out)
	}
	for _, absent := range []IntrinsicMeasurer{nil, measureFunc(nil), (*nilTableMeasurer)(nil)} {
		f, err := NewStructuralFitterWithOptions(root, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: absent})
		if err != nil {
			t.Fatal(err)
		}
		status, err := f.Enumerate(t.Context(), FitRequest{Width: 100, Height: 100}, func(FitAlternative) bool { t.Fatal("missing measurer published"); return true })
		if status != FitFailed || !errors.Is(err, ErrInvalidFit) {
			t.Fatal(status, err)
		}
	}
	root.Style.Table.BorderSpacingX = lenEm(0.5)
	if f, err := NewStructuralFitter(root, fitTestParagraphs(nil)); f != nil || !errors.Is(err, ErrInvalidTable) || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("unresolved em accepted", f, err)
	}
	parentStyle := DefaultComputedStyle()
	parentStyle.FontSizePx = 20
	parent := &LayoutNode{BoxID: 20, Box: BoxBlock, FC: FCBlock, Style: &parentStyle, Children: []*LayoutNode{root}}
	f, err = NewStructuralFitterWithOptions(parent, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })})
	if err != nil {
		t.Fatal(err)
	}
	stop, _ := f.Boundary(root.BoxID, BoundaryBefore)
	start := collectFits(t, f, FitRequest{Width: 100, Stop: stop})[0].Continuation()
	scope, err := start.BlockChild(root.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	bound, err := NewStructuralFitterFrom(scope, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })})
	if err != nil {
		t.Fatal(err)
	}
	result := collectFits(t, bound, FitRequest{Width: 100, Complete: true, Continuation: scope})[0]
	if result.Geometry()[root.BoxID].Frame.W != 20 {
		t.Fatal("table scope lost font for spacing", result.Geometry())
	}
}

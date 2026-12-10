package layout

import (
	"context"
	"errors"
	"maps"
	"math"
	"reflect"
	"slices"
	"sync"
	"testing"
)

// Match the independent numeric fixtures with a deterministic paragraph backend.
// These services use identities, not borrowed source pointers, and deliberately
// mutate their output/placement scratch immediately after the callback returns.
type tableFitServices struct {
	t        *testing.T
	groups   map[BoxID]InlineGroup
	cells    map[NodeID]tableCellFixture
	measured []BoxID
	requests []ParagraphFitRequest
}

func newTableFitServices(t *testing.T, root *LayoutNode, cells map[NodeID]tableCellFixture) *tableFitServices {
	s := &tableFitServices{t: t, groups: map[BoxID]InlineGroup{}, cells: cells}
	for g := range InlineGroups(root) {
		s.groups[g.Owner.BoxID] = g
	}
	return s
}

func (s *tableFitServices) MeasureInline(r InlineMeasureRequest) (IntrinsicWidths, error) {
	g, ok := s.groups[r.OwnerID]
	if !ok || g.Group.BoxID != r.Group.BoxID {
		s.t.Fatal("intrinsic identity", r)
	}
	s.measured = append(s.measured, r.OwnerID)
	c := s.cells[g.Owner.NodeID]
	if c.bounds != nil {
		return *c.bounds, nil
	}
	if c.Image != nil {
		return IntrinsicWidths{c.Image[0], c.Image[0]}, nil
	}
	var lo, hi float32
	for i, w := range c.Words {
		lo = max(lo, w)
		hi += w
		if i > 0 {
			hi += 4
		}
	}
	return IntrinsicWidths{lo, hi}, nil
}

func (s *tableFitServices) EnumerateParagraph(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
	g, ok := s.groups[r.Owner]
	if !ok || r.Group != g.Group.BoxID || !r.Complete || r.Height != 0 || r.From != (ParagraphPosition{}) || r.Checkpoint != nil || r.FirstLine != (FirstLineMinimum{}) || len(r.Markers) != 0 {
		s.t.Fatal("table completion request", r)
	}
	// Each independent operation measures its complete grid before any cell.
	if len(s.measured) < len(s.groups) {
		s.t.Fatal("layout before all measurements", s.measured)
	}
	s.requests = append(s.requests, r)
	c := s.cells[g.Owner.NodeID]
	a := ParagraphAlternative{Complete: true}
	if c.Image != nil {
		if len(r.Atomics) != 1 || r.Atomics[0].Consumed || r.Atomics[0].BorderWidth != c.Image[0] || r.Atomics[0].BorderHeight != c.Image[1] {
			s.t.Fatal("cell image", r.Atomics)
		}
		a.Extent = InlineExtent{c.Image[0], max(float32(10), c.Image[1])}
		a.Atomics = []AtomicPlacement{{BoxID: r.Atomics[0].BoxID}}
	} else if len(c.Words) > 0 {
		line, widest := float32(0), float32(0)
		lines := 1
		for i, w := range c.Words {
			next := w
			if i > 0 {
				next += line + 4
			}
			if i > 0 && next > r.Width {
				widest = max(widest, line)
				line = w
				lines++
			} else {
				line = next
			}
		}
		lh := c.LineHeight
		if lh == 0 {
			lh = 10
		}
		a.Extent = InlineExtent{max(widest, line), float32(lines) * lh}
	} else {
		a.AllowsMarginCollapse = true
	}
	a.End = ParagraphPosition{Offset: uint64(len(c.Words) + len(c.Image))}
	payload := &fitTestPayload{Group: r.Group, End: a.End.Offset, Bytes: []byte("cell")}
	a.Output = payload
	ok = yield(a)
	payload.Bytes[0] = '!'
	if len(a.Atomics) > 0 {
		a.Atomics[0].X = 999
	}
	if !ok {
		return FitStopped, nil
	}
	return FitExhausted, nil
}

func tableFixtureFitter(t *testing.T, tc tableLayoutFixture) (*LayoutNode, *StructuralFitter, *tableFitServices) {
	t.Helper()
	input, cells := tableSizingInput(tc.Rows, [2]Length{lenPx(tc.Spacing[0]), lenPx(tc.Spacing[1])}, tc.Edges)
	root := buildGroupFixture(t, input)
	s := newTableFitServices(t, root, cells)
	f, err := NewStructuralFitterWithOptions(root, s, StructuralFitOptions{Intrinsic: s})
	if err != nil {
		t.Fatal(err)
	}
	return root, f, s
}

func TestTableFitWholeFixtures(t *testing.T) {
	var cases []tableLayoutFixture
	readTableSection(t, "tables", &cases)
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			root, f, s := tableFixtureFitter(t, tc)
			before := copyTestTree(root)
			all := collectFits(t, f, FitRequest{Width: tc.Available, Complete: true})
			if len(all) != 1 || !all[0].Complete() || !all[0].Progress() {
				t.Fatal("whole table", all)
			}
			a := all[0]
			geom := a.Geometry()
			savedGeom := maps.Clone(geom)
			inspected := a.Geometry()
			delete(inspected, root.BoxID)
			if !reflect.DeepEqual(a.Geometry(), savedGeom) {
				t.Fatal("borrowed geometry inspection")
			}
			if g := geom[root.BoxID]; g.Frame != (Rect{W: tc.Expected.Width, H: tc.Expected.Height}) {
				t.Fatal("table geometry", g, tc.Expected)
			}
			groups := slices.Collect(InlineGroups(root))
			if len(s.requests) != len(groups) || len(a.Paragraphs()) != len(groups) || len(a.Containers()) != 1+len(root.Children)+len(tc.Rows)+len(groups) {
				t.Fatal("internal op/paragraph leakage", s.requests, a.Containers())
			}
			for i, p := range a.Paragraphs() {
				if p.Owner != groups[i].Owner.BoxID || p.Group != groups[i].Group.BoxID || !p.Complete || string(p.Output.(*fitTestPayload).Bytes) != "cell" {
					t.Fatal("retained cell", p)
				}
				x, y := fitContentOrigin(p.Owner, geom)
				if p.X != x || p.Y != y {
					t.Fatal("cell paragraph origin", p, x, y)
				}
			}
			for _, c := range a.Containers() {
				if !c.First || !c.Last || c.Geometry != geom[c.Box] {
					t.Fatal("split table container", c)
				}
			}
			for _, atom := range a.Atomics() {
				if atom.Placement().X != 0 || geom[atom.Item().BoxID].RelativeTo != atom.Owner() {
					t.Fatal("atomic placement scratch leaked", atom)
				}
			}
			if !reflect.DeepEqual(root, before) {
				t.Fatal("mutated source")
			}
			fit := collectFits(t, f, FitRequest{Width: tc.Available, Height: tc.Expected.Height, IncludeEmpty: true})
			want := 2
			if tc.Expected.Width > tc.Available {
				want = 1
			}
			if len(fit) != want || fit[len(fit)-1].Progress() {
				t.Fatal("finite fitting/empty", len(fit), want)
			}
			if want == 2 && !reflect.DeepEqual(fit[0].Geometry(), geom) {
				t.Fatal("finite/complete disagreement")
			}
			if tc.Expected.Height > 0 {
				short := collectFits(t, f, FitRequest{Width: tc.Available, Height: math.Nextafter32(tc.Expected.Height, 0), IncludeEmpty: true})
				if len(short) != 1 || short[0].Progress() || len(short[0].Paragraphs()) != 0 {
					t.Fatal("partial row escaped", short)
				}
			}
		})
	}
}

func TestTableFitBoundariesAndZeroProgress(t *testing.T) {
	root := manualTable()
	f, err := NewStructuralFitterWithOptions(root, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })})
	if err != nil {
		t.Fatal(err)
	}
	if len(f.program.ops) != 1 || f.program.ops[0].kind != fitTable {
		t.Fatal("table program", f.program.ops)
	}
	before, err := f.Boundary(root.BoxID, BoundaryBefore)
	if err != nil {
		t.Fatal(err)
	}
	after, err := f.Boundary(root.BoxID, BoundaryAfter)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range f.program.nodes {
		if n.BoxID != root.BoxID {
			for _, edge := range []BoundaryEdge{BoundaryBefore, BoundaryAfter} {
				if _, err := f.Boundary(n.BoxID, edge); !errors.Is(err, ErrUnsupportedFit) {
					t.Fatal("internal cut", n.BoxID, err)
				}
			}
		}
	}
	empty := collectFits(t, f, FitRequest{Stop: before})
	if len(empty) != 1 || empty[0].Progress() || empty[0].Continuation().Info().Next != root.BoxID {
		t.Fatal(empty)
	}
	all := collectFits(t, f, FitRequest{Stop: after, IncludeEmpty: true})
	if len(all) != 2 || !all[0].Progress() || !all[0].Complete() || all[0].Extent() != (InlineExtent{}) || all[1].Progress() {
		t.Fatal("zero table progress", all)
	}
	if d, ok := all[0].End().Compare(all[1].End()); !ok || d <= 0 {
		t.Fatal("logical position did not advance")
	}
	completed := collectFits(t, f, FitRequest{Continuation: all[0].Continuation()})
	if len(completed) != 1 || completed[0].Progress() || len(completed[0].Paragraphs()) != 0 {
		t.Fatal("repeated empty table")
	}
	c := empty[0].Continuation()
	group := root.Children[0].Children[0].Children[0].Children[0]
	if _, err := c.ParagraphChild(group.BoxID); !errors.Is(err, ErrUnsupportedFit) {
		t.Fatal("cell paragraph detached", err)
	}
	if _, err := c.BlockChild(root.Children[0].BoxID); !errors.Is(err, ErrUnsupportedFit) {
		t.Fatal("header detached", err)
	}
}

func TestTableFitRetryResumeAndScopes(t *testing.T) {
	var cases []tableLayoutFixture
	readTableSection(t, "tables", &cases)
	tc := cases[0]
	input, cells := tableSizingInput(tc.Rows, [2]Length{lenPx(3), lenPx(4)}, tc.Edges)
	before := newRenderElement(1, blockDisplay, newRenderText(2, "b"))
	after := newRenderElement(3, blockDisplay, newRenderText(4, "a"))
	root := buildGroupFixture(t, newRenderElement(5, blockDisplay, before, input, after))
	root.Style = &ComputedStyle{Width: lenAuto(), Padding: EdgeLengths{Top: lenPx(2), Bottom: lenPx(3)}}
	table := root.Children[1]
	s := newTableFitServices(t, table, cells)
	ordinary := fitTestParagraphs(map[BoxID]string{root.Children[0].Children[0].BoxID: "b", root.Children[2].Children[0].BoxID: "a"})
	backend := fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if _, ok := s.groups[r.Owner]; ok {
			return s.EnumerateParagraph(ctx, r, yield)
		}
		return ordinary(ctx, r, yield)
	})
	measure := measureFunc(func(r InlineMeasureRequest) (IntrinsicWidths, error) {
		if _, ok := s.groups[r.OwnerID]; ok {
			return s.MeasureInline(r)
		}
		return IntrinsicWidths{1, 1}, nil
	})
	f, err := NewStructuralFitterWithOptions(root, backend, StructuralFitOptions{Intrinsic: measure, FontSizePx: 16})
	if err != nil {
		t.Fatal(err)
	}
	stopBefore, _ := f.Boundary(table.BoxID, BoundaryBefore)
	stopAfter, _ := f.Boundary(table.BoxID, BoundaryAfter)
	prefix := collectFits(t, f, FitRequest{Width: 159, Height: 3, Stop: stopBefore})[0]
	if fitText(prefix) != "b" || prefix.Continuation().Info().Next != table.BoxID || len(s.requests) != 0 {
		t.Fatal("before-table cut", prefix.Continuation().Info(), s.requests)
	}
	if open := prefix.Continuation().Info().Open; len(open) != 1 || open[0].OpeningPending || !open[0].ClosingPending {
		t.Fatal("pending ancestor edges", open)
	}
	initial := collectFits(t, f, FitRequest{Width: 159, Height: 68})
	if len(initial) != 1 || fitText(initial[0]) != "b" {
		t.Fatal("too-short table consumed a cell", initial)
	}
	measureCount := len(s.measured)
	bounds, err := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 159, Continuation: prefix.Continuation()}, measure)
	if err != nil || bounds != (IntrinsicWidths{119, 199}) || len(s.measured) != measureCount+4 {
		t.Fatal("remaining table intrinsic", bounds, err)
	}
	scope, err := prefix.Continuation().BlockChild(table.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	child, err := NewStructuralFitterFrom(scope, s, StructuralFitOptions{Intrinsic: s})
	if err != nil {
		t.Fatal(err)
	}
	cb, err := child.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 159, Continuation: scope}, s)
	if err != nil || cb != bounds {
		t.Fatal("scope intrinsic", cb, err)
	}
	short := collectFits(t, child, FitRequest{Width: 159, Height: 67, Continuation: scope, IncludeEmpty: true})
	if len(short) != 1 || short[0].Progress() {
		t.Fatal("height retry consumed cells")
	}
	accepted := collectFits(t, child, FitRequest{Width: 159, Height: 68, Continuation: short[0].Continuation()})[0]
	if !accepted.Complete() || len(accepted.Paragraphs()) != 4 {
		t.Fatal("whole child", accepted)
	}
	if _, ok := accepted.Geometry()[root.BoxID]; ok {
		t.Fatal("child retained parent geometry")
	}
	oldGeometry, oldParagraphs := accepted.Geometry(), accepted.Paragraphs()
	oldRequestCount, oldMeasureCount := len(s.requests), len(s.measured)
	// An accepted table has no remaining work, even after rebinding its cursor.
	panicService := fitTestService(func(context.Context, ParagraphFitRequest, func(ParagraphAlternative) bool) (FitEnumeration, error) {
		t.Fatal("repeated accepted table")
		return FitFailed, nil
	})
	rebound, err := NewStructuralFitterFrom(accepted.Continuation(), panicService, StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) {
		t.Fatal("remeasured accepted table")
		return IntrinsicWidths{}, nil
	})})
	if err != nil {
		t.Fatal(err)
	}
	resumed := collectFits(t, rebound, FitRequest{Width: 120, Height: 100, Continuation: accepted.Continuation()})
	if len(resumed) != 1 || resumed[0].Progress() || len(s.requests) != oldRequestCount || len(s.measured) != oldMeasureCount {
		t.Fatal("after-table resume")
	}
	changed := collectFits(t, child, FitRequest{Width: 120, Height: 100, Continuation: scope})[0]
	if changed.Geometry()[table.BoxID].Frame.W != 120 || len(s.measured) != oldMeasureCount+4 {
		t.Fatal("unconsumed table did not resize")
	}
	if !reflect.DeepEqual(oldGeometry, accepted.Geometry()) || !reflect.DeepEqual(oldParagraphs, accepted.Paragraphs()) {
		t.Fatal("retry changed accepted output")
	}
	parentAccepted := collectFits(t, f, FitRequest{Width: 159, Height: 71, Stop: stopAfter})[0]
	if len(parentAccepted.Paragraphs()) != 5 || parentAccepted.Continuation().Info().Open[0].ClosingPending != true {
		t.Fatal("table plus prefix", parentAccepted.Containers())
	}
	if parentAccepted.Geometry()[table.BoxID].Frame.Y != 1 || parentAccepted.Geometry()[root.BoxID].Content.Y != 2 {
		t.Fatal("table margin/parent placement", parentAccepted.Geometry())
	}
	count := len(s.measured)
	remaining, err := f.MeasureIntrinsic(t.Context(), IntrinsicRequest{Width: 120, Continuation: parentAccepted.Continuation()}, measure)
	if err != nil || remaining != (IntrinsicWidths{1, 1}) || len(s.measured) != count {
		t.Fatal("consumed table in intrinsic scope", remaining, err)
	}
	if _, err := parentAccepted.Continuation().BlockChild(table.BoxID); !errors.Is(err, ErrInvalidFit) {
		t.Fatal("consumed child extracted", err)
	}
	count = len(s.requests)
	suffix := collectFits(t, f, FitRequest{Width: 120, Height: 4, Continuation: parentAccepted.Continuation()})[0]
	if !suffix.Complete() || fitText(suffix) != "a" || suffix.Extent().H != 4 || len(s.requests) != count {
		t.Fatal("suffix lost closing edges or repeated table", suffix)
	}
	if _, ok := suffix.Geometry()[table.BoxID]; ok {
		t.Fatal("consumed geometry repeated")
	}
}

func TestTableFitStrictBoundsAndDeferredComposition(t *testing.T) {
	for _, allow := range []bool{false, true} {
		root := manualTable()
		cell := root.Children[0].Children[0].Children[0]
		style := DefaultComputedStyle()
		style.Padding.Left = lenPx(0.3)
		cell.Style = &style
		cell.AllowTextOverflow = allow
		backend := fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
			if !r.Complete || r.AllowTextOverflow != allow {
				t.Fatal("table policy", r)
			}
			a := ParagraphAlternative{Complete: true, Extent: InlineExtent{19.7, 1}, Output: &fitTestPayload{Bytes: []byte("x")}}
			if allow {
				a.TextBounds = &Rect{X: -5, W: 100, H: 1}
			}
			if !yield(a) {
				return FitStopped, nil
			}
			return FitExhausted, nil
		})
		f, err := NewStructuralFitterWithOptions(root, backend, StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{19.7, 19.7}, nil })})
		if err != nil {
			t.Fatal(err)
		}
		for _, deferY := range []bool{false, true} {
			if got := collectFits(t, f, FitRequest{Width: 20, Height: 10, DeferVerticalBounds: deferY}); len(got) != 0 {
				t.Fatal("epsilon/overflow permission admitted oversized track", got)
			}
		}
		complete := collectFits(t, f, FitRequest{Width: 20, Complete: true})[0]
		if complete.Geometry()[root.BoxID].Frame.W != 20.000001907348633 {
			t.Fatal("complete clamped overflow", complete.Geometry())
		}
	}
	for _, top := range []float32{-20, 0} {
		root := manualTable()
		root.Style.Margin.Top = lenPx(top)
		root.Style.Margin.Bottom = lenPx(100)
		f, err := NewStructuralFitterWithOptions(root, fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
			if !yield(ParagraphAlternative{Complete: true, Extent: InlineExtent{1, 10}, Output: &fitTestPayload{}}) {
				return FitStopped, nil
			}
			return FitExhausted, nil
		}), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{1, 1}, nil })})
		if err != nil {
			t.Fatal(err)
		}
		if got := collectFits(t, f, FitRequest{Width: 100, Height: 10}); len(got) != 0 {
			t.Fatal("ordinary fit accepted outside margins")
		}
		deferred := collectFits(t, f, FitRequest{Width: 100, Height: 10, DeferVerticalBounds: true})
		if len(deferred) != 1 || deferred[0].Geometry()[root.BoxID].Frame.Y != top {
			t.Fatal("deferred margin composition", deferred)
		}
		if got := collectFits(t, f, FitRequest{Width: 100, Height: 9, DeferVerticalBounds: true}); len(got) != 0 {
			t.Fatal("deferred bounds bypassed table height ceiling")
		}
	}
}

func TestTableFitSnapshotAndConcurrentOwnership(t *testing.T) {
	tc := tableLayoutFixture{Available: 100, Spacing: [2]float32{2, 3}, Rows: [][]tableCellFixture{{{Image: []float32{20, 12}}, {Words: []float32{10}}}}}
	root, f, s := tableFixtureFitter(t, tc)
	sourceTable := root.Style.Table
	first := collectFits(t, f, FitRequest{Width: 100, Complete: true})[0]
	savedGeom, savedParagraphs, savedUsed := first.Geometry(), first.Paragraphs(), first.UsedValues()
	sourceTable.BorderSpacingX = lenPx(99)
	root.Children[0].Children[0].Children[0].Children[0].Children[0].Replaced.Height = 999
	root.Children = nil
	root.Style.Table = nil
	again := collectFits(t, f, FitRequest{Width: 100, Complete: true})[0]
	if !reflect.DeepEqual(first.Geometry(), again.Geometry()) {
		t.Fatal("fitter borrowed source styles/tree")
	}
	inspection := first.Paragraphs()
	inspection[0].Output.(*fitTestPayload).Bytes[0] = '?'
	values := first.UsedValues()
	values[f.program.root] = UsedValues{}
	atoms := first.Atomics()
	ag := atoms[0].Geometry()
	delete(ag, atoms[0].Item().BoxID)
	if !reflect.DeepEqual(savedGeom, first.Geometry()) || !reflect.DeepEqual(savedParagraphs, first.Paragraphs()) || !reflect.DeepEqual(savedUsed, first.UsedValues()) {
		t.Fatal("mutable inspection changed accepted table")
	}
	if len(s.requests) != 4 {
		t.Fatal("replay called cell backend again", s.requests)
	}
	// Independent concurrent calls bind stateless services to the same snapshot.
	stable := manualTable()
	concurrent, err := NewStructuralFitterWithOptions(stable, fitTestParagraphs(nil), StructuralFitOptions{Intrinsic: measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{}, nil })})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 3 {
				all := collectFits(t, concurrent, FitRequest{Width: 100, Height: 0, IncludeEmpty: true})
				if len(all) != 2 || !all[0].Complete() {
					t.Error("concurrent table fit")
				}
				delete(all[0].Geometry(), stable.BoxID)
			}
		}()
	}
	wg.Wait()
}

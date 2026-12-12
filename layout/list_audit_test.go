package layout

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/npillmayer/css-box-layout/text"
)

// A nil pointer can satisfy MarkerMeasurer; it must still mean no service.
type absentMarkerService struct{}

func (*absentMarkerService) MeasureMarker(MarkerMeasureRequest) (MarkerMetrics, error) {
	return MarkerMetrics{}, errors.New("called typed-nil marker service")
}

func TestListAuditTypedNilMarkerService(t *testing.T) {
	var service *absentMarkerService
	for _, position := range []ListMarkerPosition{ListPositionInside, ListPositionOutside} {
		input := outsideItem(1, newRenderText(2, "word"))
		input.Style.List.Position = position
		root := buildGroupFixture(t, input)
		p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {24}})
		t.Run(fmt.Sprint(position), func(t *testing.T) {
			t.Run("flow", func(t *testing.T) {
				res, err := FlowLayout(root, markerUsed(t, root, 100, 16), p, nil, LayoutContext{}, LayoutOptions{Markers: service})
				if res != nil || !errors.Is(err, ErrMarkerServiceRequired) {
					t.Fatal(res, err)
				}
			})
			t.Run("intrinsic", func(t *testing.T) {
				w, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: 100}, FontSizePx: 16}, p, service)
				if position == ListPositionOutside {
					if err != nil || w != (IntrinsicWidths{24, 24}) {
						t.Fatal(w, err)
					}
				} else if w != (IntrinsicWidths{}) || !errors.Is(err, ErrMarkerServiceRequired) {
					t.Fatal(w, err)
				}
			})
			t.Run("fixed", func(t *testing.T) {
				fixed := newRenderElement(3, blockDisplay, input)
				s := DefaultComputedStyle()
				s.Position = PositionFixed
				s.Width = lenPx(100)
				fs := DefaultFixedStyle()
				fs.Insets.Left, fs.Insets.Top = lenPx(0), lenPx(0)
				s.Fixed = &fs
				fixed.Style = &s
				trees, err := BuildLayoutTrees(fixed, BuildOptions{})
				if err != nil {
					t.Fatal(err)
				}
				res, err := FixedLayout(trees.Fixed, Rect{W: 100, H: 100}, p, nil, FixedLayoutOptions{FontSizePx: 16, Markers: service})
				if res != nil || !errors.Is(err, ErrMarkerServiceRequired) {
					t.Fatal(res, err)
				}
			})
			t.Run("fit", func(t *testing.T) {
				f, err := NewStructuralFitterWithOptions(root, p, StructuralFitOptions{FontSizePx: 16, Markers: service})
				if err != nil {
					t.Fatal(err)
				}
				status, err := f.Enumerate(context.Background(), FitRequest{Width: 100, Complete: true}, func(FitAlternative) bool { t.Fatal("missing-service result"); return false })
				if status != FitFailed || !errors.Is(err, ErrMarkerServiceRequired) {
					t.Fatal(status, err)
				}
			})
		})
	}
}

func TestListAuditFixedForestCollisions(t *testing.T) {
	for _, position := range []ListMarkerPosition{ListPositionInside, ListPositionOutside} {
		for _, collision := range []string{"marker-marker", "marker-box", "shared-root"} {
			t.Run(fmt.Sprintf("%d/%s", position, collision), func(t *testing.T) {
				makeFixed := func(id NodeID) *RenderNode {
					item := outsideItem(id+1, newRenderText(id+2, "word"))
					item.Style.List.Position = position
					root := newRenderElement(id, blockDisplay, item)
					s := DefaultComputedStyle()
					s.Position = PositionFixed
					s.Width = lenPx(100)
					fs := DefaultFixedStyle()
					fs.Insets.Left, fs.Insets.Top = lenPx(0), lenPx(0)
					s.Fixed = &fs
					root.Style = &s
					return root
				}
				trees, err := BuildLayoutTrees(newRenderElement(1, blockDisplay, makeFixed(2), makeFixed(5)), BuildOptions{})
				if err != nil {
					t.Fatal(err)
				}
				first, second := trees.Fixed[0].Children[0], trees.Fixed[1].Children[0]
				switch collision {
				case "marker-marker":
					second.Marker.ID = first.Marker.ID
					if position == ListPositionInside {
						firstInsideLeaf(second).BoxID = first.Marker.ID
					}
				case "marker-box":
					trees.Fixed[1].BoxID = first.Marker.ID
				case "shared-root":
					trees.Fixed[1] = trees.Fixed[0]
				}
				calls := 0
				service := markerMeasureFunc(func(MarkerMeasureRequest) (MarkerMetrics, error) { calls++; return MarkerMetrics{}, nil })
				inline := resultFunc(func(InlineRequest) (InlineResult, error) { calls++; return InlineResult{}, nil })
				measure := measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil })
				res, err := FixedLayout(trees.Fixed, Rect{W: 100, H: 100}, inline, measure, FixedLayoutOptions{FontSizePx: 16, Markers: service})
				if res != nil || !errors.Is(err, ErrInvalidList) || calls != 0 {
					t.Fatal("forest collision reached a service", res, err, calls)
				}
			})
		}
	}
}

func TestListAuditIdentityProvenanceAndGroups(t *testing.T) {
	// Mix positions, an anonymous leading marker group, atomic interiors and a
	// diverted fixed branch in one build-local identity domain. Source zero is real.
	atomicBox := newRenderElement(3, inlineBlockDisplay, insideItem(4, newRenderText(5, "one")))
	outer := insideItem(0, atomicBox, newRenderElement(6, blockDisplay, newRenderText(7, "two")))
	fixed := newRenderElement(8, blockDisplay, outsideItem(9, newRenderText(10, "three")))
	fs := DefaultComputedStyle()
	fs.Position = PositionFixed
	fs.Width = lenPx(100)
	insets := DefaultFixedStyle()
	insets.Insets.Left, insets.Insets.Top = lenPx(0), lenPx(0)
	fs.Fixed = &insets
	fixed.Style = &fs
	hidden := newRenderElement(11, noneDisplay, insideItem(12, newRenderText(13, "hidden")))
	input := newRenderElement(1, blockDisplay, outer, fixed, hidden)
	sourceRanges := map[text.TextSourceID]text.TextRef{}
	sourceText := map[text.TextSourceID]string{}
	var sourceWalk func(*RenderNode)
	sourceWalk = func(n *RenderNode) {
		if n.Text != nil {
			sourceRanges[n.Text.Source] = *n.Text
			sourceText[n.Text.Source] = n.HTML.Data
		}
		for _, c := range n.Children() {
			sourceWalk(c)
		}
	}
	sourceWalk(input)
	reads := 0
	trees, provenance, err := BuildLayoutTreesWithProvenance(input, BuildOptions{ReadText: func(ref text.TextRef) (string, error) {
		reads++
		if sourceRanges[ref.Source] != ref {
			return "", errors.New("fabricated source range")
		}
		return sourceText[ref.Source], nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	if reads != 3 {
		t.Fatal("generated or suppressed text read", reads)
	}
	roots := append([]*LayoutNode{trees.Flow}, trees.Fixed...)
	if err = validateMarkerTrees(roots...); err != nil {
		t.Fatal(err)
	}
	boxes := map[BoxID]bool{}
	markers := map[BoxID]MarkerOccurrence{}
	leaves := map[BoxID]bool{}
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		if boxes[n.BoxID] {
			t.Fatal("duplicate box", n.BoxID)
		}
		boxes[n.BoxID] = true
		if n.Box == BoxMarker {
			leaves[n.BoxID] = true
			if n.Text != (text.TextRef{}) || n.NodeID != 0 {
				t.Fatal("generated source")
			}
		} else if n.Marker != nil {
			if _, ok := markers[n.Marker.ID]; ok {
				t.Fatal("duplicate marker")
			}
			markers[n.Marker.ID] = *n.Marker
		}
		if n.Box == BoxText && n.Text != sourceRanges[n.Text.Source] {
			t.Fatal("changed source range")
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	for _, r := range roots {
		walk(r)
	}
	if len(markers) != 3 || len(leaves) != 2 {
		t.Fatal("marker inventory", markers, leaves)
	}
	grouped := map[BoxID]int{}
	for _, r := range roots {
		for g := range InlineGroups(r) {
			for _, m := range g.Markers {
				grouped[m.ID]++
				if m != markers[m.ID] {
					t.Fatal("group marker identity")
				}
				for _, a := range g.Atomics {
					if a.BoxID == m.ID {
						t.Fatal("marker treated as atomic")
					}
				}
			}
			if g.ParentAtomic != nil && len(g.Markers) != 1 {
				t.Fatal("atomic group marker isolation")
			}
			if len(g.Markers) > 0 {
				g.Markers[0].ID = 0
			}
		}
	}
	for id := range leaves {
		if grouped[id] != 1 {
			t.Fatal("group enumeration lost/duplicated marker", id)
		}
	}
	bounds := map[fitEdge]StructuralBoundary{}
	for _, b := range provenance.Boundaries() {
		if _, ok := markers[b.Box]; ok {
			t.Fatal("marker source boundary", b)
		}
		bounds[fitEdge{b.Box, b.Edge}] = b
	}
	for _, src := range provenance.Sources() {
		for _, id := range src.Occurrences {
			if _, ok := markers[id]; ok {
				t.Fatal("marker source occurrence")
			}
		}
		if src.Source == 0 && (len(src.Occurrences) != 1 || src.Occurrences[0] != trees.Flow.Children[0].BoxID) {
			t.Fatal("source zero lost", src)
		}
	}
	f, err := NewStructuralFitter(trees.Flow, fitTestParagraphs(nil))
	if err != nil {
		t.Fatal(err)
	}
	for key, cut := range f.program.cuts {
		if cut.boundary != bounds[key] {
			t.Fatal("fitting/provenance ordinals diverged", cut.boundary, bounds[key])
		}
	}
	for id := range markers {
		if _, err := f.Boundary(id, BoundaryBefore); err == nil {
			t.Fatal("synthetic resumable cut")
		}
	}
	// IDs are build-local, while descriptors and result storage are independent.
	again, err := BuildLayoutTrees(input, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(trees, again) || trees.Flow.Children[0].Marker == again.Flow.Children[0].Marker {
		t.Fatal("independent build identity/ownership")
	}
}

func TestListAuditConcurrentInvocations(t *testing.T) {
	input := newRenderElement(1, blockDisplay, insideItem(2, newRenderText(3, "words")), outsideItem(4, newRenderText(5, "word")))
	root := buildGroupFixture(t, input)
	fixedStyle := DefaultComputedStyle()
	fixedStyle.Position = PositionFixed
	insets := DefaultFixedStyle()
	insets.Insets.Left, insets.Insets.Top = lenPx(0), lenPx(0)
	fixedStyle.Fixed = &insets
	input.Style = &fixedStyle
	fixedTrees, err := BuildLayoutTrees(input, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	fixedBefore := copyTestTree(fixedTrees.Fixed[0])
	before := copyTestTree(root)
	words := map[NodeID][]float32{3: {24, 24}, 5: {24}}
	// The shared fitter uses concurrency-safe services. Each fake paragraph call
	// gets its own scratch; marker measurement itself is stateless.
	var metrics atomic.Int64
	marker := markerMeasureFunc(func(req MarkerMeasureRequest) (MarkerMetrics, error) { metrics.Add(1); return testMarkerService(req) })
	paragraph := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		return newListFitParagraphs(t, root, words).EnumerateParagraph(ctx, req, yield)
	})
	f, err := NewStructuralFitterWithOptions(root, paragraph, StructuralFitOptions{FontSizePx: 16, Markers: marker})
	if err != nil {
		t.Fatal(err)
	}
	complete := collectFits(t, f, FitRequest{Width: 100, Complete: true})[0]
	frozen := complete.Markers()
	metrics.Store(0)
	const workers = 12
	var wg sync.WaitGroup
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			width := float32(50 + 10*i)
			p := newListFitParagraphs(t, root, words)
			flow, err := FlowLayout(root, markerUsed(t, root, width, 16), p, p, LayoutContext{}, LayoutOptions{Markers: marker})
			if err != nil {
				t.Error(err)
				return
			}
			all := collectFits(t, f, FitRequest{Width: width, Complete: true})
			if len(all) != 1 || len(all[0].Markers()) != 2 || !reflect.DeepEqual(all[0].Markers(), flow.Markers) {
				t.Error("independent fit/flow mismatch")
				return
			}
			widths, err := MeasureIntrinsic(root, ResolveContext{ContainingBlock: Rect{W: width}, FontSizePx: 16}, p, marker)
			if err != nil || widths != (IntrinsicWidths{24, 62}) {
				t.Error("concurrent intrinsic result", widths, err)
				return
			}
			fixed, err := FixedLayout(fixedTrees.Fixed, Rect{W: width, H: 100}, p, p, FixedLayoutOptions{FontSizePx: 16, Markers: marker})
			if err != nil || len(fixed.Markers) != 2 {
				t.Error("concurrent fixed result", fixed, err)
				return
			}
			for id := range fixed.Markers {
				delete(fixed.Markers, id)
			}

			// Result tables and group descriptors are caller-owned, even while other
			// invocations are reading the same tree or immutable fitting program.
			for id := range flow.Markers {
				delete(flow.Markers, id)
			}
			m := all[0].Markers()
			for id := range m {
				delete(m, id)
			}
			groups := slices.Collect(InlineGroups(root))
			groups[0].Markers[0].ID = 0
		}()
	}
	wg.Wait()
	if metrics.Load() != workers*7 {
		t.Fatal("marker cache escaped its invocation", metrics.Load())
	}
	if !reflect.DeepEqual(root, before) || !reflect.DeepEqual(complete.Markers(), frozen) || !reflect.DeepEqual(fixedTrees.Fixed[0], fixedBefore) {
		t.Fatal("concurrent call mutated retained facts")
	}
}

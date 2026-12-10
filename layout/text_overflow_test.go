package layout

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/npillmayer/css-box-layout/text"
)

func overflowTree(t *testing.T, allow bool) *LayoutNode {
	t.Helper()
	n := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderText(2, "code")))
	n.AllowTextOverflow = allow
	return n
}
func overflowService(report func(ParagraphFitRequest) Rect) fitTestService {
	return func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		bounds := report(r)
		ok := yield(ParagraphAlternative{Complete: true, End: ParagraphPosition{Offset: 1}, Extent: InlineExtent{r.Width, 10}, TextBounds: &bounds, Output: &fitTestPayload{Group: r.Group, End: 1, Bytes: []byte("code")}})
		bounds = Rect{X: 999, W: 999} // provider scratch must not escape
		if !ok {
			return FitStopped, nil
		}
		return FitExhausted, nil
	}
}
func TestTextOverflowAllocationAndContentBounds(t *testing.T) {
	for _, allow := range []bool{false, true} {
		for _, bounds := range []Rect{{W: 520, H: 10}, {X: -120, W: 520, H: 10}, {X: -10, W: 530, H: 10}} {
			t.Run(fmt.Sprintf("%v/%v", allow, bounds), func(t *testing.T) {
				root := overflowTree(t, allow)
				service := overflowService(func(r ParagraphFitRequest) Rect {
					if r.AllowTextOverflow != allow || r.Owner != root.BoxID {
						t.Fatal("wrong owner policy", r)
					}
					return bounds
				})
				f, e := NewStructuralFitter(root, service)
				if e != nil {
					t.Fatal(e)
				}
				if out := collectFits(t, f, FitRequest{Width: 400, Height: 9}); len(out) != 0 {
					t.Fatal("height bypass")
				}
				got := collectFits(t, f, FitRequest{Width: 400, Height: 10, IncludeEmpty: true})
				if !allow {
					if len(got) != 1 || got[0].Progress() {
						t.Fatal("strict text overflow accepted")
					}
					return
				}
				a := got[0]
				if !a.Complete() || !a.Progress() || a.Extent() != (InlineExtent{400, 10}) || a.AllocationBounds() != (Rect{W: 400, H: 10}) {
					t.Fatal("allocation enlarged", a.Extent(), a.AllocationBounds())
				}
				if a.ContentBounds() != bounds || a.Geometry()[root.BoxID].Content.W != 400 || a.Geometry()[root.BoxID].Frame.W != 400 {
					t.Fatal("lost content or resized box", a.ContentBounds())
				}
				ps := a.Paragraphs()
				if len(ps) != 1 || ps[0].Extent.W != 400 || ps[0].TextBounds != bounds || !ps[0].AllowTextOverflow {
					t.Fatal(ps)
				}
				ps[0].TextBounds.X = 999
				ps[0].AllowTextOverflow = false
				delete(a.Geometry(), root.BoxID)
				if a.Paragraphs()[0].TextBounds != bounds || a.ContentBounds() != bounds {
					t.Fatal("inspection mutated result")
				}
			})
		}
	}
	// The old whole-scope diagnostic mode still keeps finite text overflow, but
	// cannot turn a finite-height rejection into a selected fragment.
	root := overflowTree(t, false)
	f, _ := NewStructuralFitter(root, overflowService(func(ParagraphFitRequest) Rect { return Rect{X: -20, W: 540, H: 10} }))
	if got := collectFits(t, f, FitRequest{Width: 400, Complete: true}); len(got) != 1 || got[0].ContentBounds() != (Rect{X: -20, W: 540, H: 10}) {
		t.Fatal("complete lost bounds", got)
	}
}

func TestTextOverflowSubDUAndSignedBounds(t *testing.T) {
	excess := math.Nextafter32(1, 2) - 1
	if float64(excess) >= 1.0/49152 {
		t.Fatal("fixture is not below one DU")
	}
	for _, allow := range []bool{false, true} {
		for _, left := range []bool{false, true} {
			root := overflowTree(t, allow)
			b := Rect{W: 1 + excess, H: 10}
			if left {
				b.X = -excess
			}
			f, _ := NewStructuralFitter(root, overflowService(func(ParagraphFitRequest) Rect { return b }))
			got := collectFits(t, f, FitRequest{Width: 1, Height: 10})
			if !allow {
				if len(got) != 0 {
					t.Fatal("small overflow hidden")
				}
				continue
			}
			if len(got) != 1 || got[0].ContentBounds() != b || got[0].AllocationBounds().W != 1 {
				t.Fatal(got)
			}
		}
	}
	// Contained negative margins remain signed; only the text can cross the receiver.
	root, group := fractionalWidthTree(t, 1, Edges{Left: 2, Right: 3}, Edges{Left: 1, Right: 1}, Edges{Left: -3, Right: 4})
	root.Style.Padding.Left = lenPx(10)
	root.Style.Padding.Right = lenPx(10)
	owner := root.Children[0]
	owner.AllowTextOverflow = true
	f, _ := NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect {
		if r.Group != group {
			t.Fatal(r)
		}
		return Rect{X: -20, W: r.Width + 70, H: 10}
	}))
	got := collectFits(t, f, FitRequest{Width: 400, Height: 10})
	if len(got) != 1 {
		t.Fatal("ancestor re-rejected permitted text")
	}
	a := got[0]
	paragraph := a.Paragraphs()[0]
	if a.UsedValues()[owner.BoxID].Margin.Left != -3 || paragraph.X != 10 || a.ContentBounds().X != -10 || a.AllocationBounds().X != 0 {
		t.Fatal("transforms/margins", paragraph, a.ContentBounds(), a.AllocationBounds())
	}
	// The same margin outside the receiver is structural overflow, not text.
	root.Style.Padding.Left = Length{}
	f, _ = NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect { return Rect{W: r.Width + 70, H: 10} }))
	if len(collectFits(t, f, FitRequest{Width: 400, Height: 10})) != 0 {
		t.Fatal("structural negative edge waived")
	}
}

func TestTextOverflowExactOwnerAndIntrinsic(t *testing.T) {
	for _, parent := range []bool{false, true} {
		for _, child := range []bool{false, true} {
			root := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "code"))))
			root.AllowTextOverflow = parent
			root.Children[0].AllowTextOverflow = child
			f, _ := NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect {
				if r.AllowTextOverflow != child {
					t.Fatal("inherited permission")
				}
				return Rect{W: r.Width + 120, H: 10}
			}))
			got := collectFits(t, f, FitRequest{Width: 400, Height: 10})
			if (len(got) == 1) != child {
				t.Fatal("wrong scope", parent, child, len(got))
			}
			widths, e := f.MeasureIntrinsic(context.Background(), IntrinsicRequest{Width: 400}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { return IntrinsicWidths{520, 520}, nil }))
			if e != nil || widths != (IntrinsicWidths{520, 520}) {
				t.Fatal("clamped intrinsic", widths, e)
			}
		}
	}
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "one")), newRenderElement(4, blockDisplay, newRenderText(5, "two"))))
	root.Children[0].AllowTextOverflow = true
	f, _ := NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect { return Rect{W: r.Width + 120, H: 10} }))
	choices := collectFits(t, f, FitRequest{Width: 400, Height: 20})
	if len(choices) != 1 || choices[0].Complete() || len(choices[0].Paragraphs()) != 1 {
		t.Fatal("permission leaked to sibling")
	}
	root.Children[1].Style.Width = lenPx(500)
	f, _ = NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect {
		if r.AllowTextOverflow {
			return Rect{W: r.Width + 120, H: 10}
		}
		return Rect{W: r.Width, H: 10}
	}))
	choices = collectFits(t, f, FitRequest{Width: 400, Height: 20})
	if len(choices) != 1 || choices[0].Complete() {
		t.Fatal("wide sibling accepted")
	}
}

func TestTextOverflowContinuationAndProjection(t *testing.T) {
	root := overflowTree(t, true)
	service := fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if !r.AllowTextOverflow {
			t.Fatal("lost source permission")
		}
		if r.From.Offset > 0 {
			cp := r.Checkpoint.(*fitTestPayload)
			if cp.End != r.From.Offset {
				t.Fatal("wrong checkpoint")
			}
			cp.End = 99
		}
		end := r.From.Offset + 1
		complete := end == 2
		bounds := Rect{X: -20, W: r.Width + 140, H: 10}
		a := ParagraphAlternative{End: ParagraphPosition{Offset: end}, Complete: complete, Extent: InlineExtent{r.Width, 10}, TextBounds: &bounds, Output: &fitTestPayload{End: end}}
		if !complete {
			a.Checkpoint = &fitTestPayload{End: end}
		}
		if !yield(a) {
			return FitStopped, nil
		}
		bounds.W = 999
		return FitExhausted, nil
	})
	f, _ := NewStructuralFitter(root, service)
	root.AllowTextOverflow = false // detached source snapshot
	first := collectFits(t, f, FitRequest{Width: 400, Height: 10})[0]
	before := first.ContentBounds()
	if got := collectFits(t, f, FitRequest{Width: 300, Height: 9, Continuation: first.Continuation(), IncludeEmpty: true}); len(got) != 1 || got[0].Progress() {
		t.Fatal("failed attempt consumed suffix")
	}
	suffix := collectFits(t, f, FitRequest{Width: 300, Height: 10, Continuation: first.Continuation()})[0]
	if !suffix.Complete() || suffix.Paragraphs()[0].From.Offset != 1 || suffix.ContentBounds().W != 440 || first.ContentBounds() != before {
		t.Fatal("changed-width continuation")
	}
	from, e := first.Continuation().ParagraphChild(root.Children[0].BoxID)
	if e != nil {
		t.Fatal(e)
	}
	detached, e := NewStructuralFitterFrom(from, service, StructuralFitOptions{})
	if e != nil {
		t.Fatal(e)
	}
	last := collectFits(t, detached, FitRequest{Width: 200, Height: 10, Continuation: from})[0]
	if !last.Complete() || len(last.Geometry()) != 0 || last.ContentBounds() != (Rect{X: -20, W: 340, H: 10}) || last.Paragraphs()[0].Owner != root.BoxID {
		t.Fatal("paragraph projection lost bounds")
	}
	root.AllowTextOverflow = true
	whole, e := NewParagraphContinuation(root)
	if e != nil {
		t.Fatal(e)
	}
	detached, e = NewStructuralFitterFrom(whole, service, StructuralFitOptions{})
	if e != nil {
		t.Fatal(e)
	}
	if got := collectFits(t, detached, FitRequest{Width: 200, Height: 10, Continuation: whole}); len(got) != 1 || !got[0].Paragraphs()[0].AllowTextOverflow {
		t.Fatal("whole paragraph scope")
	}
	// Block projection also keeps the exact owner's permission; no service called.
	parent := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "code"))))
	child := parent.Children[0]
	child.AllowTextOverflow = true
	pf, _ := NewStructuralFitter(parent, service)
	start := collectFits(t, pf, FitRequest{Width: 400, Height: 0, IncludeEmpty: true})[0]
	bc, e := start.Continuation().BlockChild(child.BoxID)
	if e != nil {
		t.Fatal(e)
	}
	bf, _ := NewStructuralFitterFrom(bc, service, StructuralFitOptions{})
	if got := collectFits(t, bf, FitRequest{Width: 200, Height: 10, Continuation: bc}); len(got) != 1 || got[0].ContentBounds().W != 340 {
		t.Fatal("block projection")
	}
}

func TestTextOverflowAtomicIsolation(t *testing.T) {
	for _, innerPermission := range []bool{false, true} {
		atom := newRenderElement(2, inlineBlockDisplay, newRenderText(3, "inside"))
		atom.Style = &ComputedStyle{Width: lenPx(100)}
		root := buildGroupFixture(t, newRenderElement(1, blockDisplay, atom))
		root.AllowTextOverflow = true
		child := root.Children[0].Children[0]
		child.AllowTextOverflow = innerPermission
		service := fitTestService(func(_ context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
			b := Rect{W: r.Width + 120, H: 10}
			a := ParagraphAlternative{Complete: true, End: ParagraphPosition{Offset: 1}, Extent: InlineExtent{r.Width, 10}, TextBounds: &b, Output: &fitTestPayload{}}
			if len(r.Atomics) > 0 {
				a.Atomics = []AtomicPlacement{{BoxID: r.Atomics[0].BoxID, X: 10}}
			}
			if !yield(a) {
				return FitStopped, nil
			}
			return FitExhausted, nil
		})
		f, e := NewStructuralFitter(root, service)
		if e != nil {
			t.Fatal(e)
		}
		got := collectFits(t, f, FitRequest{Width: 400, Height: 10})
		if (len(got) == 1) != innerPermission {
			t.Fatal("outer permission leaked into atomic", innerPermission, len(got))
		}
		if innerPermission {
			ps := got[0].Atomics()[0].Paragraphs()
			if len(ps) != 1 || !ps[0].AllowTextOverflow || ps[0].TextBounds.W != 220 {
				t.Fatal(ps)
			}
		}
		// Width-hidden structural overflow remains visible to geometry validation.
		child.Style.Width = lenPx(500)
		f, _ = NewStructuralFitter(root, service)
		if len(collectFits(t, f, FitRequest{Width: 400, Height: 10})) != 0 {
			t.Fatal("oversized atomic waived")
		}
	}
}

func TestTextOverflowDoesNotWaiveMarkers(t *testing.T) {
	for _, inside := range []bool{false, true} {
		input := outsideItem(1, newRenderText(2, "word"))
		if inside {
			input = insideItem(1, newRenderText(2, "word"))
		}
		root := buildGroupFixture(t, input)
		root.AllowTextOverflow = true
		p := newListFitParagraphs(t, root, map[NodeID][]float32{2: {1}})
		f, e := NewStructuralFitterWithOptions(root, p, listFitOptions(p))
		if e != nil {
			t.Fatal(e)
		}
		// Outside markers cross the left edge; inside marker advance exceeds 1px.
		if got := collectFits(t, f, FitRequest{Width: 1, Height: 100, IncludeEmpty: true}); len(got) != 1 || got[0].Progress() {
			t.Fatal("marker overflow waived", inside, got)
		}
	}
}

func TestTextOverflowValidationAndFailureIsolation(t *testing.T) {
	root := overflowTree(t, true)
	var report = Rect{W: 520, H: 10}
	boom := errors.New("late backend failure")
	fail := false
	base := overflowService(func(ParagraphFitRequest) Rect { return report })
	service := fitTestService(func(ctx context.Context, r ParagraphFitRequest, y func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if fail {
			return FitFailed, boom
		}
		return base(ctx, r, y)
	})
	f, _ := NewStructuralFitter(root, service)
	saved := collectFits(t, f, FitRequest{Width: 400, Height: 10})[0]
	for _, b := range []Rect{{W: -1}, {X: float32(math.NaN())}, {W: float32(math.Inf(1))}, {X: math.MaxFloat32, W: math.MaxFloat32}, {W: 1, Y: -1, H: 1}, {W: 1, Y: 1, H: 10}} {
		report = b
		status, e := f.Enumerate(context.Background(), FitRequest{Width: 400, Height: 10}, func(FitAlternative) bool { t.Fatal("invalid bounds published"); return true })
		var located *FitError
		if status != FitFailed || !errors.Is(e, ErrFitProtocol) || !errors.As(e, &located) || located.Box != root.Children[0].BoxID {
			t.Fatal(status, e)
		}
	}
	fail = true
	status, e := f.Enumerate(context.Background(), FitRequest{Width: 400, Height: 10}, func(FitAlternative) bool { return true })
	if status != FitFailed || !errors.Is(e, boom) || saved.ContentBounds() != (Rect{W: 520, H: 10}) {
		t.Fatal("failure invalidated output")
	}
	fail = false
	report = Rect{W: 520, H: 10}
	if len(collectFits(t, f, FitRequest{Width: 400, Height: 10})) != 1 {
		t.Fatal("retry failed")
	}
	root.Children[0].AllowTextOverflow = true
	if _, e := NewStructuralFitter(root, service); !errors.Is(e, ErrInvalidFit) {
		t.Fatal("inline group granted owner permission", e)
	}
}

func TestTextOverflowConcurrentSnapshots(t *testing.T) {
	root := overflowTree(t, true)
	f, _ := NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect { return Rect{X: -1, W: r.Width + 2, H: 10} }))
	root.AllowTextOverflow = false
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for _, w := range []float32{1, 100, 400} {
				var got []FitAlternative
				status, e := f.Enumerate(context.Background(), FitRequest{Width: w, Height: 10}, func(a FitAlternative) bool { got = append(got, a); return true })
				if status != FitExhausted || e != nil || len(got) != 1 {
					t.Error(status, e)
					return
				}
				if got[0].ContentBounds() != (Rect{X: -1, W: w + 2, H: 10}) {
					t.Error("shared bounds scratch")
				}
			}
		})
	}
	wg.Wait()
}

// Whitespace projection belongs to the caller. Neither a pre-styled owner nor
// an inline pre descendant silently changes finite fitting in the core builder.
func TestTextOverflowExplicitPolicyAndFlow(t *testing.T) {
	for _, inlinePre := range []bool{false, true} {
		source := newRenderElement(1, blockDisplay, newRenderText(2, "code"))
		target := source
		if inlinePre {
			target = newRenderElement(3, inlineDisplay, newRenderText(2, "code"))
			source = newRenderElement(1, blockDisplay, target)
		}
		style := DefaultComputedStyle()
		style.WhiteSpace = text.WhiteSpacePre
		target.Style = &style
		root := buildGroupFixture(t, source)
		if root.AllowTextOverflow {
			t.Fatal("builder inferred permission")
		}
		f, err := NewStructuralFitter(root, overflowService(func(r ParagraphFitRequest) Rect {
			if r.AllowTextOverflow {
				t.Fatal("implicit policy in paragraph request")
			}
			return Rect{W: r.Width + 120, H: 10}
		}))
		if err != nil {
			t.Fatal(err)
		}
		if got := collectFits(t, f, FitRequest{Width: 400, Height: 10}); len(got) != 0 {
			t.Fatal("style silently admitted overflow")
		}
	}
	for _, allow := range []bool{false, true} {
		root := overflowTree(t, allow)
		used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 400}})
		if err != nil {
			t.Fatal(err)
		}
		calls := 0
		bounds := Rect{X: -20, W: 540, H: 10}
		out, err := FlowLayout(root, used, resultFunc(func(r InlineRequest) (InlineResult, error) {
			calls++
			if r.AllowTextOverflow != allow || r.OwnerID != root.BoxID {
				t.Fatal("flow policy", r)
			}
			return InlineResult{Extent: InlineExtent{400, 10}, TextBounds: &bounds}, nil
		}), nil, LayoutContext{}, LayoutOptions{})
		if err != nil || calls != 1 || out.Geometry[root.BoxID].Content != (Rect{W: 400, H: 10}) {
			t.Fatal("flow allocation", out, err)
		}
		// Selected replay preserves the copied report without a paragraph service.
		frozen := fitReplay{paragraphs: map[BoxID]ParagraphFragment{root.Children[0].BoxID: {Extent: InlineExtent{400, 10}, TextBounds: bounds, AllowTextOverflow: allow}}}
		req := InlineRequest{Group: root.Children[0], OwnerID: root.BoxID, AllowTextOverflow: allow}
		a, err := frozen.LayoutInline(req)
		if err != nil || *a.TextBounds != bounds {
			t.Fatal(a, err)
		}
		a.TextBounds.X = 999
		again, err := frozen.LayoutInline(req)
		if err != nil || *again.TextBounds != bounds {
			t.Fatal("replay borrowed mutable bounds")
		}
		bounds.H = 11
		out, err = FlowLayout(root, used, resultFunc(func(InlineRequest) (InlineResult, error) {
			return InlineResult{Extent: InlineExtent{400, 10}, TextBounds: &bounds}, nil
		}), nil, LayoutContext{}, LayoutOptions{})
		if err == nil || out != nil {
			t.Fatal("flow accepted text outside allocated height")
		}
	}
}

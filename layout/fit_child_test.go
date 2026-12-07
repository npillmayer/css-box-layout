package layout

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
)

func TestFitBlockChildExactProjectionAndBoundary(t *testing.T) {
	root, groups, material := fitTestTree(t)
	f, err := NewStructuralFitter(root, fitTestParagraphs(material))
	if err != nil {
		t.Fatal(err)
	}
	prefix := collectFits(t, f, FitRequest{Width: 2, Height: 1})[0]
	if fitText(prefix) != "ab" {
		t.Fatal("prefix", fitText(prefix))
	}
	child := root.Children[0].BoxID
	from, err := prefix.Continuation().BlockChild(child)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := NewStructuralFitterFrom(from, fitTestParagraphs(material), StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	part := collectFits(t, cf, FitRequest{Width: 1, Height: 1, Continuation: from})[0]
	if fitText(part) != "c" || part.Complete() {
		t.Fatal("projected prefix", fitText(part))
	}
	last := collectFits(t, cf, FitRequest{Width: 10, Height: 100, Continuation: part.Continuation()})[0]
	if fitText(last) != "de" || !last.Complete() {
		t.Fatal("child end consumed sibling", fitText(last))
	}
	if _, exists := last.Geometry()[root.BoxID]; exists {
		t.Fatal("child output retained parent geometry")
	}
	for _, a := range []FitAlternative{part, last} {
		if a.Geometry()[child].RelativeTo != 0 {
			t.Fatal("root geometry still relative to parent")
		}
	}
	// Reusing the original checkpoint still produces the complete parent suffix.
	if got := fitText(collectFits(t, f, FitRequest{Width: 10, Height: 100, Continuation: prefix.Continuation()})[0]); got != "cdefgh" {
		t.Fatal("projection changed parent", got)
	}
	if got := fitText(collectFits(t, cf, FitRequest{Width: 10, Height: 100, Continuation: from})[0]); got != "cde" {
		t.Fatal("reuse changed child", got)
	}
	// Rebind only the exact program, never a source-equivalent fresh fitter.
	plain, _ := NewStructuralFitter(root.Children[0], fitTestParagraphs(material))
	for _, wrong := range []*StructuralFitter{f, plain} {
		_, err := wrong.Enumerate(t.Context(), FitRequest{Width: 10, Height: 100, Continuation: from}, func(FitAlternative) bool { return true })
		if !errors.Is(err, ErrInvalidFit) {
			t.Fatal("foreign program accepted", err)
		}
	}
	for _, bad := range []BoxID{root.BoxID, groups[0].Group.BoxID, 99999} {
		if got, err := prefix.Continuation().BlockChild(bad); got.Valid() || !errors.Is(err, ErrInvalidFit) {
			t.Fatal("nonchild accepted", bad, got, err)
		}
	}
	if got, err := last.Continuation().BlockChild(groups[0].Owner.BoxID); got.Valid() || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("consumed child extracted", got, err)
	}
	if got, err := (FitContinuation{}).BlockChild(child); got.Valid() || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("zero continuation accepted")
	}
}

func TestFitBlockChildUntouchedOpeningAndInheritedFont(t *testing.T) {
	root, groups, material := fitTestTree(t)
	style := DefaultComputedStyle()
	style.FontSizePx = 12
	root.Style = &style
	childStyle := DefaultComputedStyle()
	childStyle.Padding.Left = lenEm(1)
	root.Children[0].Style = &childStyle
	f, err := NewStructuralFitter(root, fitTestParagraphs(material))
	if err != nil {
		t.Fatal(err)
	}
	stop, _ := f.Boundary(groups[0].Group.BoxID, BoundaryBefore)
	start := collectFits(t, f, FitRequest{Width: 100, Height: 0, Stop: stop})[0].Continuation()
	// Stop opened the child without consuming its opening edges.
	from, err := start.BlockChild(root.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := NewStructuralFitterFrom(from, fitTestParagraphs(material), StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	all := collectFits(t, cf, FitRequest{Width: 100, Height: 100, Continuation: from})[0]
	if !all.Complete() || fitText(all) != "abcde" || all.UsedValues()[root.Children[0].BoxID].Padding.Left != 12 || !all.Containers()[0].First {
		t.Fatal("lost opening or inherited source font", all.UsedValues(), all.Containers())
	}
	// Extract a later untouched sibling without the current paragraph checkpoint.
	later, err := start.BlockChild(root.Children[1].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	lf, _ := NewStructuralFitterFrom(later, fitTestParagraphs(material), StructuralFitOptions{})
	if got := fitText(collectFits(t, lf, FitRequest{Width: 100, Height: 100, Continuation: later})[0]); got != "fgh" {
		t.Fatal("later child inherited another child's checkpoint", got)
	}
	groupRoot, _ := twoFitAtomics(t)
	gf, _ := NewStructuralFitter(groupRoot, fitAtomicParagraphs(nil))
	boundary, _ := gf.Boundary(groupRoot.BoxID, BoundaryBefore)
	initial := collectFits(t, gf, FitRequest{Width: 100, Height: 0, Stop: boundary})[0].Continuation()
	if got, err := initial.BlockChild(groupRoot.Children[0].BoxID); got.Valid() || !errors.Is(err, ErrUnsupportedFit) {
		t.Fatal("paragraph extraction accepted", got, err)
	}
}

func TestFitBlockChildPreservesAcceptedAtomics(t *testing.T) {
	a := newRenderElement(3, inlineBlockDisplay, newRenderText(4, "first"))
	b := newRenderElement(5, inlineBlockDisplay, newRenderText(6, "second"))
	style := DefaultComputedStyle()
	style.Width = lenPct(.5)
	a.Style, b.Style = &style, &style
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay,
		newRenderElement(2, blockDisplay, a, b), newRenderElement(7, blockDisplay, newRenderText(8, "last"))))
	groups := slices.Collect(InlineGroups(root))
	counts := map[BoxID]int{}
	resuming := false
	service := fitAtomicParagraphs(func(req ParagraphFitRequest) {
		counts[req.Owner]++
		if resuming && req.Group == groups[0].Group.BoxID {
			if !req.Atomics[0].Consumed || req.Atomics[0].BorderWidth != 50 || req.Atomics[1].Consumed || req.Atomics[1].BorderWidth != 40 {
				t.Fatal("projected atomic state", req.Atomics)
			}
		}
	})
	f, err := NewStructuralFitter(root, service)
	if err != nil {
		t.Fatal(err)
	}
	first := collectFits(t, f, FitRequest{Width: 100, Height: 10})[0]
	before := first.Geometry()
	calls := map[BoxID]int{}
	for k, v := range counts {
		calls[k] = v
	}
	from, err := first.Continuation().BlockChild(root.Children[0].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := NewStructuralFitterFrom(from, service, StructuralFitOptions{})
	if err != nil || !reflect.DeepEqual(counts, calls) {
		t.Fatal("projection executed services", err)
	}
	resuming = true
	last := collectFits(t, cf, FitRequest{Width: 80, Height: 100, Continuation: from})[0]
	if !last.Complete() || len(last.Atomics()) != 1 || last.Atomics()[0].Item().BorderWidth != 40 {
		t.Fatal("scoped atomic completion", last.Atomics())
	}
	if counts[groups[1].Owner.BoxID] != 1 || counts[groups[2].Owner.BoxID] != 2 || !reflect.DeepEqual(first.Geometry(), before) {
		t.Fatal("consumed atomic was relaid or old output changed", counts)
	}
	for _, absent := range []BoxID{root.BoxID, root.Children[1].BoxID, groups[1].Owner.BoxID} {
		if _, ok := last.Geometry()[absent]; ok {
			t.Fatal("unselected source republished", absent)
		}
	}
	// Interrupted calls may not alter the retained checkpoint.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = cf.Enumerate(ctx, FitRequest{Width: 80, Height: 100, Continuation: from}, func(FitAlternative) bool { return true })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

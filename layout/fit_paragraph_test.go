package layout

import (
	"errors"
	"reflect"
	"testing"
)

func TestFitParagraphScopeWholeAndContinued(t *testing.T) {
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay,
		newRenderElement(2, blockDisplay, newRenderText(3, "abcde")),
		newRenderElement(4, blockDisplay, newRenderText(5, "fgh"))))
	owner := root.Children[0]
	group := owner.Children[0].BoxID
	material := map[BoxID]string{group: "abcde"}
	style := DefaultComputedStyle()
	style.Width, style.Padding.Left, style.Border.Top = lenPx(2), lenPx(4), lenPx(3)
	owner.Style = &style
	original := copyTestTree(root)
	whole, err := NewParagraphContinuation(owner)
	if err != nil || whole.Info().Next != group || whole.Info().Paragraph != (ParagraphPosition{}) {
		t.Fatal("whole paragraph", whole.Info(), err)
	}
	f, err := NewStructuralFitterFrom(whole, fitTestParagraphs(material), StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	first := collectFits(t, f, FitRequest{Width: 2, Height: 1, Continuation: whole})[0]
	if fitText(first) != "ab" || first.Complete() || len(first.Containers()) != 0 || len(first.Geometry()) != 0 {
		t.Fatal("paragraph width/decorations", fitText(first), first.Geometry())
	}
	if _, ok := first.UsedValues()[owner.BoxID]; ok {
		t.Fatal("owner used values escaped")
	}
	part := collectFits(t, f, FitRequest{Width: 1, Height: 1, Continuation: first.Continuation()})[0]
	last := collectFits(t, f, FitRequest{Width: 20, Height: 100, Continuation: part.Continuation()})[0]
	if fitText(part) != "c" || fitText(last) != "de" || !last.Complete() {
		t.Fatal("paragraph scope or exact remainder", fitText(part), fitText(last))
	}
	for _, a := range []FitAlternative{first, part, last} {
		p := a.Paragraphs()[0]
		if p.Group != group || p.Owner != owner.BoxID || p.X != 0 || p.Y != 0 {
			t.Fatal("paragraph source/coordinates", p)
		}
	}
	// Zero continuation starts at the group, not the private envelope.
	empty := collectFits(t, f, FitRequest{Width: 2, Height: 0, IncludeEmpty: true})[0]
	if empty.Progress() || empty.End().Info().Next != group {
		t.Fatal("no-fit endpoint", empty.End().Info())
	}
	before, _ := f.Boundary(group, BoundaryBefore)
	after, _ := f.Boundary(group, BoundaryAfter)
	if before.Info().Root != group || before.Info().Order != 1 || after.Info().Root != group {
		t.Fatal("paragraph boundaries", before.Info(), after.Info())
	}
	if _, err := f.Boundary(owner.BoxID, BoundaryBefore); !errors.Is(err, ErrInvalidFit) {
		t.Fatal("private envelope boundary", err)
	}
	if !reflect.DeepEqual(root, original) {
		t.Fatal("source changed")
	}
	// Project an exact checkpoint from a normal block fit, including its edges.
	parent, _ := NewStructuralFitter(owner, fitTestParagraphs(material))
	prefix := collectFits(t, parent, FitRequest{Width: 6, Height: 4})[0]
	continued, err := prefix.Continuation().ParagraphChild(group)
	if err != nil {
		t.Fatal(err)
	}
	cf, _ := NewStructuralFitterFrom(continued, fitTestParagraphs(material), StructuralFitOptions{})
	if got := collectFits(t, cf, FitRequest{Width: 20, Height: 1, Continuation: continued})[0]; fitText(got) != "cde" || !got.Complete() {
		t.Fatal("projected paragraph", fitText(got))
	}
	if got, err := last.Continuation().ParagraphChild(group); got.Valid() || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("paragraph is not its own child", got, err)
	}
	complete := collectFits(t, parent, FitRequest{Width: 6, Height: 100})[0]
	if got, err := complete.Continuation().ParagraphChild(group); got.Valid() || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("consumed paragraph", got, err)
	}
	for _, bad := range []*LayoutNode{nil, root, owner.Children[0]} {
		if got, err := NewParagraphContinuation(bad); got.Valid() || !errors.Is(err, ErrInvalidFit) {
			t.Fatal("invalid paragraph owner", got, err)
		}
	}
}

func TestFitParagraphScopeAcceptedAtomics(t *testing.T) {
	root, groups := twoFitAtomics(t)
	counts := map[BoxID]int{}
	service := fitAtomicParagraphs(func(req ParagraphFitRequest) {
		counts[req.Owner]++
		if req.Group == groups[0].Group.BoxID && req.From.Offset > 0 {
			if !req.Atomics[0].Consumed || req.Atomics[0].BorderWidth != 50 || req.Atomics[1].Consumed || req.Atomics[1].BorderWidth != 40 {
				t.Fatal("exact accepted atomic state", req.Atomics)
			}
		}
	})
	f, _ := NewStructuralFitter(root, service)
	first := collectFits(t, f, FitRequest{Width: 100, Height: 10})[0]
	from, err := first.Continuation().ParagraphChild(groups[0].Group.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	cf, _ := NewStructuralFitterFrom(from, service, StructuralFitOptions{})
	if counts[root.BoxID] != 1 {
		t.Fatal("extraction called backend")
	}
	last := collectFits(t, cf, FitRequest{Width: 80, Height: 10, Continuation: from})[0]
	if !last.Complete() || len(last.Atomics()) != 1 || last.Atomics()[0].Item().BorderWidth != 40 || counts[groups[1].Owner.BoxID] != 1 {
		t.Fatal("atomic projection/reflow", counts)
	}
	geometry := last.Geometry()
	if _, ok := geometry[root.BoxID]; ok {
		t.Fatal("paragraph owner geometry published")
	}
	if geometry[groups[2].Owner.BoxID].RelativeTo != 0 {
		t.Fatal("atomic must be relative to receiver")
	}
	for _, g := range geometry {
		if g.RelativeTo != 0 {
			if _, ok := geometry[g.RelativeTo]; !ok {
				t.Fatal("dangling coordinate reference", g)
			}
		}
	}
}

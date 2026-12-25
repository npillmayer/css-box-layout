package layout

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
)

// Match keepFixture's material and dimensions using ordinary render nodes.
// The second paragraph spans two text leaves and an inline style boundary.
func authoredKeepFixture(t *testing.T, keeps ...ParagraphKeep) (*LayoutNode, []InlineGroup, fitTestService) {
	t.Helper()
	host := newRenderElement(2, blockDisplay,
		newRenderElement(3, blockDisplay, newRenderText(4, "HH")),
		newRenderElement(5, blockDisplay, newRenderText(6, "12"),
			newRenderElement(7, inlineDisplay, newRenderText(8, "34"))),
		newRenderElement(9, blockDisplay, newRenderText(10, "abcd")),
		newRenderElement(11, blockDisplay, newRenderText(12, "XYZ")))
	style := DefaultComputedStyle()
	style.Padding, style.Border = edges(lenPx(16)), edges(lenPx(1))
	host.Style = &style
	for _, owner := range host.ChildrenNodes[1:] {
		s := DefaultComputedStyle()
		s.Margin.Top = lenPx(4)
		owner.Style = &s
	}
	root := buildGroupFixture(t, newRenderElement(1, blockDisplay,
		newRenderElement(13, blockDisplay, newRenderText(14, "A")),
		host, newRenderElement(15, blockDisplay, newRenderText(16, "B"))))
	if len(keeps) != 0 {
		kept, err := WithParagraphKeeps(root.Children[1], keeps)
		if err != nil {
			t.Fatal(err)
		}
		root.Children[1] = kept
	}
	groups := slices.Collect(InlineGroups(root))
	material := make(map[BoxID]string)
	for i, body := range []string{"A", "HH", "1234", "abcd", "XYZ", "B"} {
		material[groups[i].Group.BoxID] = body
	}
	return root, groups, fitTestParagraphs(material)
}

// Use the same expected prefixes, heights and exact resumption checks as
// the generated fixture. Only the construction of the owners differs.
func TestAuthoredParagraphKeep(t *testing.T) {
	for _, tc := range []struct {
		name  string
		check func(*testing.T, keepTreeBuilder)
	}{
		{"every prefix", checkKeepEveryPrefix},
		{"defer and close", checkKeepDeferAndClose},
		{"closing ancestors", checkKeepClosingAncestors},
		{"boundaries", checkKeepBoundaries},
		{"child scopes", checkKeepChildScopes},
		{"complete choices", checkKeepCompleteChoices},
		{"interrupted", checkKeepInterrupted},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.check(t, authoredKeepFixture) })
	}
}

func TestAuthoredParagraphKeepCopy(t *testing.T) {
	root, _, service := authoredKeepFixture(t)
	host := root.Children[1]
	before := copyTestTree(root)
	keeps := []ParagraphKeep{{0, 2}}
	kept, err := WithParagraphKeeps(host, keeps)
	if err != nil {
		t.Fatal(err)
	}
	if kept == host || kept.BoxID != host.BoxID || kept.NodeID != host.NodeID ||
		kept.Style != host.Style || !slices.Equal(kept.Children, host.Children) {
		t.Fatal("expected a private host sharing the original paragraph owners")
	}
	keeps[0] = ParagraphKeep{2, 4}
	// Temporarily change a slot in the returned slice, without editing
	// any of the shared descendants.
	kept.Children[0] = nil
	if !reflect.DeepEqual(root, before) {
		t.Fatal("declaring keeps changed the original tree or aliased its child slice")
	}
	kept.Children[0] = host.Children[0]
	// One byte per line. The flat host can break inside either paragraph.
	req := FitRequest{Width: 35, Height: 27}
	checkFitTexts(t, keepFitter(t, root, service), req, "AHH123", "AHH12", "AHH1", "AHH", "AH", "A")
	trial := *root
	trial.Children = slices.Clone(root.Children)
	trial.Children[1] = kept
	f := keepFitter(t, &trial, service)
	clear(kept.Children)
	checkFitTexts(t, f, req, "A")
	req.Height++
	checkFitTexts(t, f, req, "AHH1234", "A")
	if !reflect.DeepEqual(root, before) {
		t.Fatal("fitting changed the original tree")
	}
}

func TestAuthoredParagraphKeepEmptyOwner(t *testing.T) {
	// The empty first paragraph has zero height but occupies an ordinal.
	// A markerless list item is an ordinary block for this purpose.
	host := buildGroupFixture(t, newRenderElement(1, flowRootDisplay,
		markerlessItem(2, ListPositionOutside),
		newRenderElement(3, blockDisplay, newRenderText(4, "xy"))))
	groups := slices.Collect(InlineGroups(host))
	service := fitTestParagraphs(map[BoxID]string{groups[1].Group.BoxID: "xy"})
	plain, err := WithParagraphKeeps(host, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := FitRequest{Width: 1, Height: 1}
	checkFitTexts(t, keepFitter(t, plain, service), req, "x", "")
	kept, err := WithParagraphKeeps(plain, []ParagraphKeep{{0, 2}})
	if err != nil {
		t.Fatal(err)
	}
	f := keepFitter(t, kept, service)
	checkFitTexts(t, f, req)
	req.Height = 2
	all := checkFitTexts(t, f, req, "xy")
	if !all[0].Complete() || len(all[0].Paragraphs()) != 2 {
		t.Fatal("empty owner disappeared from the complete keep")
	}
}

func TestAuthoredParagraphKeepInvalid(t *testing.T) {
	reject := func(t *testing.T, host *LayoutNode, keeps []ParagraphKeep) {
		t.Helper()
		var id BoxID
		if host != nil {
			id = host.BoxID
		}
		got, err := WithParagraphKeeps(host, keeps)
		var detail *FitError
		if got != nil || !errors.Is(err, ErrInvalidFit) || !errors.As(err, &detail) || detail.Box != id {
			t.Fatalf("expected no copy and invalid fit at host %d, got %v", id, err)
		}
	}
	pair := []ParagraphKeep{{0, 2}}
	reject(t, nil, pair)
	generated, _, _ := keepFixture(t)
	reject(t, generated.Children[1], pair)
	kept, _, _ := authoredKeepFixture(t, pair...)
	reject(t, kept.Children[1], []ParagraphKeep{{2, 4}})
	reject(t, kept.Children[1], nil)
	for _, marked := range []*RenderNode{insideItem(2), outsideItem(2)} {
		host := buildGroupFixture(t, newRenderElement(1, blockDisplay, marked))
		reject(t, host, []ParagraphKeep{{0, 1}})
	}

	// Damage the public tree both before declaration and after it. The
	// latter is a nested host, so the error must identify it within root.
	for _, tc := range []struct {
		name   string
		change func(*LayoutNode)
	}{
		{"anonymous host", func(h *LayoutNode) { h.Box = BoxAnonymousBlock }},
		{"inline host", func(h *LayoutNode) { h.Box = BoxInline }},
		{"positioned host", func(h *LayoutNode) { h.Style.Position = PositionFixed }},
		{"missing host source", func(h *LayoutNode) { h.NodeID = 0 }},
		{"replaced host", func(h *LayoutNode) { h.Replaced = &ReplacedContent{} }},
		{"shortened host", func(h *LayoutNode) { h.Children = h.Children[:1] }},
		{"nil owner", func(h *LayoutNode) { h.Children[1] = nil }},
		{"duplicate owner", func(h *LayoutNode) { h.Children[1] = h.Children[0] }},
		{"mixed owners", func(h *LayoutNode) { h.Children[3] = generated.Children[1].Children[3] }},
		{"table owner", func(h *LayoutNode) { h.Children[1].Box = BoxTable }},
		{"custom owner", func(h *LayoutNode) { h.Children[1].Box = BoxCustom }},
		{"missing owner source", func(h *LayoutNode) { h.Children[1].NodeID = 0 }},
		{"missing owner identity", func(h *LayoutNode) { h.Children[1].BoxID = 0 }},
		{"replaced owner", func(h *LayoutNode) { h.Children[1].Replaced = &ReplacedContent{} }},
		{"marker", func(h *LayoutNode) { h.Children[1].Marker = &MarkerOccurrence{} }},
		{"missing group", func(h *LayoutNode) { h.Children[1].Children = nil }},
		{"nil group", func(h *LayoutNode) { h.Children[1].Children[0] = nil }},
		{"shared group", func(h *LayoutNode) { h.Children[1].Children[0] = h.Children[0].Children[0] }},
		{"wrong group", func(h *LayoutNode) { h.Children[1].Children[0].Box = BoxInline }},
		{"nonanonymous group", func(h *LayoutNode) { h.Children[1].Children[0].NodeID = 42 }},
		{"multiple groups", func(h *LayoutNode) {
			h.Children[1].Children = append(h.Children[1].Children, h.Children[0].Children[0])
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _, service := authoredKeepFixture(t)
			host := root.Children[1]
			bad := copyTestTree(host)
			tc.change(bad)
			reject(t, bad, pair)
			kept, err := WithParagraphKeeps(host, pair)
			if err != nil {
				t.Fatal(err)
			}
			root.Children[1] = kept
			tc.change(kept)
			f, err := NewStructuralFitter(root, service)
			var detail *FitError
			if f != nil || !errors.Is(err, ErrInvalidFit) || !errors.As(err, &detail) || detail.Box != host.BoxID {
				t.Fatalf("expected invalid snapshot at host %d, got %v", host.BoxID, err)
			}
			if tc.name == "marker" && !errors.Is(err, ErrInvalidList) {
				t.Fatalf("lost the original marker error: %v", err)
			}
			if f, err := NewStructuralFitter(kept, service); f != nil || !errors.Is(err, ErrInvalidFit) ||
				!errors.As(err, &detail) || detail.Box != host.BoxID {
				t.Fatalf("expected invalid snapshot at standalone host %d, got %v", host.BoxID, err)
			}
		})
	}
}

func TestAuthoredParagraphKeepInvalidRanges(t *testing.T) {
	root, _, service := authoredKeepFixture(t)
	host := root.Children[1]
	for _, ranges := range [][]ParagraphKeep{
		{{-1, 1}}, {{1, 1}}, {{3, 2}}, {{0, 5}}, {{0, 2}, {1, 4}}, {{2, 3}, {0, 1}},
	} {
		if got, err := WithParagraphKeeps(host, ranges); got != nil || !errors.Is(err, ErrInvalidFit) {
			t.Fatalf("invalid ranges %v produced %v, %v", ranges, got, err)
		}
		kept, err := WithParagraphKeeps(host, []ParagraphKeep{{0, 2}})
		if err != nil {
			t.Fatal(err)
		}
		kept.paragraphKeeps = ranges
		root.Children[1] = kept
		f, err := NewStructuralFitter(root, service)
		var detail *FitError
		if f != nil || !errors.Is(err, ErrInvalidFit) || !errors.As(err, &detail) || detail.Box != host.BoxID {
			t.Fatalf("snapshot accepted ranges %v or lost the host: %v", ranges, err)
		}
	}
}

func TestAuthoredParagraphKeepOffers(t *testing.T) {
	root, groups, base := authoredKeepFixture(t, ParagraphKeep{0, 2})
	host := root.Children[1]
	req := FitRequest{Width: 35, Height: 27, IncludeEmpty: true}
	for _, tc := range []struct {
		name  string
		cause error
	}{
		{"malformed partial", ErrFitProtocol},
		{"work limit", ErrWorkLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := t.Context()
			if tc.cause == ErrWorkLimit {
				// Enter host, enter owner, visit group. The first partial
				// offer must charge another step even though it cannot win.
				ctx = WithWorkLimit(ctx, 3)
			}
			offered := false
			service := fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				if r.Complete || r.Height != req.Height || r.Width != 1 || r.Group != groups[1].Group.BoxID {
					t.Fatalf("expected the first paragraph at the finite receiver, got %+v", r)
				}
				return base(ctx, r, func(a ParagraphAlternative) bool {
					offered = !a.Complete
					if tc.cause == ErrFitProtocol && !a.Complete {
						a.Checkpoint = nil
					}
					return yield(a)
				})
			})
			f := keepFitter(t, host, service)
			status, err := f.Enumerate(ctx, req, func(FitAlternative) bool {
				t.Fatal("published a choice after a failed paragraph offer")
				return false
			})
			var detail *FitError
			if !offered || status != FitFailed || !errors.Is(err, tc.cause) || !errors.As(err, &detail) || detail.Box != groups[1].Group.BoxID {
				t.Fatalf("expected %v at first group, got %v, %v", tc.cause, status, err)
			}
		})
	}
}

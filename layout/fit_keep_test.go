package layout

import (
	"context"
	"errors"
	"math"
	"slices"
	"testing"
)

type keepTreeBuilder func(*testing.T, ...ParagraphKeep) (*LayoutNode, []InlineGroup, fitTestService)

// A and B surround a warning with 17px edges and 4px paragraph gaps.
// At width 36 the inner width is two bytes per line. The four paragraphs
// occupy one, two, two and two lines respectively, at one pixel per line.
func keepFixture(t *testing.T, keeps ...ParagraphKeep) (*LayoutNode, []InlineGroup, fitTestService) {
	t.Helper()
	host, opts := generatedHost(2, "HH", "1234", "abcd", "XYZ", "A", "B")
	host.Generated.Paragraphs = host.Generated.Paragraphs[:4]
	host.Generated.Keeps = keeps
	input := newRenderElement(1, blockDisplay,
		newRenderElement(3, blockDisplay, newRenderText(4, "A")),
		host, newRenderElement(6, blockDisplay, newRenderText(5, "B")))
	root, err := BuildLayoutTree(input, opts)
	if err != nil {
		t.Fatal(err)
	}
	groups := slices.Collect(InlineGroups(root))
	material := make(map[BoxID]string)
	for _, g := range groups {
		body, err := opts.ReadText(g.Group.Children[0].Text)
		if err != nil {
			t.Fatal(err)
		}
		material[g.Group.BoxID] = body
	}
	return root, groups, fitTestParagraphs(material)
}

func keepFitter(t *testing.T, root *LayoutNode, service ParagraphFitter) *StructuralFitter {
	t.Helper()
	f, err := NewStructuralFitter(root, service)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func checkFitTexts(t *testing.T, f *StructuralFitter, req FitRequest, want ...string) []FitAlternative {
	t.Helper()
	choices := collectFits(t, f, req)
	var got []string
	for _, a := range choices {
		got = append(got, fitText(a))
	}
	if !slices.Equal(got, want) {
		t.Fatalf("receiver %g × %g: prefixes %q, want %q", req.Width, req.Height, got, want)
	}
	return choices
}

func TestParagraphKeepEveryPrefix(t *testing.T) {
	checkKeepEveryPrefix(t, keepFixture)
}

func checkKeepEveryPrefix(t *testing.T, build keepTreeBuilder) {
	pair := ParagraphKeep{0, 2}
	for _, tc := range []struct {
		name   string
		keeps  []ParagraphKeep
		height float32
		want   []string
	}{
		{"heading and part of first", []ParagraphKeep{pair}, 24, []string{"A"}},
		{"just below", []ParagraphKeep{pair}, math.Nextafter32(25, 0), []string{"A"}},
		{"exact", []ParagraphKeep{pair}, 25, []string{"AHH1234", "A"}},
		{"flowing", []ParagraphKeep{pair}, 55, []string{"AHH1234abcdXYZB", "AHH1234abcdXYZ", "AHH1234abcdXY", "AHH1234abcd", "AHH1234ab", "AHH1234", "A"}},
		{"adjacent and singleton", []ParagraphKeep{pair, {2, 3}, {3, 4}}, 55, []string{"AHH1234abcdXYZB", "AHH1234abcdXYZ", "AHH1234abcd", "AHH1234", "A"}},
		{"adjacent pairs", []ParagraphKeep{pair, {2, 4}}, 55, []string{"AHH1234abcdXYZB", "AHH1234abcdXYZ", "AHH1234", "A"}},
		{"inside host", []ParagraphKeep{{1, 3}}, 30, []string{"AHH", "A"}},
		{"no keeps", nil, 24, []string{"AHH12", "AHH", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _, service := build(t, tc.keeps...)
			f := keepFitter(t, root, service)
			// A continuation owns its ranges even if the caller edits the tree.
			clear(root.Children[1].paragraphKeeps)
			if !slices.Equal(f.program.tree.Children[1].paragraphKeeps, tc.keeps) {
				t.Fatal("snapshot retained caller's keep slice")
			}
			req := FitRequest{Width: 36, Height: tc.height, IncludeEmpty: true}
			all := checkFitTexts(t, f, req, append(tc.want, "")...)
			for i, a := range all {
				if a.Progress() != (i < len(tc.want)) {
					t.Fatal("wrong progress", i)
				}
				if i > 0 {
					if order, ok := all[i-1].End().Compare(a.End()); !ok || order <= 0 {
						t.Fatal("changed prefix order", i)
					}
				}
				// Every possible selection conserves the original text at a
				// different receiving width, including a partial free paragraph.
				suffix := collectFits(t, f, FitRequest{Width: 35, Complete: true, Continuation: a.Continuation()})
				if len(suffix) != 1 || !suffix[0].Complete() || fitText(a)+fitText(suffix[0]) != "AHH1234abcdXYZB" {
					t.Fatal("lost or repeated text after", fitText(a))
				}
			}
		})
	}
}

func TestParagraphKeepDeferAndClose(t *testing.T) {
	checkKeepDeferAndClose(t, keepFixture)
}

func checkKeepDeferAndClose(t *testing.T, build keepTreeBuilder) {
	root, _, service := build(t, ParagraphKeep{0, 2}, ParagraphKeep{2, 4})
	host := root.Children[1]
	f := keepFitter(t, root, service)
	before := checkFitTexts(t, f, FitRequest{Width: 36, Height: 24}, "A")[0]
	if _, opened := before.Geometry()[host.BoxID]; opened || before.Extent().H != 1 {
		t.Fatal("deferred keep consumed decoration")
	}
	// No receiver fits the pending pair. Only IncludeEmpty may offer a
	// choice, with the original continuation and no speculative opening.
	for _, width := range []float32{35, 36, 37} {
		req := FitRequest{Width: width, Height: 23, Continuation: before.Continuation()}
		checkFitTexts(t, f, req)
		req.IncludeEmpty = true
		empty := checkFitTexts(t, f, req, "")[0]
		if order, ok := empty.End().Compare(before.End()); !ok || order != 0 || empty.Progress() ||
			len(empty.Containers()) != 0 || len(empty.Geometry()) != 0 || empty.Extent().H != 0 {
			t.Fatal("changed pending keep", empty.Continuation().Info())
		}
	}
	// At width 38 P1 wraps onto one line. Both paragraphs now fit.
	first := checkFitTexts(t, f, FitRequest{Width: 38, Height: 23, Continuation: before.Continuation()}, "HH1234")[0]
	if first.Extent().H != 23 || first.Geometry()[host.BoxID].Content.W != 4 {
		t.Fatal("wrong opening or line measure")
	}
	req := FitRequest{Width: 36, Continuation: first.Continuation()}
	// Two gaps, four lines and the final 17px edge must fit together.
	for _, height := range []float32{4, 12, math.Nextafter32(29, 0)} {
		req.Height = height
		checkFitTexts(t, f, req)
	}
	req.Height = 29
	last := checkFitTexts(t, f, req, "abcdXYZ")[0]
	if last.Extent().H != 29 || last.UsedValues()[host.BoxID].Padding.Bottom != 16 || last.UsedValues()[host.BoxID].Padding.Top != 0 {
		t.Fatal("wrong closing decoration", last.Extent())
	}
	checkFitTexts(t, f, FitRequest{Width: 36, Height: 1, Continuation: last.Continuation()}, "B")
	req.Height, req.DeferVerticalBounds = 2, true
	checkFitTexts(t, f, req, "abcdXYZB", "abcdXYZ")
	req.Height = 1 // Deferred geometry still requires every paragraph to meet its ceiling.
	checkFitTexts(t, f, req)
}

func TestParagraphKeepClosingAncestors(t *testing.T) {
	checkKeepClosingAncestors(t, keepFixture)
}

func checkKeepClosingAncestors(t *testing.T, build keepTreeBuilder) {
	root, groups, service := build(t, ParagraphKeep{0, 4})
	root.Children = root.Children[1:2] // The warning ends both its host and the outer block.
	style := DefaultComputedStyle()
	style.Border.Bottom = lenPx(3)
	root.Style = &style
	f := keepFitter(t, root, service)
	stop, err := f.Boundary(groups[4].Group.BoxID, BoundaryAfter)
	if err != nil {
		t.Fatal(err)
	}
	// 34px host edges + 12px gaps + seven lines + 3px ancestor border.
	req := FitRequest{Width: 36, Height: math.Nextafter32(56, 0), Stop: stop}
	checkFitTexts(t, f, req)
	req.Height = 56
	full := checkFitTexts(t, f, req, "HH1234abcdXYZ")[0]
	if !full.Complete() || !full.StopReached() || full.Extent().H != 56 {
		t.Fatal("terminal keep left a closing edge", full.Continuation().Info())
	}
}

func TestParagraphKeepBoundaries(t *testing.T) {
	checkKeepBoundaries(t, keepFixture)
}

func checkKeepBoundaries(t *testing.T, build keepTreeBuilder) {
	root, g, service := build(t, ParagraphKeep{0, 2}, ParagraphKeep{2, 4})
	f := keepFitter(t, root, service)
	host := root.Children[1]
	for _, pair := range []struct{ first, last InlineGroup }{{g[1], g[2]}, {g[3], g[4]}} {
		for _, edge := range []fitEdge{
			{pair.first.Group.BoxID, BoundaryAfter}, {pair.first.Owner.BoxID, BoundaryAfter},
			{pair.last.Owner.BoxID, BoundaryBefore}, {pair.last.Group.BoxID, BoundaryBefore},
		} {
			if _, err := f.Boundary(edge.box, edge.edge); !errors.Is(err, ErrUnsupportedFit) {
				t.Fatal("expected a known prohibited cut", edge, err)
			}
		}
	}
	if _, err := f.Boundary(0, BoundaryBefore); !errors.Is(err, ErrInvalidFit) {
		t.Fatal("unknown position", err)
	}
	// No content is consumed by entering the first paragraph. Once its
	// point advances, the same operation must no longer be publishable.
	start := f.program.cuts[fitEdge{g[1].Group.BoxID, BoundaryBefore}]
	if f.program.canEnd(start.index, ParagraphPosition{Step: 1}) {
		t.Fatal("allowed a partial first paragraph at an unchanged byte offset")
	}
	for _, tc := range []struct {
		before, after []BoxID
		want          []string
	}{
		{[]BoxID{host.BoxID, g[1].Owner.BoxID, g[1].Group.BoxID}, []BoxID{g[0].Owner.BoxID}, []string{"A"}},
		{[]BoxID{g[3].Owner.BoxID, g[3].Group.BoxID}, []BoxID{g[2].Group.BoxID, g[2].Owner.BoxID}, []string{"AHH1234", "A"}},
		{[]BoxID{g[5].Owner.BoxID}, []BoxID{g[4].Group.BoxID, g[4].Owner.BoxID, host.BoxID}, []string{"AHH1234abcdXYZ", "AHH1234", "A"}},
	} {
		for edge, boxes := range map[BoundaryEdge][]BoxID{BoundaryBefore: tc.before, BoundaryAfter: tc.after} {
			for _, box := range boxes {
				stop, err := f.Boundary(box, edge)
				if err != nil || stop.Info().Box != box || stop.Info().Edge != edge {
					t.Fatal("missing outside boundary", box, edge, err)
				}
				prefix := checkFitTexts(t, f, FitRequest{Width: 36, Height: 100, Stop: stop}, tc.want...)[0]
				if !prefix.StopReached() || prefix.Complete() {
					t.Fatal("wrong stop", stop.Info())
				}
				rest := collectFits(t, f, FitRequest{Width: 35, Continuation: prefix.Continuation(), Complete: true})
				if len(rest) != 1 || fitText(prefix)+fitText(rest[0]) != "AHH1234abcdXYZB" {
					t.Fatal("stop lost material", stop.Info())
				}
			}
		}
	}
}

func TestParagraphKeepChildScopes(t *testing.T) {
	checkKeepChildScopes(t, keepFixture)
}

func checkKeepChildScopes(t *testing.T, build keepTreeBuilder) {
	root, groups, service := build(t, ParagraphKeep{0, 2})
	f := keepFitter(t, root, service)
	before := checkFitTexts(t, f, FitRequest{Width: 36, Height: 24}, "A")[0]
	host, err := before.Continuation().BlockChild(root.Children[1].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	enclosing, err := NewStructuralFitterFrom(host, service, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	checkFitTexts(t, enclosing, FitRequest{Width: 36, Height: 23, Continuation: host})
	checkFitTexts(t, enclosing, FitRequest{Width: 36, Height: 24, Continuation: host}, "HH1234")

	// P1 is available independently even though the enclosing program
	// cannot stop before it. Its own top margin applies only in block scope.
	p1 := groups[2]
	block, err := host.BlockChild(p1.Owner.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	child, err := NewStructuralFitterFrom(block, service, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	checkFitTexts(t, child, FitRequest{Width: 2, Height: 5, Continuation: block}, "12")
	paragraph, err := block.ParagraphChild(p1.Group.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	detached, err := NewStructuralFitterFrom(paragraph, service, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cut := checkFitTexts(t, detached, FitRequest{Width: 2, Height: 1, Continuation: paragraph}, "12")[0]
	checkFitTexts(t, detached, FitRequest{Width: 2, Height: 1, Continuation: cut.Continuation()}, "34")
	for _, parent := range []*StructuralFitter{enclosing, f} {
		req := FitRequest{Width: 36, Height: 100, Continuation: cut.Continuation()}
		status, err := parent.Enumerate(t.Context(), req, func(FitAlternative) bool {
			t.Fatal("detached paragraph advanced its parent")
			return false
		})
		if status != FitFailed || !errors.Is(err, ErrInvalidFit) {
			t.Fatal(status, err)
		}
	}
}

func TestParagraphKeepTriesEveryCompleteChoice(t *testing.T) {
	checkKeepCompleteChoices(t, keepFixture)
}

func checkKeepCompleteChoices(t *testing.T, build keepTreeBuilder) {
	root, groups, base := build(t, ParagraphKeep{0, 2})
	service := fitTestService(func(ctx context.Context, req ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
		if req.Group != groups[1].Group.BoxID {
			return base(ctx, req, yield)
		}
		// The first heading is too tall once P1 is placed. The other
		// complete choices fit and must retain provider order on ties.
		for _, height := range []float32{3, 2, 1} {
			if !yield(ParagraphAlternative{Complete: true, End: ParagraphPosition{Offset: 2},
				Extent: InlineExtent{W: 2, H: height}, Output: &fitTestPayload{Bytes: []byte("HH")}}) {
				return FitStopped, nil
			}
		}
		return FitExhausted, nil
	})
	f := keepFitter(t, root.Children[1], service)
	fits := checkFitTexts(t, f, FitRequest{Width: 36, Height: 25}, "HH1234", "HH1234")
	if fits[0].Extent().H != 25 || fits[1].Extent().H != 24 {
		t.Fatal("unexpected ordering", fits[0].Extent(), fits[1].Extent())
	}
}

func TestParagraphKeepInvalidSnapshot(t *testing.T) {
	for _, mutation := range []string{"shortened host", "wrong owner", "wrong group"} {
		t.Run(mutation, func(t *testing.T) {
			root, _, service := keepFixture(t, ParagraphKeep{0, 2})
			host := root.Children[1]
			switch mutation {
			case "shortened host":
				host.Children = host.Children[:1]
			case "wrong owner":
				host.Children[1].Box = BoxBlock
			case "wrong group":
				host.Children[1].Children[0].Box = BoxBlock
			}
			f, err := NewStructuralFitter(root, service)
			var detail *FitError
			if f != nil || !errors.Is(err, ErrInvalidFit) || !errors.As(err, &detail) || detail.Box != host.BoxID {
				t.Fatal("invalid keep snapshot", err)
			}
		})
	}
}

func TestParagraphKeepInterrupted(t *testing.T) {
	checkKeepInterrupted(t, keepFixture)
}

func checkKeepInterrupted(t *testing.T, build keepTreeBuilder) {
	root, groups, base := build(t, ParagraphKeep{0, 2})
	host := root.Children[1]
	req := FitRequest{Width: 36, Height: 24, IncludeEmpty: true}
	for _, mode := range []string{"stop", "cancel", "limit"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			service := fitTestService(func(ctx context.Context, r ParagraphFitRequest, yield func(ParagraphAlternative) bool) (FitEnumeration, error) {
				if r.Group == groups[2].Group.BoxID {
					if mode == "stop" {
						return FitStopped, nil
					}
					if mode == "cancel" {
						cancel()
					}
				}
				return base(ctx, r, yield)
			})
			f := keepFitter(t, host, service)
			trial := req
			want, cause := FitFailed, context.Canceled
			switch mode {
			case "stop":
				want, cause = FitStopped, nil
			case "limit":
				// Enter host and owner, visit group and offer heading, exit
				// owner, enter P1, visit group and offer its partial choice.
				trial.MaxSteps, cause = 8, ErrFitLimit
			}
			status, err := f.Enumerate(ctx, trial, func(FitAlternative) bool {
				t.Fatal("interruption published a prefix or empty fallback")
				return false
			})
			if status != want || !errors.Is(err, cause) {
				t.Fatal(status, err)
			}
		})
	}
	f := keepFitter(t, host, base)
	var seen []string
	status, err := f.Enumerate(t.Context(), req, func(a FitAlternative) bool {
		seen = append(seen, fitText(a))
		return false
	})
	if status != FitStopped || err != nil || !slices.Equal(seen, []string{"HH1234"}) {
		t.Fatal("visitor stop", seen, status, err)
	}
}

package layout

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
)

// Use the same section and paragraph gaps as authoredKeepFixture. Replace
// the authored HH with a paragraph from an independent generated source.
func prefixInputs(t *testing.T) (*LayoutNode, *LayoutNode, fitTestService) {
	t.Helper()
	root, groups, _ := authoredKeepFixture(t)
	host := root.Children[1]
	host.Children = host.Children[1:]
	input, opts := generatedHost(20, "HH")
	generated, err := BuildLayoutTree(input, opts)
	if err != nil {
		t.Fatal(err)
	}
	h := generated.Children[0]
	return root, h, fitTestParagraphs(map[BoxID]string{
		groups[0].Group.BoxID: "A", h.Children[0].BoxID: "HH",
		groups[2].Group.BoxID: "1234", groups[3].Group.BoxID: "abcd",
		groups[4].Group.BoxID: "XYZ", groups[5].Group.BoxID: "B",
	})
}

func prefixFixture(t *testing.T, keeps ...ParagraphKeep) (*LayoutNode, []InlineGroup, fitTestService) {
	t.Helper()
	root, h, service := prefixInputs(t)
	kept, err := WithParagraphPrefix(root.Children[1], h, keeps)
	if err != nil {
		t.Fatal(err)
	}
	root.Children[1] = kept
	return root, slices.Collect(InlineGroups(root)), service
}

func TestParagraphPrefix(t *testing.T) {
	for _, tc := range []struct {
		name  string
		check func(*testing.T, keepTreeBuilder)
	}{
		{"defer and close", checkKeepDeferAndClose},
		{"closing ancestors", checkKeepClosingAncestors},
		{"boundaries", checkKeepBoundaries},
		{"child scopes", checkKeepChildScopes},
		{"complete choices", checkKeepCompleteChoices},
		{"interrupted", checkKeepInterrupted},
	} {
		t.Run(tc.name, func(t *testing.T) { tc.check(t, prefixFixture) })
	}
}

func TestParagraphPrefixBreaks(t *testing.T) {
	// At one byte per line H needs two lines and P1 four. The section's
	// top edge and one gap add 21px. The preceding A takes another pixel.
	for _, tc := range []struct {
		name   string
		keeps  []ParagraphKeep
		height float32
		want   []string
	}{
		{"partial H", []ParagraphKeep{{0, 2}}, 19, []string{"A"}},
		{"partial P1", []ParagraphKeep{{0, 2}}, math.Nextafter32(28, 0), []string{"A"}},
		{"exact", []ParagraphKeep{{0, 2}}, 28, []string{"AHH1234", "A"}},
		{"inside P2", []ParagraphKeep{{0, 2}}, 33, []string{"AHH1234a", "AHH1234", "A"}},
		{"adjacent", []ParagraphKeep{{0, 2}, {2, 3}}, 36, []string{"AHH1234abcd", "AHH1234", "A"}},
		{"enclosing", []ParagraphKeep{{0, 3}}, 36, []string{"AHH1234abcd", "A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _, service := prefixFixture(t, tc.keeps...)
			f := keepFitter(t, root, service)
			for _, a := range checkFitTexts(t, f, FitRequest{Width: 35, Height: tc.height}, tc.want...) {
				rest := collectFits(t, f, FitRequest{Width: 36, Complete: true, Continuation: a.Continuation()})
				if len(rest) != 1 || !rest[0].Complete() || fitText(a)+fitText(rest[0]) != "AHH1234abcdXYZB" {
					t.Fatal("resumption lost or repeated text after", fitText(a))
				}
			}
		})
	}
}

func TestParagraphPrefixCopy(t *testing.T) {
	root, h, service := prefixInputs(t)
	host := root.Children[1]
	before := copyTestTree(root)
	keeps := []ParagraphKeep{{0, 2}}
	kept, err := WithParagraphPrefix(host, h, keeps)
	if err != nil {
		t.Fatal(err)
	}
	if kept == host || kept.BoxID != host.BoxID || kept.NodeID != host.NodeID || kept.Style != host.Style ||
		kept.Children[0] != h || !slices.Equal(kept.Children[1:], host.Children) {
		t.Fatal("expected a private section sharing H and all original owners in order")
	}
	keeps[0].End = 3
	f := keepFitter(t, kept, service)
	clear(kept.Children)
	clear(kept.paragraphKeeps)
	h.Children[0].Children[0].GeneratedText = false
	if !reflect.DeepEqual(root, before) {
		t.Fatal("building or clearing the copy changed the original document")
	}
	req := FitRequest{Width: 35, Height: 32}
	checkFitTexts(t, f, req, "HH1234a", "HH1234")
	checkFitTexts(t, keepFitter(t, host, service), FitRequest{Width: 35, Height: 22}, "1")
}

func TestParagraphPrefixHeadingScope(t *testing.T) {
	root, groups, service := prefixFixture(t, ParagraphKeep{0, 2})
	f := keepFitter(t, root, service)
	before := checkFitTexts(t, f, FitRequest{Width: 35, Height: 19}, "A")[0]
	section, err := before.Continuation().BlockChild(root.Children[1].BoxID)
	if err != nil {
		t.Fatal(err)
	}
	heading, err := section.BlockChild(groups[1].Owner.BoxID)
	if err != nil {
		t.Fatal(err)
	}
	child, err := NewStructuralFitterFrom(heading, service, StructuralFitOptions{})
	if err != nil {
		t.Fatal(err)
	}
	checkFitTexts(t, child, FitRequest{Width: 1, Height: 1, Continuation: heading}, "H")
	// Fitting H separately has no effect on the original pending pair.
	checkFitTexts(t, f, FitRequest{Width: 35, Height: 27, Continuation: before.Continuation()}, "HH1234")
}

func TestParagraphPrefixEmptyFirstOwner(t *testing.T) {
	_, h, _ := prefixInputs(t)
	host := buildGroupFixture(t, newRenderElement(1, blockDisplay,
		newRenderElement(2, blockDisplay),
		newRenderElement(3, blockDisplay, newRenderText(4, "xy"))))
	kept, err := WithParagraphPrefix(host, h, []ParagraphKeep{{0, 2}})
	if err != nil {
		t.Fatal(err)
	}
	service := fitTestParagraphs(map[BoxID]string{h.Children[0].BoxID: "HH", host.Children[1].Children[0].BoxID: "xy"})
	f := keepFitter(t, kept, service)
	checkFitTexts(t, f, FitRequest{Width: 1, Height: 1})
	first := checkFitTexts(t, f, FitRequest{Width: 1, Height: 2}, "HH")[0]
	if len(first.Paragraphs()) != 2 || first.Complete() {
		t.Fatal("the zero-height P1 must advance with H")
	}
	checkFitTexts(t, f, FitRequest{Width: 1, Height: 1, Continuation: first.Continuation()}, "x")
}

func checkPrefixError(t *testing.T, id BoxID, err error) {
	t.Helper()
	var detail *FitError
	if !errors.Is(err, ErrInvalidFit) || !errors.As(err, &detail) || detail.Box != id {
		t.Fatalf("expected invalid fit at host %d, got %v", id, err)
	}
}

func TestParagraphPrefixAdmission(t *testing.T) {
	root, h, _ := prefixInputs(t)
	host := root.Children[1]
	pair := []ParagraphKeep{{0, 2}}
	reject := func(host, prefix *LayoutNode, keeps []ParagraphKeep) {
		t.Helper()
		var id BoxID
		if host != nil {
			id = host.BoxID
		}
		got, err := WithParagraphPrefix(host, prefix, keeps)
		if got != nil {
			t.Fatal("returned a partial copy")
		}
		checkPrefixError(t, id, err)
	}
	reject(nil, h, pair)
	reject(host, nil, pair)
	reject(host, host.Children[0], pair)
	empty := *host
	empty.Children = nil
	reject(&empty, h, pair)
	generated, _, _ := keepFixture(t)
	reject(generated.Children[1], h, pair)
	alreadyKept, err := WithParagraphKeeps(host, pair)
	if err != nil {
		t.Fatal(err)
	}
	reject(alreadyKept, h, pair)
	mixed := *host
	mixed.Children = slices.Concat([]*LayoutNode{h}, host.Children)
	if got, err := WithParagraphKeeps(&mixed, pair); got != nil || !errors.Is(err, ErrInvalidFit) {
		t.Fatal("authored-only declaration accepted a generated paragraph", err)
	}
}

func TestParagraphPrefixRanges(t *testing.T) {
	for _, ranges := range [][]ParagraphKeep{
		nil, {{0, 1}}, {{1, 3}}, {{0, 1}, {1, 2}}, {{0, 5}}, {{0, 2}, {1, 4}},
	} {
		root, h, service := prefixInputs(t)
		host := root.Children[1]
		got, err := WithParagraphPrefix(host, h, ranges)
		if got != nil {
			t.Fatalf("admitted keeps %v", ranges)
		}
		checkPrefixError(t, host.BoxID, err)
		kept, err := WithParagraphPrefix(host, h, []ParagraphKeep{{0, 2}})
		if err != nil {
			t.Fatal(err)
		}
		root.Children[1] = kept
		kept.paragraphKeeps = ranges
		f, err := NewStructuralFitter(root, service)
		if f != nil {
			t.Fatalf("snapshot admitted keeps %v", ranges)
		}
		checkPrefixError(t, host.BoxID, err)
		if ValidateParagraphKeeps(ranges, 4) != nil && !errors.Is(err, ErrInvalidGeneratedContent) {
			t.Fatal("lost the range error", err)
		}
	}
}

func TestParagraphPrefixSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(root, host *LayoutNode)
	}{
		{"removed H", func(_, host *LayoutNode) { host.Children = host.Children[1:] }},
		{"collision before host", func(root, host *LayoutNode) { host.Children[0].BoxID = root.Children[0].BoxID }},
		{"collision after host", func(root, host *LayoutNode) {
			host.Children[0].Children[0].Children[0].BoxID = root.Children[2].BoxID
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _, service := prefixFixture(t, ParagraphKeep{0, 2})
			host := root.Children[1]
			tc.change(root, host)
			f, err := NewStructuralFitter(root, service)
			if f != nil {
				t.Fatal("snapshot admitted a missing or ambiguous prefix")
			}
			checkPrefixError(t, host.BoxID, err)
		})
	}
}

func TestParagraphPrefixInvalidShape(t *testing.T) {
	h := func(s *LayoutNode) *LayoutNode { return s.Children[0] }
	group := func(s *LayoutNode) *LayoutNode { return h(s).Children[0] }
	leaf := func(s *LayoutNode) *LayoutNode { return group(s).Children[0] }
	custom := customNode(t, 12, 1, 1).Custom
	for _, tc := range []struct {
		name   string
		change func(*LayoutNode)
	}{
		{"positioned host", func(s *LayoutNode) { s.Style.Position = PositionFixed }},
		{"missing H", func(s *LayoutNode) { s.Children[0] = nil }},
		{"authored H", func(s *LayoutNode) { s.Children[0] = copyTestTree(s.Children[1]) }},
		{"owner source", func(s *LayoutNode) { h(s).NodeID = 5 }},
		{"owner context", func(s *LayoutNode) { h(s).FC = FCInline }},
		{"replaced owner", func(s *LayoutNode) { h(s).Replaced = &ReplacedContent{} }},
		{"custom owner", func(s *LayoutNode) { h(s).Custom = custom }},
		{"missing style", func(s *LayoutNode) { h(s).Style = nil }},
		{"bad font", func(s *LayoutNode) { h(s).Style.FontSizePx = 0 }},
		{"positioned group", func(s *LayoutNode) { group(s).Style.Position = PositionFixed }},
		{"marker", func(s *LayoutNode) { group(s).Marker = &MarkerOccurrence{} }},
		{"group source", func(s *LayoutNode) { group(s).NodeID = 5 }},
		{"missing group", func(s *LayoutNode) { h(s).Children = nil }},
		{"wrong group", func(s *LayoutNode) { group(s).Box = BoxInline }},
		{"empty group", func(s *LayoutNode) { group(s).Children = nil }},
		{"two leaves", func(s *LayoutNode) { group(s).Children = append(group(s).Children, leaf(s)) }},
		{"nil leaf", func(s *LayoutNode) { group(s).Children[0] = nil }},
		{"leaf source", func(s *LayoutNode) { leaf(s).NodeID = 5 }},
		{"authored text", func(s *LayoutNode) { leaf(s).GeneratedText = false }},
		{"empty text", func(s *LayoutNode) { leaf(s).Text.Range.End = 0 }},
		{"leaf child", func(s *LayoutNode) { leaf(s).Children = []*LayoutNode{h(s)} }},
		{"zero ID", func(s *LayoutNode) { group(s).BoxID = 0 }},
		{"duplicate ID", func(s *LayoutNode) { leaf(s).BoxID = h(s).BoxID }},
		{"host ID", func(s *LayoutNode) { h(s).BoxID = s.BoxID }},
		{"tail ID", func(s *LayoutNode) { group(s).BoxID = s.Children[3].BoxID }},
		{"nested text ID", func(s *LayoutNode) { h(s).BoxID = s.Children[1].Children[0].Children[1].Children[0].BoxID }},
		{"anonymous tail", func(s *LayoutNode) { s.Children[3].Box = BoxAnonymousBlock }},
		{"interleaved", func(s *LayoutNode) { s.Children[2] = copyTestTree(h(s)) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, prefix, service := prefixInputs(t)
			host := root.Children[1]
			pair := []ParagraphKeep{{0, 2}}
			kept, err := WithParagraphPrefix(host, prefix, pair)
			if err != nil {
				t.Fatal(err)
			}
			root.Children[1] = kept
			tc.change(kept)
			// Submit the same damaged inputs afresh and via a nested snapshot.
			host.Children = kept.Children[1:]
			got, err := WithParagraphPrefix(host, h(kept), pair)
			if got != nil {
				t.Fatal("accepted malformed input")
			}
			checkPrefixError(t, host.BoxID, err)
			f, err := NewStructuralFitter(root, service)
			if f != nil {
				t.Fatal("accepted a mutated declaration")
			}
			checkPrefixError(t, host.BoxID, err)
			if tc.name == "marker" && !errors.Is(err, ErrInvalidList) {
				t.Fatal("lost the original marker error", err)
			}
		})
	}
}

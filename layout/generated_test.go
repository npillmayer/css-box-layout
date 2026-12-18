package layout

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/npillmayer/css-box-layout/text"
)

func TestValidateParagraphKeeps(t *testing.T) {
	for _, tc := range []struct {
		count int
		keeps []ParagraphKeep
		valid bool
	}{
		{0, nil, true},
		{-1, nil, false},
		{4, []ParagraphKeep{{0, 2}, {2, 3}, {3, 4}}, true},
		{4, []ParagraphKeep{{1, 2}, {3, 4}}, true},
		{2, []ParagraphKeep{{-1, 1}}, false},
		{2, []ParagraphKeep{{1, 1}}, false},
		{2, []ParagraphKeep{{2, 1}}, false},
		{2, []ParagraphKeep{{0, 3}}, false},
		{2, []ParagraphKeep{{0, 2}, {1, 2}}, false},
		{2, []ParagraphKeep{{1, 2}, {0, 1}}, false},
	} {
		err := ValidateParagraphKeeps(tc.keeps, tc.count)
		if (err == nil) != tc.valid || err != nil && !errors.Is(err, ErrInvalidGeneratedContent) {
			t.Errorf("keeps %v on %d paragraphs: %v", tc.keeps, tc.count, err)
		}
	}
}

func generatedHost(id NodeID, sources ...string) (*RenderNode, BuildOptions) {
	host := newRenderElement(id, blockDisplay)
	style := DefaultComputedStyle()
	style.FontSizePx = 15
	style.Padding, style.Border = edges(lenPx(16)), edges(lenPx(1))
	host.Style = &style
	host.Generated = &GeneratedContent{}
	for i, value := range sources {
		p := GeneratedParagraph{
			Text:       text.TextRef{Source: text.TextSourceID(i), Range: text.TextRange{End: uint64(len(value))}},
			FontSizePx: 20,
		}
		if i > 0 {
			p.SpaceBefore = 4
		}
		host.Generated.Paragraphs = append(host.Generated.Paragraphs, p)
	}
	return host, BuildOptions{ReadText: func(ref text.TextRef) (string, error) {
		if int(ref.Source) >= len(sources) || ref.Range.Start > ref.Range.End || ref.Range.End > uint64(len(sources[ref.Source])) {
			return "", fmt.Errorf("unknown text range %+v", ref)
		}
		return sources[ref.Source][ref.Range.Start:ref.Range.End], nil
	}}
}

func TestGeneratedParagraphsRoot(t *testing.T) {
	host, opts := generatedHost(0, "Heading", "  First  paragraph ", "\t\n", "xx世界")
	host.Display = flowRootDisplay
	input := host.Generated
	input.Paragraphs[0].FontSizePx = 24
	input.Paragraphs[2].WhiteSpace = text.WhiteSpacePre
	input.Paragraphs[2].AllowTextOverflow = true
	input.Paragraphs[3].Text.Range.Start = 2
	input.Paragraphs[3].SpaceBefore = 2.5
	input.Keeps = []ParagraphKeep{{0, 2}, {2, 3}, {3, 4}}
	original := copyRenderProjection(host)

	trees, provenance, err := BuildLayoutTreesWithProvenance(host, opts)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := BuildLayoutTrees(host, opts)
	if err != nil || !reflect.DeepEqual(plain, trees) {
		t.Fatal("provenance changed normalization", err)
	}
	root, err := BuildLayoutTree(host, opts)
	if err != nil || !reflect.DeepEqual(root, trees.Flow) || !reflect.DeepEqual(original, host) {
		t.Fatal("builders disagree or mutated the input", err)
	}
	clear(input.Paragraphs)
	clear(input.Keeps)
	host.Style.Padding = EdgeLengths{}
	root = trees.Flow
	if root.Box != BoxBlock || root.NodeID != 0 || !root.EstablishesBFC || root.AllowTextOverflow ||
		*root.Style != *original.Style || len(root.Children) != 4 || !slices.Equal(root.paragraphKeeps, original.Generated.Keeps) {
		t.Fatalf("host lost style, children or keeps: %+v", root)
	}
	records := provenance.GeneratedParagraphs()
	groups := slices.Collect(InlineGroups(root))
	if len(records) != 4 || len(groups) != 4 || len(provenance.Sources()) != 1 ||
		!slices.Equal(provenanceSource(t, provenance, 0).Occurrences, []BoxID{root.BoxID}) {
		t.Fatal("incorrect host or paragraph inventory", records, provenance.Sources())
	}

	var want []StructuralBoundary
	edge := func(id, group BoxID, side BoundaryEdge) {
		want = append(want, StructuralBoundary{Root: root.BoxID, Box: id, Group: group, Edge: side, Order: uint64(len(want) + 1)})
	}
	edge(root.BoxID, 0, BoundaryBefore)
	for i, p := range original.Generated.Paragraphs {
		owner := root.Children[i]
		if owner.Box != BoxAnonymousBlock || owner.FC != FCBlock || len(owner.Children) != 1 {
			t.Fatalf("paragraph %d owner %+v", i, owner)
		}
		group := owner.Children[0]
		if group.Box != BoxAnonymousInline || group.FC != FCInline || len(group.Children) != 1 ||
			groups[i].Group != group || groups[i].Owner != owner {
			t.Fatalf("paragraph %d inline group %+v", i, group)
		}
		leaf := group.Children[0]
		if leaf.Box != BoxText || !leaf.GeneratedText || leaf.Text != p.Text || len(leaf.Children) != 0 {
			t.Fatalf("paragraph %d text %+v", i, leaf)
		}
		style := DefaultComputedStyle()
		style.WhiteSpace, style.FontSizePx = p.WhiteSpace, p.FontSizePx
		if *group.Style != style || *leaf.Style != style || group.AllowTextOverflow || leaf.AllowTextOverflow {
			t.Fatalf("paragraph %d leaked block edges or overflow into inline content", i)
		}
		style.Margin.Top = lenPx(p.SpaceBefore)
		if *owner.Style != style || owner.AllowTextOverflow != p.AllowTextOverflow {
			t.Fatalf("paragraph %d lost its resolved style or overflow policy", i)
		}
		if records[i] != (GeneratedParagraphBoxes{Host: host.ID, HostBox: root.BoxID, Ordinal: i, Owner: owner.BoxID, Group: group.BoxID, Leaf: leaf.BoxID}) {
			t.Fatalf("paragraph %d provenance %+v", i, records[i])
		}
		edge(owner.BoxID, 0, BoundaryBefore)
		edge(group.BoxID, group.BoxID, BoundaryBefore)
		edge(leaf.BoxID, group.BoxID, BoundaryBefore)
		edge(leaf.BoxID, group.BoxID, BoundaryAfter)
		edge(group.BoxID, group.BoxID, BoundaryAfter)
		edge(owner.BoxID, 0, BoundaryAfter)
	}
	edge(root.BoxID, 0, BoundaryAfter)
	if !slices.Equal(provenance.Boundaries(), want) {
		t.Fatal("unexpected structural order", provenance.Boundaries())
	}
	records[0] = GeneratedParagraphBoxes{}
	if provenance.GeneratedParagraphs()[0].Owner != root.Children[0].BoxID {
		t.Fatal("mutable provenance")
	}
}

func TestGeneratedParagraphsMixedSources(t *testing.T) {
	a, opts := generatedHost(2, "before", "same", "after")
	a.Generated.Paragraphs = a.Generated.Paragraphs[1:2]
	b := newRenderElement(3, blockDisplay)
	b.Generated = a.Generated
	// The real text node with ID zero is in a mixed inline run. Its wrapper
	// and the two generated owners are all allocated by the same builder.
	root := newRenderElement(1, blockDisplay, newRenderText(0, "before"), a, b,
		newRenderElement(4, blockDisplay, newRenderText(5, "after")))
	root.ChildrenNodes[3].ChildrenNodes[0].Text.Source = 2
	trees, p, err := BuildLayoutTreesWithProvenance(root, opts)
	if err != nil {
		t.Fatal(err)
	}
	groups := slices.Collect(InlineGroups(trees.Flow))
	records := p.GeneratedParagraphs()
	if len(groups) != 4 || len(records) != 2 || len(p.Sources()) != 6 {
		t.Fatal("wrong number of paragraphs or sources")
	}
	for i, src := range []text.TextSourceID{0, 1, 1, 2} {
		leaf := groups[i].Group.Children[0]
		if leaf.Text.Source != src || leaf.GeneratedText != (i == 1 || i == 2) {
			t.Fatalf("group %d: %+v", i, leaf)
		}
	}
	if got := provenanceSource(t, p, 0).Occurrences; !slices.Equal(got, []BoxID{groups[0].Group.Children[0].BoxID}) {
		t.Fatal("generated text claimed the authored source with ID zero", got)
	}
	for i, r := range records {
		host := trees.Flow.Children[i+1]
		src := provenanceSource(t, p, host.NodeID)
		if r.Host != NodeID(i+2) || r.HostBox != host.BoxID || r.Ordinal != 0 || r.Owner != groups[i+1].Owner.BoxID ||
			!slices.Equal(src.Occurrences, []BoxID{host.BoxID}) || src.Before.Position.Box != host.BoxID || src.After.Position.Box != host.BoxID {
			t.Fatal("lost host or occurrence", r, src)
		}
	}
	seen := map[BoxID]bool{}
	for _, edge := range p.Boundaries() {
		if edge.Edge == BoundaryBefore {
			if edge.Box == 0 || seen[edge.Box] {
				t.Fatal("invalid or reused box ID", edge)
			}
			seen[edge.Box] = true
		}
	}
	if f, err := NewStructuralFitter(trees.Flow, fitTestParagraphs(nil)); err != nil || f == nil {
		t.Fatal("ordinary fitting without keeps", err)
	}
}

func TestGeneratedParagraphsLayoutMatchesAuthored(t *testing.T) {
	// A deterministic inline service measures each byte as ten pixels.
	// The outer block owns both 17 px edges at either receiving width.
	texts := []string{"Title", strings.Repeat("a", 60), strings.Repeat("b", 71), strings.Repeat("c", 78)}
	host, opts := generatedHost(1, texts...)
	host.Generated.Keeps = []ParagraphKeep{{0, 2}}
	generated, err := BuildLayoutTree(host, opts)
	if err != nil {
		t.Fatal(err)
	}
	authored := newRenderElement(1, blockDisplay)
	authored.Style = host.Style
	for i, value := range texts {
		child := newRenderElement(NodeID(10+i), blockDisplay, newRenderText(NodeID(20+i), value))
		s := DefaultComputedStyle()
		s.FontSizePx = 20
		if i > 0 {
			s.Margin.Top = lenPx(4)
		}
		child.Style = &s
		authored.ChildrenNodes = append(authored.ChildrenNodes, child)
	}
	ordinary, err := BuildLayoutTree(authored, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	measure := measureFunc(func(q InlineMeasureRequest) (IntrinsicWidths, error) {
		ref := q.Group.Children[0].Text
		return IntrinsicWidths{MinContent: 10, MaxContent: 10 * float32(ref.Range.End-ref.Range.Start)}, nil
	})
	for _, trial := range []struct{ width, lines float32 }{{460, 7}, {254, 12}} {
		width := trial.width
		ctx := ResolveContext{ContainingBlock: Rect{W: width}}
		layoutFor := func(root *LayoutNode) []Rect {
			t.Helper()
			got, err := MeasureIntrinsic(root, ctx, measure, nil)
			if err != nil || got != (IntrinsicWidths{MinContent: 44, MaxContent: 814}) {
				t.Fatal(width, got, err)
			}
			used, err := ResolveUsedValues(root, ctx)
			if err != nil {
				t.Fatal(err)
			}
			inline := inlineFunc(func(q InlineRequest) (InlineExtent, error) {
				if q.ContentWidth != width-34 || q.AllowTextOverflow {
					t.Fatal("wrong paragraph receiver", q.ContentWidth)
				}
				ref := q.Group.Children[0].Text
				lines := math.Ceil(10 * float64(ref.Range.End-ref.Range.Start) / float64(q.ContentWidth))
				return InlineExtent{W: q.ContentWidth, H: float32(lines) * 20}, nil
			})
			laid, err := FlowLayout(root, used, inline, measure, LayoutContext{}, LayoutOptions{})
			if err != nil {
				t.Fatal(err)
			}
			var rects []Rect
			for _, node := range append([]*LayoutNode{root}, root.Children...) {
				g := laid.Geometry[node.BoxID]
				rects = append(rects, g.Frame, g.Content)
			}
			return rects
		}
		got, want := layoutFor(generated), layoutFor(ordinary)
		height := trial.lines*20 + 3*4 + 2*17
		if !slices.Equal(got, want) || got[0] != (Rect{W: width, H: height}) || got[1].W != width-34 {
			t.Fatalf("width %g: generated %v, authored %v", width, got, want)
		}
	}
}

func checkGeneratedFailure(t *testing.T, root *RenderNode, host NodeID, opts BuildOptions, cause error) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		var at *BuildError
		if !errors.As(err, &at) || at.RootID != root.ID || !at.HasNode || at.NodeID != host ||
			!errors.Is(err, ErrInvalidGeneratedContent) || cause != nil && !errors.Is(err, cause) {
			t.Fatalf("expected failure at root %d host %d, got %v", root.ID, host, err)
		}
	}
	single, err := BuildLayoutTree(root, opts)
	check(err)
	multi, err := BuildLayoutTrees(root, opts)
	check(err)
	traced, provenance, err := BuildLayoutTreesWithProvenance(root, opts)
	check(err)
	if single != nil || multi != nil || traced != nil || provenance != nil {
		t.Fatal("failed build published a partial result")
	}
}

func TestGeneratedParagraphsRejectInvalidHosts(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*RenderNode)
	}{
		{"children", func(n *RenderNode) { n.ChildrenNodes = []*RenderNode{newRenderElement(42, noneDisplay)} }},
		{"text reference", func(n *RenderNode) { n.Text = &text.TextRef{} }},
		{"text node", func(n *RenderNode) { n.HTML = newRenderText(0, "").HTML; n.Display = Display{} }},
		{"custom", func(n *RenderNode) { n.Custom = customNode(t, 9, 10, 10).Custom }},
		{"replaced", func(n *RenderNode) { n.Replaced = &ReplacedContent{Height: 10} }},
		{"fixed", func(n *RenderNode) { n.Style.Position = PositionFixed }},
		{"inline", func(n *RenderNode) { n.Display = inlineDisplay }},
		{"atomic", func(n *RenderNode) { n.Display = inlineBlockDisplay }},
		{"none", func(n *RenderNode) { n.Display = noneDisplay }},
		{"list item", func(n *RenderNode) { n.Display.ListItem = true; l := DefaultListStyle(); n.Style.List = &l }},
		{"table", func(n *RenderNode) { n.Display = tableDisplay; n.Style.Table = &TableStyle{} }},
		{"table cell", func(n *RenderNode) { n.Display = tablePart(1, TableRoleCell).Display }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, opts := generatedHost(0, "generated")
			tc.edit(host)
			checkGeneratedFailure(t, newRenderElement(1, blockDisplay, host), 0, opts, nil)
		})
	}
	for _, tc := range []struct {
		name    string
		display Display
		style   *ComputedStyle
	}{
		{"inside inline", inlineDisplay, nil},
		{"inside atomic", inlineBlockDisplay, nil},
		{"inside fixed", blockDisplay, &ComputedStyle{Position: PositionFixed}},
		{"inside marked list", Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerFlow, ListItem: true},
			&ComputedStyle{List: &ListStyle{Type: ListMarkerDisc, Position: ListPositionOutside}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, opts := generatedHost(0, "generated")
			// An intervening ordinary block must not erase the restriction.
			parent := newRenderElement(3, tc.display, newRenderElement(4, blockDisplay, host))
			parent.Style = tc.style
			checkGeneratedFailure(t, newRenderElement(1, blockDisplay, parent), 0, opts, nil)
		})
	}
}

func TestGeneratedParagraphsRejectInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*GeneratedParagraph)
	}{
		{"empty range", func(p *GeneratedParagraph) { p.Text.Range = text.TextRange{} }},
		{"reversed range", func(p *GeneratedParagraph) { p.Text.Range.Start = p.Text.Range.End + 1 }},
		{"past end", func(p *GeneratedParagraph) { p.Text.Range.End++ }},
		{"missing source", func(p *GeneratedParagraph) { p.Text.Source = 99 }},
		{"split UTF-8", func(p *GeneratedParagraph) { p.Text.Range.Start = 1 }},
		{"zero font", func(p *GeneratedParagraph) { p.FontSizePx = 0 }},
		{"nonfinite font", func(p *GeneratedParagraph) { p.FontSizePx = float32(math.NaN()) }},
		{"negative spacing", func(p *GeneratedParagraph) { p.SpaceBefore = -1 }},
		{"nonfinite spacing", func(p *GeneratedParagraph) { p.SpaceBefore = float32(math.Inf(1)) }},
		{"unsupported whitespace", func(p *GeneratedParagraph) { p.WhiteSpace = text.WhiteSpacePreWrap }},
		{"overflow on normal", func(p *GeneratedParagraph) { p.AllowTextOverflow = true }},
		{"pre without explicit policy", func(p *GeneratedParagraph) { p.WhiteSpace = text.WhiteSpacePre }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, opts := generatedHost(0, "valid", "é")
			tc.edit(&host.Generated.Paragraphs[1])
			checkGeneratedFailure(t, host, host.ID, opts, nil)
		})
	}
	for _, keeps := range [][]ParagraphKeep{
		{{-1, 1}}, {{1, 1}}, {{2, 1}}, {{1, 3}}, {{0, 2}, {1, 2}}, {{1, 2}, {0, 1}},
	} {
		host, opts := generatedHost(0, "a", "b")
		host.Generated.Keeps = keeps
		checkGeneratedFailure(t, host, host.ID, opts, nil)
	}
	empty, opts := generatedHost(0)
	checkGeneratedFailure(t, empty, 0, opts, nil)
	blank, opts := generatedHost(0, " \t\r\n\f")
	checkGeneratedFailure(t, blank, 0, opts, nil)
}

func TestGeneratedParagraphsReadText(t *testing.T) {
	host, opts := generatedHost(0, "first", "last")
	earlier := newRenderElement(8, blockDisplay)
	earlier.Style = &ComputedStyle{Position: PositionFixed}
	root := newRenderElement(1, blockDisplay, earlier, host)
	checkGeneratedFailure(t, root, host.ID, BuildOptions{}, nil)
	checkGeneratedFailure(t, root, host.ID, BuildOptions{ReadText: func(text.TextRef) (string, error) { return "x", nil }}, nil)
	failure := errors.New("source unavailable")
	read := opts.ReadText
	opts.ReadText = func(ref text.TextRef) (string, error) {
		if ref.Source == 1 {
			return "", failure
		}
		return read(ref)
	}
	checkGeneratedFailure(t, root, host.ID, opts, failure)

	// Suppressed ancestors exclude their descendants even with no reader.
	hidden := newRenderElement(2, noneDisplay, host)
	trees, p, err := BuildLayoutTreesWithProvenance(newRenderElement(1, blockDisplay, hidden), BuildOptions{})
	if err != nil || trees.Flow == nil || len(p.GeneratedParagraphs()) != 0 || provenanceSource(t, p, 0).Before.Disposition != BoundarySuppressed {
		t.Fatal("suppressed host was processed", err)
	}
}

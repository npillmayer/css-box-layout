package layout_test

import (
	"context"
	"fmt"

	"github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// Synthetic word advances, with a one-pixel space/line height. Source lookup,
// real line breaking and painting remain the consumer's responsibility.
type exampleTableParagraphs map[layout.BoxID][]float32

func (p exampleTableParagraphs) MeasureInline(r layout.InlineMeasureRequest) (layout.IntrinsicWidths, error) {
	var lo, hi float32
	for i, word := range p[r.OwnerID] {
		lo = max(lo, word)
		hi += word
		if i > 0 {
			hi++
		}
	}
	return layout.IntrinsicWidths{MinContent: lo, MaxContent: hi}, nil
}

func (p exampleTableParagraphs) extent(owner layout.BoxID, width float32) layout.InlineExtent {
	words := p[owner]
	if len(words) == 0 {
		return layout.InlineExtent{}
	}
	var line, widest float32
	lines := float32(1)
	for i, word := range words {
		next := word
		if i > 0 {
			next += line + 1
		}
		if i > 0 && next > width {
			widest, line = max(widest, line), word
			lines++
		} else {
			line = next
		}
	}
	return layout.InlineExtent{W: max(widest, line), H: lines}
}

func (p exampleTableParagraphs) LayoutInline(r layout.InlineRequest) (layout.InlineResult, error) {
	e := p.extent(r.OwnerID, r.ContentWidth)
	return layout.InlineResult{Extent: e, AllowsMarginCollapse: e.H == 0}, nil
}

func (p exampleTableParagraphs) EnumerateParagraph(_ context.Context, r layout.ParagraphFitRequest, yield func(layout.ParagraphAlternative) bool) (layout.FitEnumeration, error) {
	if !r.Complete {
		return layout.FitFailed, fmt.Errorf("this example only completes table cells")
	}
	e := p.extent(r.Owner, r.Width)
	if !yield(layout.ParagraphAlternative{
		Complete: true, End: layout.ParagraphPosition{Offset: uint64(len(p[r.Owner]))},
		Extent: e, AllowsMarginCollapse: e.H == 0, Output: exampleFitOutput("cell"),
	}) {
		return layout.FitStopped, nil
	}
	return layout.FitExhausted, nil
}

func ExampleStructuralFitter_tables() {
	part := func(id layout.NodeID, tag string, role layout.TableRole, children ...*layout.RenderNode) *layout.RenderNode {
		return &layout.RenderNode{ID: id, HTML: &html.Node{Type: html.ElementNode, Data: tag},
			Display: layout.Display{Kind: layout.DisplayInternal, Internal: role}, ChildrenNodes: children}
	}
	cell := func(id layout.NodeID, body string) *layout.RenderNode {
		n := part(id, "th", layout.TableRoleCell)
		if body != "" {
			n.ChildrenNodes = []*layout.RenderNode{{ID: id + 10, HTML: &html.Node{Type: html.TextNode, Data: body},
				Text: &text.TextRef{Source: text.TextSourceID(id), Range: text.TextRange{End: uint64(len(body))}}}}
		}
		return n
	}
	style := layout.DefaultComputedStyle()
	style.Table = &layout.TableStyle{BorderSpacingX: layout.Length{Kind: layout.LenPx, Value: 1}, BorderSpacingY: layout.Length{Kind: layout.LenPx, Value: 1}}
	source := &layout.RenderNode{ID: 1, HTML: &html.Node{Type: html.ElementNode, Data: "table"},
		Display: layout.Display{Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerTable}, Style: &style,
		ChildrenNodes: []*layout.RenderNode{part(2, "thead", layout.TableRoleHeaderGroup,
			part(3, "tr", layout.TableRoleRow, cell(4, "aa bb"), cell(5, "cccc"), cell(6, "")))}}
	root, err := layout.BuildLayoutTree(source, layout.BuildOptions{})
	if err != nil {
		panic(err)
	}
	paragraphs := exampleTableParagraphs{}
	for g := range layout.InlineGroups(root) {
		paragraphs[g.Owner.BoxID] = map[layout.NodeID][]float32{4: {2, 2}, 5: {4}, 6: nil}[g.Owner.NodeID]
	}
	bounds, err := layout.MeasureIntrinsic(root, layout.ResolveContext{}, paragraphs, nil)
	if err != nil {
		panic(err)
	}
	fmt.Printf("intrinsic: %.0f..%.0f\n", bounds.MinContent, bounds.MaxContent)
	for _, width := range []float32{10, 13} {
		used, err := layout.ResolveUsedValues(root, layout.ResolveContext{ContainingBlock: layout.Rect{W: width}})
		if err != nil {
			panic(err)
		}
		out, err := layout.FlowLayout(root, used, paragraphs, paragraphs, layout.LayoutContext{}, layout.LayoutOptions{})
		if err != nil {
			panic(err)
		}
		frame := out.Geometry[root.BoxID].Frame
		fmt.Printf("layout: %.0fx%.0f\n", frame.W, frame.H)
	}
	fitter, err := layout.NewStructuralFitterWithOptions(root, paragraphs, layout.StructuralFitOptions{Intrinsic: paragraphs})
	if err != nil {
		panic(err)
	}
	var before layout.FitContinuation
	status, err := fitter.Enumerate(context.Background(), layout.FitRequest{Width: 13, Height: 2, IncludeEmpty: true}, func(a layout.FitAlternative) bool {
		fmt.Println("too short consumes table:", a.Progress())
		before = a.Continuation()
		return true
	})
	if err != nil || status != layout.FitExhausted {
		panic("incomplete enumeration")
	}
	status, err = fitter.Enumerate(context.Background(), layout.FitRequest{Width: 10, Height: 4, Continuation: before}, func(a layout.FitAlternative) bool {
		fmt.Printf("retry: complete=%v cells=%d\n", a.Complete(), len(a.Paragraphs()))
		return true
	})
	if err != nil || status != layout.FitExhausted {
		panic("incomplete retry")
	}
	// Output:
	// intrinsic: 10..13
	// layout: 10x4
	// layout: 13x3
	// too short consumes table: false
	// retry: complete=true cells=3
}

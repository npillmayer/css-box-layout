package layout_test

import (
	"fmt"

	"github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// Each entry stands in for a prepared, single-line paragraph in this example.
type exampleLines map[layout.BoxID]layout.InlineExtent

func (lines exampleLines) LayoutInline(req layout.InlineRequest) (layout.InlineResult, error) {
	extent, ok := lines[req.Group.BoxID]
	if !ok {
		return layout.InlineResult{}, fmt.Errorf("unknown group %d", req.Group.BoxID)
	}
	return layout.InlineResult{Extent: extent}, nil
}

func ExampleFlowLayout() {
	style := layout.DefaultComputedStyle()
	style.Padding.Left = layout.Length{Value: 4}
	source := &layout.RenderNode{
		ID: 1, HTML: &html.Node{Type: html.ElementNode, Data: "p"},
		Display: layout.Display{Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerFlow},
		Style:   &style,
		ChildrenNodes: []*layout.RenderNode{{
			ID: 2, HTML: &html.Node{Type: html.TextNode, Data: "hello"},
			Text: &text.TextRef{Source: 7, Range: text.TextRange{Start: 100, End: 105}},
		}},
	}
	tree, err := layout.BuildLayoutTree(source, layout.BuildOptions{})
	if err != nil {
		panic(err)
	}
	lines := exampleLines{}
	for group := range layout.InlineGroups(tree) {
		lines[group.Group.BoxID] = layout.InlineExtent{W: 40, H: 16}
	}
	used, err := layout.ResolveUsedValues(tree, layout.ResolveContext{
		ContainingBlock: layout.Rect{W: 140}, FontSizePx: 16,
	})
	if err != nil {
		panic(err)
	}
	result, err := layout.FlowLayout(tree, used, lines, nil, layout.LayoutContext{}, layout.LayoutOptions{})
	if err != nil {
		panic(err)
	}
	g := result.Geometry[tree.BoxID]
	fmt.Println("frame", g.Frame)
	fmt.Println("content", g.Content)
	// Output:
	// frame {0 0 140 16}
	// content {4 0 136 16}
}

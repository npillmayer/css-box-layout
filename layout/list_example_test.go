package layout_test

import (
	"context"
	"fmt"
	"strings"

	"github.com/npillmayer/css-box-layout/layout"
	"github.com/npillmayer/css-box-layout/text"
	"golang.org/x/net/html"
)

// These are synthetic metrics, not glyphs. A real adapter measures the selected
// marker using the source item's typography and paints it separately.
type exampleListMarkers struct{}

func (exampleListMarkers) MeasureMarker(layout.MarkerMeasureRequest) (layout.MarkerMetrics, error) {
	return layout.MarkerMetrics{Width: 6, Height: 6, Baseline: 5, Gap: 4}, nil
}

// This fixture-only backend knows the source "one two": each word is 24px wide,
// interword space is 4px and text ascent/descent is 8/2. It handles one paragraph,
// with no inline boxes or atomics. Real source lookup and shaping stay external.
type exampleListParagraph struct{}
type exampleListCheckpoint struct {
	nextWord int
	marker   layout.BoxID
	point    layout.ParagraphPosition
}

func (s exampleListCheckpoint) Clone() layout.FitPayload { return s }

type exampleListText string

func (s exampleListText) Clone() layout.FitPayload { return s }

func exampleListStart(from layout.ParagraphPosition, payload layout.FitPayload, consumed []layout.BoxID) (exampleListCheckpoint, error) {
	s := exampleListCheckpoint{}
	if payload != nil {
		var ok bool
		s, ok = payload.(exampleListCheckpoint)
		if !ok || s.point != from {
			return s, fmt.Errorf("invalid example checkpoint")
		}
	} else if from != (layout.ParagraphPosition{}) {
		return s, fmt.Errorf("missing example checkpoint")
	}
	if s.marker == 0 && len(consumed) != 0 || s.marker != 0 && (len(consumed) != 1 || consumed[0] != s.marker) {
		return s, fmt.Errorf("inconsistent marker consumption")
	}
	return s, nil
}

// Offer every complete-line prefix. A marker-only line advances Step without
// consuming source bytes. Checkpoints and output are immutable value payloads.
func (exampleListParagraph) EnumerateParagraph(ctx context.Context, req layout.ParagraphFitRequest, yield func(layout.ParagraphAlternative) bool) (layout.FitEnumeration, error) {
	start, err := exampleListStart(req.From, req.Checkpoint, req.ConsumedMarkers)
	if err != nil {
		return layout.FitFailed, err
	}
	type item struct {
		marker                layout.BoxID
		word                  int
		advance, above, below float32
	}
	var items []item
	for _, m := range req.Markers {
		v := m.Metrics
		items = append(items, item{marker: m.Marker.ID, word: -1, advance: v.Width + v.Gap, above: v.Baseline, below: v.Height - v.Baseline})
	}
	for i := start.nextWord; i < 2; i++ {
		items = append(items, item{word: i, advance: 24, above: 8, below: 2})
	}
	state := start
	var result layout.ParagraphAlternative
	var line []item
	var origins []float32
	var x, y, above, below float32
	lines := 0
	emit := func(complete bool) bool {
		if lines == 0 && req.FirstLine.Active {
			above = max(above, req.FirstLine.Above)
			below = max(below, req.FirstLine.Below)
			result.FirstLine = layout.FirstLineAnchor{Present: true, Top: y, Baseline: y + above, Bottom: y + above + below}
		}
		for i, it := range line {
			if it.marker != 0 {
				result.Markers = append(result.Markers, layout.MarkerPlacement{Marker: it.marker, X: origins[i], Y: y + above - it.above})
				state.marker = it.marker
				state.point.Step++
			} else {
				state.nextWord = it.word + 1
				state.point = layout.ParagraphPosition{Offset: []uint64{3, 7}[it.word]}
			}
		}
		result.Extent.W = max(result.Extent.W, x)
		y += above + below
		result.Extent.H = y
		if len(line) > 0 || req.FirstLine.Active {
			lines++
		}
		result.End, result.Complete, result.AllowsMarginCollapse = state.point, complete, lines == 0
		result.Output = exampleListText(strings.Join([]string{"one", "two"}[start.nextWord:state.nextWord], " "))
		result.Checkpoint = nil
		if !complete {
			result.Checkpoint = state
		}
		keepGoing := true
		if !req.Complete || complete {
			keepGoing = yield(result)
		}
		line = nil
		origins = nil
		x, above, below = 0, 0, 0
		return keepGoing
	}
	for _, it := range items {
		if err := ctx.Err(); err != nil {
			return layout.FitFailed, err
		}
		space := float32(0)
		if len(line) > 0 && it.word >= 0 && line[len(line)-1].word >= 0 {
			space = 4
		}
		if len(line) > 0 && x+space+it.advance > req.Width {
			if !emit(false) {
				return layout.FitStopped, nil
			}
			space = 0
		}
		x += space
		origins = append(origins, x)
		line = append(line, it)
		x += it.advance
		above = max(above, it.above)
		below = max(below, it.below)
	}
	if !emit(true) {
		return layout.FitStopped, nil
	}
	return layout.FitExhausted, nil
}
func (p exampleListParagraph) LayoutInline(req layout.InlineRequest) (layout.InlineResult, error) {
	var out layout.InlineResult
	_, err := p.EnumerateParagraph(context.Background(), layout.ParagraphFitRequest{Width: req.ContentWidth, Complete: true, Markers: req.Markers, FirstLine: req.FirstLine}, func(a layout.ParagraphAlternative) bool {
		out = layout.InlineResult{Extent: a.Extent, Markers: a.Markers, FirstLine: a.FirstLine, AllowsMarginCollapse: a.AllowsMarginCollapse}
		return true
	})
	return out, err
}
func (exampleListParagraph) MeasureInline(req layout.InlineMeasureRequest) (layout.IntrinsicWidths, error) {
	s, err := exampleListStart(req.From, req.Checkpoint, req.ConsumedMarkers)
	if err != nil {
		return layout.IntrinsicWidths{}, err
	}
	var w layout.IntrinsicWidths
	if remaining := 2 - s.nextWord; remaining > 0 {
		w.MinContent = 24
		w.MaxContent = float32(24*remaining + 4*(remaining-1))
	}
	for _, m := range req.Markers {
		advance := m.Metrics.Width + m.Metrics.Gap
		w.MinContent = max(w.MinContent, advance)
		w.MaxContent += advance
	}
	return w, nil
}
func exampleListTree(kind layout.ListMarkerType, position layout.ListMarkerPosition) *layout.LayoutNode {
	style := layout.DefaultComputedStyle()
	style.List = &layout.ListStyle{Type: kind, Position: position}
	style.FontSizePx = 16
	tree, err := layout.BuildLayoutTree(&layout.RenderNode{
		ID: 1, HTML: &html.Node{Type: html.ElementNode, Data: "li"},
		Display: layout.Display{Kind: layout.DisplayBox, Outer: layout.OuterBlock, Inner: layout.InnerFlow, ListItem: true}, Style: &style,
		ChildrenNodes: []*layout.RenderNode{{ID: 2, HTML: &html.Node{Type: html.TextNode, Data: "one two"}, Text: &text.TextRef{Source: 1, Range: text.TextRange{End: 7}}}},
	}, layout.BuildOptions{})
	if err != nil {
		panic(err)
	}
	return tree
}

func ExampleFlowLayout_listMarkers() {
	paragraph, markers := exampleListParagraph{}, exampleListMarkers{}
	for _, tc := range []struct {
		name     string
		kind     layout.ListMarkerType
		position layout.ListMarkerPosition
	}{
		{"none", layout.ListMarkerNone, layout.ListPositionOutside},
		{"outside", layout.ListMarkerDisc, layout.ListPositionOutside},
		{"inside", layout.ListMarkerDisc, layout.ListPositionInside},
	} {
		tree := exampleListTree(tc.kind, tc.position)
		ctx := layout.ResolveContext{ContainingBlock: layout.Rect{W: 50}, FontSizePx: 16}
		used, err := layout.ResolveUsedValues(tree, ctx)
		if err != nil {
			panic(err)
		}
		widths, err := layout.MeasureIntrinsic(tree, ctx, paragraph, markers)
		if err != nil {
			panic(err)
		}
		result, err := layout.FlowLayout(tree, used, paragraph, paragraph, layout.LayoutContext{}, layout.LayoutOptions{Markers: markers})
		if err != nil {
			panic(err)
		}
		fmt.Printf("%s: intrinsic=%g/%g height=%g markers=%d\n", tc.name, widths.MinContent, widths.MaxContent, result.Geometry[tree.BoxID].Content.H, len(result.Markers))
		if tree.Marker != nil {
			g := result.Markers[tree.Marker.ID]
			fmt.Printf("  marker=(%g,%g %gx%g) relative to item: %t\n", g.Rect.X, g.Rect.Y, g.Rect.W, g.Rect.H, g.RelativeTo == tree.BoxID)
		}
	}
	// Outside geometry can extend left of the item; indentation is supplied by
	// the caller's styles. These rectangles prove layout, not rendered bullets.
	// Output:
	// none: intrinsic=24/52 height=20 markers=0
	// outside: intrinsic=24/52 height=20 markers=1
	//   marker=(-10,3 6x6) relative to item: true
	// inside: intrinsic=24/62 height=20 markers=1
	//   marker=(0,3 6x6) relative to item: true
}

func ExampleStructuralFitter_insideMarker() {
	tree := exampleListTree(layout.ListMarkerDisc, layout.ListPositionInside)
	paragraph := exampleListParagraph{}
	f, err := layout.NewStructuralFitterWithOptions(tree, paragraph, layout.StructuralFitOptions{Markers: exampleListMarkers{}})
	if err != nil {
		panic(err)
	}
	var prefix layout.FitAlternative
	status, err := f.Enumerate(context.Background(), layout.FitRequest{Width: 10, Height: 6}, func(a layout.FitAlternative) bool { prefix = a; return true })
	if err != nil || status != layout.FitExhausted || !prefix.Progress() {
		panic("example prefix failed")
	}
	point := prefix.End().Info().Paragraph
	fmt.Printf("prefix: offset=%d step=%d markers=%d\n", point.Offset, point.Step, len(prefix.Markers()))
	widths, err := f.MeasureIntrinsic(context.Background(), layout.IntrinsicRequest{Width: 50, Continuation: prefix.Continuation()}, paragraph)
	if err != nil {
		panic(err)
	}
	fmt.Printf("suffix intrinsic: %g/%g\n", widths.MinContent, widths.MaxContent)
	status, err = f.Enumerate(context.Background(), layout.FitRequest{Width: 50, Height: 20, Continuation: prefix.Continuation()}, func(a layout.FitAlternative) bool {
		if a.Complete() {
			fmt.Printf("suffix: %q markers=%d\n", a.Paragraphs()[0].Output, len(a.Markers()))
		}
		return true
	})
	if err != nil || status != layout.FitExhausted {
		panic("example suffix failed")
	}
	fmt.Println("retained prefix markers:", len(prefix.Markers()))
	// Output:
	// prefix: offset=0 step=1 markers=1
	// suffix intrinsic: 24/52
	// suffix: "one two" markers=0
	// retained prefix markers: 1
}

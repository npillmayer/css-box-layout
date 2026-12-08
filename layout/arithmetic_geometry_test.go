package layout

import (
	"errors"
	"math"
	"testing"
)

func TestCSSNormalAndFixedWidthRounding(t *testing.T) {
	s := DefaultComputedStyle()
	s.Padding.Left, s.Padding.Right = lenPx(.1), lenPx(.1)
	s.Margin.Left, s.Margin.Right = lenAuto(), lenAuto()
	root := &LayoutNode{BoxID: 1, Box: BoxBlock, Style: &s}
	used, err := ResolveUsedValues(root, ResolveContext{ContainingBlock: Rect{W: 100}})
	if err != nil {
		t.Fatal(err)
	}
	// Normal flow uses the inward neighbor and leaves auto margins at zero.
	inward := math.Nextafter32(float32(99.8), 0)
	if u := used[1]; u.ContentWidth != inward || u.Margin.Left != 0 || u.Margin.Right != 0 {
		t.Fatalf("normal receiver/margins changed: %+v", u)
	}
	// The fixed-axis equation publishes its solved content size to nearest.
	// It must not acquire the normal-flow available-width rounding policy.
	s.Position = PositionFixed
	f := DefaultFixedStyle()
	f.Insets.Left, f.Insets.Right, f.Insets.Top = lenPx(0), lenPx(0), lenPx(0)
	f.Height = lenPx(10)
	s.Fixed = &f
	g, err := ResolveFixedGeometry(s, Rect{W: 100, H: 100}, FixedLayoutOptions{})
	if err != nil || g.Content.W != float32(99.8) || g.Frame.W != 100 || g.Frame.X != 0 {
		t.Fatalf("fixed rounding changed: %+v, %v", g, err)
	}
}

func TestCSSPhysicalWidthRoundsCompletedSum(t *testing.T) {
	// At 2^24 each individual +1 would round away in float32. Keeping the
	// whole expression wide retains both edges in the published physical size.
	const content, want = 16777216, 16777218
	u := UsedValues{ContentWidth: content, Padding: Edges{Left: 1, Right: 1}}
	if got := borderBoxWidth(u); got != want {
		t.Fatalf("physical width = %g, want %g", got, float32(want))
	}
	s := definiteFixedStyle()
	s.Width = lenPx(content)
	s.Padding.Left, s.Padding.Right = lenPx(1), lenPx(1)
	g, err := ResolveFixedGeometry(s, Rect{W: 2 * content, H: 100}, FixedLayoutOptions{})
	if err != nil || g.Frame.W != want || g.Content.W != content {
		t.Fatalf("fixed physical width = %+v, %v", g, err)
	}
}

func TestCSSSignedOriginsAndOverflow(t *testing.T) {
	// Marker origins accumulate in float64, including cancellation of signed
	// coordinates. Keep the validation at every ancestor, before publication.
	geom := LayoutGeometryTable{
		3: {RelativeTo: 2, Content: Rect{X: 16777216, Y: -16777216}},
		2: {RelativeTo: 1, Content: Rect{X: 1, Y: -1}},
		1: {Content: Rect{X: -16777216, Y: 16777216}},
	}
	x, y, err := contentOffset(3, 0, geom)
	if err != nil || x != 1 || y != -1 {
		t.Fatalf("signed origin = %g,%g, %v", x, y, err)
	}
	geom[3] = LayoutGeometry{RelativeTo: 2, Content: Rect{X: math.MaxFloat32}}
	geom[2] = LayoutGeometry{RelativeTo: 1, Content: Rect{X: math.MaxFloat32}}
	geom[1] = LayoutGeometry{Content: Rect{X: -math.MaxFloat32}}
	if x, y, err = contentOffset(3, 0, geom); !errors.Is(err, ErrMarkerProtocol) || x != 0 || y != 0 {
		t.Fatalf("intermediate overflow concealed by later cancellation: %g,%g, %v", x, y, err)
	}
}

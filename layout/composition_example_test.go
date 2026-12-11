package layout_test

import (
	"fmt"

	"github.com/npillmayer/css-box-layout/layout"
)

func ExampleCompose() {
	child, err := layout.Compose(layout.CompositionSpec{Width: 20, Height: 10})
	if err != nil {
		panic(err)
	}
	panel, err := layout.Compose(layout.CompositionSpec{
		Width: 8, Height: 8,
		Children: []layout.Placement{{Box: child, X: -5, Y: 7}},
	})
	if err != nil {
		panic(err)
	}
	info, _ := panel.Info()
	fmt.Printf("allocation: %g × %g\n", info.Width, info.Height)
	bounds := info.AllocationBounds
	fmt.Printf("bounds: (%g, %g), %g × %g\n", bounds.X, bounds.Y, bounds.W, bounds.H)
	// Inspection is detached; this does not move the retained child.
	panel.Children()[0].X = 0
	fmt.Printf("child x: %g\n", panel.Children()[0].X)
	// Output:
	// allocation: 8 × 8
	// bounds: (-5, 0), 20 × 17
	// child x: -5
}

package layout_test

import (
	"fmt"

	"github.com/npillmayer/css-box-layout/layout"
)

func ExampleHBox() {
	left, err := layout.EmptyBox(20, 10)
	if err != nil {
		panic(err)
	}
	right, err := layout.EmptyBox(30, 15)
	if err != nil {
		panic(err)
	}
	space, err := layout.HSpace(12)
	if err != nil {
		panic(err)
	}
	panel, err := layout.HBox(left, space, right)
	if err != nil {
		panic(err)
	}
	info, _ := panel.Info()
	fmt.Printf("panel: %g × %g\n", info.Width, info.Height)
	for _, p := range panel.Children() {
		fmt.Printf("child at (%g, %g)\n", p.X, p.Y)
	}
	verticalSpace, err := layout.VSpace(8)
	if err != nil {
		panic(err)
	}
	column, err := layout.VBox(left, verticalSpace, right)
	if err != nil {
		panic(err)
	}
	info, _ = column.Info()
	fmt.Printf("column: %g × %g\n", info.Width, info.Height)
	// Output:
	// panel: 62 × 15
	// child at (0, 0)
	// child at (20, 0)
	// child at (32, 0)
	// column: 30 × 33
}

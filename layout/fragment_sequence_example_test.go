package layout_test

import (
	"context"
	"fmt"

	"github.com/npillmayer/css-box-layout/layout"
)

func ExampleNewFragmentSequence() {
	// Stand in for a finished header and three rows of equal height.
	header, err := layout.EmptyBox(100, 10)
	if err != nil {
		panic(err)
	}
	row, err := layout.EmptyBox(100, 20)
	if err != nil {
		panic(err)
	}
	remaining, err := layout.NewFragmentSequence(layout.FragmentSequenceSpec{
		Width: 100, Prefix: header, Units: []layout.Box{row, row, row},
		Cuts: []int{2, 3}, // Keep the first two rows together.
	})
	if err != nil {
		panic(err)
	}

	for remaining.Valid() {
		req := layout.SplitRequest{Box: remaining, Width: 100, Height: 50}
		var choice layout.SplitAlternative
		status, err := layout.EnumerateSplits(context.Background(), req, func(a layout.SplitAlternative) bool {
			choice = a
			return false // The first fitting prefix is the longest.
		})
		if err != nil {
			panic(err)
		}
		if status == layout.FitExhausted {
			fmt.Println("No group fits with its header.")
			break
		}
		info, _ := choice.Box().Info()
		fmt.Println("rows", choice.Progress(), "height", info.Height)
		remaining = choice.Rest()
	}
	// Output:
	// rows 2 height 50
	// rows 1 height 30
}

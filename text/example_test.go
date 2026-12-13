package text_test

import (
	"fmt"

	"github.com/npillmayer/css-box-layout/text"
)

func ExampleNormalizeNormal() {
	output, spans := text.NormalizeNormal("  café   noir")
	fmt.Println(output)
	for _, span := range spans {
		if span.Kind == "collapsed" {
			fmt.Println(span.SourceStart, span.SourceEnd, "->", span.Start, span.End)
		}
	}
	// Output:
	// café noir
	// 7 10 -> 5 6
}

func ExamplePrepareInline() {
	source := "\tcode\n"
	plan, err := text.PrepareInline(text.InlineInput{
		Source: source,
		Scopes: []text.InlineScope{{Parent: -1, WhiteSpace: text.WhiteSpacePre}},
		Runs:   []text.InlineRun{{Range: text.TextRange{End: uint64(len(source))}, Scope: 0}},
		Tabs:   text.ExpandTabsToFourSpaces,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%q\n", plan.Text)
	fmt.Println(plan.Spans[0].Kind, plan.Runs[0].Preserve)
	// Output:
	// "    code\n"
	// expanded true
}

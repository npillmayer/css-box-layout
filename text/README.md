# text

Import `github.com/npillmayer/css-box-layout/text`. Pass one inline group
of decoded UTF-8 after HTML preprocessing. Use half-open byte ranges at
rune boundaries, including for multibyte characters.

## Collapse ordinary whitespace

For known-valid UTF-8 in normal mode, call `NormalizeNormal`. Use
`PrepareInline` if you need to handle malformed input as an error.

```go
output, spans := text.NormalizeNormal("  café   noir")
fmt.Println(output) // café noir
for _, span := range spans {
	if span.Kind == "collapsed" {
		fmt.Println(span.SourceStart, span.SourceEnd, "->", span.Start, span.End)
		// 7 10 -> 5 6
	}
}
```

To map a selection back to its source, use each span's `Start` and `End`
in the output and `SourceStart` and `SourceEnd` in the input.

| `Kind` | How to map the bytes |
| --- | --- |
| `""` | Apply the byte offset within the span. |
| `"collapsed"` | Associate the output space with the whole source range. |
| `"omitted"` | Keep the source range at the empty output position. |
| `"expanded"` | Associate all four output spaces with one source tab. |

## Preserve indentation and line feeds

```go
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
fmt.Printf("%q\n", plan.Text) // "    code\n"
```

The default tab policy returns `ErrPreservedTab` in pre mode. Choose
`ExpandTabsToFourSpaces` to insert four spaces per tab at any position.
Use `errors.As` with `*text.ProcessingError` to locate a failing source range.

## Combine runs and inline objects

- Put the owner at scope zero with `Parent: -1`, even for empty input.
  Add children after their parents. Use `WhiteSpaceNormal` or `WhiteSpacePre`
  in every scope.
- Partition the source into nonempty runs in order. A closed scope cannot
  reopen. Supply sorted, unique byte offsets of U+FFFC placeholders in
  `Atomics` to keep inline objects separate from surrounding whitespace.
- Use `plan.Runs[i].InputRun` to recover the style of the first contributor.
  For a collapsed space spanning runs, use `Spans` to find all contributors.
- Respect `Preserve` when trimming line edges. Check `Wrap` within runs and
  `Boundaries` at joins when deciding whether to use a soft break opportunity.
  Keep preserved line feeds as mandatory breaks.

See the [runnable examples](example_test.go) for exact offsets and output.

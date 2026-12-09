package text

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"
	"unicode/utf8"
)

func inlineInput(source string, mode WhiteSpace) InlineInput {
	in := InlineInput{Source: source, Scopes: []InlineScope{{-1, mode}}, Tabs: ExpandTabsToFourSpaces}
	if source != "" {
		in.Runs = []InlineRun{{TextRange{0, uint64(len(source))}, 0}}
	}
	return in
}

func requirePlan(t *testing.T, in InlineInput) InlinePlan {
	t.Helper()
	p, err := PrepareInline(in)
	if err != nil {
		t.Fatal(err)
	}
	var source, output uint64
	for _, s := range p.Spans {
		if s.SourceStart != source || s.Start != output || s.SourceEnd <= source || s.End < output {
			t.Fatal("mapping partition", p.Spans)
		}
		if !utf8.ValidString(in.Source[s.SourceStart:s.SourceEnd]) || !utf8.ValidString(p.Text[s.Start:s.End]) {
			t.Fatal("split scalar", s)
		}
		if s.Kind == "" && in.Source[s.SourceStart:s.SourceEnd] != p.Text[s.Start:s.End] {
			t.Fatal("false identity", s)
		}
		source, output = s.SourceEnd, s.End
	}
	if source != uint64(len(in.Source)) || output != uint64(len(p.Text)) {
		t.Fatal("incomplete mapping", p)
	}
	output = 0
	for _, r := range p.Runs {
		if r.Range.Start != output || r.Range.End <= output {
			t.Fatal("policy partition", p.Runs)
		}
		output = r.Range.End
	}
	if output != uint64(len(p.Text)) {
		t.Fatal("missing policy", p.Runs)
	}
	return p
}

func TestPrepareInlineExactMappings(t *testing.T) {
	for _, tc := range []struct {
		name, source, output string
		mode                 WhiteSpace
		spans                []Span
	}{
		{"normal", " \tA\t B \n", "A B", WhiteSpaceNormal, []Span{{0, 0, 0, 2, "omitted"}, {0, 1, 2, 3, ""}, {1, 2, 3, 5, "collapsed"}, {2, 3, 5, 6, ""}, {3, 3, 6, 8, "omitted"}}},
		{"tabs", "\tA\t\n \t", "    A    \n     ", WhiteSpacePre, []Span{{0, 4, 0, 1, "expanded"}, {4, 5, 1, 2, ""}, {5, 9, 2, 3, "expanded"}, {9, 11, 3, 5, ""}, {11, 15, 5, 6, "expanded"}}},
		{"unicode", "é\tאב", "é    אב", WhiteSpacePre, []Span{{0, 2, 0, 2, ""}, {2, 6, 2, 3, "expanded"}, {6, 10, 3, 7, ""}}},
		{"tab-only", "\t\t", "        ", WhiteSpacePre, []Span{{0, 4, 0, 1, "expanded"}, {4, 8, 1, 2, "expanded"}}},
		{"preserved-only", "  \n\n ", "  \n\n ", WhiteSpacePre, []Span{{0, 5, 0, 5, ""}}},
		{"empty", "", "", WhiteSpacePre, nil},
		{"normal-only", "\t \r\n\f", "", WhiteSpaceNormal, []Span{{0, 0, 0, 5, "omitted"}}},
		{"other-unicode", "\u00a0\u2028\u2029\u0085\v", "\u00a0\u2028\u2029\u0085\v", WhiteSpaceNormal, []Span{{0, 11, 0, 11, ""}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := requirePlan(t, inlineInput(tc.source, tc.mode))
			if p.Text != tc.output || !reflect.DeepEqual(p.Spans, tc.spans) {
				t.Fatalf("got %q %+v; want %q %+v", p.Text, p.Spans, tc.output, tc.spans)
			}
			for _, r := range p.Runs {
				if r.Preserve != (tc.mode == WhiteSpacePre) || r.Wrap != (tc.mode == WhiteSpaceNormal) {
					t.Fatal(r)
				}
			}
			if tc.mode == WhiteSpaceNormal {
				text, spans := NormalizeNormal(tc.source)
				if text != tc.output || !reflect.DeepEqual(spans, tc.spans) {
					t.Fatal("normal convenience diverged", text, spans)
				}
			}
		})
	}
}

func TestPrepareInlineMixedOwnership(t *testing.T) {
	in := InlineInput{Source: "a  \t b ", Tabs: ExpandTabsToFourSpaces,
		Scopes: []InlineScope{{-1, WhiteSpaceNormal}, {0, WhiteSpacePre}},
		Runs:   []InlineRun{{TextRange{0, 2}, 0}, {TextRange{2, 4}, 1}, {TextRange{4, 7}, 0}}}
	p := requirePlan(t, in)
	if p.Text != "a "+"     "+" b" || !reflect.DeepEqual(p.Spans, []Span{{0, 3, 0, 3, ""}, {3, 7, 3, 4, "expanded"}, {7, 9, 4, 6, ""}, {9, 9, 6, 7, "omitted"}}) {
		t.Fatal(p)
	}
	if !reflect.DeepEqual(p.Runs, []ProcessedRun{{TextRange{0, 2}, 0, 0, false, true}, {TextRange{2, 7}, 1, 1, true, false}, {TextRange{7, 9}, 2, 0, false, true}}) {
		t.Fatal(p.Runs)
	}
	if !reflect.DeepEqual(p.Boundaries, []WrapBoundary{{2, 0, true}, {7, 1, false}}) {
		t.Fatal(p.Boundaries)
	}
	// The first source space owns the collapsed output even across styled nodes.
	in = InlineInput{Source: "a  b", Scopes: []InlineScope{{-1, WhiteSpacePre}, {0, WhiteSpaceNormal}, {0, WhiteSpaceNormal}}, Runs: []InlineRun{{TextRange{0, 2}, 1}, {TextRange{2, 4}, 2}}}
	p = requirePlan(t, in)
	if p.Text != "a b" || !reflect.DeepEqual(p.Spans, []Span{{0, 1, 0, 1, ""}, {1, 2, 1, 3, "collapsed"}, {2, 3, 3, 4, ""}}) {
		t.Fatal(p)
	}
	if p.Runs[0].InputRun != 0 || p.Runs[0].Range.End != 2 || !reflect.DeepEqual(p.Boundaries, []WrapBoundary{{2, 1, true}}) {
		t.Fatal("first-contributor policy", p)
	}
	// A join between non-space characters instead uses their common ancestor.
	in.Source = "甲乙"
	in.Runs = []InlineRun{{TextRange{0, 3}, 1}, {TextRange{3, 6}, 2}}
	p = requirePlan(t, in)
	if !reflect.DeepEqual(p.Boundaries, []WrapBoundary{{3, 0, false}}) {
		t.Fatal("ancestor policy", p.Boundaries)
	}
}

func TestPrepareInlineForcedEdgesAndAtomics(t *testing.T) {
	in := InlineInput{Source: "a \n b", Scopes: []InlineScope{{-1, WhiteSpaceNormal}, {0, WhiteSpacePre}}, Runs: []InlineRun{{TextRange{0, 2}, 0}, {TextRange{2, 3}, 1}, {TextRange{3, 5}, 0}}}
	p := requirePlan(t, in)
	if p.Text != "a\nb" || !reflect.DeepEqual(p.Spans, []Span{{0, 1, 0, 1, ""}, {1, 1, 1, 2, "omitted"}, {1, 2, 2, 3, ""}, {2, 2, 3, 4, "omitted"}, {2, 3, 4, 5, ""}}) || len(p.Boundaries) != 0 {
		t.Fatal(p)
	}
	in = inlineInput(" \t\uFFFC \tx", WhiteSpaceNormal)
	in.Atomics = []uint64{2}
	p = requirePlan(t, in)
	if p.Text != "\uFFFC x" || !slices.Equal(p.Atomics, []uint64{0}) || !reflect.DeepEqual(p.Spans, []Span{{0, 0, 0, 2, "omitted"}, {0, 3, 2, 5, ""}, {3, 4, 5, 7, "collapsed"}, {4, 5, 7, 8, ""}}) {
		t.Fatal(p)
	}
	if !reflect.DeepEqual(p.Boundaries, []WrapBoundary{{3, 0, true}}) {
		t.Fatal(p.Boundaries)
	}
	in = inlineInput("a\uFFFCb", WhiteSpacePre)
	in.Atomics = []uint64{1}
	p = requirePlan(t, in)
	if !reflect.DeepEqual(p.Boundaries, []WrapBoundary{{1, 0, false}, {4, 0, false}}) {
		t.Fatal(p.Boundaries)
	}
	in.Atomics = nil
	if q := requirePlan(t, in); len(q.Atomics) != 0 || len(q.Boundaries) != 0 {
		t.Fatal("authored object character became an atomic", q)
	}
}

func TestPrepareInlineRejectsBeforePublication(t *testing.T) {
	for _, c := range []rune{'\r', '\f', '\u0085', '\u2028', '\u2029'} {
		in := inlineInput("é"+string(c), WhiteSpacePre)
		p, err := PrepareInline(in)
		var located *ProcessingError
		if !errors.Is(err, ErrPreservedSeparator) || !errors.As(err, &located) || located.Range != (TextRange{2, uint64(len(in.Source))}) || !reflect.DeepEqual(p, InlinePlan{}) {
			t.Fatal(p, err)
		}
	}
	for _, tc := range []struct {
		name  string
		edit  func(*InlineInput)
		cause error
	}{
		{"utf8", func(i *InlineInput) { i.Source = "\xff" }, ErrInlineInput},
		{"range", func(i *InlineInput) { i.Runs[0].Range.End = 99 }, ErrInlineInput},
		{"scalar", func(i *InlineInput) { i.Source = "é"; i.Runs[0].Range.End = 1 }, ErrInlineInput},
		{"gap", func(i *InlineInput) { i.Runs = nil }, ErrInlineInput},
		{"parent", func(i *InlineInput) { i.Scopes[0].Parent = 0 }, ErrInlineInput},
		{"cycle", func(i *InlineInput) { i.Scopes = append(i.Scopes, InlineScope{1, WhiteSpacePre}) }, ErrInlineInput},
		{"scope", func(i *InlineInput) { i.Runs[0].Scope = 1 }, ErrInlineInput},
		{"mode", func(i *InlineInput) { i.Scopes[0].WhiteSpace = WhiteSpacePreWrap }, ErrWhitespaceMode},
		{"tab-policy", func(i *InlineInput) { i.Tabs = 99 }, ErrInlineInput},
		{"tab", func(i *InlineInput) { i.Source = "\t"; i.Tabs = RejectPreservedTabs }, ErrPreservedTab},
		{"atomic", func(i *InlineInput) { i.Atomics = []uint64{0} }, ErrInlineInput},
		{"atomic-overflow", func(i *InlineInput) { i.Atomics = []uint64{^uint64(0)} }, ErrInlineInput},
		{"duplicate", func(i *InlineInput) { i.Source = "\uFFFC"; i.Runs[0].Range.End = 3; i.Atomics = []uint64{0, 0} }, ErrInlineInput},
		{"reopened-scope", func(i *InlineInput) {
			i.Source = "abc"
			i.Scopes = append(i.Scopes, InlineScope{0, WhiteSpaceNormal})
			i.Runs = []InlineRun{{TextRange{0, 1}, 1}, {TextRange{1, 2}, 0}, {TextRange{2, 3}, 1}}
		}, ErrInlineInput},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := inlineInput("a", WhiteSpacePre)
			tc.edit(&in)
			p, err := PrepareInline(in)
			if !errors.Is(err, tc.cause) || !reflect.DeepEqual(p, InlinePlan{}) {
				t.Fatal(p, err)
			}
		})
	}
}

func TestPrepareInlineDetachedAndConcurrent(t *testing.T) {
	in := inlineInput("\t\uFFFC", WhiteSpacePre)
	in.Atomics = []uint64{1}
	want := requirePlan(t, in)
	p := requirePlan(t, in)
	in.Scopes[0].WhiteSpace = WhiteSpaceNormal
	in.Runs[0].Range.End = 0
	in.Atomics[0] = 0
	if p.Scopes[0].WhiteSpace != WhiteSpacePre || p.Runs[0].Range.End != 7 || !slices.Equal(p.Atomics, []uint64{4}) || !reflect.DeepEqual(p, want) {
		t.Fatal("input alias")
	}
	p.Scopes[0].WhiteSpace = WhiteSpaceNormal
	p.Spans[0].End = 0
	p.Runs[0].Wrap = true
	p.Atomics[0] = 99
	p.Boundaries[0].Wrap = true
	in = inlineInput("\t\uFFFC", WhiteSpacePre)
	in.Atomics = []uint64{1}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 20 {
				got, err := PrepareInline(in)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Error("shared input/result", err)
				}
			}
		}()
	}
	wg.Wait()
}

package text

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Processing failures distinguish malformed input from valid but unsupported
// modes, separators and preserved tabs. Use errors.Is through ProcessingError.
var (
	ErrInlineInput        = errors.New("invalid inline processing input")
	ErrWhitespaceMode     = errors.New("unsupported whitespace processing mode")
	ErrPreservedSeparator = errors.New("unsupported preserved separator")
	ErrPreservedTab       = errors.New("preserved tab requires explicit expansion policy")
)

// ProcessingError locates a failure in the original decoded Source bytes.
// Range can be empty for invalid structural metadata. No partial plan is returned.
type ProcessingError struct {
	Range TextRange
	Cause error
}

// Error includes the byte range in the decoded input.
func (e *ProcessingError) Error() string {
	return fmt.Sprintf("inline bytes [%d,%d): %v", e.Range.Start, e.Range.End, e.Cause)
}

// Unwrap exposes the processing error for [errors.Is].
func (e *ProcessingError) Unwrap() error { return e.Cause }

// TabPolicy selects source processing, not a font metric or CSS tab stop.
type TabPolicy uint8

const (
	// RejectPreservedTabs leaves normal collapsing unchanged and rejects a tab in pre.
	RejectPreservedTabs TabPolicy = iota
	// ExpandTabsToFourSpaces substitutes four U+0020 characters per preserved
	// tab at any position. Tabs in normal mode still collapse as whitespace.
	ExpandTabsToFourSpaces
)

// InlineScope is detached normalized ancestry. Scope zero is the group owner
// (Parent == -1); every other Parent precedes its child in Scopes. WhiteSpace is
// already computed, including inheritance. Scopes contain no styles or DOM nodes.
type InlineScope struct {
	Parent     int
	WhiteSpace WhiteSpace
}

// InlineRun identifies consecutive decoded bytes and their containing scope.
// Runs partition Source exactly at scalar boundaries, in structural source order.
// Separate runs can carry different caller-owned font/paint/source metadata even
// when they share a scope. InputRun in the output preserves this correspondence.
type InlineRun struct {
	Range TextRange
	Scope int
}

// InlineInput describes one normalized inline group. Source is decoded UTF-8,
// after HTML parser preprocessing; this API never strips an initial pre newline.
// Scopes must contain the owner even for empty input. Atomics are sorted unique
// byte offsets selecting individual U+FFFC occurrences; their interiors belong
// to separate groups. Unlisted U+FFFC characters remain ordinary text.
type InlineInput struct {
	Source  string
	Scopes  []InlineScope
	Runs    []InlineRun
	Atomics []uint64
	Tabs    TabPolicy
}

// ProcessedRun assigns layout facts and first-contributor ownership to processed
// bytes. Preserve prevents line-edge space removal; Wrap permits considering
// optional Unicode/discretionary opportunities. Neither creates opportunities,
// overrides mandatory LF or authorizes splitting a shaping cluster.
type ProcessedRun struct {
	Range           TextRange
	InputRun, Scope int
	Preserve, Wrap  bool
}

// WrapBoundary resolves wrapping permission at run and atomic joins. Internal
// positions use ProcessedRun.Wrap. At a join after U+0020 or soft hyphen, its
// containing scope controls permission; other joins use the nearest common
// ancestor. This is permission only, not a Unicode break opportunity or penalty.
// LF-adjacent joins and paragraph endpoints need no optional-boundary record.
type WrapBoundary struct {
	Offset uint64
	Scope  int
	Wrap   bool
}

// InlinePlan owns independent result slices. Scopes retain the owner defaults
// and normalized ancestry, including scopes with only omitted or empty content.
// Spans partition original bytes; an expanded span maps one tab to four spaces,
// a collapsed span retains all contributors, and omitted spans consume source
// without output. InputRun on surviving output selects the first contributor.
// Callers may edit their result; no input slices or mutable services are retained.
type InlinePlan struct {
	Text       string
	Spans      []Span
	Scopes     []InlineScope
	Runs       []ProcessedRun
	Atomics    []uint64
	Boundaries []WrapBoundary
}

// PrepareInline processes normal/pre runs in one source-aware pass. Other modes
// remain explicitly unsupported. Normal behavior matches NormalizeNormal,
// including its established CR/form-feed collapse and non-CSS Unicode spaces.
// Pre preserves LF and literal spaces; CR, form feed, NEL, U+2028 and U+2029 are
// rejected pending a separate separator contract. Tabs require explicit policy.
// Normal spaces at group/forced-line edges are omitted; soft-line edge trimming
// remains a later layout operation. Atomic occurrences fence collapse.
func PrepareInline(in InlineInput) (InlinePlan, error) {
	if err := validateInline(in); err != nil {
		return InlinePlan{}, err
	}
	return processInline(in), nil
}

func processingError(r TextRange, cause error) error { return &ProcessingError{r, cause} }

// Each atomic occurrence spans one UTF-8 object replacement character.
const atomicPlaceholder = "\uFFFC"
const atomicBytes = uint64(len(atomicPlaceholder))

func validateInline(in InlineInput) error {
	bad := func(r TextRange) error { return processingError(r, ErrInlineInput) }
	length := uint64(len(in.Source))
	if !utf8.ValidString(in.Source) || len(in.Scopes) == 0 || in.Tabs > ExpandTabsToFourSpaces {
		return bad(TextRange{0, length})
	}
	for i, scope := range in.Scopes {
		if i == 0 && scope.Parent != -1 || i > 0 && (scope.Parent < 0 || scope.Parent >= i) {
			return bad(TextRange{})
		}
		if scope.WhiteSpace != WhiteSpaceNormal && scope.WhiteSpace != WhiteSpacePre {
			return processingError(TextRange{}, ErrWhitespaceMode)
		}
	}
	boundary := func(at uint64) bool { return at <= length && (at == length || utf8.RuneStart(in.Source[at])) }
	var end uint64
	closed := make([]bool, len(in.Scopes))
	previous := 0
	for _, run := range in.Runs {
		r := run.Range
		if r.Start != end || r.End <= r.Start || !boundary(r.Start) || !boundary(r.End) || run.Scope < 0 || run.Scope >= len(in.Scopes) {
			return bad(r)
		}
		common := commonScope(in.Scopes, previous, run.Scope)
		for p := previous; p != common; p = in.Scopes[p].Parent {
			closed[p] = true
		}
		for p := run.Scope; p != common; p = in.Scopes[p].Parent {
			if closed[p] {
				return bad(r)
			}
		}
		previous, end = run.Scope, r.End
		if in.Scopes[run.Scope].WhiteSpace == WhiteSpacePre {
			if err := validatePreserved(in, r); err != nil {
				return err
			}
		}
	}
	if end != length {
		return bad(TextRange{end, length})
	}
	for i, at := range in.Atomics {
		if at > length || length-at < atomicBytes || !boundary(at) ||
			in.Source[at:at+atomicBytes] != atomicPlaceholder || i > 0 && at <= in.Atomics[i-1] {
			return bad(TextRange{at, at})
		}
	}
	return nil
}

func validatePreserved(in InlineInput, r TextRange) error {
	for at, c := range in.Source[r.Start:r.End] {
		span := TextRange{r.Start + uint64(at), r.Start + uint64(at+utf8.RuneLen(c))}
		switch c {
		case '\t':
			if in.Tabs != ExpandTabsToFourSpaces {
				return processingError(span, ErrPreservedTab)
			}
		case '\r', '\f', '\u0085', '\u2028', '\u2029':
			return processingError(span, ErrPreservedSeparator)
		}
	}
	return nil
}

func commonScope(scopes []InlineScope, a, b int) int {
	// Parents precede children. Climbing the larger index first reaches
	// the nearest common ancestor without computing either depth.
	for a != b {
		if a > b {
			a = scopes[a].Parent
		} else {
			b = scopes[b].Parent
		}
	}
	return a
}

func processInline(in InlineInput) InlinePlan {
	plan := InlinePlan{Scopes: slices.Clone(in.Scopes)}
	var out strings.Builder
	emit := func(from, to uint64, value, kind string, runIndex int) {
		start := uint64(out.Len())
		out.WriteString(value)
		end := uint64(out.Len())
		plan.recordSpan(Span{start, end, from, to, kind}, runIndex, in.Runs[runIndex].Scope)
	}
	// Delay a whole run of collapsible bytes until the next character
	// determines whether the space touches a forced line edge. The first
	// contributing input run owns the space even across a style boundary.
	pendingRun := -1
	var pendingStart, pendingEnd uint64
	lineStart := true
	flush := func(edge bool) {
		if pendingRun < 0 {
			return
		}
		value, kind := " ", "collapsed"
		if edge || lineStart {
			value, kind = "", "omitted"
		} else if in.Source[pendingStart:pendingEnd] == " " {
			kind = ""
		}
		emit(pendingStart, pendingEnd, value, kind, pendingRun)
		pendingRun = -1
	}
	atomic := 0
	for i, run := range in.Runs {
		pre := in.Scopes[run.Scope].WhiteSpace == WhiteSpacePre
		for at, c := range in.Source[run.Range.Start:run.Range.End] {
			from := run.Range.Start + uint64(at)
			to := from + uint64(utf8.RuneLen(c))
			if !pre && IsCollapsible(c) {
				if pendingRun < 0 {
					pendingRun, pendingStart = i, from
				}
				pendingEnd = to
				continue
			}
			flush(c == '\n')
			if atomic < len(in.Atomics) && in.Atomics[atomic] == from {
				plan.Atomics = append(plan.Atomics, uint64(out.Len()))
				atomic++
			}
			if pre && c == '\t' {
				emit(from, to, "    ", "expanded", i)
			} else {
				emit(from, to, in.Source[from:to], "", i)
			}
			lineStart = c == '\n'
		}
	}
	flush(true)
	plan.Text = out.String()
	plan.resolveWrapping()
	return plan
}

// Identity spans can cross a run boundary. Style ownership cannot, so
// coalesce the source map and the processed runs independently.
func (p *InlinePlan) recordSpan(span Span, runIndex, scope int) {
	n := len(p.Spans)
	if span.Kind == "" && n > 0 && p.Spans[n-1].Kind == "" && p.Spans[n-1].SourceEnd == span.SourceStart {
		p.Spans[n-1].SourceEnd, p.Spans[n-1].End = span.SourceEnd, span.End
	} else {
		p.Spans = append(p.Spans, span)
	}
	if span.Start == span.End {
		return // Omitted source has no output run.
	}
	n = len(p.Runs)
	if n > 0 && p.Runs[n-1].InputRun == runIndex {
		p.Runs[n-1].Range.End = span.End
		return
	}
	preserve := p.Scopes[scope].WhiteSpace == WhiteSpacePre
	p.Runs = append(p.Runs, ProcessedRun{
		Range: TextRange{span.Start, span.End}, InputRun: runIndex, Scope: scope,
		Preserve: preserve, Wrap: !preserve,
	})
}

func (p *InlinePlan) resolveWrapping() {
	var joins []uint64
	for _, run := range p.Runs {
		joins = append(joins, run.Range.Start)
	}
	for _, at := range p.Atomics {
		joins = append(joins, at, at+atomicBytes)
	}
	slices.Sort(joins)
	joins = slices.Compact(joins)
	i := 0
	for _, at := range joins {
		if at == 0 || at == uint64(len(p.Text)) {
			continue
		}
		for p.Runs[i].Range.End < at {
			i++
		}
		left, right := p.Runs[i], p.Runs[i]
		if left.Range.End == at {
			right = p.Runs[i+1]
		}
		before, _ := utf8.DecodeLastRuneInString(p.Text[:at])
		after, _ := utf8.DecodeRuneInString(p.Text[at:])
		if before == '\n' || after == '\n' {
			continue
		}
		scope := commonScope(p.Scopes, left.Scope, right.Scope)
		if before == ' ' || before == '\u00ad' {
			scope = left.Scope
		}
		p.Boundaries = append(p.Boundaries, WrapBoundary{at, scope, p.Scopes[scope].WhiteSpace == WhiteSpaceNormal})
	}
}

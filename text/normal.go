package text

// Span maps half-open processed UTF-8 bytes to original decoded input bytes.
// Kind is empty for identity, collapsed for many-to-one whitespace, omitted for
// source with no output, or expanded for a tab's one-to-four substitution.
// Non-identity spans are whole associations; do not use identity byte arithmetic
// to project a partial expanded or collapsed span.
type Span struct {
	Start, End             uint64
	SourceStart, SourceEnd uint64
	Kind                   string
}

// IsCollapsible identifies the existing normal-mode CSS document whitespace
// profile. Nonbreaking spaces and other Unicode separators remain unchanged.
func IsCollapsible(r rune) bool {
	switch r {
	case ' ', '\t', '\n', '\r', '\f':
		return true
	}
	return false
}

// NormalizeNormal processes one valid UTF-8 inline group with normal whitespace.
// Segment breaks become spaces; repeated whitespace collapses and group edges
// are trimmed. Returned mappings account for every input byte. This convenience
// entry uses PrepareInline's engine; it has no separate normalization algorithm.
// The caller must supply valid UTF-8; invalid input panics. Use PrepareInline for
// checked input and for mixed modes, ancestry, atomics or explicit tab expansion.
func NormalizeNormal(source string) (string, []Span) {
	in := InlineInput{Source: source, Scopes: []InlineScope{{Parent: -1, WhiteSpace: WhiteSpaceNormal}}}
	if len(source) > 0 {
		in.Runs = []InlineRun{{Range: TextRange{0, uint64(len(source))}, Scope: 0}}
	}
	p, err := PrepareInline(in)
	if err != nil {
		panic(err)
	}
	return p.Text, p.Spans
}

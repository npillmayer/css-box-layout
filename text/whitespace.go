package text

import "strings"

// WhiteSpace is the computed CSS white-space value. Adapters resolve inheritance;
// layout construction carries inherited values separately from text processing.
// Core uses it for box generation; inline services must implement or explicitly
// reject unsupported modes when transforming, measuring and laying out text.
type WhiteSpace uint8

const (
	WhiteSpaceNormal WhiteSpace = iota
	WhiteSpaceNowrap
	WhiteSpacePre
	WhiteSpacePreWrap
	WhiteSpacePreLine
	WhiteSpaceBreakSpaces
)

// CollapsesEntirely reports whether whitespace-only source can be suppressed during
// box generation. It does not process text or admit a mode for paragraph layout.
func (w WhiteSpace) CollapsesEntirely(s string) bool {
	switch w {
	case WhiteSpaceNormal, WhiteSpaceNowrap:
		return strings.Trim(s, " \t\n\r\f") == ""
	case WhiteSpacePreLine:
		return strings.Trim(s, " \t") == "" // Segment breaks survive.
	default:
		return s == ""
	}
}

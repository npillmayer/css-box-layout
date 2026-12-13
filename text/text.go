package text

// TextPos is a byte offset in decoded UTF-8 text.
type TextPos = uint64

// TextRange identifies the half-open interval [Start, End) in bytes.
// Use offsets at rune boundaries. Equal endpoints denote an empty range.
type TextRange struct{ Start, End TextPos }

// TextSourceID identifies a text source in the caller’s collection.
type TextSourceID uint32

// TextRef locates a range within a source. The caller owns the source bytes.
type TextRef struct {
	Source TextSourceID
	Range  TextRange
}

// TextSource reports the identity and byte length of a decoded source.
type TextSource interface {
	ID() TextSourceID
	LenBytes() uint64
}

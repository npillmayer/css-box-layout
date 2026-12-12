package layout

import (
	"github.com/npillmayer/css-box-layout/text"
)

type Edges struct{ Top, Right, Bottom, Left float32 }

// LayoutNode is structural input. Geometry belongs to result tables, not nodes;
// callers and adapters must treat a published tree and its styles as immutable.
type LayoutNode struct {
	Custom           CustomBlock      // explicit indivisible block interior; no source children
	collapsibleText  bool             // derived from source text and computed white-space during build
	markerFontSizePx float32          // generated leaf's source font before anonymous normalization
	Replaced         *ReplacedContent // copied during build; no children or paragraph strut
	BoxID            BoxID
	NodeID           NodeID
	Box              BoxKind
	FC               FormattingContextKind
	// EstablishesBFC records an independent internal block formatting context.
	// An in-flow flow-root's own margins still participate in outer flow;
	// fixed roots do not participate there. The supplied root is separately contained.
	// Build sets this for tables, cells, non-replaced flow-root containers and fixed roots;
	// ordinary and anonymous block containers leave it false.
	EstablishesBFC bool
	// AllowTextOverflow permits horizontal text bounds outside this exact block
	// container's allocation during finite fitting. It applies to its direct
	// anonymous inline group, not nested owners, borders, atomics or markers.
	// This explicit caller-resolved policy defaults to false. Build never infers
	// it from a tag or whitespace style; set anonymous block owners individually.
	// Snapshotting and child/paragraph projection retain it with this BoxID.
	AllowTextOverflow bool
	Style             *ComputedStyle
	// Marker is an owned generated occurrence on a visible list principal.
	// An inside BoxMarker leaf shares that immutable descriptor; outside markers
	// are metadata only. Neither form introduces source text.
	Marker   *MarkerOccurrence
	Children []*LayoutNode
	Text     text.TextRef // For BoxText only (range in base rope)
}

type BoxKind uint8

const (
	BoxBlock BoxKind = iota
	BoxInline
	BoxText
	BoxAnonymousBlock
	BoxAnonymousInline
	BoxInlineBlock // atomic inline, lays out children with block rules
	BoxMarker      // generated inside-marker leaf; metrics replace ordinary box sizing
	BoxTable
	BoxTableHeaderGroup
	BoxTableRowGroup // body group
	BoxTableRow
	BoxTableCell
	BoxCustom // explicit fixed or formatted block interior
)

// IsBlockContainer describes ordinary block/paragraph ownership, independent of
// outer participation. Cells own inline groups; table principals dispatch separately.
func IsBlockContainer(kind BoxKind) bool {
	switch kind {
	case BoxBlock, BoxAnonymousBlock, BoxInlineBlock, BoxTableCell, BoxCustom:
		return true
	default:
		return false
	}
}

// IsBlockLevel excludes inline-blocks, which participate atomically in inline flow.
func IsBlockLevel(kind BoxKind) bool {
	return kind == BoxBlock || kind == BoxAnonymousBlock || kind == BoxTable || kind == BoxCustom
}

type FormattingContextKind uint8

const (
	FCNone FormattingContextKind = iota
	// FCBlock identifies internal block layout, not establishment of a new BFC.
	FCBlock
	FCInline
	FCTable
)

type Rect struct{ X, Y, W, H float32 }

type BoxMetrics struct {
	MarginTop, MarginBottom float32
	// later: left/right, padding, border
}

type LengthKind uint8

const (
	LenPx LengthKind = iota
	LenPercent
	LenEm
	LenAuto
)

type Length struct {
	Kind  LengthKind
	Value float32 // px, percent (0..1), em
}

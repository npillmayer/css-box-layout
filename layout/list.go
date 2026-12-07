package layout

import (
	"errors"
	"fmt"

	"github.com/npillmayer/css-box-layout/text"
)

// ListMarkerType is a resolved marker selection, not CSS syntax.
type ListMarkerType uint8

const (
	ListMarkerInvalid ListMarkerType = iota
	ListMarkerNone
	ListMarkerDisc
	ListMarkerCircle
	ListMarkerSquare
)

// ListMarkerPosition records the resolved position, including when Type is None.
type ListMarkerPosition uint8

const (
	ListPositionInvalid ListMarkerPosition = iota
	ListPositionOutside
	ListPositionInside
)

// ListStyle describes an item's already resolved list properties. It is not
// inherited by construction. Both zero enums are invalid; None is explicit.
type ListStyle struct {
	Type     ListMarkerType
	Position ListMarkerPosition
}

// DefaultListStyle explicitly selects disc/outside.
func DefaultListStyle() ListStyle {
	return ListStyle{Type: ListMarkerDisc, Position: ListPositionOutside}
}

var (
	// ErrInvalidList identifies malformed or inconsistent typed list input.
	ErrInvalidList = errors.New("invalid list input")
	// ErrUnsupportedList identifies valid list semantics outside the current profile.
	ErrUnsupportedList = errors.New("unsupported list layout")
)

func validateListStyle(s ComputedStyle) error {
	if s.List == nil {
		return nil
	}
	if !finite(s.FontSizePx) || s.FontSizePx < 0 {
		return fmt.Errorf("%w: invalid source font size", ErrInvalidList)
	}
	l := *s.List
	if l.Type < ListMarkerNone || l.Type > ListMarkerSquare ||
		(l.Position != ListPositionOutside && l.Position != ListPositionInside) {
		return fmt.Errorf("%w: type=%d position=%d", ErrInvalidList, l.Type, l.Position)
	}
	if s.Position != PositionStatic {
		return fmt.Errorf("%w: positioned list item", ErrUnsupportedList)
	}
	return nil
}

func validateRenderList(r *RenderNode, s ComputedStyle) error {
	if r.Display.ListItem != (s.List != nil) {
		return fmt.Errorf("%w: Display.ListItem requires an explicit Style.List, and non-items require nil", ErrInvalidList)
	}
	if r.Display.ListItem && (r.Display.Outer != OuterBlock || r.Display.Inner != InnerFlow || r.Replaced != nil) {
		return fmt.Errorf("%w: expected a non-replaced block flow list item", ErrUnsupportedList)
	}
	return nil
}

// In normalized input, List on the principal style is the item-role signal.
// Check every entry path, including trees supplied without the render builder.
func validateListNode(n *LayoutNode) error {
	if n.Box == BoxMarker {
		m := n.Marker
		if m == nil || m.ID == 0 || m.ID != n.BoxID || m.Item == m.ID || m.Position != ListPositionInside || m.Type < ListMarkerDisc || m.Type > ListMarkerSquare || n.Style != nil || len(n.Children) != 0 || n.Replaced != nil || n.EstablishesBFC || n.NodeID != 0 || n.Text != (text.TextRef{}) || n.collapsibleText || n.FC != FCInline {
			return fmt.Errorf("%w: malformed marker leaf %d", ErrInvalidList, n.BoxID)
		}
		return nil
	}
	s := styleOrDefault(n.Style)
	if err := validateListStyle(s); err != nil {
		return err
	}
	if s.List != nil {
		if n.Box != BoxBlock {
			return fmt.Errorf("%w: item style requires a principal block", ErrInvalidList)
		}
		if n.Replaced != nil || n.EstablishesBFC {
			return fmt.Errorf("%w: replaced or independent-BFC list item", ErrUnsupportedList)
		}
	}
	visible := s.List != nil && s.List.Type != ListMarkerNone
	if visible != (n.Marker != nil) {
		return fmt.Errorf("%w: visible item requires a marker; other nodes require none", ErrInvalidList)
	}
	if m := n.Marker; m != nil {
		if m.ID == 0 || m.ID == n.BoxID || m.Item != n.BoxID || m.Source != n.NodeID || m.Type != s.List.Type || m.Position != s.List.Position {
			return fmt.Errorf("%w: inconsistent marker %d on item %d", ErrInvalidList, m.ID, n.BoxID)
		}
	}
	return nil
}

// Fitting must not strip or silently omit visible decoration before its
// consumption protocol is implemented (BOX-LIST-04).
func validateFitListNode(n *LayoutNode) error {
	if n.Box == BoxMarker {
		return fmt.Errorf("%w: marker leaf in fitting", ErrUnsupportedList)
	}
	if s := styleOrDefault(n.Style); s.List != nil && s.List.Type >= ListMarkerDisc && s.List.Type <= ListMarkerSquare {
		return fmt.Errorf("%w: visible markers in fitting", ErrUnsupportedList)
	}
	return validateListNode(n)
}

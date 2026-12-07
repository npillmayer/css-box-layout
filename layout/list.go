package layout

import (
	"errors"
	"fmt"
)

// ListMarkerType is a resolved marker selection, not CSS syntax. Only None
// currently executes; the visible selections are reserved for later stages.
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

// DefaultListStyle explicitly selects disc/outside. Visible markers are not
// implemented yet; select ListMarkerNone for the current executable profile.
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
	l := *s.List
	if l.Type < ListMarkerNone || l.Type > ListMarkerSquare ||
		(l.Position != ListPositionOutside && l.Position != ListPositionInside) {
		return fmt.Errorf("%w: type=%d position=%d", ErrInvalidList, l.Type, l.Position)
	}
	if s.Position != PositionStatic {
		return fmt.Errorf("%w: positioned list item", ErrUnsupportedList)
	}
	if l.Type != ListMarkerNone {
		return fmt.Errorf("%w: visible marker type=%d", ErrUnsupportedList, l.Type)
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
	return nil
}

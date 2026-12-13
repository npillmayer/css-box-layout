package layout

// LayoutGeometry gives a box’s border frame and content rectangle in CSS
// pixels. Both origins are relative to the content origin of RelativeTo.
// Zero identifies the receiving rectangle or the local viewport for fixed layout.
type LayoutGeometry struct {
	RelativeTo BoxID
	Frame      Rect
	Content    Rect
}

// LayoutGeometryTable indexes geometry by [BoxID] within one layout result.
type LayoutGeometryTable map[BoxID]LayoutGeometry

// LayoutPolicy is reserved for flow layout options. Use its zero value.
type LayoutPolicy struct{}

// LayoutContext is accepted by [FlowLayout] for the layout environment.
// The current implementation takes its constraints from the used values.
type LayoutContext struct {
	ContainingBlock Rect
	Policy          LayoutPolicy
}

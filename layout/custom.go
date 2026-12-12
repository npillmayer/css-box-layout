package layout

import (
	"context"
	"fmt"
	"slices"
)

// CustomBlock is immutable, explicitly admitted block content. It retains either
// finished geometry or a formatter capability, never execution services. Logical
// children are inspection identities; they are not CSS children or resumable cuts.
type CustomBlock struct{ data *customBlockData }
type customBlockData struct {
	fixed      Box
	capability Capability
	children   []BoxSourceRef
	continuing bool
}

// FixedBlock admits an immutable finished interior without resizing or execution.
func FixedBlock(box Box) (CustomBlock, error) {
	if !box.Valid() {
		return CustomBlock{}, ErrInvalidBox
	}
	return CustomBlock{&customBlockData{fixed: box}}, nil
}

// FormattedBlock preserves the complete formatter's logical input order. Exact
// child scopes and coverage remain the executor's responsibility.
func FormattedBlock(capability Capability, children ...BoxSourceRef) (CustomBlock, error) {
	if !capability.Valid() {
		return CustomBlock{}, ErrInvalidCapability
	}
	for _, c := range children {
		if !c.Valid() {
			return CustomBlock{}, ErrInvalidCapability
		}
	}
	return CustomBlock{&customBlockData{capability: capability, children: slices.Clone(children)}}, nil
}
func (b CustomBlock) Valid() bool { return b.data != nil }
func (b CustomBlock) Capability() Capability {
	if !b.Valid() {
		return Capability{}
	}
	return b.data.capability
}
func (b CustomBlock) Children() []BoxSourceRef {
	if !b.Valid() {
		return nil
	}
	return slices.Clone(b.data.children)
}
func (b CustomBlock) Fixed() Box {
	if !b.Valid() {
		return Box{}
	}
	return b.data.fixed
}

func (b CustomBlock) complete(ctx context.Context, width float32, executor ContainerExecutor) (Box, error) {
	if !b.Valid() {
		return Box{}, ErrInvalidBox
	}
	if err := ChargeWork(ctx); err != nil {
		return Box{}, err
	}
	if b.data.fixed.Valid() {
		return b.data.fixed, nil
	}
	if nilInterfaceValue(executor) {
		return Box{}, &ExtensionError{b.Capability(), "compose", ErrUnsupportedCapability}
	}
	box, err := executor.ComposeContainer(ctx, b.Capability(), ContainerRequest{Width: width})
	if err != nil {
		return Box{}, err
	}
	if err := ctx.Err(); err != nil {
		return Box{}, err
	}
	i, ok := box.Info()
	if !ok || i.Width != width {
		return Box{}, &ExtensionError{b.Capability(), "compose", fmt.Errorf("%w: allocation must equal resolved content width", ErrInvalidBox)}
	}
	return box, nil
}

func validateCustomNode(n *LayoutNode) error {
	if n == nil {
		return nil
	}
	if n.Box != BoxCustom && !n.Custom.Valid() {
		return nil
	}
	s := styleOrDefault(n.Style)
	if n.Box != BoxCustom || !n.Custom.Valid() || !n.EstablishesBFC || len(n.Children) != 0 || n.Replaced != nil || n.Marker != nil || s.List != nil || s.Table != nil || s.Position != PositionStatic || n.AllowTextOverflow {
		return fmt.Errorf("%w: custom block requires static contained leaf without source children", ErrUnsupportedCapability)
	}
	return nil
}

func containsCustom(n *LayoutNode) bool {
	if n == nil {
		return false
	}
	if n.Custom.Valid() || n.Box == BoxCustom {
		return true
	}
	for _, c := range n.Children {
		if containsCustom(c) {
			return true
		}
	}
	return false
}

func buildCustomNode(r *RenderNode, id BoxID, style *ComputedStyle) (*LayoutNode, error) {
	n := &LayoutNode{BoxID: id, NodeID: r.ID, Box: BoxCustom, FC: FCBlock, EstablishesBFC: true, Style: style, Custom: r.Custom}
	if r.Display.Kind != DisplayBox || r.Display.Outer != OuterBlock || (r.Display.Inner != InnerFlow && r.Display.Inner != InnerFlowRoot) || r.Display.ListItem || r.Replaced != nil || len(r.Children()) != 0 {
		return nil, buildError(r.ID, fmt.Errorf("%w: custom admission requires static block flow without source children", ErrUnsupportedCapability))
	}
	if err := validateCustomNode(n); err != nil {
		return nil, buildError(r.ID, err)
	}
	return n, nil
}

// customLayout is private replay dispatch, independent of paragraph services.
type customLayout interface {
	customBox(*LayoutNode, float32) (Box, error)
}
type customFlow struct {
	InlineLayouter
	ctx      context.Context
	executor ContainerExecutor
	boxes    map[BoxID]Box
}

func (p *customFlow) customBox(n *LayoutNode, width float32) (Box, error) {
	b, err := n.Custom.complete(p.ctx, width, p.executor)
	if err == nil {
		p.boxes[n.BoxID] = b
	}
	return b, err
}
func (p *customFlow) LayoutInline(req InlineRequest) (InlineResult, error) {
	if nilInterfaceValue(p.InlineLayouter) {
		return InlineResult{}, fmt.Errorf("inline layouter required")
	}
	return p.InlineLayouter.LayoutInline(req)
}

// BoxFits checks every retained structural allocation and exact owner's text
// policy. It never lays out, clips, splits or consumes anything. Zero sizes fit
// normally; the adapter owns their logical acceptance.
func BoxFits(box Box, width, height float32) (bool, error) {
	if !box.Valid() || !finite(width) || !finite(height) || width < 0 || height < 0 {
		return false, ErrInvalidBox
	}
	return boxFitsAt(box, width, height, 0, 0, false), nil
}

func boxFitsAt(box Box, width, height float32, ox, oy float64, deferY bool) bool {
	fits := true
	check := func(rect Rect, x, y float64, textOverflow bool) {
		left, top := x+float64(rect.X), y+float64(rect.Y)
		right, bottom := left+float64(rect.W), top+float64(rect.H)
		if !finiteCSS(left) || !finiteCSS(top) || !finiteCSS(right) || !finiteCSS(bottom) || !textOverflow && (left < 0 || right > float64(width)) || !deferY && (top < 0 || bottom > float64(height)) {
			fits = false
		}
	}
	_ = walkBox(box, func(b Box, x, y float64, _ []int) error {
		x, y = x+ox, y+oy
		check(Rect{W: b.data.info.Width, H: b.data.info.Height}, x, y, false)
		for _, a := range b.data.retained.allocations {
			check(a.bounds, x+a.x, y+a.y, false)
		}
		for _, p := range b.data.retained.paragraphs {
			px, py := x+float64(p.x), y+float64(p.y)
			check(Rect{W: p.extent.W, H: p.extent.H}, px, py, false)
			if p.extent.W > p.ownerWidth || !p.allowTextOverflow && !textFitsWidth(p.textBounds, p.ownerWidth) {
				fits = false
			}
			check(p.textBounds, px, py, p.allowTextOverflow)
		}
		return nil
	})
	return fits
}

func validateCustomTree(root *LayoutNode, forbidden bool) error {
	type item struct {
		node      *LayoutNode
		forbidden bool
	}
	stack := []item{{root, forbidden}}
	seen := map[*LayoutNode]bool{}
	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n := current.node
		if n == nil {
			continue
		}
		// The owning tree validator reports malformed topology with its own
		// diagnostic. Do not recurse forever before it gets that opportunity.
		if seen[n] {
			continue
		}
		seen[n] = true
		if err := validateCustomNode(n); err != nil {
			return err
		}
		if n.Box == BoxCustom && current.forbidden {
			return ErrUnsupportedCapability
		}
		blocked := current.forbidden || n.Box == BoxInline || n.Box == BoxInlineBlock || n.Box == BoxAnonymousInline || isTableBox(n.Box) || n.Marker != nil
		for _, c := range n.Children {
			stack = append(stack, item{c, blocked})
		}
	}
	return nil
}

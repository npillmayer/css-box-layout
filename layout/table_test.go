package layout

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/npillmayer/css-box-layout/text"
)

var tableDisplay = Display{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerTable}

func tablePart(id NodeID, role TableRole, children ...*RenderNode) *RenderNode {
	return newRenderElement(id, Display{Kind: DisplayInternal, Internal: role}, children...)
}

func tableInput() *RenderNode {
	image := newRenderElement(21, inlineDisplay)
	image.Style = &ComputedStyle{Width: lenPx(36)}
	image.Replaced = &ReplacedContent{Height: 12}
	n := newRenderElement(10, tableDisplay,
		tablePart(11, TableRoleHeaderGroup, tablePart(12, TableRoleRow,
			tablePart(13, TableRoleCell, newRenderText(14, "header")), tablePart(15, TableRoleCell))),
		tablePart(16, TableRoleBodyGroup, tablePart(17, TableRoleRow,
			tablePart(18, TableRoleCell, newRenderElement(19, inlineDisplay, newRenderText(20, "body"), image)),
			tablePart(22, TableRoleCell, newRenderText(23, "last")))))
	s := DefaultComputedStyle()
	s.Table = &TableStyle{BorderSpacingX: Length{Kind: LenEm, Value: 0.5}, BorderSpacingY: lenPx(4)}
	s.FontSizePx = 12
	n.Style = &s
	return n
}

func tableCases(t *testing.T, section string) []struct {
	ID       string
	Expected json.RawMessage
} {
	t.Helper()
	data, err := os.ReadFile("testdata/tables/box-table-00.json")
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err := json.Unmarshal(data, &sections); err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID       string
		Expected json.RawMessage
	}
	if err := json.Unmarshal(sections[section], &cases); err != nil {
		t.Fatal(err)
	}
	return cases
}

func tableExpected(t *testing.T, expected json.RawMessage, actual any) {
	t.Helper()
	encoded, err := json.Marshal(actual)
	if err != nil {
		t.Fatal(err)
	}
	var want, got any
	if err := json.Unmarshal(expected, &want); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s; want %s", encoded, expected)
	}
}

func TestTableDisplay(t *testing.T) {
	if DefaultComputedStyle().Table != nil || (TableStyle{}) != (TableStyle{lenPx(0), lenPx(0)}) {
		t.Fatal("implicit table defaults")
	}
	for _, d := range []Display{tableDisplay, {Kind: DisplayBox, Outer: OuterInline, Inner: InnerTable}} {
		for _, list := range []bool{false, true} {
			d.ListItem = list
			if err := d.Validate(); err != nil {
				t.Fatal(d, err)
			}
		}
	}
	for i, name := range []string{"table-header-group", "table-row-group", "table-row", "table-cell"} {
		d := Display{Kind: DisplayInternal, Internal: TableRole(i + 1)}
		if d.Validate() != nil || d.String() != name {
			t.Fatal(d)
		}
	}
	if tableDisplay.String() != "block table" {
		t.Fatal(tableDisplay)
	}
	for _, d := range []Display{
		{Kind: DisplayInternal}, {Kind: DisplayInternal, Internal: 99},
		{Kind: DisplayInternal, Internal: TableRoleRow, Outer: OuterBlock},
		{Kind: DisplayInternal, Internal: TableRoleCell, Inner: InnerFlow},
		{Kind: DisplayInternal, Internal: TableRoleCell, ListItem: true},
		{Kind: DisplayBox, Outer: OuterBlock, Inner: InnerTable, Internal: TableRoleRow},
		{Kind: DisplayNone, Internal: TableRoleRow},
	} {
		if !errors.Is(d.Validate(), ErrInvalidDisplay) {
			t.Fatal(d)
		}
		assertBuildDisplayError(t, newRenderElement(1, blockDisplay, newRenderElement(2, d)), ErrInvalidDisplay, 2)
	}
}

func TestTableConstructionOwnershipAndGroups(t *testing.T) {
	input := tableInput()
	before := copyRenderProjection(input)
	trees, provenance, err := BuildLayoutTreesWithProvenance(input, BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	root := trees.Flow
	if len(trees.Fixed) != 0 || !reflect.DeepEqual(input, before) {
		t.Fatal("source mutation or diversion")
	}
	if found, err := validateTableTree(root); !found || err != nil {
		t.Fatal(found, err)
	}
	again := buildGroupFixture(t, input)
	if !reflect.DeepEqual(root, again) {
		t.Fatal("nondeterministic construction")
	}
	if root.Style == input.Style || root.Style.Table == input.Style.Table || root.Style.Table == again.Style.Table {
		t.Fatal("shared table style")
	}
	groups := slices.Collect(InlineGroups(root))
	if len(groups) != 4 {
		t.Fatal(groups)
	}
	for i, id := range []NodeID{13, 15, 18, 22} {
		g := groups[i]
		if g.Owner.NodeID != id || g.Owner.Box != BoxTableCell || g.Owner.FC != FCInline || !g.Owner.EstablishesBFC || IsBlockLevel(g.Owner.Box) || !IsBlockContainer(g.Owner.Box) || g.ParentAtomic != nil || g.Group.Box != BoxAnonymousInline {
			t.Fatalf("cell group %d: %+v", i, g)
		}
		if g.Owner.Style.Table != nil || g.Group.Style.Table != nil || g.Group.Style.FontSizePx != 12 {
			t.Fatal("style inheritance")
		}
	}
	if len(groups[1].Group.Children) != 0 || len(groups[2].Atomics) != 1 || groups[2].Atomics[0].NodeID != 21 || groups[2].Atomics[0].Replaced == input.ChildrenNodes[1].ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[1].Replaced {
		t.Fatal("empty group or replaced snapshot")
	}
	if !IsBlockLevel(root.Box) || IsBlockContainer(root.Box) || root.FC != FCTable || !root.EstablishesBFC {
		t.Fatal("table role")
	}
	for _, g := range root.Children {
		for _, n := range []*LayoutNode{g, g.Children[0]} {
			if n.FC != FCNone || n.EstablishesBFC || IsBlockContainer(n.Box) || IsBlockLevel(n.Box) {
				t.Fatal("structural role")
			}
		}
	}
	ids := map[BoxID]bool{}
	var walk func(*LayoutNode)
	walk = func(n *LayoutNode) {
		if n.BoxID == 0 || ids[n.BoxID] {
			t.Fatal("duplicate/zero identity")
		}
		ids[n.BoxID] = true
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	for _, s := range provenance.Sources() {
		if s.Before.Disposition != BoundaryRetained || s.After.Disposition != BoundaryRetained || len(s.Occurrences) != 1 || !ids[s.Occurrences[0]] || s.Before.Position.Order >= s.After.Position.Order {
			t.Fatal("lost source boundary", s)
		}
	}
	if len(provenance.Boundaries()) != 2*len(ids) {
		t.Fatal("lost structural boundaries")
	}
	copy := copyTestTree(root)
	for range InlineGroups(root) {
		break
	}
	groups[2].Atomics[0] = nil
	if fresh := slices.Collect(InlineGroups(root)); fresh[2].Atomics[0] == nil || !reflect.DeepEqual(root, copy) {
		t.Fatal("iterator ownership")
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 4 {
				if len(slices.Collect(InlineGroups(root))) != 4 {
					t.Error("concurrent enumeration")
				}
			}
		})
	}
	wg.Wait()
	input.Style.Table.BorderSpacingX.Value = 99
	input.ChildrenNodes[0].ChildrenNodes = nil
	if root.Style.Table.BorderSpacingX.Value != 0.5 || !reflect.DeepEqual(root, copy) {
		t.Fatal("source edit escaped snapshot")
	}
}

func TestTableStructureFixtures(t *testing.T) {
	for _, tc := range tableCases(t, "structure") {
		t.Run(tc.ID, func(t *testing.T) {
			input := tableInput()
			var actual map[string]any
			switch tc.ID {
			case "header-root":
				input.ChildrenNodes = input.ChildrenNodes[:1]
				r := buildGroupFixture(t, input)
				groups := slices.Collect(InlineGroups(r))
				owners := "cells"
				for _, g := range groups {
					if g.Owner.Box != BoxTableCell {
						owners = "wrong"
					}
				}
				actual = map[string]any{"groups": len(groups), "owners": owners, "root": "BoxTable", "table_bfc": r.EstablishesBFC, "cell_bfc": groups[0].Owner.EstablishesBFC, "synthetic_table_paragraphs": len(groups) - 2}
			case "table-between-blocks":
				input.ChildrenNodes = input.ChildrenNodes[:1]
				input.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes = input.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[:1]
				r := buildGroupFixture(t, newRenderElement(1, blockDisplay, newRenderElement(2, blockDisplay, newRenderText(3, "before")), input, newRenderElement(4, blockDisplay, newRenderText(5, "after"))))
				groups := slices.Collect(InlineGroups(r))
				if len(groups) != 3 || groups[0].Owner.NodeID != 2 || groups[1].Owner.NodeID != 13 || groups[2].Owner.NodeID != 4 {
					t.Fatal("structural order", groups)
				}
				actual = map[string]any{"order": "before,cell,after", "table_is_block_level": IsBlockLevel(r.Children[1].Box), "table_is_block_container": IsBlockContainer(r.Children[1].Box)}
			case "list-table-barrier":
				r := buildGroupFixture(t, outsideItem(1, input))
				p := newMarkerPass(r)
				if len(p.items) != 1 || p.items[0].target != 0 {
					t.Fatal("marker crossed table boundary")
				}
				actual = map[string]any{"marker_target": "item-start-fallback", "cell_first_line_requests": len(p.targets)}
			case "hidden-table-subtree":
				input.Style.Table = nil
				input.ChildrenNodes[0].Display = Display{}
				hidden := newRenderElement(1, noneDisplay, input)
				calls := 0
				r, p, err := BuildLayoutTreesWithProvenance(hidden, BuildOptions{ReadText: func(text.TextRef) (string, error) { calls++; return "", errors.New("hidden read") }})
				if err != nil || r.Flow != nil || len(r.Fixed) != 0 {
					t.Fatal(r, err)
				}
				for _, s := range p.Sources() {
					if s.Before.Disposition != BoundarySuppressed {
						t.Fatal(s)
					}
				}
				actual = map[string]any{"error": nil, "callbacks": calls, "provenance": p.Sources()[0].Before.Disposition}
			case "interstitial-collapsible-whitespace":
				for _, group := range input.ChildrenNodes {
					group.ChildrenNodes[0].ChildrenNodes = group.ChildrenNodes[0].ChildrenNodes[:1]
				}
				input.ChildrenNodes = slices.Insert(input.ChildrenNodes, 1, newRenderText(30, " \n\t"))
				r, p, err := BuildLayoutTreesWithProvenance(input, BuildOptions{})
				if err != nil {
					t.Fatal(err)
				}
				var disposition BoundaryDisposition
				for _, s := range p.Sources() {
					if s.Source == 30 {
						disposition = s.Before.Disposition
						if s.After.Disposition != disposition || len(s.Occurrences) != 0 {
							t.Fatal(s)
						}
					}
				}
				actual = map[string]any{"rows": len(r.Flow.Children[0].Children) + len(r.Flow.Children[1].Children), "paragraphs": len(slices.Collect(InlineGroups(r.Flow))), "whitespace_provenance": disposition}
			default:
				t.Fatal("unimplemented structural fixture", tc.ID)
			}
			tableExpected(t, tc.Expected, actual)
		})
	}
}

func tableBuildError(t *testing.T, input *RenderNode, at NodeID, causes ...error) {
	t.Helper()
	check := func(err error) {
		t.Helper()
		var located *BuildError
		if !errors.As(err, &located) || located.RootID != input.ID || !located.HasNode || located.NodeID != at {
			t.Fatalf("wrong error location: %v; want root %d node %d", err, input.ID, at)
		}
		for _, cause := range causes {
			if !errors.Is(err, cause) {
				t.Fatalf("%v does not wrap %v", err, cause)
			}
		}
	}
	r, err := BuildLayoutTree(input, BuildOptions{})
	if r != nil {
		t.Fatal("partial tree")
	}
	check(err)
	trees, err := BuildLayoutTrees(input, BuildOptions{})
	if trees != nil {
		t.Fatal("partial trees")
	}
	check(err)
	trees, p, err := BuildLayoutTreesWithProvenance(input, BuildOptions{})
	if trees != nil || p != nil {
		t.Fatal("partial provenance")
	}
	check(err)
}

func TestTableRejectionFixtures(t *testing.T) {
	for _, tc := range tableCases(t, "rejections") {
		t.Run(tc.ID, func(t *testing.T) {
			n := tableInput()
			header, body := n.ChildrenNodes[0], n.ChildrenNodes[1]
			row, cell := header.ChildrenNodes[0], header.ChildrenNodes[0].ChildrenNodes[0]
			at := n.ID
			setStyle := func(r *RenderNode) *ComputedStyle {
				s := DefaultComputedStyle()
				r.Style = &s
				at = r.ID
				return r.Style
			}
			switch tc.ID {
			case "missing-table-style":
				n.Style.Table = nil
			case "stray-table-style":
				setStyle(cell).Table = &TableStyle{}
			case "negative-spacing":
				n.Style.Table.BorderSpacingX.Value = -1
			case "nonfinite-spacing":
				n.Style.Table.BorderSpacingX.Value = float32(math.NaN())
			case "infinite-spacing":
				n.Style.Table.BorderSpacingY.Value = float32(math.Inf(1))
			case "nonzero-em-missing-font":
				n.Style.FontSizePx = 0
				n.Style.Table.BorderSpacingX = lenEm(1)
				built := buildGroupFixture(t, n) // Construction keeps the unresolved length.
				used, err := ResolveUsedValues(built, ResolveContext{})
				if used != nil || !errors.Is(err, ErrInvalidTable) {
					t.Fatal(used, err)
				}
				calls := 0
				bounds, err := MeasureIntrinsic(built, ResolveContext{}, measureFunc(func(InlineMeasureRequest) (IntrinsicWidths, error) { calls++; return IntrinsicWidths{}, nil }), nil)
				if bounds != (IntrinsicWidths{}) || !errors.Is(err, ErrInvalidTable) || calls != 0 {
					t.Fatal(bounds, err, calls)
				}
				return
			case "unequal-row-count":
				body.ChildrenNodes[0].ChildrenNodes = body.ChildrenNodes[0].ChildrenNodes[:1]
				at = body.ChildrenNodes[0].ID
			case "missing-header":
				n.ChildrenNodes = n.ChildrenNodes[1:]
			case "extra-header-row":
				header.ChildrenNodes = append(header.ChildrenNodes, tablePart(30, TableRoleRow, tablePart(31, TableRoleCell), tablePart(32, TableRoleCell)))
				at = header.ID
			case "empty-body-group":
				body.ChildrenNodes = nil
				at = body.ID
			case "row-padding":
				setStyle(row).Padding.Left = lenPx(1)
			case "nested-table-through-inline":
				nested := newRenderElement(30, tableDisplay)
				s := DefaultComputedStyle()
				s.Table = &TableStyle{}
				nested.Style = &s
				cell.ChildrenNodes = []*RenderNode{newRenderElement(31, inlineDisplay, nested)}
				at = 30
			case "block-in-cell":
				cell.ChildrenNodes = []*RenderNode{newRenderElement(30, blockDisplay)}
				at = 30
			case "explicit-table-width":
				n.Style.Width = lenPx(100)
			case "percentage-spacing":
				n.Style.Table.BorderSpacingX = Length{Kind: LenPercent}
			case "table-in-atomic":
				n = newRenderElement(1, blockDisplay, newRenderElement(2, inlineBlockDisplay, n))
			case "fixed-table":
				n.Style.Position = PositionFixed
			case "cell-root":
				n = cell
				at = cell.ID
			case "raw-table-layout-string":
				n.Styles["table-layout"] = "auto"
			case "preserved-interstitial-space":
				space := newRenderText(30, " ")
				setStyle(space).WhiteSpace = text.WhiteSpacePre
				n.ChildrenNodes = slices.Insert(n.ChildrenNodes, 1, space)
			default:
				t.Fatal("unimplemented rejection fixture", tc.ID)
			}
			var names []string
			if err := json.Unmarshal(tc.Expected, &names); err != nil {
				var name string
				if err := json.Unmarshal(tc.Expected, &name); err != nil {
					t.Fatal(err)
				}
				names = []string{name}
			}
			var causes []error
			for _, name := range names {
				cause := map[string]error{"ErrInvalidTable": ErrInvalidTable, "ErrUnsupportedTable": ErrUnsupportedTable, "ErrInvalidRoot": ErrInvalidRoot}[name]
				if cause == nil {
					t.Fatal(name)
				}
				causes = append(causes, cause)
			}
			tableBuildError(t, n, at, causes...)
		})
	}
}

func TestTablePlacementAndSuppression(t *testing.T) {
	for _, display := range []Display{inlineDisplay, inlineBlockDisplay} {
		input := newRenderElement(1, blockDisplay, newRenderElement(2, display, tableInput()))
		tableBuildError(t, input, 10, ErrUnsupportedTable)
	}
	for _, fixedDisplay := range []Display{blockDisplay, inlineDisplay} {
		fixed := newRenderElement(2, fixedDisplay, newRenderElement(3, blockDisplay, tableInput()))
		s := DefaultComputedStyle()
		s.Position = PositionFixed
		fixed.Style = &s
		tableBuildError(t, newRenderElement(1, blockDisplay, fixed), 10, ErrUnsupportedTable)
	}
	for _, role := range []TableRole{TableRoleHeaderGroup, TableRoleBodyGroup, TableRoleRow, TableRoleCell} {
		tableBuildError(t, tablePart(2, role), 2, ErrInvalidRoot, ErrInvalidTable)
		tableBuildError(t, newRenderElement(1, blockDisplay, tablePart(2, role)), 2, ErrInvalidTable)
	}
	for _, kind := range []string{"block", "atomic", "fixed", "nested", "hidden"} {
		t.Run(kind, func(t *testing.T) {
			n := tableInput()
			cell := n.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0]
			bad := newRenderElement(30, blockDisplay)
			switch kind {
			case "atomic":
				bad.Display = inlineBlockDisplay
			case "fixed":
				bad.Display = inlineDisplay
				s := DefaultComputedStyle()
				s.Position = PositionFixed
				bad.Style = &s
			case "nested":
				bad.Display = tableDisplay
				s := DefaultComputedStyle()
				s.Table = &TableStyle{}
				bad.Style = &s
			}
			cell.ChildrenNodes = []*RenderNode{newRenderElement(31, inlineDisplay, newRenderElement(32, inlineDisplay, bad))}
			if kind == "hidden" {
				cell.ChildrenNodes[0].Display = noneDisplay
				buildGroupFixture(t, n)
			} else {
				tableBuildError(t, n, 30, ErrUnsupportedTable)
			}
		})
	}
	// Suppression precedes shape validation; removing cells is not repaired.
	for _, part := range []string{"body", "header", "cell"} {
		n := tableInput()
		target := n.ChildrenNodes[1]
		if part == "header" {
			target = n.ChildrenNodes[0]
		}
		if part == "cell" {
			target = n.ChildrenNodes[1].ChildrenNodes[0].ChildrenNodes[1]
		}
		target.Display = noneDisplay
		target.Style = &ComputedStyle{Table: &TableStyle{BorderSpacingX: lenPx(-1)}}
		if part == "body" {
			if len(buildGroupFixture(t, n).Children) != 1 {
				t.Fatal("suppressed body retained")
			}
		} else {
			at := n.ID
			if part == "cell" {
				at = 17
			}
			tableBuildError(t, n, at, ErrInvalidTable)
		}
	}
}

func TestTableStyleBoundaries(t *testing.T) {
	for _, name := range []string{"inline-table", "list-table", "replaced-table", "auto-spacing", "unknown-spacing", "negative-padding", "cell-width", "cell-margin", "group-border", "zero-percent-edge", "stray-ordinary", "raw-collapse", "raw-spacing", "raw-empty", "raw-align"} {
		t.Run(name, func(t *testing.T) {
			n := tableInput()
			at := n.ID
			cause := ErrInvalidTable
			switch name {
			case "inline-table":
				n.Display.Outer = OuterInline
				cause = ErrUnsupportedTable
			case "list-table":
				n.Display.ListItem = true
				cause = ErrUnsupportedTable
			case "replaced-table":
				n.Replaced = &ReplacedContent{}
				cause = ErrUnsupportedTable
			case "auto-spacing":
				n.Style.Table.BorderSpacingX = Length{Kind: LenAuto}
			case "unknown-spacing":
				n.Style.Table.BorderSpacingX.Kind = 99
			case "negative-padding":
				n.Style.Padding.Left = lenPx(-1)
			case "cell-width", "cell-margin":
				cell := n.ChildrenNodes[0].ChildrenNodes[0].ChildrenNodes[0]
				s := DefaultComputedStyle()
				cell.Style = &s
				at = cell.ID
				if name == "cell-width" {
					s.Width = lenPx(4)
					cause = ErrUnsupportedTable
				} else {
					s.Margin.Left = lenPx(1)
				}
			case "group-border":
				g := n.ChildrenNodes[0]
				s := DefaultComputedStyle()
				s.Border.Right = lenPx(1)
				g.Style = &s
				at = g.ID
			case "zero-percent-edge":
				n.Style.Padding.Left = Length{Kind: LenPercent}
				cause = ErrUnsupportedTable
			case "stray-ordinary":
				n.Display = blockDisplay
			default:
				prop := map[string]string{"raw-collapse": "border-collapse", "raw-spacing": "border-spacing", "raw-empty": "empty-cells", "raw-align": "vertical-align"}[name]
				n.Styles[prop] = "value"
			}
			tableBuildError(t, n, at, cause)
		})
	}
	// Construction preserves unresolved em values, zero dimensions and signed
	// outer margins without borrowing pointer-valued table metadata.
	n := tableInput()
	n.Style.FontSizePx = 0
	n.Style.Margin.Left = Length{Kind: LenAuto}
	n.Style.Margin.Top = lenPx(-2)
	buildGroupFixture(t, n)
}

func TestTableStructuralTextAndReaderErrors(t *testing.T) {
	for _, content := range []string{"visible", "\u00a0"} {
		n := tableInput()
		n.ChildrenNodes = append(n.ChildrenNodes, newRenderText(30, content))
		tableBuildError(t, n, 30, ErrUnsupportedTable)
	}
	n := tableInput()
	n.ChildrenNodes = append(n.ChildrenNodes, newRenderText(30, " "))
	sentinel := errors.New("read failed")
	r, p, err := BuildLayoutTreesWithProvenance(n, BuildOptions{ReadText: func(ref text.TextRef) (string, error) {
		if ref.Source == 30 {
			return "", sentinel
		}
		return map[text.TextSourceID]string{14: "header", 20: "body", 23: "last"}[ref.Source], nil
	}})
	var located *BuildError
	if r != nil || p != nil || !errors.Is(err, sentinel) || !errors.As(err, &located) || located.NodeID != 30 || located.RootID != 10 {
		t.Fatal(r, p, err)
	}
	for _, textID := range []NodeID{0, 30} {
		input := tableInput()
		input.ChildrenNodes = append(input.ChildrenNodes, newRenderText(textID, ""))
		_, provenance, err := BuildLayoutTreesWithProvenance(input, BuildOptions{})
		if err != nil {
			t.Fatal(err)
		}
		for _, source := range provenance.Sources() {
			if source.Source == textID && source.Before.Disposition != BoundaryEmpty {
				t.Fatal(source)
			}
		}
	}
}

func TestTableMultiplePlacementContextRestores(t *testing.T) {
	// Finishing an inline, atomic or fixed sibling must not taint following flow.
	for _, display := range []Display{inlineDisplay, inlineBlockDisplay, blockDisplay} {
		prefix := newRenderElement(2, display)
		if display == blockDisplay {
			s := DefaultComputedStyle()
			s.Position = PositionFixed
			prefix.Style = &s
		}
		n := newRenderElement(1, blockDisplay, prefix, tableInput())
		r, err := BuildLayoutTrees(n, BuildOptions{})
		if err != nil {
			t.Fatal(fmt.Sprint(display), err)
		}
		if r.Flow.Children[len(r.Flow.Children)-1].Box != BoxTable {
			t.Fatal("table was not a flow sibling")
		}
	}
}

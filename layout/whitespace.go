package layout

// CSS 2.2 9.4.2: empty inline boxes with nonzero edges participate even without
// text. Font/line-height differences alone do not make an empty line exist.
func hasInlineEdges(s *ComputedStyle) bool {
	if s == nil {
		return false
	}
	for _, edges := range []EdgeLengths{s.Margin, s.Padding, s.Border} {
		for _, v := range []Length{edges.Top, edges.Right, edges.Bottom, edges.Left} {
			if v.Kind != LenAuto && v.Value != 0 {
				return true
			}
		}
	}
	return false
}

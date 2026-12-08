package layout

import "math"

// Normal-flow horizontal arithmetic accumulates before narrowing to CSS float32.
// Available auto widths round inward; intrinsic contributions round outward.
// Border-box widths use one nearest conversion of content plus padding/borders.
// Non-finite conversions remain invalid; these helpers do not saturate them.
func horizontal(e Edges) float64 { return float64(e.Left) + float64(e.Right) }

func widthDown(v float64) float32 {
	w := float32(v)
	if finite(w) && float64(w) > v {
		w = math.Nextafter32(w, float32(math.Inf(-1)))
	}
	return w
}

func widthUp(v float64) float32 {
	w := float32(v)
	if finite(w) && float64(w) < v {
		w = math.Nextafter32(w, float32(math.Inf(1)))
	}
	return w
}

func availableWidth(containing float32, margin, padding, border Edges) float32 {
	return widthDown(max(0, float64(containing)-horizontal(margin)-horizontal(padding)-horizontal(border)))
}

func borderBoxWidth(u UsedValues) float32 {
	return float32(float64(u.ContentWidth) + horizontal(u.Padding) + horizontal(u.Border))
}

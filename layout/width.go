package layout

// Normal-flow horizontal arithmetic accumulates before narrowing to CSS float32.
// Keep these groupings: regrouping sums/subtractions can change rounding even
// with float64 intermediates. Fixed-box equations retain their own order.
func horizontal(e Edges) float64 { return float64(e.Left) + float64(e.Right) }

// availableWidth computes a normal-flow receiver without exceeding available
// space. Clamp negative space to zero here, not in the signed rounding helper.
func availableWidth(containing float32, margin, padding, border Edges) float32 {
	return widthDown(max(0, float64(containing)-horizontal(margin)-horizontal(padding)-horizontal(border)))
}

// borderBoxWidth publishes a physical size, rounding the completed sum once to
// nearest. It is not an outward intrinsic bound or an inward receiver width.
func borderBoxWidth(u UsedValues) float32 {
	return float32(float64(u.ContentWidth) + horizontal(u.Padding) + horizontal(u.Border))
}

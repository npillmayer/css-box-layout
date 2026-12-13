// Package text identifies decoded UTF-8 source ranges and prepares whitespace
// for inline layout. All offsets are byte offsets. Ranges exclude their end.
//
// Use [TextRef] to identify bytes within a source and [WhiteSpace] to carry
// the computed mode. [NormalizeNormal] handles a valid UTF-8 string in normal
// mode. Use [PrepareInline] for checked input, mixed normal and pre scopes,
// atomic placeholders or explicit tab expansion.
//
// [InlinePlan.Spans] maps processed text back to the decoded input. Keep the
// input runs to recover style and source ownership. [WrapBoundary] records
// where a line breaker may consider an opportunity at a join.
package text

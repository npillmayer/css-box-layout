// Package layout builds CSS box trees, lays them out in CSS pixels and fits
// fragments into finite rectangles. Callers supply computed styles, text
// sources and paragraph services.
//
// # From source to geometry
//
// Use [BuildLayoutTree] for normal flow or [BuildLayoutTrees] to separate
// fixed roots for [FixedLayout]. Treat the resulting [LayoutNode] tree as
// read-only. A [BoxID] is unique within one build. For source positions
// across splits and anonymous wrappers, use [BuildLayoutTreesWithProvenance].
//
// [RenderNode.Generated] supplies paragraph children on an empty static
// block. Provide [BuildOptions.ReadText] for their text references. Use
// [NormalizationProvenance.GeneratedParagraphs] to associate each paragraph
// with its owner, group and leaf. [ParagraphKeep] keeps consecutive
// paragraphs together while allowing each to wrap at the receiving width.
// Use [ValidateParagraphKeeps] to check ranges before building the tree.
// For authored paragraph blocks, [WithParagraphKeeps] attaches ranges
// to a private copy of the normalized host.
// A structural position inside a keep remains available for inspection.
// [StructuralFitter.Boundary] accepts only permitted stops.
//
// [InlineGroups] visits the paragraphs to prepare, including empty groups
// and groups inside atomic boxes. [MeasureIntrinsic] computes width bounds
// without laying out lines. To lay out the whole tree, pass the table from
// [ResolveUsedValues] to [FlowLayout]. Each [LayoutGeometry] gives a border
// frame and content rectangle relative to its parent's content origin.
//
// # Fitting and resumption
//
// [StructuralFitter.Enumerate] visits alternatives for a [FitRequest]. Keep
// the chosen [FitAlternative] and pass its [FitAlternative.Continuation] to
// the next request, even when the receiving width changes. An exhaustive
// search with no alternatives means no prefix fits. Check for [FitStopped]
// and errors before treating the search as exhaustive.
//
// # Finished boxes
//
// [Compose], [HBox] and [VBox] assemble immutable [Box] values. Inspect
// allocation and overflow with [Box.Info] or check enclosure with [BoxFits].
// Use [FixedBlock] to embed a finished box in flow. To allow breaks, declare
// them with [WithVerticalBreaks] or use [NewFragmentSequence] to repeat a
// prefix. [EnumerateSplits] also works directly on finished boxes.
package layout

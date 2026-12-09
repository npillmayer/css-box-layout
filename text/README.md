# Inline source processing

`text.WhiteSpace` is the shared computed mode type used by layout construction
and source processing. It retains all six CSS keywords. `PrepareInline` currently
processes **normal and pre only**; recognizing a mode during box generation does
not implement its text layout.

```go
source := "\tcode\n"
plan, err := text.PrepareInline(text.InlineInput{
    Source: source,
    Scopes: []text.InlineScope{{Parent: -1, WhiteSpace: text.WhiteSpacePre}},
    Runs: []text.InlineRun{{Range: text.TextRange{Start: 0, End: uint64(len(source))}, Scope: 0}},
    Tabs: text.ExpandTabsToFourSpaces,
})
// plan.Text == "    code\n"; handle err before using plan.
```

Input is one decoded, normalized inline group, not HTML file bytes. The HTML
parser owns newline preprocessing and removal of the first newline in `<pre>`;
this transform never repeats either operation. The owner is scope zero, with
parent -1. Remaining scope parents precede their children, and each scope carries
its already resolved mode. Runs cover all source bytes in structural order;
closed scopes cannot be reopened. Empty input still retains the owner's scope.
Atomic offsets select sorted, unique U+FFFC occurrences and keep their interiors
outside this group. All offsets are UTF-8 bytes at scalar boundaries.

Results own their slices and contain no DOM/style pointers, fonts, callbacks or
input buffers. `ProcessedRun.InputRun` identifies the caller's source/style/paint
run; collapsed output belongs to the first contributor. `Spans` account for all
decoded bytes, including every contributor to a collapsed space and omitted
edge whitespace. Identity spans can cross run boundaries; intersect them with
original runs when mapping back to node-local source identities.

| Kind | Source → processed bytes | Meaning |
| --- | --- | --- |
| Empty string | Same bytes | Identity; bytewise projection is valid |
| `collapsed` | Multiple bytes → one space | Whole association with all source contributors |
| `omitted` | Source bytes → empty range | Consumed during processing, with no output |
| `expanded` | One tab → four spaces | One source occurrence; do not invent four source bytes |

`ExpandTabsToFourSpaces` is an explicit application policy, **not CSS tab sizing**.
Each preserved tab expands to exactly four real U+0020 characters at any position.
Normal-mode collapse gives the same output/maps with either tab policy. The
default rejects preserved tabs. There is no tab-stop positioning or `tab-size`
metric service. Pre accepts LF, retains all spaces and does not trim an initial
or terminal LF. Decoded CR, form feed, NEL, U+2028 and U+2029 in pre are explicitly
rejected until their separate processing contract is implemented. Normal retains
its existing CR/form-feed collapse and leaves other Unicode separators untouched.

Normal spaces collapse across runs, but preserved spaces and atomic occurrences
fence collapse. Normal spaces at group/forced-line edges are omitted. Soft-line
edge trimming is still a layout operation. `NormalizeNormal` is a convenience
entry into the same engine for valid UTF-8; checked callers use `PrepareInline`.

`ProcessedRun` carries preservation and wrapping facts. `WrapBoundary` resolves
permission at run/atomic joins using the character's scope for a disappearing
space/soft hyphen, otherwise the nearest common ancestor. It does not create
Unicode opportunities, implement atomic-edge line-breaking rules, override LF
or split glyph clusters. See [CSS Text Level 3, line breaking](https://www.w3.org/TR/css-text-3/#line-breaking).
Mandatory LF remains source text; there is no duplicate break-event list.

Errors wrap distinct causes in `ProcessingError`, with original decoded source
ranges where applicable. Invalid UTF-8, range partitions, ancestry, atomics or
policies fail without partial output. Unused scopes with unsupported modes are
also rejected. No new document mode is admitted by this API: pagelayout and
tytui retain their normal-only loader/preparation profiles.

`inline_test.go` pins exact maps and ownership, mixed modes, forced edges,
atomic fences, common-ancestor permission, rejection, detached results and
concurrent read-only reuse. Pagelayout's `TestPreSourceProcessingBeforeAdmission`
checks the HTML preprocessing boundary and the closed public profile.

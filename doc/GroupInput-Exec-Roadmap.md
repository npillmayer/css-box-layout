# Preparing one supplied paragraph as Content

This follow-up to [BOX-EXT-04](Extension-Exec-Roadmap.md#ext-stage-04) starts
with a caller who already has a complete `content.GroupInput`. The goal is to
prepare that paragraph once, then use ordinary `Content` for measurement, layout,
filling, composition and retained painting.

The [current bridge](../../pagelayout/preparation/typography/bridge.go) already
handles mixed styles. It maps resolved `w3c-dom/style/textstyle.Style` spans to
`typography/style.Style`, itemizes with the configured fonts, and prepares the
paragraph. Foreground paint travels separately. The new path should share that
bridge and the existing preparation lifecycle.

## Step 1 — Check and snapshot one group

[pagelayout/content](../../pagelayout/content/README.md#check-one-supplied-paragraph)
owns admission. Its public API is

```go
func AdmitGroup(input GroupInput) (AdmittedGroup, error)
func (g AdmittedGroup) Valid() bool
func (g AdmittedGroup) Input() GroupInput
```

- [x] Admit an existing paragraph with its original group, owner, tree, source
  or generated origin and paragraph defaults. Accept empty text, mixed styles,
  normal/pre whitespace and existing bidi isolate information.
- [x] Validate UTF-8 byte ranges, whitespace, style and paint coverage,
  hyphenation and source correspondence. Compare against the actual source
  group so an edited inspection copy cannot claim different text, styles or
  source ranges under an existing identity.
- [x] Exclude inline objects and their interiors, markers and owning events.
  Check source associations even when the caller clears the corresponding
  slices. An authored U+FFFC remains ordinary text.
- [x] Return an immutable admission result with copied inspection. Perform no
  backend work. Preserve located errors and publish no result on failure.

Acceptance requires independent input and inspection slices, including nested
whitespace data. An admitted paragraph survives closure of the session that
originally supplied its input. Tests cover equal-looking foreign groups, omitted
and collapsed whitespace, expanded tabs, invalid byte boundaries, changed
metadata, removed events and unsupported material. Existing document and
single-style supplied-text preparation keep their current profiles.

[AdmitGroup](../../pagelayout/content/admission.go) checks the supplied spans
against fresh extraction from the original immutable source. When a tree has
active flow anchors, admission reconstructs event positions using the groups
in that tree. This catches empty anchors attached to neighbouring text. The
result keeps only the selected input and its original source handles.
[Admission tests](../../pagelayout/content/admission_test.go) cover these
cases and can be run from `pagelayout` with
`go test ./content -run '^TestAdmitGroup' -count=1`.

## Step 2 — Share preparation and session ownership

[`pagelayout/content`](../../pagelayout/content/README.md#prepare-one-supplied-paragraph)
owns the preparation lifecycle. Its public entry point is

```go
func PrepareGroup(input GroupInput, backend Preparer) (*PreparedSnapshot, *PreparationSession, error)
```

- [x] Use step 1 for the supplied paragraph. Factor the common driver out of
  [Prepare](../../pagelayout/content/prepare.go) so document and single-group
  preparation share preflight, handle qualification, publication and cleanup.
- [x] Bind the new pair to exactly the selected group and its paragraph scope.
  Audit `Covers`, child access, fitting and measurement. Sharing a source
  snapshot with a sibling paragraph must not make that sibling executable.
- [x] Preserve independent backend inputs, original causes, generated/source
  diagnostics, reverse cleanup and the existing borrowed-resource lifetime.

Acceptance requires one preflight and one preparation for a valid group, zero
backend calls for failed admission, and no live handle or partial output after
failure. A foreign group, session or checkpoint must fail. Earlier preparations
remain usable. Whole-document coverage and ordering must still pass.

`PrepareGroup` calls `AdmitGroup` internally. The selected group must be the
owner's only child. `Covers` accepts exactly those two handles and `Document()`
returns nil, even for a source with one paragraph. For a normal-flow owner,
`ParagraphChild` and `NewFitterFrom` bind the paragraph without owner decoration.
The [preparation tests](../../pagelayout/content/prepare_group_test.go) cover
isolation, changed-width continuation, diagnostics and cleanup. Run them from
`pagelayout` with `go test ./content -run '^TestPrepareGroup' -count=1`.

## Step 3 — Return Content from the text service

The [extension facade](../../pagelayout/extension/README.md#prepare-an-existing-paragraph)
exposes the result. Its module location remains provisional. Production engine
packages stay independent of the facade.

- [x] Add `textService.PrepareGroup(ctx, input)` returning `Content` and an error.
  Reuse [PrepareText](../../pagelayout/extension/text.go) session registration,
  cancellation and cleanup. Select the exact admitted paragraph.
- [x] Offer the same path to scoped producers. Preserve invocation expiry,
  service qualification, work limits, rollback and close semantics.

Acceptance requires ordinary `Intrinsic`, `Layout`, `Fill`, exact remainders and
Box composition. A failed or canceled invocation publishes no Content and
releases only its newly acquired preparations. Closing the service leaves
frozen output available for painting while borrowed fonts remain valid.

The direct method and [`r.Services.PrepareGroup(input)`](../../pagelayout/extension/hooks.go)
return the detached paragraph at the receiving width. Both require a normal-flow
owner that supports paragraph extraction. Repeated preparations preserve the same
source identity for overlap checks. Rollback uses the preparation ID to leave
earlier sessions and their fitters intact.

The [service tests](../../pagelayout/extension/group_test.go) cover both entry
points. A [pinned-font test](../../pagelayout/paint/typography/text_test.go)
replays two foreground colors after both sessions close. Run these checks from
`pagelayout` with `go test ./extension ./paint/typography -run PrepareGroup -count=1`.

## Step 4 — Prove mixed styles through rendering

The facade and the typography preparation and paint adapters share this proof.

- [x] Compare a supplied paragraph containing regular, bold and colored text
  with equivalent HTML using the same pinned fonts and configuration.
- [x] Compare processed ranges, font choices, geometry and paint. Include a
  color-only change that permits shared shaping. Check two widths, exact
  continuation and reuse of the original preparation.
- [x] Exercise errors and cleanup. Render a reproducible proof after service
  closure, inspect it and verify replay invokes no preparation or layout work.

Acceptance requires equivalent results through both paths and passing owning
module tests, race tests, build and vet. Record the proof command and location.

The [rendered comparison](../../pagelayout/extension/testdata/proof/supplied-group.svg)
shows the original HTML paragraph alongside a separate preparation of its
`GroupInput`. Both produce two lines at 404 CSS pixels and three at 224.
The first line at 224 ends at processed byte 23. Both remainders resume at
“Zürich” and finish in one line at 404. The color change within “sunlight”
preserves one shaping run.

The [proof test](../../pagelayout/paint/typography/group_test.go) checks the
two layouts and compares glyph placement and paint after closing the services.
The [failure tests](../../pagelayout/preparation/typography/text_test.go)
verify diagnostics, retry and cleanup. The SVG was rasterized and visually
checked on 2026-12-12. Full `pagelayout` tests, race tests, build and vet passed.

Run from `pagelayout` with the [pinned Gentium Plus fixtures](../../pagelayout/extension/testdata/proof/README.md#supplied-group-proof)
in the sibling `opentype` and `tytui` checkouts. The first command checks the
existing proof. The second explicitly regenerates it.

```sh
go test ./paint/typography ./preparation/typography -run '^TestPrepareGroup' -count=1
PAGELAYOUT_GROUP_PROOF="$PWD/extension/testdata/proof/supplied-group.svg" go test ./paint/typography -run '^TestPrepareGroupRetainedProof$' -count=1
```

## Later input construction

Once this path works, provide a checked constructor for `styled.Text` carrying
`typography/style.Style` values and a practical way for clients to obtain those
styles. Settle the mapping into the current input representation, owner defaults,
paint, whitespace processing and generated byte provenance there. The library
creates new source identities for newly authored material. Clients should not
have to fabricate box handles or edit a source paragraph's inspection data.

Arbitrary style implementations, markup evaluation and the separate
[placeholder and interpolation discussion](Extension-Exec-Roadmap.md#future-tasks)
are outside these four steps.

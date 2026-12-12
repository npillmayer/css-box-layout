# Extension API: staged implementation roadmap

Status: BOX-EXT-00–07 complete, 2026-12-12: shared contracts, construction,
packing, native adaptation, supplied-text preparation, retained rendering and
scoped execution, custom flow/region placement and declared shallow fragmentation.
Design stages 1–3 and BOX-EXT-00–08 are complete. This document turns
[Box-Composition-Initial-Design.md](Box-Composition-Initial-Design.md) into concrete
work packages and records implementation evidence. Ordinary CSS behavior and
HTML loading profiles are unchanged; typed custom block admission is explicit. `Content` follows the implemented `pagelayout/extension.Content` name;
`Box` denotes the common finished result. BOX-EXT-00 freezes initial ownership,
construction and selection targets. Native/text bridge and hook signatures are
settled in their assigned later packages. Core now implements `layout.Box`,
checked `Compose`, ordinary spacers and fixed `HBox`/`VBox` packing. Native results and supplied paragraphs use the same Box API.
The facade's module location remains provisional. `pagelayout/extension` below
names its current home, not a required final location. Production pagelayout
packages must not depend on the facade.

This is the extension-specific task list, not a second decision log. Record frozen
decisions in [Exec-Roadmap.md](Exec-Roadmap.md), core signatures in
[Pass-Signatures.md](Pass-Signatures.md), and implemented core behavior in
[CSS-Algo-Overview.md](CSS-Algo-Overview.md). Update
[Current-Checklist.md](Current-Checklist.md) and the affected sibling-module API
documentation as packages land. Keep completion evidence here with its package.

## Scope and delivery gates

The first release ends at **BOX-EXT-06**. It provides shared prepared Content and
finished Box values, checked manual assembly, ordinary spacers, fixed variadic
packing, supplied-text preparation, scoped producers/formatters, and indivisible
custom content in direct region filling and static block flow.
Placeholder binding and interpolation are deferred to a broader Typst-inspired
concept; they are not requirements for this release. See [future tasks](#future-tasks).

BOX-EXT-07–08 add optional fragmentation. They are a separate milestone, not a
prerequisite for the first release. Existing CSS Content fitting retains its
current behavior throughout; making new composite Boxes indivisible must not
disable ordinary paragraph/block breaking.

| Package | Deliverable | Depends on | Design stage |
| --- | --- | --- | --- |
| [BOX-EXT-00](#ext-stage-00) (complete) | Minimal contracts and independent acceptance fixtures | Existing design | 1 |
| [BOX-EXT-01](#ext-stage-01) (complete) | Neutral immutable Box construction | 00 | 1 |
| [BOX-EXT-02](#ext-stage-02) (complete) | Ordinary spacers and fixed HBox/VBox packing | 01 | 1 |
| [BOX-EXT-03](#ext-stage-03) (complete) | Native Content/Box adaptation and retained rendering | 02 | 1 |
| [BOX-EXT-04](#ext-stage-04) (complete) | Supplied text through the shared preparation path | 03 | 1: standalone construction milestone |
| [BOX-EXT-05](#ext-stage-05) (complete) | Scoped Content producers and complete formatters | 04 | 2 |
| [BOX-EXT-06](#ext-stage-06) | Indivisible CSS/flow integration and release audit | 05 | 2: first-release milestone |
| [BOX-EXT-07](#ext-stage-07) (complete) | Shallow vertical fragmentation and exact remainders | 06 | 3 |
| [BOX-EXT-08](#ext-stage-08) (complete) | Native-table extension with repeated headers | 07 and completed BOX-TABLE-00–06 | 3: fragmentation milestone |

Execute packages in this order. A package is complete only when its tasks and
acceptance criteria have evidence in the owning modules; a core-only result does
not complete a cross-module integration package. Intermediate entry points reject
unsupported capabilities explicitly, before callbacks or partial publication.

The initial profile excludes append operations on Boxes, configurable packing
alignment, baseline packing, glue, penalties, spacer disposal at breaks,
scripting, inline/positioned custom embedding, and coordinated column/cell cuts.
Generated text initially means one paragraph in one explicit style with known
values and configured fonts. Mixed styles, placeholder binding/interpolation,
arbitrary HTML evaluation, total page counts and forward references are deferred.
Table spans, collapsed borders and reflowing table continuations remain outside
BOX-EXT-08.

## Existing foundations and module ownership

Reuse the existing paths rather than introduce another layout engine:

- `layout` already provides immutable native results, intrinsic measurement,
  structural fitting and qualified continuations. Native tables currently fit
  indivisibly; see [Tables-Exec-Roadmap.md](Tables-Exec-Roadmap.md).
- [pagelayout/extension](../../pagelayout/extension/README.md) already exposes
  content scopes, child extraction, layout, fill and intrinsic services. Adapt
  these to the shared model; today's `content.Box` is a source handle and today's
  `FitFragment` is native output, neither a second public finished-box category.
- [The typography preparation adapter](../../pagelayout/preparation/typography/README.md)
  already connects itemization, paragraph preparation, retained content and
  fitting. BOX-EXT-04 exposes this path for supplied concrete text.

Core owns neutral geometry, checked assembly, fitting and continuation facts.
`pagelayout/content` owns native scopes, payloads, origins and coverage;
the facade owns public Content/Box access and scoped services. Its current package
is `pagelayout/extension`; the containing module remains provisional. Concrete typography
wiring stays in `pagelayout/preparation/typography`; `typography` and `khipu` retain
their existing preparation/shaping responsibilities. Neither core nor khipu
interprets placeholders or page numbers.

Root `pagelayout` owns candidate state, acceptance and flow progression. The
application host supplies generation context and wires facade adapters to engines.
Client extensions choose layouts, legal groups and repetitions. Source adapters
preserve typed custom-container identity; `w3c-dom` remains responsible for
HTML/CSS interpretation, not custom packing. Painting consumes retained results.
`registers` remains generic persistent storage. Core gains no dependencies on
typography, DOM, page policy, painting or a scripting runtime.

The required production direction is `facade -> pagelayout/content -> core`,
with a direct `facade -> core` dependency where needed. **Pagelayout must not
depend on the facade:** root, content, preparation, template and paint packages
use engine-owned contracts and native/core values, never facade Content/Selection
types. The facade implements adapters; the application supplies them to the engines.
Core must not import the facade either. This rule holds in every work package,
whether the facade stays in its current module or moves elsewhere.

Moving the facade alone preserves its existing content-engine dependency. It
does not require a more general backend abstraction or force a relocation now.
If relocated, move facade-dependent integration tests to the facade/consumer
layer as needed so pagelayout's `go.mod` acquires no reverse facade requirement.

Across all packages, preserve these contracts:

- Content and Box values are immutable; inspection copies mutable collections.
  A valid empty value, exhausted Content and an invalid value are distinct.
- Allocation dimensions, aggregate structural bounds and content-layout bounds
  are distinct. Use current CSS-pixel arithmetic, directed narrowing and strict
  published-domain fit checks, including existing owner-specific text exceptions.
- Native IDs are qualified internally. Logical consumption, presentation
  occurrences and authorised repetition are separate; speculative work consumes
  nothing. No public import step or identity bookkeeping is required.
- Failures publish no partial result and preserve input and earlier selections.
  Preserve causes and source/generated-origin locations. No silent CSS fallback.
- Accepted output retains geometry and content for replay without generation,
  formatting or shaping. Resource lifetimes stay explicit; results retain no
  borrowed execution service or mutable trial workspace.

<a id="ext-stage-00"></a>
## BOX-EXT-00 — Freeze the minimal contracts — complete 2026-12-11

**Owners:** core and the content/extension adapters. **Depends on:** the design.

**Tasks**

- [x] Specify how the existing `extension.Content` serves the shared prepared
  input and remainder contract. Keep its name; freeze ownership/dependency
  boundaries and the initial Box, placement, selection and inspection signatures.
  Leave the facade's module location provisional. Keep neutral geometry near
  `layout` and one finished-box model across native/manual results.
- [x] Specify ownership of payload associations, source/generated origins,
  qualified occurrences, exact Content remainders and compatible resources.
  Define valid empties and the invalid Go zero value explicitly.
- [x] Settle allocation, structural/content bounds, baseline validation and
  native root offsets/spacing advances. Specify how manual packing preserves
  native spacing without applying source margins twice or introducing CSS margin
  collapse between manually placed children.
- [x] Write an input/rejection and lifetime matrix covering layout, composition,
  preparation, fill and inspection. Reserve typed capability/continuation
  boundaries without implementing callbacks or freezing later split signatures.
- [x] Record independently calculated numeric fixtures and short API examples
  for native layout, manual packing, supplied text and unchanged-input failure.
  Update the existing contract documents with settled decisions.

**Acceptance criteria**

1. Examples use `layout(Content) -> Box` and direct Box composition without an
   import/conversion operation or a public producer-specific Fragment model.
2. The matrix distinguishes complete overflowing layout from finite fit, valid
   empty Boxes from invalid values, no-fit from failure, and resource closure
   from the lifetime of retained output.
3. Fixture expectations cover the packing and nesting examples below, negative
   offsets, honest descendant bounds, root margins, fractional publication and
   zero-height logical progress. Expectations are not computed by the future
   implementation under test.
4. Module ownership and API sketches contain no new core typography/DOM/page
   dependency. This package delivers contracts and fixture expectations only;
   runtime support remains unimplemented.

**Evidence:** [frozen decisions](Exec-Roadmap.md#extension-initial-decisions),
[target core/facade signatures](Pass-Signatures.md#extension-contract-signatures),
[target algorithm contract](CSS-Algo-Overview.md#initial-extension-contract),
[pagelayout input/lifetime matrix and examples](../../pagelayout/doc/EXTENSION_API.md#box-ext-00-contract),
[40 core fixture records](../layout/testdata/extension/README.md), and
[22 adapter fixture records](../../pagelayout/extension/testdata/README.md).
The independent checker passes for both datasets; Markdown links, signatures and
status boundaries were checked. These are contract/data checks, not production
Box tests or rendering evidence. No Go implementation changed; runtime acceptance
and Go release checks remain assigned to BOX-EXT-01 onward.

<a id="ext-stage-01"></a>
## BOX-EXT-01 — Implement neutral Box construction

**Owner:** `css-box-layout/layout`. **Depends on:** BOX-EXT-00.
**Status:** complete, 2026-12-11.

**Tasks**

- [x] Implement the opaque immutable geometry value and checked `Compose`, with
  declared allocation, optional baseline, ordered placements and neutral retained
  content associations. Snapshot caller-owned collections before publication.
- [x] Compute translated aggregate structural/content bounds while retaining
  individual owner facts. Permit finite overlap and negative placements in
  complete compositions without inventing clipping or changing allocation.
- [x] Add internal source/occurrence qualification suitable for independently
  constructed native results. Keep logical coverage separate from placement IDs.
- [x] Reuse existing numeric helpers; reject nonfinite/negative dimensions,
  nonfinite coordinates, invalid children, invalid baselines and unpublishable
  aggregate arithmetic. Return no Box on error.
- [x] Provide copied inspection and tests for nesting, bounds, ordering,
  immutability and qualified identity, using deterministic retained payloads.

**Acceptance criteria**

1. A `20 × 10` child at `(-5, 7)` inside a declared `8 × 8` parent retains child
   bounds `[-5, 7]–[15, 17]`; the parent's small allocation does not hide them.
   A further translation composes correctly at every nesting level.
2. Allocation remains as declared even with overflow. Overlapping children retain
   both payloads and traverse in declaration order, independent of coordinates.
3. Mutating input slices or inspected copies changes neither the Box nor an
   earlier composition. No mutable scratch or execution service is retained.
4. Independently scoped native identities with the same local numeric ID remain
   distinguishable. Constructing alternative occurrences advances no source scope.
5. Invalid input and aggregate overflow fail atomically with inspectable causes.
   Core builds and tests without concrete text, image, DOM or renderer types.

**Evidence:** [construction and inspection](../layout/composition.go),
[private retained facts and qualification](../layout/composition_retained.go),
[construction tests](../layout/composition_test.go),
[retention tests](../layout/composition_retained_test.go) and a
[runnable public example](../layout/composition_example_test.go).
Runtime tests execute all three composition fixtures, five baseline fixtures and
11 construction rejections (the two packer rejections belong to 02). They also
cover zero-axis allocation, nested groups, copied input/inspection, concurrent
reuse, declared payload order, source-qualified colliding IDs, root-qualified
occurrence paths and preserved clone failures. Fractional tests distinguish
descendant facts from translated rounded bounds and reject outward overflow.
Private retention tests cover separate text/allocation bounds, unchanged owner
permissions and the three published native envelopes; they do not implement or
certify the public native adapter or real rendering planned for 03.

`go test ./... -count=1`, `go test -race ./... -count=1`, `go build ./...` and
`go vet ./...` pass. The independent checker still passes 40 core and 22 adapter
records. Only css-box-layout changed; no new module dependency or facade import
was introduced. Existing fit bounds use the same arithmetic with their original
error classification. Packing is delivered in 02 below; native attachment,
coverage acceptance, hooks and fragmentation remain assigned to later packages.

<a id="ext-stage-02"></a>
## BOX-EXT-02 — Add fixed packing and ordinary spacer boxes

**Owner:** `css-box-layout/layout`. **Depends on:** BOX-EXT-01.
**Status:** complete, 2026-12-11.

**Tasks**

- [x] Implement `EmptyBox(w, h)`, `HSpace(w)` and `VSpace(h)` through checked Box
  construction. They have no painted content and need no separate glue type.
- [x] Implement variadic `HBox(...Box)` and `VBox(...Box)`: top/left alignment,
  summed main-axis allocations, maximum cross-axis allocation, argument order.
- [x] Retain nested children, metrics and bounds. Do not flatten groups, infer a
  parent baseline, resize children, add gaps or discard zero-dimension spacers.
- [x] Execute the fixed-packing numeric fixtures, including fractional sums,
  empty argument lists and overflow/error publication.

**Acceptance criteria**

1. For `a = 20 × 10`, `b = 30 × 15`, `HBox(a, HSpace(12), b)` is `62 × 15`,
   with child origins `(0,0)`, `(20,0)`, `(32,0)`.
2. `VBox(a, VSpace(8), b)` is `30 × 33`, with origins `(0,0)`, `(0,10)`, `(0,18)`.
   Spacers contribute through ordinary allocation rules despite having no ink.
3. Empty `HBox()` and `VBox()` return valid `0 × 0` Boxes. Negative/nonfinite
   spacer dimensions and invalid children fail without partial assembly.
4. `VBox(VBox(a, b), c)` retains the inner Box as one immediate child. Packing
   geometry may match a flat list, but future legal break boundaries differ.
5. Native child baselines and overflow remain inspectable; packers synthesize no
   baseline. Their public arguments are only Boxes; append and alignment options
   are absent. Spacer treatment at future vertical cuts remains undecided.

**Evidence:** [constructors and packing](../layout/packing.go),
[runtime tests](../layout/packing_test.go) and a
[runnable public example](../layout/packing_example_test.go).
Tests execute all ten packing fixtures, both grouping fixtures, both packer
rejections on both axes, and all five invalid-dimension fixtures through
`EmptyBox`. Additional checks cover invalid spacer values/children, zero-axis
allocation, retained zero-size children, copied inputs/inspection, unchanged
child baselines and signed allocation/text overflow. Published native-envelope
facts retain their frame offsets and payload order: B starts at `(44,4)` in the
horizontal example and `(2,30)` vertically. This is core retention evidence;
native adaptation and rendering remain BOX-EXT-03 obligations.

Fractional tests pin per-child upward cursor publication on both axes, including
subnormal advances lost by an unguarded float64 sum. Adding any positive size to
MaxFloat32 fails, while adding zero succeeds. Nested fractional packing uses the
inner group's published allocation; it does not flatten to a different total.
Aggregate descendant overflow also fails atomically, preserving earlier Boxes.

`go test ./... -count=1`, `go test -race ./... -count=1`, `go build ./...` and
`go vet ./...` pass. The independent checker passes 40 core and 22 adapter
records. Only css-box-layout changed; no new dependencies, facade imports or
CSS entry points were added. Append, configurable alignment, fragmentation,
penalties and spacer disposal remain deferred.

<a id="ext-stage-03"></a>
## BOX-EXT-03 — Connect native results to shared Content and Box

**Owners:** `pagelayout/content`, the extension facade, preparation/painting
adapters; core only for required neutral retention support.
**Depends on:** BOX-EXT-02.

**Tasks**

- [x] Adapt existing prepared content scopes, child extraction, layout,
  intrinsic measurement and fill behind the common Content/Box facade. Preserve
  opaque exact remainders and the distinction between source handles and results.
- [x] Preserve facade relocatability through public engine APIs. Keep module
  placement provisional; any relocation updates imports and integration-test
  ownership without introducing a pagelayout-to-facade dependency.
- [x] Retain native geometry, paragraph/image payloads, paint facts, origins,
  owner-specific bounds, root offsets and spacing advances in composable Boxes.
  Keep adaptation internal; update current integrations directly.
- [x] Join payload ownership across independently prepared inputs with qualified
  identities. Preserve required coverage, including visually empty content;
  reject unsupported duplicate consumption instead of inferring repetition.
- [x] Extend retained-output traversal for nested manual/native assemblies.
  Reuse applicable native replay/retention machinery without importing CSS-flow
  margin collapse into manual `VBox` packing.
- [x] Add an adapter proof that extracts two child scopes, lays them out,
  assembles them with a spacer and renders retained text/image content.

**Acceptance criteria**

1. Native layout and manual composition expose the same finished Box API. A
   client can lay out two Content values and pass the results directly to `HBox`.
2. Fill returns a Selection associating the selected Box and exact remaining
   Content. No-fit returns a valid nonprogressing Selection with an invalid Box
   and unchanged Rest; failure and exhaustion stay distinct.
3. Source widths, edges and root spacing follow BOX-EXT-00's envelope contract
   and occur exactly once. Paragraph extraction excludes the owner's outer edges.
4. Combining independently prepared inputs does not collide local IDs, lose paint
   or source links, or mutate the original parent Content and earlier selections.
5. The proof renders after preparation/service closure while declared borrowed
   font/image resources remain alive. Instrumented counters confirm no reshaping,
   child relayout or reopening of source preparation during assembly or painting.
6. Existing native layout/fill regressions pass. No obsolete aliases or separate
   client-facing native-box import API are retained for compatibility.
7. Native adaptation uses public lower-level APIs. Production pagelayout and core
   packages import no facade package, and engine contracts expose no facade-owned
   types. This package can complete while the facade's module location stays open.

**Completion evidence (2026-12-11)**

`Selection.Box()` now returns the canonical `layout.Box`; the old facade accessor
has been removed. `Content`, extraction, intrinsic measurement, exact remainders,
no-fit and failure behavior keep their existing contracts. The facade aliases the
core value and offers checked `Compose`, spacers and `HBox`/`VBox`.

Core supplies checked `NewRetainedBox`/`Attachment`, source-scope tokens and
`WalkBox` with root-qualified occurrence paths. Native adapters preserve the
published extent, original local geometry and wide parent-origin sums, paragraph
owner permissions and paint. `content.BoxFragment` inspects detached native facts;
`SourceIdentity` joins them to original sources without retaining source trees.
The Box holds no service, preparation or exact remainder. Typography detaches
source handles while retaining frozen output and declared borrowed fonts.

`content.ValidateBox` rejects overlapping paragraph coverage, repeated structural
or marker obligations and zero-size sourced/generated content, including nested
assemblies made through core. Disjoint exact remainders and independently loaded
sources compose successfully. `CoverageError` preserves qualified source and path.
Native spacing fixtures reproduce `80×27` horizontally and `38×53` vertically,
with B's border at `(44,4)` / `(2,30)`; no second CSS margin operation occurs.

Neutral and typography `paint.WalkBox` traverse native/manual assemblies with
existing paragraph/atomic playback. The [retained SVG proof](../../pagelayout/extension/testdata/proof/README.md)
extracts two child scopes, retains text and an inline atomic, and packs them with
spacers and an explicitly supplied image. It renders after service/session closure;
sealed provider counters prove no shaping, measurement or child fitting during
assembly/painting. The SVG was rasterized and visually inspected. Tests also cover
copied output, detached ownership, per-owner overflow, callback errors and preflight
rejection before drawing. The image profile is `content.NewImageBox` with explicit
size/resource/origin; HTML image admission, decoding and fetching are not added.

Both modules pass tests, race tests, build and vet. The independent checker passes
40 core and 22 adapter records. Production imports contain no engine-to-facade edge;
core gains no pagelayout, typography, font or paint dependency. Facade location is
still provisional. Supplied text and scoped hooks are implemented in BOX-EXT-04–05
below; BOX-EXT-06 adds flow embedding and completes the first-release gate.
Fragmentation remains BOX-EXT-07–08.

<a id="ext-stage-04"></a>
## BOX-EXT-04 — Prepare supplied text as Content

**Owners:** typography preparation adapter, content/extension facade; reusable
preparation support in `typography` as needed. **Depends on:** BOX-EXT-03.

**Tasks**

- [x] Define a neutral text-preparation request with concrete decoded UTF-8 text,
  resolved single style, language/direction, whitespace and line-height settings,
  explicit generated origin and explicitly injected font services.
- [x] Extend the existing itemization/paragraph-preparation path to accept this
  input without a fabricated DOM node. Keep preprocessing ownership explicit;
  preserve the existing supported text/font profile and unit conversion rules.
- [x] Return reusable Content with retained paragraph, paint and lifetime
  associations through an injected facade service. Preparation adapters expose
  engine-owned results that the facade adapts; they do not import the facade.
  Do not add a compiler,
  HTML/CSS evaluator, font discovery or page-context policy.
- [x] Add failure/ownership tests and a rendered proof mixing a supplied label
  with CSS-derived text/image Boxes. Use this same preparation service in 05.

**Acceptance criteria**

1. One prepared paragraph can be measured and laid out at two widths without
   repeating preparation; the earlier result and input remain unchanged.
2. The generated paragraph and CSS-derived content compose through the same Box
   operations. Generated content retains explicit origin, style and paint facts
   without pretending to consume an unrelated HTML source range.
3. Invalid style/text input, unavailable configured fonts and backend failure
   publish no Content. Supported whitespace and line-height behavior agree with
   the existing preparation path for equivalent concrete inputs.
4. The retained-output proof survives service closure under the documented
   resource lifetime and paints without preparation or shaping callbacks.
5. Standalone clients can prepare text, lay out Content and assemble Boxes
   without registering an extension. **Design stage 1 is complete.**

**Implemented (2026-12-12)**

- Engine-owned `content.TextRequest` contains `Text string`, one resolved
  `textstyle.Style` and `GeneratedOrigin{Name, Template}`. `content.PrepareText`
  uses native paragraph structure, core `text.PrepareInline` and the existing
  `Preparer` lifecycle; it constructs no DOM nodes or HTML source identities.
  Generated byte ranges address the supplied string. `PreparedSnapshot.Document`
  returns nil; group input, retained box facts and errors carry explicit origin.
- `extension.NewTextService(preparer, fitter)` returns the same `LayoutService`.
  `PrepareText(ctx, request)` returns paragraph Content usable by `Intrinsic`,
  `Layout` and `Fill`. Its preparation sessions close in reverse creation order;
  host-injected services and fonts remain borrowed. The existing document service
  continues to borrow its host-owned preparation/session pair.
- Initial text profile: one resolved style, LTR/RTL, normal/isolate bidi,
  normal/pre whitespace, normal line height and none/manual hyphenation (manual
  requires the existing explicit-marker backend). Shared whitespace processing
  precedes itemization; pre tabs expand to four spaces. There is no HTML parser
  preprocessing, markup evaluation, mixed-style input or placeholder binding.
  Placeholder binding is deferred to [future tasks](#future-tasks), outside
  BOX-EXT-05 and the first extension release.
- Neutral tests cover validation before backend work, origin/ranges, empty text,
  rollback, retained ownership, cancellation, service qualification and closure.
  Typography tests compare real-font supplied/source paragraphs at two widths,
  including pre, RTL, blank lines, exact changed-width remainders and failure
  causes. The [supplied-text SVG proof](../../pagelayout/extension/testdata/proof/README.md#supplied-text-proof)
  combines CSS text, an image and a supplied label after service closure.

The facade remains relocatable; production engine packages do not import it.
No runtime changes were needed in core, typography, khipu or w3c-dom. Validation:
pagelayout full tests/race/build/vet, core checks, the 62-record contract checker,
document links and visual inspection of the retained SVG proof.

<a id="ext-stage-05"></a>
## BOX-EXT-05 — Introduce scoped extension execution

**Owners:** the extension facade, content/preparation adapters and host execution
wiring; neutral capability contracts in core. **Depends on:** BOX-EXT-04.

This stage supplies scoped producer and formatter execution. Producers use
explicit application inputs, existing admitted Content or concrete text/style
requests through BOX-EXT-04. Placeholder syntax, interpolation, captured
placeholder styling and page-context value binding are deferred; they are not
part of its tasks or acceptance criteria.

**Tasks**

- [x] Add explicit per-run binding for Content producers and complete container
  formatters. Retain immutable capability descriptors in values, with compatible
  execution lookup; introduce no global mutable registry or stored live service.
- [x] Define engine-facing hook contracts in their owning engine packages, with
  native/core types. Implement facade adapters and application-side wiring;
  pagelayout does not import the facade to invoke an extension.
- [x] Provide invocation-scoped child measurement/layout for admitted Content values
  and explicitly admitted generated inputs. Validate ownership, required coverage,
  source context and service expiry; prevent recursive dependency cycles and
  re-entry into an already borrowed preparation service.
- [x] Implement definite-width composition and optional intrinsic measurement.
  Auto-width requests require a valid intrinsic provider; validate finite min/max
  results. Keep fixed-Box intrinsic allocation separate from descendant overflow.
- [x] Thread cancellation and shared work limits through speculative calls.
  Preserve callback causes/origins, reject invalid output atomically, and document
  cooperative callback cancellation and serialized resource lifetimes.

**Acceptance criteria**

1. A formatter lays out unequal child Content values at two definite widths and
   returns ordinary composable Boxes. It accounts for every required input,
   including empty children; trial layouts do not double-consume selected content.
2. Auto-width measurement with no intrinsic provider fails explicitly. A supplied
   provider produces checked finite bounds without running final layout or hiding
   a source child's fixed-width/overflow constraints.
3. A producer can prepare a concrete label through BOX-EXT-04 or reuse explicitly
   admitted Content. Its result uses the ordinary measurement/layout/fill APIs
   and retains its origin. A new invocation with different explicit inputs leaves
   earlier Content and selected Boxes unchanged.
4. Production precedes affected measurement; repeated use of stable Content
   does not invoke its producer again. No paint-time generation, hidden HTML
   reparsing or implicit font discovery occurs.
5. Foreign/stale scopes, invalid coverage, undeclared duplication, dependency
   cycles, service re-entry, cancellation and callback failure produce no partial
   selection or state advance. Earlier outputs and exact retry inputs survive.
6. Services cannot escape their invocation through returned values. Failed
   extension execution never silently falls back to ordinary CSS layout.
7. Hook execution preserves the production dependency direction: engines accept
   their own interfaces and the application injects facade adapters. No engine
   signature requires facade Content, Selection or formatter declarations.

**Implemented (2026-12-12)**

- Core owns opaque `layout.Capability`, `ContainerExecutor`, `ContainerRequest`,
  `FixedBoxIntrinsic` and a shared cooperative work budget. Fitting steps and
  intrinsic traversal checkpoints charge the same budget as nested hook/service
  calls. Existing local `MaxSteps` caps still apply; ordinary calls without a
  shared budget keep their prior behavior.
- `content.ProducerExecutor` returns an immutable native `PreparedInput`
  association: snapshot, root and exact checkpoint, without a facade type or
  execution service. `content.ValidateComposition` checks complete issued child
  trials, distinct occurrences, missing empty children and unadmitted output,
  alongside existing qualified source-coverage checks.
- The facade exposes immutable `Producer`/`Container` declarations and
  `NewExecution(ExecutionConfig)` with copied per-run bindings and borrowed layout
  services. `Produce` returns ordinary Content with its producer capability;
  `Compose` returns an ordinary Box. `Intrinsic` requires `IntrinsicFormatter`
  and validates finite ordered bounds. The executor implements both native
  engine contracts; BOX-EXT-06 below supplies flow admission/invocation.
- Producer callbacks receive copied string parameters/admitted Content and scoped
  preparation services. Formatter callbacks receive admitted Content plus scoped
  layout/measurement; measurement callbacks cannot obtain final-layout services.
  Every required child must occur as an intact complete issued trial; discarded
  trials consume nothing. Retained native output from another invocation is not
  an issued child result. Manual spacer/wrapper geometry remains ordinary Box
  construction. This does not derive a parent Selection or flow remainder.
- Invocation services expire and drop execution/input references on return.
  Configured services are reserved without borrowing paragraph handles across
  callbacks. Re-entry, recursive dependencies, stale scopes and swallowed scoped
  failures cannot publish output. Failed/canceled producer trees release newly
  created preparations in reverse order, preserving cleanup causes and prior
  Content. Successful preparations remain owned by the configured text service.

Evidence: [hook tests](../../pagelayout/extension/hooks_test.go),
[lifecycle tests](../../pagelayout/extension/hook_lifecycle_test.go),
[executable example](../../pagelayout/extension/hook_example_test.go), native
scope/coverage tests and core capability/budget tests. The
[real-font integration test](../../pagelayout/preparation/typography/hook_test.go)
combines CSS-sized and produced text at two widths, checks intrinsic sizing and
reuses frozen rendering after closure with sealed preparation counters.
Both modules pass tests/race/build/vet; the 62-record contract checker, document
links and production dependency audit pass. Placeholder/interpolation support
remains on the [future-tasks list](#future-tasks), with no stage assigned.

<a id="ext-stage-06"></a>
## BOX-EXT-06 — Integrate indivisible custom boxes into flow

**Owners:** core structural layout/fitting, content/source adapters and root
`pagelayout`; painting for the integration proof. **Depends on:** BOX-EXT-05.

**Tasks**

- [x] Add explicit typed admission for finished Boxes and complete custom
  containers. Preserve custom identity and logical children through normalization;
  do not disguise them as tables, images or ordinary source blocks.
- [x] Implement static block embedding: CSS resolves outer width/edges/margins,
  then places the fixed Box or asks the formatter for its interior. Contain
  interior margins and validate the returned allocation and retained bounds.
- [x] Connect direct finite filling and the flow bridge to whole-box fit/no-fit.
  Use the actual remaining receiver budget after prior flow and wrapper edges;
  keep selection speculative until the host accepts it. The bridge translates
  facade values to engine-owned payloads; root pagelayout imports no facade.
- [x] Carry exact logical progress and frozen replay through the flow payload and
  persistent register versions. Keep generic register storage free of layout
  policy; record acceptance once even for zero-height logical content.
- [x] Produce a bounded flow/region rendering proof, run the first-release audit
  and update implemented contracts and examples. Keep new composites indivisible.

**Acceptance criteria**

1. The same custom panel can be placed directly into a region and admitted to
   static block flow. With equivalent usable geometry, both paths agree on fit,
   retained output and logical consumption.
2. Exact fit succeeds. Insufficient width/height, including hidden descendant
   structural overflow or wrapper edges, consumes nothing and leaves the original
   register/Content reusable. Existing owner-specific text exceptions remain.
3. CSS wrapper edges apply once; interior margins cannot collapse into external
   flow. A fixed Box keeps its geometry at a different receiving width. Responsive
   re-layout is an explicit formatter/Content operation.
4. A rejected trial advances no register. Acceptance advances the selected
   logical scope once; zero-height content can progress without a retry loop.
   An oversized indivisible Box returns no-fit rather than being clipped or split.
5. Painting accepted output invokes no producer, formatter, layout or shaping
   service. The proof includes native/generated content, nonzero wrapper edges,
   two receiver widths and rejection followed by a successful retry.
6. Ordinary block/list/table fitting and source/paint retention regressions pass.
   Core and affected sibling checks pass with recorded proof evidence, including
   the production import graph: flow integration adds no engine-to-facade edge.
   **Design stage 2 and the first extension release are complete.**

**Implemented evidence (2026-12-12)**

- Core `CustomBlock` admission uses `FixedBlock` or `FormattedBlock`, carried by
  `RenderNode.Custom` / `LayoutNode.Custom` and normalized as `BoxCustom`. Its
  immutable capability and ordered logical child identities survive normalization.
  Static block flow is supported; inline, positioned, table and list-marker
  ancestry remain outside this custom profile.
- `FlowLayout` and `StructuralFitter` resolve ordinary CSS wrapper geometry and
  retain custom interiors separately. Responsive allocations must equal the
  resolved content width; fixed interiors keep their dimensions. One structural
  operation consumes each custom entry, including zero-height entries. Replay
  uses frozen Boxes, never callbacks. `BoxFits` checks descendant allocations and
  exact-owner text permissions without using aggregate text overflow as permission.
- The content adapter exposes immutable `content.Block` entries, `FitBlocks`
  and `MeasureBlock`. The facade's `NewBoxContent` / `NewContainerContent` return
  ordinary `Content`; `Execution.Layout` / `Fill` return ordinary `Selection`.
  `Content.FlowBlock` exports the engine payload. Logical children remain
  inspectable; no DOM node or source position is invented for the custom wrapper.
- Root `pagelayout.BlockFlow` wraps a persistent `Register[content.Block]`.
  `FillBlockFlow` trials whole FIFO prefixes; `Accept` validates the exact input
  version and returns its suffix. Rejecting a trial leaves that version intact.
  Reapplying acceptance to an advanced version fails. Persistent branching from
  the original version remains legal. Generic registers gained no layout policy.
- This is a bounded region/flow bridge. Existing source-document `Pagination`,
  span ownership, search, dynamic templates and HTML admission keep their current
  profile. Native prepared input enters a custom formatter, or is explicitly
  completed and admitted as a fixed Box; no continuation is inferred from geometry.
- Regressions: [core](../layout/custom_test.go),
  [direct/flow acceptance](../../pagelayout/block_flow_test.go), and
  [retained real-font rendering](../../pagelayout/paint/typography/block_flow_test.go).
  The [SVG proof](../../pagelayout/extension/testdata/proof/custom-flow.svg) uses
  native and supplied text, nonzero CSS wrapper edges, two widths, prior flow,
  rejection and successful retry. Painting runs twice after all execution closes,
  with shaping/fitting/formatter counters sealed; the proof is visually inspected.
- Validation: full tests, race tests, build and vet in core and pagelayout;
  fixture verification and production import audit. No engine imports the facade;
  no dependency was added. BOX-EXT-07–08 and placeholders remain future work.

<a id="ext-stage-07"></a>
## BOX-EXT-07 — Add shallow vertical fragmentation

**Owners:** core split/fitting contracts and content/extension adapters; direct
fill and flow consumers. **Depends on:** BOX-EXT-06.

**Tasks**

- [x] Finalize the optional fragmentation descriptor and checked alternative
  builders. Bind each placed Box, exact remainder Box, logical progress and
  immutable continuation to one qualified input and compatible capability.
- [x] Implement declared immediate-child cuts for vertical assemblies. Retain
  nested groups and fixed child geometry; use no recursive flattening, clipping
  or height-derived reconstruction of consumption.
- [x] Enumerate all admitted fitting prefixes, including shorter choices and
  completion when available. Preserve Exhausted/Stopped/Failed; a selecting facade
  publishes a best choice or exhaustive no-fit only after complete enumeration.
- [x] Resume exact remainder Boxes through the same direct-fill/flow mechanism,
  with actual usable budgets and final wrapper/bounds validation. Advance only
  accepted choices and replay accepted prefixes without callbacks.
- [x] Add numeric, ownership, interruption and multi-region continuation tests.
  Limit initial admitted cuts to boundaries without standalone spacers; document
  that broader cuts await the deferred spacer/penalty policy.

**Acceptance criteria**

1. For equal-width children of heights `20`, `30`, `40`, a declared flat VBox
   with height budget `55` offers progressing prefixes of heights `50` and `20`.
   The corresponding nested `VBox(VBox(a, b), c)` offers only the `50` prefix.
   At budget `25`, the flat Box can place `a`; the nested Box cannot progress.
2. Plain Boxes, including unannotated VBoxes, remain indivisible. A nested group
   remains intact even if it has its own capability when used independently.
3. Resuming the selected remainder consumes exactly the remaining children.
   Already accepted geometry is unchanged; rejected alternatives and repeated
   trials do not consume or rerun accepted children. Zero-height units can advance.
4. A complete choice has no remainder. Exhaustive no-fit leaves input unchanged;
   visitor stop, cancellation, limits and failure cannot masquerade as exhaustion
   or publish a provisional best through the selecting facade.
5. Foreign, stale or mismatched continuations and fabricated prefix/remainder
   pairs fail explicitly. Clients supply no guessed offsets or identity tables.
6. Direct fill and flow agree on legal alternatives and remaining content. A
   changed receiving width does not silently reflow the fixed remainder.
7. Standalone spacer cuts are not admitted, trimmed or assigned penalty values.
   Ordinary composition still retains all spacer dimensions.

**Implementation evidence (2026-12-12)**

- Core [fragmentation.go](../layout/fragmentation.go) adds `WithVerticalBreaks`,
  an immutable capability descriptor, qualified `SplitCut` handles, checked
  `SplitAt`, and exhaustive `EnumerateSplits`. The exact remainder Box is the
  continuation; there is no client-supplied offset or callback in it. The initial
  capability uses the built-in shallow policy. Client fragmenter binding and
  authorized repeated headers remain BOX-EXT-08.
- [fit_custom.go](../layout/fit_custom.go) retains each sealed `CustomSelection`
  and carries exact fixed remainders in structural continuations. Logical position,
  child-scope projection and intrinsic measurement preserve partial custom input.
  Usable budgets account for prior entries/opening edges; final geometry also
  checks closing edges, descendants and exact-owner text overflow permissions.
- [content.Block](../../pagelayout/content/block.go) shares `EnumerateBlocks` and
  selecting `FitBlocks` between direct filling and the persistent
  [flow bridge](../../pagelayout/block_flow.go). `Progress` includes partial and
  zero-height units; `Count` counts completed entries. Detached wrappers retain
  first/last edges and disjoint custom-unit coverage, including intermediate
  fragments with neither opening nor closing claims.
- [Core regressions](../layout/fragmentation_test.go) cover flat/nested prefixes,
  annotated inner groups, spacers, fixed widths, fractional fit boundaries,
  foreign/stale/fabricated cuts, interrupted enumeration, CSS edges, exact
  continuation, scope projection and measurement without the formatter.
  [Direct/flow regressions](../../pagelayout/block_split_test.go) compare all legal
  choices, three-region resumption, no-fit/retry, zero-height progress, stale
  acceptance, duplicate intermediate coverage and failure after a provisional fit.
- The [real-font proof](../../pagelayout/paint/typography/block_split_test.go)
  splits native and supplied content, closes all services, resumes the fixed
  remainder at a wider region through both APIs, and paints twice without work.
  [split-flow.svg](../../pagelayout/extension/testdata/proof/split-flow.svg) was
  rendered and visually inspected. Existing proofs remain unchanged.
- Core and pagelayout release checks: full tests, race tests, build and vet.
  Engine imports remain facade-independent; no dependency was added. Placeholders,
  penalties, spacer disposal and table repetition remain deferred.

<a id="ext-stage-08"></a>
## BOX-EXT-08 — Prove table fragmentation with repeated headers

**Owners:** native table retention in core, `pagelayout/content` and preparation
adapters, a client extension, and the flow/painting proof.
**Depends on:** BOX-EXT-07 and completed BOX-TABLE-00–06.

**Tasks**

- [x] Expose immutable native-table logical rows, declared groups, header
  associations and whole-table column/cell geometry through the shared model.
  Keep semantic row cuts distinct from incidental `thead`/`tbody` tree wrappers.
- [x] Add the bounded native-table admission and retained payload/paint support
  needed by the content/preparation adapters. The existing GFM consumer proof
  does not already enable `pagelayout/content` or PDF table pagination.
- [x] Implement a client fragmenter that selects whole row groups, repeats the
  declared header and retains original tracks/cell layouts. Return checked placed
  and remainder Boxes, with first/last fragment and decoration facts explicit.
- [x] Authorise header presentation repetition explicitly: fresh occurrence IDs,
  shared immutable content, no second logical consumption. Initially admit only
  headers without owning events; reject unsupported repeated event effects.
- [x] Validate header/decorations and enclosing edges against the usable region.
  Preserve exact remaining rows/groups and capability identity across multiple
  splits, shorter alternatives, rejected trials and resumption.
- [x] Add deterministic table fixtures and a rendered multi-region proof through
  the owning content/flow/painting adapters. Record the fragmentation release
  audit without broadening the existing GFM cell/span/border profile.

**Acceptance criteria**

1. With zero spacing/decoration, a header of height `10` and five data rows of
   height `20` form height `110`. A height budget of `70` selects header+3 rows
   and returns header+2 rows as the remainder. Splitting that remainder at height
   `30` yields header+1 and header+1. All shorter admitted prefixes remain offered.
2. Header height counts on every fragment. A budget of `29` cannot place a header
   plus one such row; header-only output makes no data-row progress. An oversized
   next row/group returns no-fit with unchanged input. Zero-height rows can still
   advance once when the full candidate fits.
3. Every fragment retains the whole-table column vector and completed cell
   geometry. No fragment independently remeasures its smaller row set; a narrower
   receiver may yield no-fit instead of changing accepted column/cell layout.
4. A body wrapper does not keep all rows together implicitly. An explicitly
   grouped pair of data rows does remain together; no cut enters a cell.
5. Across repeated headers, each data row is consumed exactly once, the original
   header is not consumed again, and presentation occurrences remain distinct.
   Undeclared duplication and unsupported repeated footnote/routing/owning events
   fail explicitly, without deleting their source associations.
6. Nonzero spacing/decoration and CSS wrapper-edge fixtures verify actual final
   bounds and first/last fragment treatment. Direct fill and flow agree on
   remaining rows. Painting/resumption never relayouts accepted rows or regenerates
   the retained header.
7. Native tables without the capability remain indivisible. Invalid alternatives,
   interruption and changed-width retries preserve earlier fragments/checkpoints.
   All core and affected adapter checks and the rendered proof pass.
8. **Design stage 3 is complete.** Spans, collapsed borders, cell/parallel-column
   splitting, penalties and spacer disposal remain unimplemented by this roadmap.

**Completion evidence (2026-12-12)**

- Core [TableSnapshot](../layout/table_snapshot.go) copies native row/header/cell
  associations and whole-table columns. [FragmentSequence](../layout/fragment_sequence.go)
  retains fixed prefix/units/tracks, declared group boundaries and exact suffixes.
  It contains no table policy or services. Client execution verifies exact input,
  legal cuts, physical fit and exhaustive enumeration before selecting output.
- [Native table adaptation](../../pagelayout/content/table_box.go) retains completed
  header/row subtrees and original source paint. `NewTableBlock` and facade
  `NewTableContent` explicitly enable repeated headers; ordinary tables remain
  indivisible. `TableBreakSpec.Groups` declares consecutive data-row counts.
  Separate borders, top-aligned inline-only rectangular cells and auto layout
  remain the bounded profile. A repeated-header table requires at least one body row.
- [Client FragmenterBinding](../../pagelayout/extension/fragmentation.go) supplies
  a per-run callback through the engine-owned `FragmenterExecutor` interface.
  Prefix repetition is sequence-qualified and limited to the exact header path.
  The same immutable header Box is reused with new root/path occurrences; data
  and wrapper coverage remain disjoint. Owning header events, naked repetition
  permits and undeclared duplication fail without losing source associations.
- [Numeric tests](../../pagelayout/content/table_test.go) cover 70/30/30 budgets,
  shorter choices, grouped rows, header-only no-fit, zero-height progress,
  fractional spacing/edges, immutable inspection and changed-width retries.
  [Client tests](../../pagelayout/extension/table_test.go) compare direct and flow
  paths, stale acceptance, closed-service resumption and late callback failure.
  Core protocol tests additionally cover invalid/missing/duplicate alternatives,
  cancellation, work limits and unchanged input on retry.
- The [real-font proof test](../../pagelayout/paint/typography/table_test.go) uses
  two columns, nonzero spacing and table/cell decoration. It compares direct and
  flow results, checks first/last edges and distinct header occurrences, closes
  preparation before splitting, and paints twice without layout or callback work.
  [table-fragments.svg](../../pagelayout/extension/testdata/proof/table-fragments.svg)
  was regenerated with the documented command, rendered and visually inspected.
- Both modules pass full tests, race tests, build and vet. Production import
  inspection preserves engine-to-facade independence; no module dependency was
  added. Design stage 3 is complete. Source-document Pagination/activation/search,
  placeholders, spans, collapse, cell splitting, penalties and spacer disposal
  remain outside this milestone.

## Future tasks

- [ ] Revisit placeholders and interpolation within a more general concept
  inspired by Typst. Design its inputs, context access, evaluation timing and
  style/origin associations before committing to a placeholder API. This includes
  examples such as `Page {pageNumber}` and any captured placeholder styling or
  page-context binding. Reuse the concrete-text preparation path where applicable.
  This work has no assigned BOX-EXT stage and does not block BOX-EXT-05–08 or the
  first extension release; it is not implicitly moved into BOX-EXT-06.

## Verification and completion evidence

For each package, record changed APIs/modules, contract decisions, executed
acceptance cases, commands/results and remaining profile limits before checking
it complete. Use deterministic services and independent numeric oracles for core
geometry/progress; use real retained resources for adapter lifetime and rendering
proofs. Core tests alone do not certify those cross-module properties.

For implementation changes, run the applicable focused tests, then the required
core checks with local dependency wiring:

```sh
go test ./... -count=1
go test -race ./... -count=1
go build ./...
go vet ./...
```

For facade/adaptation/hook integration, inspect production imports as part of the
owning-module checks. Pagelayout and core must not import the facade, directly or
through an adapter that reverses the intended dependency. If module placement
changes, check module requirements and integration-test imports as well.

Run the relevant checks in each changed sibling module under its own repository
instructions. Save a reproducible fixture/proof command and artifact location for
the rendering gates in BOX-EXT-03–04, BOX-EXT-06 and BOX-EXT-08. Inspect the result
as well as checking callback counts, geometry, coverage and retained identities.
Documentation-only contract work needs link/consistency checks; proposed fixtures
are not runtime evidence until later packages execute them.

- [x] BOX-EXT-00: contracts, 40 core/22 adapter fixture expectations and data-check evidence recorded (2026-12-11).
- [x] BOX-EXT-01: neutral construction and ownership evidence recorded (2026-12-11).
- [x] BOX-EXT-02: fixed packing numeric evidence recorded (2026-12-11).
- [x] BOX-EXT-03: native adaptation and retained rendering proof recorded (2026-12-11).
- [x] BOX-EXT-04: supplied-text preparation and retained proof; design stage 1 complete (2026-12-12).
- [x] BOX-EXT-05: scoped execution and producer/formatter evidence recorded (2026-12-12).
- [x] BOX-EXT-06: direct/flow proof and first-release audit; design stage 2 complete (2026-12-12).
- [x] BOX-EXT-07: shallow splitting and exact continuation evidence recorded.
- [x] BOX-EXT-08: repeated-header proof and audit; design stage 3 complete.

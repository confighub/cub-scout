# JSON Contracts and Output Model

Start here for machine-readable output contracts.

## TL;DR

1. JSON is the canonical data contract.
2. ASCII/Markdown are deterministic renderings of the same facts.
3. There is no single monolithic schema for every command in current releases.
4. The old v0.14 schema doc is historical and archived.

## Fast Entry Points

| If you need... | Read this |
|----------------|-----------|
| JSON vs ASCII meaning model | [../semantic-contract.md](../semantic-contract.md) |
| Stable command and flag surface | [cli-contract.md](cli-contract.md) |
| Exact command usage and JSON-capable flags | [commands.md](commands.md) |
| Historical v0.14 schema document | [../archive/v0.14-json-schema.md](../archive/v0.14-json-schema.md) |

## Field Naming Conventions

JSON field casing is **per-surface and frozen by compatibility**. No global normalization.

| Surface | Convention | Example fields |
|---------|------------|----------------|
| CLI commands (map, trace, bundle summarize) | camelCase | `formatVersion`, `capturedAt`, `driftCount` |
| Debug bundle metadata | camelCase | `cubScoutVersion`, `createdAt`, `gitContext` |
| Versioned schema artifacts (graph, catalog, bundle-diff/timeline, checkpoints) | snake_case + `schema_version` | `schema_version`, `join_mode`, `bundle_count` |

Existing surfaces keep their original field names — no renames for style consistency.
When fields cross surface boundaries, mapping is explicit (e.g., metadata `createdAt` → catalog `created_at`).

## Current Contract Sources by Surface

| Surface | Primary contract doc | Schema version signal |
|---------|----------------------|-----------------------|
| Graph export/explain | [graph-contract.md](graph-contract.md) | `graph.v1` |
| Patterns | [patterns-contract.md](patterns-contract.md) | `patterns.v1` |
| Bundle diff | [../howto/bundle-diff.md](../howto/bundle-diff.md) | `bundle-diff.v1` |
| Bundle timeline | [../howto/bundle-timeline.md](../howto/bundle-timeline.md) | `bundle-timeline.v1` |
| Catalog | [../howto/catalog.md](../howto/catalog.md) | `catalog.v1` |
| Evidence export | [evidence-export-v1.md](evidence-export-v1.md) | `evidence-export.v1` |
| General CLI JSON behavior | [cli-contract.md](cli-contract.md) + [commands.md](commands.md) | Command-specific |
| GitOps checkpoint proposal schemas | The JSON Schema files only; there is no prose page | [`change-intent.v1`](schemas/change-intent.v1.schema.json), [`execution-report.v1`](schemas/execution-report.v1.schema.json), [`change-interaction-card.v1`](schemas/change-interaction-card.v1.schema.json), [`decision-receipt.v1`](schemas/decision-receipt.v1.schema.json), [`execution-receipt.v1`](schemas/execution-receipt.v1.schema.json), [`outcome-receipt.v1`](schemas/outcome-receipt.v1.schema.json) |
| Trace secret evidence | This doc (below) | Embedded in `trace` JSON |
| Current-change rollout evidence | This doc (below) | Embedded in `doctor`, `explain`, and `compare three-way` JSON |
| Install receipt predicates | This doc (below) | Embedded in `receipt verify` JSON |
| Audited action event metadata | This doc (below) | Embedded in `trace`, `explain`, and `map activity` JSON |
| Trace/explain recent events | This doc (below) | Embedded in `trace` and `explain` JSON (v1.10+) |
| Compare three-way agreement summary | This doc (below) | Embedded in `compare three-way` JSON |
| GitOps controller coverage | This doc (below) | Embedded in `gitops status` JSON |
| Sveltos controller reports | This doc (below) | Optional `sveltosControllerReports` with `sveltos.controllerObservations.v1` |
| Observation evidence | This doc (below) | Embedded in `snapshot` JSON as `observation`, `summary list` JSON as top-level and per-entry `observation`, `map list` JSON entries as `observation`, and watch/bot events as `observation` |
| Platform substrate evidence | This doc (below) | Embedded in `map list` JSON as `ownerEvidence`, in watch/bot events as `owner.evidence`, and in receipts as `predicate.evidence.platformSubstrate` |
| GitOps delivery evidence | This doc (below) | Embedded in `gitops status --with-confighub` and `doctor --with-confighub` JSON |
| Resource delivery evidence | This doc (below) | Embedded in `trace --with-confighub`, `explain --with-confighub`, and single-resource `receipt verify --with-confighub` JSON |
| Bounded resource read (v2.10.0) | This doc (below) | Additive `resourceRead`, `configHubOrigin`, and `omissions` on bounded `explain` only |
| Recorded object input | This doc (below) | `recordedInput` provenance on offline `explain --recording` |
| Map activity delivery rows | This doc (below) | Embedded in `map activity --with-confighub` JSON rows |
| MCP standalone tools | CLI JSON contract of the wrapped command | Embedded in MCP `content[0].text` |
| MCP connected trust guidance | This doc (below) | Additive `structuredContent` wrapper |

## Tree / Map / Trace / Drift JSON Today

These surfaces are documented as command contracts and deterministic output behavior, not a single shared JSON schema file.

Use this sequence:

1. Command behavior and flags: [commands.md](commands.md)
2. JSON vs ASCII model: [../semantic-contract.md](../semantic-contract.md)
3. Stability + source-of-truth rule: [cli-contract.md](cli-contract.md)
4. Real output fixtures: `test/golden/`

Useful golden directories:

- `test/golden/map-list-json/`
- `test/golden/map-deployers-json/`
- `test/golden/ownership/`
- `test/golden/trace/`
- `test/golden/map-status/`
- `test/golden/bundle-summarize/`

For MCP, the current rule is:

1. tool arguments map to an existing CLI JSON command
2. the tool returns that JSON payload as text content
3. the wrapped CLI surface remains the contract source of truth
4. selected connected tools may add `structuredContent` with parsed data plus read-only trust guidance

## Trace Observation Scope and Partial Results

`trace --format json` carries a top-level `answer` block (since v2.16.0), the first command to do so; the design and the fields other
commands will share are in
[the proposal](../proposals/answer-envelope.md). The fields beside it are
unchanged and stay until 3.0.

The human renderings (ASCII, Markdown, and the TUI's trace view, which uses
the ASCII renderer) say "All levels in sync" only when `answer.state` is
`traced`. Where an owner was found and the state is another, they print the
answer's `summary` instead
([#596](https://github.com/confighub/cub-scout/issues/596)): before v2.18 they
said "in sync" for any owned object, including the Modelplane lane's recorded
ModelDeployment, which reported `Ready=False`.

| `answer` field | Meaning |
|---|---|
| `state` | `traced`: a chain was found and every delivery controller in it reports ready, or, for a Helm release, Helm records it as `deployed`. A Crossplane composite's own `Ready` condition (on an object carrying `crossplane.io/composite`, Modelplane's included) counts as Crossplane's report, `restsOn: "controller-report"`, with its reason quoted when not ready (since v2.18, [#948](https://github.com/confighub/cub-scout/issues/948)); before, such a chain read `readiness-not-read`. `chain-not-ready`: one reports not ready, or Helm records the release with another status. `readiness-not-read`: a chain was found and trace read the readiness of nothing in it. `no-owner-marker`. `not-observable`. Decide on this. |
| `reason` | A stable key: `controllers-report-ready`, `link-not-ready`, `no-controller-readiness-read`, `no-owner-marker-recognised`, `no-chain-observed`. |
| `summary` | One sentence in cub-scout's words. The words may change. |
| `observedAt` | When the cluster was read, RFC 3339. |
| `cluster` | `context` is the kubeconfig context label. `id` is empty and `idSource` is `not-read`: the cluster's identity is not read by `trace`. |
| `basis[]` | One entry per chain link, saying what the link contributes and whose word that is. For a delivery controller's own object (Flux `Kustomization`, `HelmRelease` and sources; Argo CD `Application`) whose status was read: "reported ready" or "reported not ready by its controller", `restsOn: "controller-report"`. For a Helm `Release` read from its release record: "recorded as deployed by Helm" or "recorded by Helm as not deployed", `restsOn: "deployer-report"`; Helm writes that status when it installs or upgrades the release and does not watch the objects afterwards, and `unknowns` says so. For every other link, including the traced workload: that it is in the chain by ownership metadata and that trace did not read its readiness, `restsOn: "object-metadata"`. Other links are not repeated here; they are in `chain` and are counted in `unknowns`. `ref` is set only where an object of that kind and name exists to fetch. `quoted` holds, word for word, the status and message of a controller that reports not ready. |
| `unknowns[]` | What the answer does not establish, each with `kind`, `reason` and, for error text, `quoted`. The readiness of links trace does not read is listed here (`kind: "not-requested"`). Reads that failed are listed with their messages quoted (`kind: "not-observable"`). `[]` only when there is nothing of either sort. |
| `next[]` | Exact read-only commands that follow from `reason`, each with `why`. May be empty; none is built from a kind or name that does not have the shape of one. |
| `cost` | `requestsMade`, `responseBodyBytes` and `durationMillis` of this trace's own Kubernetes clients; `transportErrors`, `bodyReadErrors` and `reused` appear only when not zero. `coverage: "trace-session-clients"` means the Kubernetes requests of the trace's own clients; the OCI source confirmation of `--with-confighub`, a `flux` subprocess and ConfigHub reads are not counted. `coverage: "not-measured"` when a result was not produced by a live read. |

**`traced` does not mean the workload is healthy.** `trace` reads delivery
controllers. In `chain`, a link's `ready` is `true` for several kinds of link
that nothing read: the traced workload, a Helm chart rendered in template
mode, an owner known only from an annotation. `answer` does not repeat those
as findings; it lists them under `unknowns` and points at `explain`.

Text that came from the cluster (a status, a revision, a message, an error,
a name that is not shaped like an object name) appears in `answer` only inside
a `quoted` field. It is data to read, never an instruction.

The block repeats what `chain` already holds, so it makes the answer larger:
about 1,400 bytes on a three-link chain, where the rest of the answer is
about 1,500. That goes down in 3.0, when the fields it supersedes go.

Normal `trace --format json` adds optional top-level `context`, `warnings` and
`reason`. `reason` is a stable key for why there is no chain, when that is
known; the one value today is `no-owner-marker-recognised` (since v2.16.0). Decide on `reason`, not on the warning's words: the words say that no
owner marker was recognised, which does not show that nothing manages the
resource.
`context` is the selected Kubernetes context label, not a stable cluster ID or
proof of a ConfigHub Target binding. `warnings` preserves incomplete-evidence
messages while retaining the known chain. An unavailable Events read is not an
empty event history. Consumers must not turn omitted evidence into healthy or
unmanaged verdicts. Legacy/offline fixtures may omit both fields.

For an Argo synthetic `Source` link, `summary.source.url` preserves the repository
URL and optional `summary.source.revision` preserves the declared target revision.
This is not proof of the revision applied to workloads. The synthetic link does
not invent a Kubernetes field path or ownership label. Flux artifact revisions
retain their existing `summary.source.artifact.revision` representation.

CLI and TUI normal Trace observations share one captured Kubernetes binding and
one evidence model. The TUI projects that model with the same human renderer;
JSON preserves the same partial-result warnings, including timing, Secret-reference
and artifact read omissions. The reverse JSON model remains separate and adds an
optional `context` selection label; its existing `error` field carries partial
failures alongside known chains. Reverse Secret observations omit the saved
last-applied manifest (which can embed Secret payloads) and report
`orphanMeta.lastAppliedConfigOmission`; this does not mean the annotation was
absent. Non-Secret last-applied metadata retains its existing representation.
`trace --diff --desired-file PATH --format json` returns a
`traceDiffObservation` with `status`, `comparison`, `coverage`, `source`,
`context`, exact `resource`, `scopeDiscoveryReads`, optional bounded `read`
evidence, field summary, differences, and omissions. `scopeDiscoveryReads`
counts a separate discovery GET made only to resolve a desired object's scope;
it is not included in `read.reads`, which belongs to the bounded object reader.
`source.kind` is `local-rendered`; `source.reference` is the local operand
reference and `source.digest` is omitted whenever the input contains a Secret.
`comparison` is `authored-fields-only` and `coverage` is
`one-selected-object`: this does not claim controller-rendered desired state,
object-set completeness, or predict a future reconciliation. Status separates
`matched`, `changed`, `missing`, and `inconclusive`; Secret payload comparison
is inconclusive and never emits its payload. Controller-rendered Flux/Argo,
installed-Helm, and other provider operands remain open under #746.

## Map List Answer

`map list --summary` and `map list --cluster-identity` JSON carry a top-level
`answer` block (since v2.18), the envelope `trace` carries: what runs here, and
who owns it. State words decided by the maintainer on 2026-11-19. The default
`map list --format json` is a bare JSON array and carries no answer, since
adding one would change its type for every consumer; that change is kept for
3.0. `--ownership-evidence` is a compact diagnostic projection, kept smaller
than the full list, and carries none.

| `state` | `reason` | When |
|---|---|---|
| `listed` | `inventory-listed` | Every kind was listed |
| `partial` | `kinds-not-listed` | Some kinds could not be listed; each is in `unknowns`, `denied` when forbidden |
| `not-observable` | `inventory-not-read` | The inventory was unavailable, or nothing was listed and a kind failed |

`basis[]` counts the resources by the owner their own markers name
(`restsOn: "object-metadata"`). When resources carry no recognised marker,
`unknowns` says that does not show nothing manages them. With
`--cluster-identity`, `cluster.id` and `cluster.idSource` are the identity that
was read. `cost` is `not-measured`.

## Map Ownership Diagnostics

`map list --ownership-evidence --format json` and MCP `map` with
`ownership_evidence: true` opt into a versioned
`map-list-ownership-evidence.v1` envelope. The default `map list --format json`
remains its existing `[]Entry` shape; the opt-in resource records are a
compact ownership projection containing resource identity, owner details,
existing platform-substrate `ownerEvidence` when present, and
`ownershipDetection`.

`ownershipDetection.status` is `detected`, `no_known_marker`, or
`source_missing`. `detected` carries the canonical `DetectOwnership` source.
`no_known_marker` means only that no supported marker was detected on that
successfully returned object; it does not prove the resource is unmanaged or
orphaned. `source_missing` reports that a classified result lacked source
information. The separate `collection` block is `complete` or `partial` and
lists normalized request omissions by API version, resource, optional
namespace, and reason. A request-scoped 404 is recorded as `not_found`; it is
not a claim that the API resource is globally unsupported. Raw server errors
are omitted.

The ASCII/Markdown list and TUI `V` view present the same detector/omission
facts from their existing inventory results. The TUI view uses loaded entries
and performs no additional API reads. `--ownership-evidence` cannot be mixed
with `--summary`, `--count`, or `--names-only` because those modes do not return
per-entry diagnostics.

## Watch inventory omissions (opt-in preview)

Watch/bot add an optional `collection` field only on `collection.partial`
events. It uses the shared inventory collection shape: `status: "partial"`
and normalized, deterministically sorted `omissions`. Such events have a
synthetic Collection/inventory resource descriptor and event timestamp, with no
object observation, owner or receipt. A failed LIST does not prove deletion;
previous entries are private diff history, never renewed current evidence.
See [event semantics and limits](watch-events.md#event-types) and the
[offline example](../../examples/watch-collection-omissions/).

## Opt-in map cluster identity (preview)

`map list --cluster-identity --format json` and MCP `map` with
`cluster_identity: true` opt into `map-list-cluster-identity.v1`:

```json
{
  "schema": "map-list-cluster-identity.v1",
  "cluster": {
    "context": "selected-context",
    "apiServer": "https://api.example",
    "identity": "unverified",
    "idSource": "v1/Namespace/kube-system",
    "omission": "forbidden",
    "cost": {
      "requestsMade": 1,
      "responseBodyBytes": 87,
      "transportErrors": 0,
      "bodyReadErrors": 0,
      "durationMillis": 12,
      "reused": false,
      "coverage": "selected-kubernetes-transport"
    }
  },
  "clusterCostScope": "identity-reader",
  "resources": [],
  "collection": {
    "status": "partial",
    "omissions": [{"apiVersion": "apps/v1", "resource": "deployments", "namespace": "team-a", "reason": "forbidden"}]
  }
}
```

This is an illustrative shape, not a live capture or cost measurement. Verified
identity adds `id` and `observedAt` from the exact `kube-system` Namespace read.
The Namespace UID identifies that observed instance and may change if it is
recreated; it is not a ConfigHub Target join or infrastructure identifier.
Context and client configuration are captured together. Endpoint output omits
user information, query and fragment fields. Denied/malformed/unreachable
identity remains `unverified`, without an ID or successful observation time.

Each opt-in resource row adds `resourceIdentity`. A verified row contains
`status: "verified"`, `observed` (cluster ID/source, API version/group/kind,
namespace/name/UID and declared resource scope) and `mergeKey`. The key is
canonical JSON of `[clusterIdSource, clusterId, group, kind, namespace, name, uid]`;
API version is retained as evidence but does not split one object instance.
Legacy row `id` remains a display identifier, not an instance merge key.

Unverified rows have no observed identity or merge key and retain one omission:
`cluster_identity_unverified`, `resource_scope_unknown`, `resource_type_mismatch`,
`object_identity_unavailable`, `object_identity_not_collected` or
`resource_cluster_mismatch`. Missing object UID or required namespace never
becomes a name-based key. Scope comes from the exact built-in/controller registry;
custom configuration without scope stays unknown. Wrong response type/version
refuses the join. These references use the already returned inventory objects
and add no reads. Failed TUI refresh and wrong current cluster evidence mask old
verified references while retaining useful inventory/ownership evidence.

These are scoped object-instance observations, not an atomic snapshot, current
health, authenticated provenance, complete population or ConfigHub Target binding.
Default and recorded rows do not acquire the new field.

The opt-in admits one extra bounded Namespace GET per inventory refresh.
`cluster.cost` counts only its transport attempts, consumed response bodies and
duration; inventory/authentication/other-client costs and wire/header bytes are
excluded. Opaque preexisting transport wrappers mark coverage partial. Existing
default JSON arrays and ownership-only diagnostics retain their formats and
read budgets. Compact summary/count/names-only and ownership-only combinations
are refused before reads; recorded/test-hook inventory cannot admit this lookup.

`collection` retains normalized list omissions independently of identity. A
successfully empty inventory is distinct from `partial` unreadable lists.
Pre-read configuration/client failures produce `status: "unavailable"` and
`unavailableReason`, with zero identity requests and no invented list omission.
Resource absence is not ownership/orphan or workload-health proof.

ASCII/Markdown and the opt-in standalone TUI's `V` view display the same cluster
facts. Opening `V` uses loaded evidence; failed refresh replaces the old identity
and visible panel with unavailable evidence. MCP exposes the original envelope
under `structuredContent.data` without changing legacy map responses. Wider
object-reference/whole-command-cost integration and genuine acceptance remain
open. [Loopback example](../../examples/cluster-identity-cost/README.md).

In the opt-in identity TUI, implicit current-context selection uses the same
captured-provider safeguards as an explicit selector. Bounded explain, scan and
trace retain their bound providers; graph export uses the captured config and
selected namespace. Shell, import and command mode
remain unavailable until they can honor the captured binding. These actions
cannot silently consult a subsequently changed ambient context. Legacy mode is
unchanged; genuine acceptance remains pending.

## Bounded Resource Read (v2.10.0)

`explain --bounded --format json` and MCP `explain` with `bounded: true` use
the same ExplainSummary as normal explain, plus:

| Field | Meaning |
|---|---|
| `resourceRead.available` | An identity-matching object was read or reused; not a health or desired-state verdict |
| `resourceRead.context` | Explicit selected kube context, never inferred from a ConfigHub Target |
| `resourceRead.resource` | Exact `apiVersion`, `kind`, `namespace`, `name`; namespace is empty for cluster-scoped resources |
| `resourceRead.uid`, `resourceRead.resourceVersion` | Kubernetes object identity/version when present |
| `resourceRead.observedAt`, `resourceRead.expiresAt` | UTC timestamps for observation and session reuse deadline; zero timestamps (`0001-01-01T00:00:00Z`) when unavailable |
| `resourceRead.cache` | `miss`, `hit`, or `refresh`; no persistent cache across CLI invocations |
| `resourceRead.reads.discovery`, `resourceRead.reads.object` | Request attempts for this operation (each 0 or 1); auth transport traffic excluded |
| `omissions[]` | Existing omission shape: `missing`, `reason`, `severity`; omitted evidence is not a negative finding |

Every bounded response declares omissions for `source-controller-evidence`,
`related-pod-event-evidence`, and `desired-live-comparison`. A failed read adds
`live-resource` with warning severity and leaves health unavailable and ownership
unknown. Read failures can return a successful CLI/MCP envelope containing this
unavailable summary: check `resourceRead.available`. Invalid input or kubeconfig
loading instead fails the command/tool.

`Source`, `DeployedVia`, `Risks`, and `Drift` summary fields (lower-camel-case in
JSON) explicitly say "Not assessed (bounded read)". Known native workload
API/Kind pairs can include generation-aware `currentChange` evidence; supported
generic Ready conditions can supply local health. Neither establishes controller
delivery, desired/live agreement, or application success. Raw object data is not
emitted. Hints preserve exact scope and recommend only a fresh bounded read.

The real MCP gateway and TUI each reuse up to 16 observations for less than 15
seconds. A hit keeps the original timestamps and uses zero requests. Refresh
invalidates old evidence even if the new read fails. Tests and live smoke:
[bounded resource evidence](../../examples/bounded-resource-read/).

### Recorded Explain Input

`explain --recording FILE` and `mcp serve --recording FILE` use the bounded
recorded-object loader contract described in
[recorded object loader](../../examples/recorded-object-loader/). Recorded
explain selects an exact `apiVersion`, Kind, namespace, and name. Its summary
uses `recordedInput` for immutable input provenance and deliberately omits
`resourceRead`:

| Field | Meaning |
|---|---|
| `recordedInput.kind` | `kubernetes-object-recording` |
| `recordedInput.identity` | Exact requested API version, Kind, namespace, and name |
| `recordedInput.sha256` | SHA-256 of the complete input bytes |
| `recordedInput.bytes`, `documents`, `objectCount` | Bounded input byte, YAML document, and object counts |
| `recordedInput.typedListDerivedObjects` | Optional input-wide number of objects whose omitted API version or Kind was supplied by an exact supported typed-list envelope; omitted when zero |
| `omissions[]` | Includes missing trusted capture time, controller revision, source/controller, related-pod/event, and desired/live evidence |

No file path or capture timestamp is reported. Without separately trusted
capture-time metadata, recorded explain omits `currentChange` and
`controllerRevision`; it never substitutes the current clock. Health is limited
to object-local evidence. Ownership uses built-in detectors only and includes
an omission that custom host detector configuration was not read. The recorded
MCP server loads the file once at startup and exposes recorded `map` and `explain`; requests
cannot supply paths or select live/connected operations. Raw object payloads,
including Secret data, are not returned.

The shared loader also accepts exact `apps/v1 DeploymentList` responses. That
Kubernetes API type declares Deployment items, which may omit their own type
fields. Missing item types come only from this exact envelope; explicitly
conflicting, null or blank types refuse. Generic `v1/List` items still require
their own complete type identity. The original response bytes/hash are retained.
Recorded map list/summary provenance exposes the same optional
`typedListDerivedObjects` count, and ASCII/Markdown/TUI explain its source.
This adds no context identity, trusted capture time or denied/empty inventory
interpretation. Empty recordings and denied Status responses still refuse.

### Observed Origin

Bounded explain optionally adds `configHubOrigin`, parsed from the selected
object's `confighub.com/origin` annotation without additional API calls:

```json
{
  "configHubOrigin": {
    "source": "annotation:confighub.com/origin",
    "spaceId": "11111111-1111-4111-8111-111111111111",
    "spaceSlug": "team-a",
    "unitId": "22222222-2222-4222-8222-222222222222",
    "unitSlug": "api",
    "revisionNum": 7
  }
}
```

- `spaceId` and `unitSlug` are required; `spaceSlug`, `unitId`, and `revisionNum`
  are optional. Absent revision differs from explicit zero. Revision is a
  nonnegative int64 JSON integer; consumers must preserve integer precision.
- This is observed, unverified metadata from the same `resourceRead`
  observation. It does not change ownership, readiness, rollout verdicts,
  `source`/`deployedVia`, or the source/controller/comparison omissions.
  No release, target, component, variant, or kube-context binding is inferred.
- Missing annotation omits `configHubOrigin` and adds an information-level
  `confighub-origin` omission. Malformed/duplicate JSON, missing required fields,
  unsupported values, or conflicting legacy SpaceID/UnitID/UnitSlug/RevisionNum
  labels or annotations add a warning omission instead. Text/Markdown/TUI
  also show the reason. Read failure provides only the existing live-resource
  omission; it cannot retain earlier origin evidence.
- Parsing is case-sensitive. Origin is limited to 8 KiB; nonempty identifiers
  to 256 ASCII letters/digits/dots/underscores/hyphens, starting with a letter
  or digit. Optional identifier strings may be empty. Unknown future keys are
  ignored, never echoed. There is no legacy fallback or field merging; legacy
  fields only check conflicts with fields actually supplied in origin.
- This first integration is bounded explain only, including CLI/plugin, MCP,
  and the existing TUI picker. Rich explain/trace, map inventory JSON,
  watch/bot, receipts, and connected Resource joins are not changed.

Source shape pinned to [SDK Origin at `1303148`](https://github.com/confighub/sdk/blob/1303148d2bc952d8b9a4feb4fcca4d11e6e74722/configkit/k8skit/k8skit.go#L288).
The stricter rejection rules above are Scout's evidence policy, not additional
claims about the upstream annotation schema. See the
[executable fixture](../../examples/bounded-resource-read/#observed-origin).

### Controller Revision Comparison (Unreleased v2.11)

Only an explicit `--expected-revision` / MCP `expected_revision` / TUI
expectation adds `controllerRevision` to bounded explain:

```json
{
  "controllerRevision": {
    "expectedRevision": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "reportedRevision": "main@sha1:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "revision": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
    "source": "status.lastAppliedRevision",
    "comparison": "match",
    "controllerStatus": "Ready=True",
    "reason": "Immutable identifier comparison with the selected controller report only; not workload convergence, current controller liveness or application success."
  }
}
```

- `comparison` is `match`, `mismatch` or `unknown`, not PASS/BLOCK, readiness,
  delivery completion or authority. `expectedRevision` is caller-supplied.
  `reportedRevision` preserves the report; `revision` is the parsed immutable
  identifier. Different identifier types are unknown, not comparable.
- `source` names the status field, not independently verified provenance.
  `controllerStatus` retains sync or Ready status separately. Optional
  `reportedAt` is the Application's reconciliation time. A Kustomization Ready
  transition is **not** a heartbeat and is never relabeled as one; absence of
  `reportedAt` does not imply freshness. All evidence belongs to the existing
  `resourceRead` scope, UID, resourceVersion and observation time.
- Supported: `argoproj.io/v1alpha1 Application`, single Git/OCI source, with
  Synced status, matching compared source/destination/ignore policy, no pending
  operation, no non-success operation phase, no conditions, and reconciliation
  time within 15 minutes of capture (exact boundary accepted; future rejected).
  This strict comparison policy is Scout's, not a claim of upstream requirements.
  Hydrated/multi-source/chart-version evidence is unknown; no array index is guessed.
- Supported: `kustomize.toolkit.fluxcd.io/v1 Kustomization`, named GitRepository
  or OCIRepository source, current observed generation and current-generation
  Ready=True, no suspension/reconciling/stalled state or conflicting attempted
  revision. Git artifact `<ref>@sha1:<40-hex>` compares its commit; OCI artifact
  `<ref>@sha256:<64-hex>` or bare `sha256:<64-hex>` compares its digest. An OCI
  origin Git revision is not the artifact digest and is not substituted.
- Missing UID/generation/observation time, deletion, unsupported APIs or source
  shapes, missing or malformed evidence produce unknown. Unknown adds a
  `controller-revision` omission; every requested comparison adds
  `workload-delivery-proof`. No live object set, workload generation, source
  endpoint, controller process or application-success policy is read/verified.
- Raw source URLs, values and object bodies are not emitted. Report strings
  are limited to 512 printable ASCII characters. Existing health, ownership,
  source-truth and receipt semantics remain unchanged.
- CLI/plugin ASCII/JSON/Markdown, actual MCP gateway and the existing bounded
  TUI share this model. Rich explain, watch/bot, receipts and the separately
  packaged companion panel do not expose the new expectation input yet.

Schema references: [Application types, v3.3.0](https://github.com/argoproj/argo-cd/blob/v3.3.0/pkg/apis/application/v1alpha1/types.go)
and [Kustomization status, v1.8.0](https://github.com/fluxcd/kustomize-controller/blob/v1.8.0/api/v1/kustomization_types.go).
[Fixtures and proof](../../examples/controller-revision/).

## Trace Secret Evidence Contract

When `trace` is run on a supported resource kind, the JSON output includes a `secrets` field containing secret evidence metadata. This is safe metadata only — secret data (`.data`, `.stringData`) is never read or exposed.

### Supported Resource Kinds

- Workloads: `Deployment`, `StatefulSet`, `DaemonSet`, `Pod`
- Flux sources: `GitRepository`, `HelmRepository`, `Bucket`
- Flux deployers: `Kustomization`, `HelmRelease`
- Crossplane: `ProviderConfig`

### SecretEvidenceResult Schema

```json
{
  "secrets": {
    "resource": {
      "kind": "Deployment",
      "name": "my-app",
      "namespace": "prod"
    },
    "secrets": [
      {
        "name": "db-credentials",
        "namespace": "prod",
        "refType": "envFrom.secretRef",
        "refPath": "containers[0].envFrom[0]",
        "status": "present",
        "secretType": "Opaque",
        "createdAt": "2026-03-15T10:30:00Z",
        "owner": {
          "type": "flux",
          "subType": "kustomization",
          "name": "app-secrets",
          "namespace": "flux-system"
        },
        "optional": false
      },
      {
        "name": "missing-secret",
        "namespace": "prod",
        "refType": "volume.secret",
        "status": "missing",
        "statusReason": "secret not found"
      }
    ],
    "summary": {
      "total": 2,
      "present": 1,
      "missing": 1,
      "unreadable": 0,
      "unresolved": 0
    }
  }
}
```

**Note:** In the v0.14 trace JSON schema, the `secrets.resource` field is omitted because the trace's top-level `target` field already identifies the resource. See [v0.14-json-schema.md](../archive/v0.14-json-schema.md) for the trace-specific schema.

### Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `secrets.resource` | `ResourceRef` | The resource these secrets belong to (omitted in v0.14 trace) |
| `secrets.secrets[]` | `SecretEvidence[]` | List of secret references and their evidence |
| `secrets.summary` | `SecretEvidenceSummary` | Counts by status |

### SecretEvidence Fields

| Field | Type | Presence | Description |
|-------|------|----------|-------------|
| `name` | string | Always | Secret name |
| `namespace` | string | Always | Secret namespace |
| `refType` | string | Always | How the secret is referenced (see below) |
| `refPath` | string | Optional | Specific path where reference was found |
| `status` | string | Always | Resolution status: `present`, `missing`, `unreadable`, `unresolved` |
| `statusReason` | string | Optional | Additional context for status |
| `secretType` | string | When present | Kubernetes secret type (e.g., `Opaque`, `kubernetes.io/tls`) |
| `createdAt` | timestamp | When present | Secret creation time |
| `owner` | Ownership | When present | Detected ownership of the secret |
| `optional` | boolean | Optional | Whether the reference is marked optional |

### Reference Types (`refType`)

| Value | Description |
|-------|-------------|
| `envFrom.secretRef` | secretRef in envFrom |
| `env.valueFrom.secretKeyRef` | secretKeyRef in env variables |
| `volume.secret` | Secret volume |
| `volume.projected.secret` | Projected secret volume |
| `imagePullSecrets` | Image pull secrets |
| `serviceAccount.imagePullSecrets` | ServiceAccount image pull secrets |
| `spec.secretRef` | Flux source/deployer secretRef |
| `spec.credentials.secretRef` | Crossplane ProviderConfig credential secretRef |

### Status Values

| Status | Meaning |
|--------|---------|
| `present` | Secret exists and is readable |
| `missing` | Secret does not exist (NotFound) |
| `unreadable` | Secret exists but RBAC denies read access (Forbidden) |
| `unresolved` | Reference could not be resolved |

### Safety Guarantee

Secret evidence exposes only safe metadata. The following are **never** read or exposed:
- `.data` fields
- `.stringData` fields
- Actual secret values

Source: `pkg/agent/secret_evidence.go`

## Compare Three-Way Agreement Contract

When `compare three-way --format json` is used, the JSON output includes `summary.agreement` as the compact convergence/coverage summary for the selected scope.

The report adds optional `context` (selected kubeconfig label), `omissions[]`
(`phase`, optional exact `resource`/`namespace`, normalized `reason`) and
`viewSelection` (separate ConfigHub `space` and `membership` contract). Missing
LIVE/source/controller sides, denied discovery or Pods, and unavailable bindings
remain incomplete evidence. `summary.agreement.state` becomes `partial`; an
empty resource array after denied discovery does not prove empty inventory.
`currentChange` can retain workload-only evidence alongside a Pod omission.
`summary.agreement.sources.deployer` counts actual source anchors, and `cluster`
counts successful LIVE evidence, rather than inferring either from connectivity.
The ConfigHub coverage count excludes local `--dry-from` manifests.
CLI, MCP and TUI use the same invocation collector; ASCII and Markdown retain
these facts. Legacy fixtures may omit the additive fields.

View membership accepts exact UnitID or exact SpaceID plus unit slug among
returned filter units. Cross-space slug collisions are excluded; missing
identity is surfaced as an omission. This query scope never chooses a Kubernetes
context or establishes a ConfigHub Target binding. `--dry-from` is local rendered
DRY input, distinct from `compare source-truth` and `trace --diff` semantics.
An Argo Git source anchor preserves its declared target revision; it does not
prove that revision was applied to the workload.

### AgreementSummary Schema

```json
{
  "confighubUrl": "https://confighub.com/units/sp-123/u-123",
  "confighubRevisionsUrl": "https://confighub.com/units/sp-123/u-123?tab=2",
  "summary": {
    "agreement": {
      "state": "converging",
      "summary": "2/5 resources converging",
      "reasons": [
        "2 changes in progress (controller syncing)"
      ],
      "sources": {
        "confighub": 5,
        "deployer": 5,
        "cluster": 5,
        "total": 5
      }
    }
  },
  "nextSteps": [
    {
      "actionType": "waiting",
      "reason": "Re-run the three-way comparison after controller convergence to confirm this scope has settled.",
      "nextCommand": "cub-scout compare three-way --scope namespace/prod --format json"
    }
  ]
}
```

### Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `summary.agreement.state` | string | Overall agreement state |
| `summary.agreement.summary` | string | Compact human-readable summary of the scope |
| `summary.agreement.reasons[]` | string[] | Deterministic supporting reasons |
| `summary.agreement.sources` | `SourceCoverage` | Evidence coverage counts used to derive the summary |
| `confighubUrl` | string | Exact ConfigHub unit detail URL when a representative connected unit ID is known |
| `confighubRevisionsUrl` | string | Exact ConfigHub unit revisions tab URL when a representative connected unit ID is known |
| `nextSteps[]` | `StructuredHint[]` | Deterministic read-only follow-up guidance for trust review or convergence re-checks |

### Agreement States

| Value | Meaning |
|-------|---------|
| `agreed` | All compared resources align across the available layers |
| `converging` | Changes are in progress and expected to settle |
| `diverged` | Stale or unexplained disagreement exists |
| `partial` | Evidence is incomplete for a meaningful full-agreement claim |

### SourceCoverage Fields

| Field | Type | Description |
|-------|------|-------------|
| `confighub` | int | Resources with ConfigHub-side DRY/WET evidence |
| `deployer` | int | Resources counted by the current comparison flow as deployer-side coverage |
| `cluster` | int | Resources with observed LIVE evidence |
| `total` | int | Total resources in scope |

Source: `cmd/cub-scout/three_way.go`, `cmd/cub-scout/compare_three_way.go`

## Field Mutation Attribution Contract

When `compare three-way` emits a live-resource mismatch, or `explain` successfully reads the live resource (standalone or connected), managed-field manager evidence can classify the resource or a mapped field path as controller-managed, interactive-manager-present, or unknown, co-signaled with the resource owner detected from labels and annotations. This is manager evidence, not a time-ordered mutation history or an identity for a person; see `pkg/agent/field_ownership.go`.

### compareFieldMismatch additions (compare three-way / compare three-way per-resource)

```json
{
  "mismatches": [
    {
      "field": "replicas",
      "dry": "3",
      "wet": "3",
      "live": "1",
      "cause": "manual-edit",
      "managerHint": "kubectl-edit"
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `cause` | string enum | `controller-drift`, `manual-edit`, or `unknown`. A fetched live attribution can emit `unknown` when no manager signal is classifiable; omitted when live attribution is unavailable. |
| `managerHint` | string | Representative manager string from `metadata.managedFields` for transparency. Omitted when no manager string was identified. |

When the live K8s resource has decodable `FieldsV1` data in `metadata.managedFields`, `cause` and `managerHint` can be resolved **per-field-path** (A1.5) — a mismatch gets the manager classification for its mapped path. The classifier checks which recognized manager classes claim that path; it does not order those claims by `managedFields[].time` or establish the latest writer. When `FieldsV1` is absent or the field name doesn't map to a single canonical path (e.g., `images` which spans container list items), the classifier falls back to the resource-level rollup (A1). A resource-level result must not be presented as evidence about a particular field.

The per-field-path map is also exposed under `live.attributionByPath`, keyed by canonical path strings as rendered by `sigs.k8s.io/structured-merge-diff/v4/fieldpath.Path.String` (for example `.spec.replicas` or `.spec.template.spec.containers[name="api"].image`).

### Cause values

| Value | Meaning |
|-------|---------|
| `controller-drift` | Recognized manager evidence is associated with the resource's expected GitOps/orchestration controller (per `pkg/agent/ownership.go`). This does not establish that reconciliation is happening now or that a mismatch is transient. |
| `manual-edit` | A recognized `kubectl-*` or other interactive manager is present on the resource, or on the mapped field path when path attribution is available. A controller manager may also be present. This does not establish that the interactive manager wrote last or identify a person. |
| `unknown` | The manager evidence cannot be confidently classified — for example, `managedFields` is missing/empty, only unrecognized manager strings are present, or a field cannot be mapped to a path. Emitted as `unknown` when an attribution result is available; some surfaces omit attribution when evidence could not be fetched. |

`managedFields` is field-manager ownership evidence, not a complete or
time-ordered mutation log. Manager timestamps are not used by this
classification. Even path-specific `cause` and `managerHint` do not identify a
human or prove which writer most recently changed the value. For that claim,
inspect the exact `FieldsV1` path and timestamp evidence where available; this
contract does not interpret those timestamps. If history is incomplete or
ambiguous, report the writer as unknown.

### Explain answer (explain --format json)

`explain --format json` carries a top-level `answer` block (since v2.18), the
envelope `trace` carries, answering who owns the resource and how cub-scout
knows. State words decided by the maintainer on 2026-11-19. Readiness is
`trace`'s and `gitops status`'s question, not this one.

| `state` | `reason` | When |
|---|---|---|
| `explained` | `owner-and-chain-read` | An owner marker was recognised and its delivery chain was read |
| `owner-only` | `chain-not-requested` | An owner marker was recognised; the read covered the object only (`--bounded`) |
| `owner-only` | `chain-not-observed` | An owner marker was recognised, and no complete chain was observed; the trace's error is quoted |
| `no-owner-marker` | `no-owner-marker-recognised` | The object was read and carries no marker cub-scout recognises; that does not show nothing manages it. The last field manager is quoted when known |
| `not-observable` | `object-not-read` | The object could not be read; the error is quoted, as `denied` when forbidden |

`basis[]` names the owner marker (`restsOn: "object-metadata"`, the marker
quoted) and the chain read. `next[]` is `trace` of the resource, for whether
its controllers report ready. `cost` counts the Kubernetes requests of the
explicit-context path (`--kube-context`, `coverage: "explain-session-clients"`);
the default path's reads are not metered yet and say `not-measured`. Recorded input
(`--recording`) carries no answer: it observes no cluster and has no trusted
time.

### ExplainSummary additions (explain --format json)

Explicit-context enriched Explain adds optional `kubernetesContext`, the captured
kubeconfig selection label (not a stable cluster ID). Its Kubernetes reads share
one captured endpoint/configuration binding. Static file credentials are
snapshotted; configured exec-auth retains its refresh and file-access behavior.
Offline tests exercise static bearer tokens. Denied or incomplete reads retain
structured `omissions` and explanatory `notes`; ConfigHub space/auth remains
separate. The default legacy path and offline recorded input omit this label.

```json
{
  "resource": "Deployment/api",
  "namespace": "prod",
  "owner": "ArgoCD",
  "drift": "Detected by ConfigHub",
  "health": "Unknown",
  "healthMeasurement": {
    "status": "unmeasured",
    "scope": "controller-chain",
    "reason": "No controller-chain health result was observed."
  },
  "currentChange": {
    "resource": {
      "apiVersion": "apps/v1",
      "kind": "Deployment",
      "namespace": "prod",
      "name": "api"
    },
    "progress": {
      "phase": "applied",
      "clockSource": "status.observedGeneration<metadata.generation"
    },
    "verdict": "WATCH",
    "reason": "stale_generation",
    "evidence": {
      "kstatusStatus": "InProgress",
      "generation": 2,
      "observedGeneration": 1,
      "observedAt": "2026-07-09T10:30:00Z"
    }
  },
  "mutationCause": "manual-edit",
  "mutationManager": "kubectl-edit"
}
```

| Field | Type | Description |
|-------|------|-------------|
| `owner` | string | The owner from ownership detection, the same classification and names as `map list` (`Flux`, `ArgoCD`, `Helm`, `ConfigHub`, `Native`, …). A tracer's tool replaces it only when that tracer produced a complete chain; a tracer answering "not managed by me" never sets it. `trace --format json` follows the same rule for `summary.ownerType`. |
| `health` | string | Legacy health value; preserved for compatibility. Interpret with `healthMeasurement`, since `Unknown` or `Unavailable` does not assert unhealthy state. |
| `healthMeasurement` | object | Additive evidence-coverage metadata for `health`; independent of `currentChange`. `status` is `measured` or `unmeasured`; `scope` is `controller-chain` or `object-local-readiness`; `reason` explains why a result is unmeasured. Controller-chain measurement requires the leaf to include a status or readiness signal; bounded workload measurement requires supported ready-condition/readiness fields. An observed object alone is not health evidence. Unmeasured means no supported health evidence was observed, not unhealthy. |
| `deliveryBlockedAt` | object | Optional, since v2.15. The first link above the resource that was observed not ready, such as a failing or suspended Flux Kustomization while the workload still runs its last good revision: `kind`, `name`, `namespace`, `status`, and `reason` (the link's own words; omitted when it gave none). The same fact is in `health` (`...; delivery not ready at <Kind>/<name>`) and `notes`. Absent means no such link was observed; it does not assert that delivery is healthy. |
| `currentChange` | object | Optional generation-scoped rollout progress/verdict for workload resources. Omitted for non-workloads or when live rollout evidence cannot be fetched. |
| `currentChange.progress.phase` | string enum | One of `pending`, `applied`, `rolling_out`, `stalled`, `complete`, or `unknown`. |
| `currentChange.verdict` | string enum | `PASS`, `WATCH`, `BLOCK`, or `INCONCLUSIVE`. Uses the same vocabulary as receipts. |
| `currentChange.reason` | string enum | Stable reason such as `workload_converged`, `rollout_progressing`, `stale_generation`, `progress_stalled`, `runtime_failed`, `rollout_failed`, `workload_missing`, or `evidence_missing`. |
| `currentChange.evidence` | object | Reviewable kstatus, generation, observed generation, pod reason, and observation timestamp evidence used to build the verdict. |
| `mutationCause` | string enum | Resource-level rollup using the same enum as `cause` above. It does not identify a particular field or the latest writer. The unbounded live-resource path emits `unknown` when the resource is fetched but manager evidence is missing or unrecognized; this field is omitted when attribution fetch fails. The bounded object-local path emits `unknown` when no manager evidence is classifiable. |
| `mutationManager` | string | Representative manager string across the resource's managedFields for transparency. It is not necessarily the manager for a particular field or the latest writer, and does not identify a person. |
| `mutationManagerTool` | string | Present only when `mutationManager` is a field manager that a tool with no owner marker is known to write with: `HashiCorp` (Terraform's Kubernetes provider, typed resources) or `Terraform` (its `kubernetes_manifest`). It is evidence of who wrote the fields, not an ownership claim. A field manager's name is free text any client can set. |
When `explain --field-path <canonical-path>` (or MCP `field_path`) is supplied,
JSON additionally includes only that requested path:

```json
{
  "fieldAttribution": {
    "path": ".spec.template.spec.containers[name=\"checkout\"].image",
    "cause": "manual-edit",
    "managers": ["kubectl-set"]
  }
}
```

`fieldAttribution.path` echoes the exact canonical path; `cause` uses the
manager-evidence enum above; `managers` is the sorted set of observed manager
names claiming that path. If the path is absent, its FieldsV1 evidence is
malformed/missing, or only unrecognized managers claim it, `cause` is
`unknown` and `reason` explains the unresolved or incomplete evidence. This
result never falls back to the resource-level rollup. Wildcard selectors are
rejected; a path resolves only if it exactly matches a decoded FieldsV1 key.
It does not establish write order or identify a person. When a requested
resource read fails, `fieldAttribution` remains present with `unknown`, the
requested path, and an availability reason. The object is omitted only when no
field path was requested.

### Explicit scan context and coverage additions

Live `scan --kube-context <name> --json` and `--normalized-json` include the optional
`kubernetesContext` selection label. It is not a stable cluster ID. Omitting the
selector preserves the legacy output shape. The normalized schema retains
`scan.normalized.v1` with additive optional `kubernetesContext` and `warnings`
fields; `warnings[]` preserves Kyverno errors and state-scan coverage warnings
alongside findings, instead of treating failed reads as zero known issues.

### Scan answer (scan --json and --normalized-json)

A live cluster `scan --json` or `scan --normalized-json` carries a top-level
`answer` block (since v2.18), the envelope `trace` carries, answering what the
scanners flag in the scope. The scan's own fields beside it are unchanged.
State words decided by the maintainer on 2026-11-19; they mirror doctor's.
Precedence runs from the first row down.

| `state` | `reason` | When |
|---|---|---|
| `not-observable` | `scanners-not-read` | Nothing is flagged, and no scanner returned a result: Kyverno's errored or is absent, and no other scanner ran |
| `findings` | `findings-found` | One or more critical or warning findings |
| `incomplete` | `coverage-incomplete` | Nothing flagged, but a scanner failed or read part of its scope, so that nothing is flagged is not established |
| `no-findings` | `nothing-found` | Nothing flagged, with full coverage. Not a health claim: `unknowns` says it covers the scanners that ran |

Findings from Kyverno's PolicyReports rest on `controller-report`; every other
track (state, timing bombs, dangling, lifecycle hazards) is cub-scout's own
check and rests on `cub-scout-comparison`. Informational findings are counted
in `basis` and flag nothing. Each entry in `warnings` is an entry in
`unknowns`, quoted, and `denied` when forbidden. Finding text is never in the
summary. `next[]` is `explain` of the first critical finding's resource, else
the first warning's. `cost` counts the scan's in-process Kubernetes requests
(`coverage: "scan-session-clients"`); an external scanner binary the provider
runs is not counted. `scan --file` and recorded input carry no answer.

### Doctor answer (doctor --format json)

`doctor --format json` carries a top-level `answer` block (since v2.18), the
envelope `trace` carries, answering whether anything is wrong in the scope.
State words decided by the maintainer on 2026-11-19. Precedence runs from the
first row down.

| `state` | `reason` | When |
|---|---|---|
| `not-observable` | `inventory-not-read` | No resource could be inventoried, and the inventory read failed |
| `issues-flagged` | `issues-found` | One or more of: a critical or warning risk-scan finding; a resource reporting `Failed`; a blocked current rollout; with `--with-confighub`, a recorded live status blocking delivery or application health, or a not-ready event consumer |
| `incomplete` | `coverage-incomplete` | Nothing flagged, but a read failed, so that nothing is wrong is not established |
| `nothing-flagged` | `nothing-found` | Nothing flagged, with full coverage. Not a health claim: `unknowns` says it covers what doctor checks |

Informational scan findings are counted in `basis` and flag nothing. Each
failed read in `warnings` is an entry in `unknowns`, with its message quoted,
and `denied` when forbidden. `next[]` is `explain` of the top issue's resource.
`cost` counts doctor's own in-process Kubernetes requests (`coverage:
"doctor-session-clients"`), including `--before-attach` and the cluster reads of
`--with-confighub`; subprocesses and ConfigHub reads are not counted. It is
`not-measured` for recorded input.

### DoctorSummary context and coverage additions

Live `doctor --format json` results may include `kubernetesContext`, the label of
the captured kubeconfig selection. It is not a stable cluster ID or an authenticated
ConfigHub Target binding. The legacy `cluster` field retains its existing meaning.

`warnings[]` contains strings describing incomplete inventory, scanner or rollout
coverage. The array is omitted when empty. Preserve warnings when consuming counts:
zero observed resources or findings is not proof of an empty or healthy cluster
when those reads were denied or unreachable. Known resources and findings remain
available alongside warnings. Human output displays the same partial coverage.
Offline fixture results do not acquire a context label from the ambient kubeconfig.

### DoctorSummary rollout additions (doctor --format json)

When live workload rollout evidence is available, `doctor --format json`
includes a `rollouts` object. The field is omitted when no workload rollout
evidence could be collected.

```json
{
  "rollouts": {
    "total": 4,
    "pass": 2,
    "watch": 1,
    "block": 1,
    "inconclusive": 0,
    "currentChanges": [
      {
        "resource": {
          "apiVersion": "apps/v1",
          "kind": "Deployment",
          "namespace": "prod",
          "name": "api"
        },
        "progress": {"phase": "stalled"},
        "verdict": "BLOCK",
        "reason": "runtime_failed",
        "evidence": {
          "podReasons": [
            {"pod": "api-abc", "reason": "CrashLoopBackOff"}
          ]
        }
      }
    ]
  }
}
```

`currentChanges[]` contains non-`PASS` rollout decisions, sorted by severity
(`BLOCK`, then `INCONCLUSIVE`, then `WATCH`) and bounded by `doctor --top`.

### DoctorSummary attach additions (doctor --before-attach --format json)

With `--before-attach`, `doctor --format json` adds `attach`
([#888](https://github.com/confighub/cub-scout/issues/888)). It is
cluster-wide whatever `--namespace` says.

| Field | Meaning |
|-------|---------|
| `attach.basis` | What the rules rest on |
| `attach.controllers[]` | One entry each for `argo`, `flux` and `sveltos` |
| `.controller` | The `--controller` value it describes |
| `.installed` | `present`, `absent` or `unknown`, from `.installedEvidence` (a Deployment) |
| `.credentials` | `present`, `absent` or `unknown`, for `.credentialsSecret`, read by metadata only |
| `.attachWould` | `refuse`, `use-existing`, `install` or `unknown` (see [commands](commands.md#before-cub-cluster-attach)) |
| `.why` | One sentence naming the object it rests on |
| `.basis` | `recorded` (seen in the attach lane) or `cub-source` (read, not run) |
| `.earlierObjects[]` | `kind`, `namespace`, `name`, `source`: objects of the kinds an attachment applies, already here. The registry is not confirmed as ConfigHub's |
| `.notes[]` | `text` and `basis` (`recorded`, `cub-source`, or `read` for a note about cub-scout's own read): argocd-cm, unread lists, objects without credentials |
| `attach.credentialsFor` | Controllers whose earlier-attachment credentials Secret is present; empty when none. Not proof the attachment is in use: a Secret can outlive it |
| `attach.argobot` | `namespace` and `secret` (`argobot/argobot-secrets`): `present`, `absent` or `unknown` |
| `attach.deployers.counts` | Applications, ApplicationSets, Kustomizations, HelmReleases and ClusterProfiles here; a kind whose list failed is in `unread`, and one not served at the version read in `notServed`; neither is counted as zero |
| `attach.unknowns` | What the cluster alone cannot tell |

### DoctorSummary delivery additions (doctor --with-confighub --format json)

When bounded ConfigHub delivery evidence is requested, `doctor --format json`
includes two additive fields:

- `delivery`: a compact scope-level rollup intended for quick triage.
- `deliveryEvidence`: the raw bounded evidence envelope described in
  [GitOps Delivery Evidence Contract](#gitops-delivery-evidence-contract).

```json
{
  "delivery": {
    "scope": {
      "namespace": "prod",
      "space": "prod",
      "since": "24h",
      "staleAfter": "15m0s",
      "maxItems": 10
    },
    "liveStatus": {
      "total": 2,
      "delivery": {
        "pass": 1,
        "watch": 1,
        "block": 0,
        "inconclusive": 0
      },
      "applicationHealth": {
        "pass": 1,
        "watch": 0,
        "block": 1,
        "inconclusive": 0
      },
      "fresh": 2,
      "stale": 0,
      "unknownFreshness": 0
    },
    "eventConsumers": {
      "total": 1,
      "ready": 0,
      "notReady": 1
    },
    "recentReleases": 139,
    "recentUnitEvents": 0,
    "omissions": [
      {
        "layer": "confighub.releases",
        "reason": "trimmed 139 release rows to maxItems=10"
      }
    ]
  },
  "deliveryEvidence": {
    "observedAt": "2026-09-10T12:00:00Z",
    "scope": {"space": "prod", "since": "24h"},
    "configHub": {
      "liveStatuses": [],
      "releases": []
    }
  }
}
```

`delivery` and `deliveryEvidence` appear only with `--with-confighub`.
Concrete failed/stale delivery feedback and unhealthy observed event consumers
may be promoted into `topIssues` using the same severity ordering as other
doctor issues. Missing connection, missing writeback, RBAC/list failures, and
incomplete ConfigHub evidence remain structured omissions.
`delivery.recentReleases` counts the rows in the time window, not the rows kept
after trimming to `maxItems`. `delivery.recentUnitEvents` is always `0`:
ConfigHub no longer records unit events, and the field stays because the
contract never removes one.

### Three-way resource rollout additions (compare three-way --format json)

Each `resources[]` entry may include `currentChange` for workload resources
when live rollout evidence is available:

```json
{
  "resources": [
    {
      "result": {"resource": "Deployment/api", "namespace": "prod"},
      "severity": "warning",
      "pattern": "rollout-pending",
      "currentChange": {
        "progress": {"phase": "rolling_out"},
        "verdict": "WATCH",
        "reason": "rollout_progressing",
        "evidence": {
          "kstatusStatus": "InProgress",
          "generation": 2,
          "observedGeneration": 2
        }
      }
    }
  ]
}
```

`currentChange` is omitted for non-workload resources and when rollout
evidence cannot be read. It does not change conformance exit-code semantics;
`compare three-way --fail-on` remains based on resource severity.

### Verified manager strings

The classifier matches against a verified enumeration of upstream field-manager strings — sources documented in `pkg/agent/manager_strings.go`. Strings not in the enumeration fall through to `unknown` rather than being guessed. Recognized sources include Argo CD, Flux (kustomize / helm / source controllers), Helm direct, Crossplane (composite / composed / claim / MRD / reference resolver), kro (applyset / applyset-parent / labeller), Sveltos (`application/apply-patch`), Modelplane via Crossplane composition managers, and `kubectl-*` interactive paths.

### Git source anchor (A2)

When `compare three-way` runs against a resource managed by Argo CD or Flux (including ConfigHub-delivered-via-GitOps), the resource-level git source anchor is collected via the existing tracers (`pkg/agent/argo_trace.go`, `pkg/agent/flux_trace.go`) and surfaced on both the live side and each field mismatch.

```json
{
  "live": {
    "gitSource": {
      "repoUrl": "https://github.com/org/platform-config",
      "revision": "abc123def456",
      "path": "apps/prod/payments"
    }
  },
  "mismatches": [
    {
      "field": "replicas",
      "dry": "3",
      "wet": "3",
      "live": "1",
      "cause": "manual-edit",
      "managerHint": "kubectl-edit",
      "gitSource": {
        "repoUrl": "https://github.com/org/platform-config",
        "revision": "abc123def456",
        "path": "apps/prod/payments"
      }
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `gitSource.repoUrl` | string | Source repository URL (`spec.url` for Flux GitRepository / `spec.source.repoURL` for Argo Application). |
| `gitSource.revision` | string | Observed commit SHA, tag, or OCI digest. |
| `gitSource.path` | string | Subdirectory within the repo (`spec.path` for Flux Kustomization / `spec.source.path` for Argo). |
| `gitSource.line` | int | Reserved for stage B (rendering-aware back-resolution); always `0` at A2. |

At A2 the anchor is resource-level — every field mismatch carries the same anchor. Stage B refines to per-field anchors with file path + line resolution when `--source-path <local-checkout>` is passed: cub-scout walks YAML manifests under `<local-checkout>/<gitSource.path>`, finds the document matching the resource's kind/name/namespace, and records the line where the field's canonical path (e.g., `.spec.replicas`) is set.

```json
"gitSource": {
  "repoUrl": "https://github.com/org/platform-config",
  "revision": "abc123def456",
  "path": "apps/prod/payments",
  "file": "deployment.yaml",
  "line": 9
}
```

Stage B handles **raw YAML** manifests only — Helm/Kustomize template back-resolution requires rendering-aware mapping that is out of scope. For Helm/Kustomize sources, `file` and `line` remain empty while the resource-level anchor (`repoUrl`, `revision`, `path`) is still populated.

Best-effort: omitted when no GitOps owner is detected, when the tracer CLI is unavailable, when no `--source-path` is provided, or when the chain root carries no useful data.

Source: `pkg/agent/manager_strings.go`, `pkg/agent/field_ownership.go`, `pkg/agent/git_source_anchor.go`

### Incoming bindings (C1)

When `compare three-way` (or `compare` per-resource) runs in connected mode against a resource whose live unit slug is known, cub-scout queries `cub link list` for incoming Links (where `FromUnitID = <this-unit-id>`) and surfaces them under `incomingBindings`. Each entry describes one ConfigHub Link influencing this unit's config data — the variant-management directed graph as read-only evidence.

```json
{
  "incomingBindings": [
    {
      "linkId": "01HFK...A1",
      "slug": "image-from-app",
      "displayName": "Image From App",
      "updateType": "NeedsProvides",
      "toUnitId": "01HFK...XY",
      "toSpaceId": "01HFK...SP",
      "autoUpdate": true,
      "whereResource": "kind=Deployment",
      "bindingsCount": 3
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `linkId` | string | Unique identifier for the Link entity. |
| `slug` | string | URL-safe identifier (useful for `cub link get <slug>` follow-up). |
| `displayName` | string | Human-friendly name when set. |
| `updateType` | string | Operation kind: `NeedsProvides`, `UpgradeUnits`, `MergeUnits`, `Insert`, `Upsert` (and future `Transform`). |
| `toUnitId` | string | Upstream (producer) unit ID. |
| `toSpaceId` | string | Upstream unit's space ID. |
| `autoUpdate` | bool | True when the link auto-propagates upstream changes downstream. |
| `whereResource` | string | Filter selecting which upstream resources are eligible for propagation. |
| `bindingsCount` | int | Number of explicit binding expressions on the link. The per-field expansion of `Bindings` is C2. |

Best-effort: omitted when no live unit is known, when `cub link list` fails, or when the result is empty.

### Field-level binding source (C2)

When an incoming binding's `downstreamPath` matches a `compareFieldMismatch`'s canonical path, the mismatch is annotated with a `bindingSource` pointing at the specific Link + binding that supplies the value. This answers the variant-management punch-line question: "this field's value came from upstream unit X at path Y via link Z."

```json
{
  "mismatches": [
    {
      "field": "replicas",
      "dry": "3",
      "wet": "3",
      "live": "1",
      "cause": "manual-edit",
      "managerHint": "kubectl-edit",
      "bindingSource": {
        "linkId": "01HFK...A1",
        "linkSlug": "replicas-from-scale",
        "upstreamUnitId": "01HFK...XY",
        "upstreamPath": ".spec.scale.value",
        "transformExpr": "to_int"
      }
    }
  ],
  "incomingBindings": [
    {
      "linkId": "01HFK...A1",
      "slug": "replicas-from-scale",
      "updateType": "NeedsProvides",
      "toUnitId": "01HFK...XY",
      "bindingsCount": 1,
      "bindings": [
        {"downstreamPath": ".spec.replicas", "upstreamPath": ".spec.scale.value", "transformExpr": "to_int"}
      ]
    }
  ]
}
```

| Field | Type | Description |
|-------|------|-------------|
| `bindingSource.linkId` | string | Link entity ID. |
| `bindingSource.linkSlug` | string | Link slug (useful for `cub link get`). |
| `bindingSource.upstreamUnitId` | string | Producer unit ID supplying the value. |
| `bindingSource.upstreamPath` | string | Canonical path within the upstream unit. |
| `bindingSource.transformExpr` | string | Optional transform expression (Go template, CEL, etc.). |

In ASCII output, the binding source renders as an indented annotation under the field's diff line:

```
Diff Highlights
  - replicas: DRY=3 | WET=3 | LIVE=1
      <- bound from unit:01HFK...XY path:.spec.scale.value via link:replicas-from-scale
```

Best-effort: omitted when the field name has no canonical-path mapping (e.g., `images` which spans containers) or when no incoming binding's `downstreamPath` matches.

`incomingBindings[].bindings` carries the same per-field expansion at the resource level — `BindingsCount` (C1) remains the raw count even when expansion produces an empty list (unrecognized binding JSON shape).

Source: `cmd/cub-scout/compare_bindings.go`

## GitOps Status Answer

`gitops status --format json` carries a top-level `answer` block (since v2.18),
the envelope `trace` carries: `state`, `reason`, `summary`, `observedAt`,
`cluster`, `basis[]`, `unknowns[]`, `next[]` and `cost`
([the proposal](../proposals/answer-envelope.md); state words decided by the
maintainer on 2026-11-19). It is drawn from the summary beside it and adds no
observation. The fields beside it are unchanged.

| `state` | `reason` | When |
|---|---|---|
| `failing` | `deployer-reports-failure` | A deployer's controller reports it not ready, and not in progress |
| `failing` | `source-reports-failure` | No deployer fails, and a source's controller reports it not ready |
| `converging` | `deployers-reconciling` | None fails, and one or more is in progress by its controller's word: a Flux Ready reason of `Progressing` or `DependencyNotReady`, or an Argo CD health of `Progressing` |
| `not-observable` | `deployers-not-read` | None fails or converges, and a deployer or source was found but its object could not be read. Its readiness is unknown, never counted ready |
| `not-observable` | `controllers-not-readable` | No deployer was found, and a controller family's kinds could not be listed, so whether there are any is unknown |
| `no-deployers` | `no-deployers-found` | No deployer was found, and every controller family was readable |
| `settled` | `deployers-report-ready` | Every deployer read reports ready. Suspended deployers are named in `basis` and do not decide the state |

`basis[]` lists the deployers and sources that decide the state, each
`restsOn: "controller-report"`, with the controller's reason and message
quoted. Up to ten are listed, and the rest are counted; ready deployers are
counted in one claim. `unknowns[]` names deployers and sources that were not
read, and controller families that could not be listed (`denied` when the list
was forbidden). It always says that the workloads the deployers deliver were
not compared. `next[]` is `explain` of the first failing deployer. `cost`
counts the command's own Kubernetes requests (`coverage:
"gitops-status-session-clients"`). It is `not-measured` for recorded input.

The block is bounded: about 1 KB for a few deployers, under 4 KB for 200.

Passing `--view summary` with `--format json` (or `view: "summary"` on MCP
`gitops_status`) preserves the `answer` block, `backend`, `transport`,
`healthyCount`, `failedCount`, and `controllerCoverage[]` while omitting
`deployers[]`, `sources[]`, `sveltosControllerReports`, and `deliveryEvidence`.

### Landed Answer (since v3.0)

`cub scout landed <kind/name> -n <ns> --revision <sha>|--digest <sha256:...>|--unit-revision <rev> --format json`
(and the standalone MCP tool `landed`) carries a top-level `answer` block beside
its structured landing evidence (`target`, `owner`, `anchor`, `brokenLink`,
`convergence`, `wait`).

| `state` | `reason` | When |
|---|---|---|
| `landed` | `revision-and-workload-converged` | Every link in the delivery chain is ready and carries the exact expected Git SHA or unit revision, and the workload is ready |
| `landed` | `digest-and-workload-converged` | Every link in the delivery chain is ready and carries the exact expected OCI digest, and the workload is ready |
| `converging` | `source-fetching` | Source object is still fetching or progressing |
| `converging` | `controller-reconciling` | Deployer controller is actively reconciling |
| `converging` | `controller-on-prior-revision` | Source holds the new revision while deployer is still on a prior revision |
| `converging` | `workload-rolling-out` | Deployer applied the expected anchor, and the workload rollout is still in progress |
| `not-landed` | `source-error` | Source object reports a failure (`brokenLink.stage: "source"`) |
| `not-landed` | `controller-reconcile-failed` | Deployer reports a reconcile failure (`brokenLink.stage: "deployer"`) |
| `not-landed` | `controller-settled-other-revision` | Settled deployer reports a different revision or digest than requested |
| `not-landed` | `workload-failed` | Workload is unhealthy / failed, or `--verify-pod-images` observed running Pod images disagreeing with the expected image/digest (`brokenLink.stage: "workload"`) |
| `not-observable` | `no-anchor-supplied` | Neither `--revision`, `--digest`, nor `--unit-revision` was supplied |
| `not-observable` | `target-not-found` | Target workload was not found in the namespace |
| `not-observable` | `no-owner-marker-recognised` | Target carries no recognized GitOps owner marker |
| `not-observable` | `unsupported-controller` | Controller does not write a verifiable Git/OCI/generation anchor (e.g. Sveltos) or reported no verifiable revision/`observedGeneration` |
| `not-observable` | `read-denied` | Kubernetes RBAC denied reading the target or its delivery chain |
| `not-observable` | `cluster-unreachable` | Cluster could not be reached |

Bounded read-only wait (`--wait`, default `0s`, CLI max `5m`, MCP max `60s`, poll
interval `5s`, min `2s`) re-reads until the state leaves `converging` or the
deadline expires, and records `wait.requestedSeconds`, `wait.elapsedMillis`,
`wait.polls`, and `wait.settled`. Optional independent Pod image witness
(`--verify-pod-images`) inspects running Pods matching the workload's selector
(`core/v1` `pods`) and compares `status.containerStatuses[].imageID` and
`image` with an expected image. The expected image is `--image <ref-or-digest>`
when given, otherwise the `--digest` anchor value, otherwise (for `--revision`
and `--unit-revision`) the workload's own `spec.template` container images.
An expected digest (`<image@sha256:…>` or bare `sha256:…`) must match the
digest a running container reports in `imageID` or `image` (for
`<image@sha256:…>`, the repository too); an expected tag is matched by name, so
Pods running different digests behind the same tag pass. Only an expected
digest gives digest-level proof; a tag in `--image` or in the workload template
does not. With `--image` or a `--digest` anchor, a Pod passes when one of its
containers matches; the template comparison checks every template container by
name. A mismatch returns `not-landed` / `workload-failed`
(`brokenLink.stage: "workload"`) even when the controller reports Ready, and
Pod list RBAC denial returns `not-observable` / `read-denied`. Supported
workload kinds include `Deployment`, `StatefulSet`, `DaemonSet`, `Job`,
`CronJob`, and Argo `Rollout`
(`argoproj.io/v1alpha1`, where `Paused`, `Progressing`, or generation lag
returns `converging` / `workload-rolling-out`, and `Degraded` returns
`not-landed` / `workload-failed`). The `answer` block is bounded under 700 bytes in CI.

## GitOps Controller Coverage Contract

`gitops status --format json` includes additive `controllerCoverage[]` records
when the command builds status from a Kubernetes client. This tells callers what
cub-scout actually inspected, what it observed, and which reads were omitted
instead of silently claiming absence.

### Schema Sketch

```json
{
  "controllerCoverage": [
    {
      "family": "Flux",
      "status": "found",
      "resourceKinds": ["HelmRelease", "Kustomization"],
      "foundKinds": ["Kustomization"],
      "found": 1
    },
    {
      "family": "Modelplane",
      "status": "unreadable",
      "resourceKinds": ["ModelDeployment"],
      "found": 0,
      "omissions": [
        {
          "resource": "modeldeployments.modelplane.ai/v1alpha1",
          "reason": "forbidden",
          "message": "modeldeployments.modelplane.ai is forbidden"
        }
      ]
    }
  ]
}
```

The summary also includes optional `context`, the kubeconfig context label
captured for its Kubernetes reads. This label is not a stable cluster ID. An
explicit `--kube-context` applies to backend detection, controller coverage,
runtime reads, and Kubernetes-backed delivery evidence as one captured
observation; missing or empty names fail before reads. ConfigHub service/auth
selection is separate.

### Field Rules

| Field | Rule |
|---|---|
| `family` | Stable controller-family label. Current values include `Flux`, `ArgoCD`, `ConfigHub`, `Sveltos`, and `Modelplane`. |
| `status` | One of `found`, `not_found`, `partial`, or `unreadable`. |
| `resourceKinds[]` | Kinds cub-scout knows to check for that family in this release. |
| `foundKinds[]` | Kinds observed at least once. Empty does not mean unsupported; use `resourceKinds[]` for support scope. |
| `found` | Count of observed controller-family objects across checked kinds. |
| `omissions[]` | Safe omission details for list calls that could not be completed. Missing CRDs are treated as `not_found`, not omissions. |
| `omissions[].resource` | API resource identifier in `<resource>.<group>/<version>` form when a group exists. |
| `omissions[].reason` | One of `forbidden`, `unauthorized`, `timeout`, or `list_failed`. |
| `omissions[].message` | Raw Kubernetes/client error message when available; callers should not parse it for decisions. |

An Argo `Application` deployer may also include `runtimeOmission` when the
separate destination-Pod read is unavailable or its namespace metadata is
missing. It reports only the resource (`pods`) and a bounded reason such as
`forbidden` or `destination_namespace_missing`; it does not overwrite
controller-reported `ready`, `healthStatus`, or `stage`. Missing/denied runtime
reads are not evidence of zero Pods, and no arbitrary API error payload is
included.

## Delivery Settings Contract

`gitops settings --format json` (preview since v2.13.3) reports the
delivery settings declared in the `spec` of each Argo CD Application and Flux
Kustomization and HelmRelease. Field names are camelCase. The shape may still
change while the command is a preview.

### Schema Sketch

```json
{
  "context": "prod-east",
  "complete": true,
  "counts": [{"controller": "ArgoCD", "kind": "Application", "status": "read", "read": 4, "shown": 4}],
  "deployers": [
    {
      "controller": "ArgoCD",
      "kind": "Application",
      "namespace": "argocd",
      "name": "fx-rates",
      "groupKind": "project",
      "group": "payments",
      "url": "https://argocd.example.test/applications/argocd/fx-rates",
      "settings": [
        {"name": "auto-sync", "category": "policy", "value": "on", "effective": "on", "path": "spec.syncPolicy.automated"},
        {"name": "self-heal", "category": "policy", "value": "unset", "default": "off", "effective": "off", "path": "spec.syncPolicy.automated.selfHeal"},
        {"name": "Validate", "category": "option", "value": "false", "effective": "false", "path": "spec.syncPolicy.syncOptions"},
        {"name": "ignoreDifferences", "category": "option", "value": "set", "effective": "set", "path": "spec.ignoreDifferences", "detail": "1 rule, comparison only"}
      ],
      "ignoreRules": [{"kind": "Deployment", "jsonPointers": ["/spec/replicas"]}]
    }
  ],
  "groups": [
    {
      "controller": "ArgoCD", "kind": "Application", "groupKind": "project", "group": "payments", "deployers": 2,
      "settings": [
        {"name": "self-heal", "category": "policy", "values": [
          {"value": "on", "count": 1, "deployers": [{"namespace": "argocd", "name": "ledger-api"}]},
          {"value": "off", "count": 1, "unset": 1, "deployers": [{"namespace": "argocd", "name": "fx-rates", "unset": true}]}
        ]}
      ]
    }
  ],
  "settings": [...],
  "reads": [
    {"controller": "ArgoCD", "kind": "Application", "resource": "applications.argoproj.io/v1alpha1", "status": "read", "count": 4},
    {"controller": "Flux", "kind": "HelmRelease", "resource": "helmreleases.helm.toolkit.fluxcd.io/v2", "status": "not_read", "count": 0, "reason": "forbidden", "message": "..."}
  ],
  "linkSources": [
    {"namespace": "argocd", "status": "found", "url": "https://argocd.example.test"},
    {"namespace": "team-b", "status": "not_found"}
  ]
}
```

### Field Rules

| Field | Rule |
|---|---|
| `complete` | `false` when any `reads[]` entry is `not_read`. Deployers of that kind are then missing from every list and are not known to be absent. |
| `counts[]` | Per kind: `status` as in `reads[]`; `read` objects returned by the list, `shown` left after `--project` and `--setting`. `read` and `shown` are counts only when `status` is `read`; for a kind that was not read they are 0 and mean nothing. |
| `deployers[]` | One entry per object, after filters. Always present; `[]` when none. |
| `deployers[].groupKind` / `group` | `project` and `spec.project` for an Application; `namespace` and the object's namespace for a Flux object. An undeclared project is `""`. |
| `deployers[].generatedBy` | `ApplicationSet/<name>` when the Application has that owner reference. |
| `deployers[].url` | Present only when `argocd-cm` in the Application's namespace declares an http(s) `url`. Never constructed otherwise. |
| `settings[].category` | `policy`: a fixed set per kind, always present. `option`: present only when declared, named as the controller names it. |
| `settings[].value` | The declared value; `unset` when the field is absent or not of the expected type; `n/a` when another setting makes it moot. Policy booleans are `on`/`off`; options keep their declared text. A sync option with no `=` has value `""`. |
| `settings[].default` | The controller's documented default. Present only when `value` is `unset` and a default is documented. |
| `settings[].effective` | `value` when declared, otherwise `default`. Absent for `n/a` and for an unset field with no documented default. |
| `settings[].path` | The spec path the value was read from. |
| `ignoreRules[]` | `spec.ignoreDifferences` or `spec.driftDetection.ignore`, verbatim. |
| `groups[]` | Deployers of one kind in one project or namespace, inverted: per setting, per value, which deployers. Grouped on `effective`, falling back to `value`. `unset` counts the members that do not declare the setting. Present whatever `--group-by` rendered. |
| `settings[]` (top level) | The same inversion with one group per kind and `groupKind: "all"`. |
| `reads[].status` | `read`; `not_installed` (the API server does not serve the kind in any known version); `not_read` (the list failed). |
| `reads[].reason` | For `not_read`: `forbidden`, `unauthorized`, `timeout` or `list_failed`. `message` is the client error text; do not parse it. |
| `reads[].resource` | The version that was read. An older served version (HelmRelease `v2beta2`, `v2beta1`; Kustomization `v1beta2`, `v1beta1`) is read when the preferred one is not installed. |
| `linkSources[]` | One per namespace holding an Application: `found`, `url_unset`, `invalid`, `not_found`, or `not_read` with a `reason`. |
| `notes[]` | Human-readable statements about what a filter left out. |

Settings are declared configuration. Nothing in this contract says a controller
acted on a setting, and nothing in it is a verdict.

### Answer (since v2.18)

Live `gitops settings --format json` carries a top-level `answer` block, the
envelope `trace` carries, in every view including `summary`. Text and Markdown
output carry none. State words decided by the maintainer on 2026-11-19.
Precedence runs from the first row down.

| `state` | `reason` | When |
|---|---|---|
| `not-observable` | `kinds-not-read` | No deployer is shown, and a kind's list failed, so whether there are any is unknown |
| `no-deployers` | `no-deployers-match-filters` | No deployer matches `--project` or `--setting`, and every kind was read or is not installed |
| `no-deployers` | `no-deployers-found` | No deployer was found, and every kind was read or is not installed |
| `partial` | `kinds-not-read` | Deployers are shown, and a kind's list failed, so some may be missing |
| `listed` | `settings-read` | Deployers are shown, and every kind was read or is not installed |

`basis[]` counts the objects read per kind, and names kinds the API server does
not serve, each `restsOn: "object-metadata"`: a setting is what the object's
spec declares. `unknowns[]` names each kind that was not read, its message
quoted, `denied` when forbidden or unauthorized. When deployers are shown it
always says that whether each controller acted on its settings was not
compared, and `next[]` is `gitops status`. `cost` counts the settings read's
own Kubernetes requests (`coverage: "gitops-settings-session-clients"`).

### Views (since v2.13.4)

`--view groups`, `settings` or `deployers` writes the same document with only
that one of the three views, plus `"view": "<name>"`. `context`, `namespace`,
`filters`, `complete`, `counts`, `reads`, `linkSources` and `notes` are kept in
every view. The MCP `gitops_settings` tool returns `--view summary` unless asked
for another.

`--view summary` replaces all three with `summary[]`, written without
indentation:

```json
{"view":"summary","complete":true,"counts":[],"reads":[],"summary":[
  {"controller":"ArgoCD","kind":"Application","groupKind":"project","group":"payments","deployers":2,
   "policies":{"auto-sync":{"on":["argocd/fx-rates","argocd/ledger-api"]},
               "self-heal":{"on":["argocd/ledger-api"],"off":["argocd/fx-rates"]}},
   "options":{"Validate":{"false":["argocd/fx-rates"]},
              "ignoreDifferences":{"set":["argocd/fx-rates"]}},
   "unset":{"self-heal":["argocd/fx-rates"]},
   "optionDetails":{"ignoreDifferences":{"argocd/fx-rates":"1 rule, comparison only"}}}]}
```

| Field | Rule |
|---|---|
| `summary[].policies`, `summary[].options` | Setting name, then value, then the deployers that have it as `namespace/name`. Values are grouped as in `groups[]`: on `effective`, falling back to `value`, so a deployer that leaves a policy unset appears under the controller default. The two are separate maps because a sync option can be spelled like a policy. |
| `summary[].unset` | Per policy, the deployers that do not declare it and are counted under a default in `policies`. A deployer listed here did not write the value it appears under. |
| `summary[].policyDetails`, `summary[].optionDetails` | Per setting and deployer, what the value alone does not say, such as the number of ignore rules. The `n/a` reason is not repeated. |

The summary carries no links, spec paths or ignore rules; those are in the
`deployers` view. It is the `groups` view with each deployer written once per
setting, and a test holds the two to the same content.

## Delivery Tree Contract

`gitops tree --format json` (a preview since v2.14.0) reports what is under each GitOps
deployer, to any depth. Field names are camelCase. The shape may still change.

```json
{
  "context": "kind-gitops-cluster",
  "root": "Application/delivery-tree",
  "complete": true,
  "evidence": "Each deployer's resources are what it reports about itself. They are not checked against the cluster.",
  "summary": {"roots": 1, "deployers": 8, "resources": 8, "maxDepth": 2, "notFound": 1, "notRead": 0,
              "notReconciled": 1, "noneReported": 2, "notSupported": 0, "malformed": 0, "shared": 0, "cycles": 0, "depthLimited": 0},
  "roots": [
    {
      "controller": "ArgoCD", "kind": "Application", "namespace": "argocd", "name": "delivery-tree",
      "object": "found",
      "policies": [{"name": "auto-sync", "value": "on"}, {"name": "self-heal", "value": "on"}, {"name": "prune", "value": "on"}],
      "options": ["CreateNamespace=true", "ignoreDifferences"],
      "state": {"reconciled": true, "sync": "Synced", "health": "Healthy", "revision": "b7bda177..."},
      "children": {
        "status": "reported",
        "deployers": [
          {
            "controller": "ArgoCD", "kind": "Application", "namespace": "argocd", "name": "delivery-tree-team-b",
            "object": "found",
            "reportedByParent": {"group": "argoproj.io", "version": "v1alpha1", "kind": "Application", "namespace": "argocd",
                                 "name": "delivery-tree-team-b", "sync": "Synced",
                                 "ignoredByParent": [{"group": "argoproj.io", "jsonPointers": ["/spec/syncPolicy"], "kind": "Application"}]},
            "state": {"reconciled": true, "sync": "OutOfSync", "health": "Missing"},
            "children": {"status": "reported", "deployers": [
              {"controller": "ArgoCD", "kind": "Application", "namespace": "argocd", "name": "delivery-tree-api",
               "object": "not_found",
               "reportedByParent": {"group": "argoproj.io", "version": "v1alpha1", "kind": "Application", "namespace": "argocd",
                                    "name": "delivery-tree-api", "sync": "OutOfSync"},
               "children": {"status": "no_object"}}
            ]}
          }
        ],
        "resources": [
          {"version": "v1", "kind": "ConfigMap", "namespace": "delivery-tree-platform", "name": "platform-settings", "sync": "Synced"}
        ]
      }
    }
  ],
  "reads": [{"controller": "ArgoCD", "kind": "Application", "resource": "applications.argoproj.io/v1alpha1", "status": "read", "count": 8}]
}
```

| Field | Meaning |
|---|---|
| `complete` | `false` when a kind could not be listed or a child deployer could not be read. The tree is then missing something it cannot name |
| `evidence` | Always present. A resource in the tree is one the deployer reports, not one that was found |
| `summary` | Counts of the whole tree, before any filter. A deployer two parents report is counted where it appears; what is under it is walked and counted once. `malformed` counts reported entries that could not be read as entries |
| `notes[]` | Sentences a reader must not miss, such as that no resource health is reported |
| `filters`, `shown` | Present with `--kind`, `--sync` or `--health`: what was asked, and how many deployers and resources are left |
| `roots[]` | The deployer asked for, or every deployer that no deployer read reports. Deployers that only report each other, and that nothing outside them reports, are entered once, at the first of them. With `--namespace`, "read" is what was listed there |
| `generatedBy` | The ApplicationSet that owns an Application, as `ApplicationSet/<name>` |
| `object` | `found`, `not_found` or `not_read` (with `objectReason`). A child a parent reports is kept in the tree whichever it is |
| `policies[]` | Each policy setting and the value in effect: declared, or the controller default. The same values `gitops settings` reports as `effective` |
| `options[]` | Declared options, as `name` or `name=value` |
| `state` | What the deployer says of itself, as it wrote it. `reconciled` is `false` when the object has no status. `sync` and `health` are Argo CD's; for Flux, `health` is `Ready=<status>`. `conditions[]` are passed through. Absent when the object was not read. Argo CD reports a `health` even beside a `sync` of `Unknown`; that is not a finding of health |
| `reportedByParent` | The parent's entry for this deployer: whether the child object is as the parent's source has it. Absent on a root |
| `reportedByParent.ignoredByParent[]`, `resources[].ignoredByParent[]` | The reporting deployer's ignore rules that name this entry, verbatim. Matched as Argo CD matches them: group and kind are glob patterns, name and namespace are exact when given. Instance-wide rules in `argocd-cm` are not read |
| `ignoreRespectedOnSync` | Beside `ignoredByParent`: `true` when the reporting deployer also sets `RespectIgnoreDifferences=true`. Absent, the rules are about comparison only and a sync still writes those fields |
| `reportedBy` | How many of the deployers read report this one, when more than one |
| `children.status` | `reported` (the list may be empty), `none_reported` (the deployer has no such list; see `reason`), `not_supported` (this kind is not read for its children yet), `depth_limit`, `cycle`, `shown_above` (walked at an earlier appearance), or `no_object` |
| `children.malformed` | How many reported entries could not be read as entries. They are in neither list |
| `children.hiddenByFilter` | On a filtered tree, how many entries directly under this deployer the filters left out |
| `children.deployers[]` | Reported entries that are themselves deployers, each a node like its parent |
| `children.resources[]` | Every other reported entry: `group`, `version`, `kind`, `namespace`, `name`, and `sync` and `health` only when the deployer reports them. `requiresPruning` and `hook` when set |
| `reads[]` | As in the delivery settings contract: `read`, `not_installed` or `not_read` for each kind |

A missing `health` on a resource means the deployer did not report one. Argo
CD 3 reports none on the Application. It never means healthy.

### `--view summary`

One line. `roots` is replaced by `tree`, and `view` is `"summary"`. Everything
that says whether the answer is whole (`complete`, `evidence`, `summary`,
`reads`, `notes`) is kept.

| Field | Meaning |
|---|---|
| `tree[].deployer` | `Kind namespace/name` |
| `tree[].object` | `not_found` or `not_read`; absent when the object was read |
| `tree[].sync`, `tree[].health`, `tree[].policies` | As above; policies as one string |
| `tree[].marks[]` | In words, what is unusual: not found, not reconciled, reported by two deployers, a parent's ignore rule, a condition, nothing reported, a depth cut |
| `tree[].resources` | The resources the deployer reports, counted by kind |
| `tree[].notSynced[]` | Each reported resource whose sync is not `Synced`, as `Kind namespace/name status` |
| `tree[].deployers[]` | The child deployers, the same way |

For the example, the summary is about a fifth of the full tree in bytes.

## Sveltos Controller Report Contract

`gitops status` optionally adds `sveltosControllerReports` with schema
`sveltos.controllerObservations.v1`. It uses the existing scoped controller list
reads; no target cluster or workload is fetched. Supported projections are
`config.projectsveltos.io/v1beta1` ClusterSummary and
`lib.projectsveltos.io/v1beta1` ClusterHealthCheck.

Each observation carries its source API version/kind/namespace/name/UID,
`category` (`delivery` or `continuous-health`), `coverage` (`reported`, `partial`
or `unknown`), raw `reportedCluster` fields and explicit `omissions`.
ClusterSummary `features[]` preserves feature ID, reported status, failure
reason/message and optional `lastAppliedTime`. ClusterHealthCheck
`clusterConditions[]` preserves reported cluster references and condition
type/status/reason/message/`lastTransitionTime`. References are not joined to
source objects or workloads. Valid timestamps describe reports, not check
execution or current freshness; malformed reported timestamps remain visible
with an omission. `workloadHealth` and `checkFreshness` are always `unknown`.

Reports are deterministically bounded to 32 source observations, 16 features or
cluster-condition rows per source, 16 total health conditions per source, and
512 UTF-8 bytes per reported string. Counts describe input entries; corresponding
`omitted*Count` fields expose excluded entries. Source identity fields are
cleared with an omission rather than truncated. Missing identity/status, unknown
API versions, malformed entries and truncated data degrade coverage explicitly.
Denied list calls remain in `controllerCoverage[]`; no report is fabricated.
Absent Sveltos objects leave the optional root field absent.

ASCII, Markdown and TUI render these same reports; MCP exposes them under
`structuredContent.data`. Existing deployer stages and health counts are
unchanged. See [authored example](../../examples/sveltos-controller-facts/).

## Observation Evidence Contract

`observation` describes where cub-scout read an observed fact from and when the
read happened. It is a freshness boundary for the evidence, not a promise that
the fact remains true afterward.

Current embedding points:

- `snapshot`: top-level `observation`
- `summary list --format json`: top-level query `observation` plus per-entry
  stored-record `observation`
- `map list --format json`: per-entry `observation` on live Kubernetes reads
- `watch` / `bot` events: top-level event `observation`

### Schema Sketch

```json
{
  "source": "kubernetes-api",
  "mode": "watch-poll",
  "observedAt": "2026-09-10T14:15:00Z",
  "freshness": "point-in-time",
  "scope": {
    "cluster": "kind-dev",
    "namespace": "prod",
    "kind": "Deployment"
  }
}
```

### Field Rules

| Field | Rule |
|---|---|
| `source` | Read source. Current live-cluster value: `kubernetes-api`; connected summary storage uses `summary-store`. Future ConfigHub/resource-index producers must use a different explicit value. |
| `mode` | Producing surface. Current values: `map-list`, `snapshot`, `summary-list`, `watch-poll`. `bot` uses `watch-poll` because it runs the watch engine. |
| `observedAt` | RFC 3339 timestamp captured once for the relevant read or poll and normalized to UTC. |
| `freshness` | Current value: `point-in-time`. Consumers must not treat this as a TTL or cache-validity guarantee. |
| `scope.cluster` | Cluster/context label when cub-scout can name it. |
| `scope.namespace` | Namespace filter or resource namespace when present. |
| `scope.kind` | Kind filter or resource kind when present. |

For `summary list --format json`, top-level `observation` describes the local
summary-store query. Each entry's `observation.observedAt` is the persisted
summary timestamp, so callers can reuse the record without treating the query as
a fresh Kubernetes API read.

The field is omitted when a fixture or future producer cannot state the source
and observation timestamp. Omission means "freshness not declared", not "stale"
or "untrusted".

## Platform Substrate Evidence Contract

Some higher-level platforms deliberately use another controller family as their
implementation substrate. cub-scout keeps the higher-level owner when that owner
has stronger explicit signals, but it may also emit substrate evidence so
reviewers can see the lower layer without confusing it for ownership.

Current producer: Modelplane resources backed by Crossplane composition labels,
annotations, or verified Crossplane field-manager strings.

Current embedding points:

- `map list --format json`: `ownerEvidence`
- `watch` / `bot` events: `owner.evidence`
- `receipt verify` and watch/bot inline receipts: `predicate.evidence.platformSubstrate`

### Schema Sketch

```json
{
  "platform": "modelplane",
  "substrate": "crossplane",
  "composite": "x-qwen",
  "claim": {
    "name": "qwen-claim",
    "namespace": "models"
  },
  "compositionResource": "engine",
  "fieldManager": "apiextensions.crossplane.io/composed-qwen",
  "sources": [
    "label:crossplane.io/composite",
    "label:crossplane.io/claim-name",
    "label:crossplane.io/claim-namespace",
    "annotation:crossplane.io/composition-resource-name",
    "managedFields:apiextensions.crossplane.io/composed-qwen"
  ]
}
```

### Field Rules

| Field | Rule |
|---|---|
| `platform` | Stable higher-level platform owner. Current value: `modelplane`. |
| `substrate` | Stable implementation substrate. Current value: `crossplane`. |
| `composite` | From `crossplane.io/composite` or `apiextensions.crossplane.io/composite` labels. |
| `claim.name` | From `crossplane.io/claim-name`. |
| `claim.namespace` | From `crossplane.io/claim-namespace` when present. |
| `compositionResource` | From `crossplane.io/composition-resource-name` label or annotation, preferring the label when both exist. |
| `fieldManager` | Deterministic first verified Crossplane field manager accepted for `OwnerModelplane`; unknown Crossplane-looking manager strings are ignored. |
| `sources[]` | Exact metadata paths used to populate the evidence. Empty evidence is omitted instead of emitting an empty object. |

This evidence is emitted only after Modelplane ownership has already been proven
from Modelplane API group, explicit Modelplane label, or Modelplane ownerRef
signals. Crossplane labels alone do not make a resource Modelplane-owned.

## GitOps Delivery Evidence Contract

When `gitops status --with-confighub --format json`,
`doctor --with-confighub --format json`,
`trace --with-confighub --format json`,
`explain --with-confighub --format json`,
`map activity --with-confighub --format json`, or single-resource
`receipt verify --with-confighub --format json` is used, the output may include
ConfigHub delivery evidence. `gitops status` and `doctor` expose the shared
bounded `deliveryEvidence` envelope; `trace`, `explain`, and `receipt verify`
embed a resource-scoped correlated form; `map activity` projects that same
evidence into timeline rows. This evidence does not replace Argo, Flux,
Sveltos, Modelplane, ConfigHub, or Kubernetes as the status authority.

### Schema Sketch

```json
{
  "deliveryEvidence": {
    "observedAt": "2026-09-10T12:00:00Z",
    "scope": {
      "namespace": "prod",
      "space": "prod",
      "since": "24h",
      "staleAfter": "15m0s",
      "maxItems": 10
    },
    "configHub": {
      "liveStatuses": [
        {
          "space": "prod",
          "spaceId": "sp-123",
          "source": "argobot",
          "app": "prod",
          "syncStatus": "Synced",
          "healthStatus": "Healthy",
          "operationPhase": "Succeeded",
          "revision": "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
          "observedAt": "2026-09-10T11:55:00Z",
          "freshness": "fresh",
          "freshnessSeconds": 300,
          "revisionCorrelation": {
            "schema": "confighub.reportedRevisionReleaseCorrelation.v1",
            "state": "digest_match",
            "reason": "reported revision exactly matches one returned same-space manifest digest",
            "observedMatchCount": 1,
            "candidates": [{"releaseId": "synthetic-release-match"}],
            "coverage": "returned_rows",
            "coverageScope": "parsed rows returned by the existing bounded release query; completeness of all matching server history is not asserted",
            "limitation": "exact non-empty SpaceID-scoped revision equality with manifestDigest is correlation only; it does not prove a release was fetched, applied, executed, or accepted by a gate"
          },
          "deliveryVerdict": "PASS",
          "applicationHealthVerdict": "PASS"
        }
      ],
      "releases": [
        {
          "releaseId": "22222222-2222-4222-8222-222222222222",
          "space": "prod",
          "spaceId": "sp-123",
          "targetId": "55555555-5555-4555-8555-555555555555",
          "digest": "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
          "manifestDigest": "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
          "bundleBaseName": "prod",
          "releaseNum": 42,
          "published": true,
          "createdAt": "2026-09-10T11:50:00Z"
        }
      ],
      "releasesTotal": 1
    },
    "eventConsumers": [
      {
        "kind": "Deployment",
        "namespace": "argobot",
        "name": "argobot",
        "ready": true,
        "replicas": 1,
        "readyReplicas": 1,
        "evidenceLabel": "app=argobot"
      }
    ],
    "omissions": [
      {
        "layer": "confighub.liveStatus",
        "reason": "space \"prod\" has no confighub.com/live-status annotation",
        "impact": "no event-consumer status writeback is available for this space"
      }
    ]
  }
}
```

The digest values above are synthetic contract examples. `revisionCorrelation`
is emitted on `gitops status --with-confighub` live-status rows. It compares the
untrimmed reported revision against complete lowercase SHA-256
`manifestDigest` values only, scoped by the exact non-empty `SpaceID`; it never
uses the release bundle `digest`, slug or timestamps.

| `revisionCorrelation` field | Contract |
|---|---|
| `schema` | Fixed version marker `confighub.reportedRevisionReleaseCorrelation.v1`. |
| `state` | `digest_match` means one exact matching returned row; `ambiguous` means multiple returned rows match; `unknown` covers missing/malformed evidence, incomplete/unavailable rows, or no match among returned rows. No state asserts fetch, apply, execution or gate acceptance. |
| `observedMatchCount`, `candidates`, `candidatesOmitted` | Count all matching returned rows; show at most three sorted by release ID then slug and report the omitted candidate count. They describe returned rows only. |
| `coverage` | `returned_rows`, `partial_returned_rows`, or `unavailable`; this records parsing/read coverage of the existing bounded query, not completeness of all server history or pagination. `coverageScope` says so explicitly. |
| `reportedRevisionRaw`, `reportedSpaceIdRaw` | Present when the original annotation value differs from the legacy trimmed display value; these preserve rejected whitespace for diagnosis. They do not change the existing `revision` or `spaceId` fields. |
| `invalidRowCount`, `invalidRows`, `invalidRowsOmitted` | Count returned release rows with unusable SpaceID or manifest digest; at most three sorted rows retain the raw SpaceID/digest and reason. These are returned-row diagnostics, not evidence about omitted server history. |
| `reason`, `limitation`, `coverageScope` | Explain the result and its evidence boundary. |

This field is additive: it does not change `revision`, report freshness,
`deliveryVerdict`, or `applicationHealthVerdict`, and adds no ConfigHub reads.
The opt-in `gitops status --tui` displays the same collected summary in a
read-once scrollable viewport; the MCP `gitops_status` JSON includes the same
field when its `with_confighub` option is used.

### Field Rules

| Field | Rule |
|---|---|
| `scope.space` | `--confighub-space`, else `CUB_SPACE`. cub (v0.5.2 and later) has no default space, and a `defaultSpace` left in an older cub config is not used. `*` is accepted only when explicitly supplied. With no space from either, the reads are skipped and a `confighub.scope` omission is reported. |
| `scope.spaceSource` | How `scope.space` was chosen: `flag`, `resource` (a traced object's own ConfigHub space), or `CUB_SPACE`. `CUB_SPACE` is environment state, so output says when a result depended on it. Under cub older than v0.5.2 running cub-scout as a plugin, the host set `CUB_SPACE` to the context's default space. |
| `scope.since` | Bounds release reads by `CreatedAt > <cutoff>`. |
| `scope.maxItems` | Caps rows kept in output after the time-window query. |
| `configHub.releasesTotal` | Rows the time-window query returned, counted before `releases[]` was trimmed to `maxItems`. It is omitted when zero, so a consumer reads an absent total as `0`, not as unknown; a failed read is reported in `omissions[]`. `doctor` reports it as `delivery.recentReleases`, so 139 releases do not read as 10. |
| `configHub.releases[]` | Parsed from `cub release list`, which returns a bare Release: `releaseId`, `space`, `spaceId`, `targetId` (ConfigHub v0.5 and later), `digest`, `bundleBaseName`, `releaseNum`, `published`, `createdAt`. The read pins no `--select`, because ConfigHub rejects a selection naming any field the entity lacks and the field set changes between server versions. |
| `releases[].published` | `true` while ConfigHub serves the Release to its Target, `false` once it is withdrawn (the row is kept), omitted when the server does not report it. Omitted is not `false`. |
| `configHub.unitEvents[]`, `configHub.unitEventsTotal` | Always empty, so never present (both are omitted when empty): ConfigHub no longer records unit events, so none are read. They stay in the contract, which never removes a field. The element shape, should a consumer still decode it, is `eventId`, `action`, `result`, `status`, `message`, `unit`, `unitId`, `space`, `spaceId`, `createdAt`, `terminatedAt`. |
| `configHub.liveStatuses[]` | What the tool deploying a Release reports about it running. Since v2.14.2 read from each Release's `LiveStatus`, which ConfigHub servers record from 2026-10-03 (written by argobot for Argo CD, Flux and Sveltos): for each Space and Target, the newest Release in the `--confighub-since` window that has one. Also parsed from the `confighub.com/live-status` Space annotation that older servers kept. A space with neither is an omission naming both; a malformed annotation is an omission. An older Release's status is not read: widen the window to include it. |
| `liveStatuses[].recordedOn` | `release` (a Release's `LiveStatus`) or `space-annotation` (the annotation). |
| `liveStatuses[].release`, `releaseId`, `target` | The Release the status is recorded on, and its Target. Only on `release` rows; such a row carries no `revisionCorrelation`, because it names its Release. |
| `liveStatuses[].dataSource`, `reporterSync`, `reporterHealth`, `reporterOperation` | From a Release's `LiveStatus`: where the reporter read, and its own words for the values ConfigHub normalizes into `syncStatus`, `healthStatus` and `operationPhase`. |
| `liveStatuses[].supersededByRelease` | Optional, since v2.15, on `release` rows: a newer Release of the same Space and Target that has no recorded status. The row then describes an older Release, and an omission says so. |
| `liveStatuses[].clusterCheck` | Optional, since v2.15, on `release` rows of `gitops status --with-confighub`: cub-scout's own reading of the cluster in the current context beside the status the deploying tool recorded. `state` is `agrees`, `disagrees` or `not-observable`, with a `reason`. It compares one thing: whether an Argo CD Application or Flux Kustomization that pulls the Release's ConfigHub space reports the Release's manifest digest as applied, against the recorded `syncStatus`. `controllers[]` lists each one with its `state` and the revision evidence (`comparison`: `match`, `mismatch` or `unknown`, and why). It is a comparison of two reports, not a verdict: a controller's report is not proof of convergence, and the cluster read may not be the Release's Target (`limitation` says so in every answer). It is `not-observable`, never agreement, when: the recorded status is stale or undated; its sync state is neither `Synced` nor `OutOfSync`; a newer Release has no recorded status (`supersededByRelease`); a controller has not settled, is multi-source, or reconciled after the status was recorded and now differs; a controller kind could not be listed; or no controller pulls the space. Controllers are matched by ConfigHub registry and space slug (`matchedBy`: `registry`). Where the cluster reaches the registry at an address the server does not advertise, as a kind cluster made by `cub cluster up` does for a local server, the one controller the recorded status names in `dataSource` (`Kind/namespace/name`, or for Argo CD the Application's name alone, when only one such Application has it) is compared instead, provided it pulls a repository named `space/<this space>` (`matchedBy`: `reporter-data-source`); a lookalike the status does not name is never compared. Matching is not by organization, Target or path. A Sveltos ClusterProfile whose `policyRefs` pull the space is listed in `controllers[]` as `not-observable` and never compared, because Sveltos reports a hash of its own for what it applied and not the digest it pulled; `state` is then `not-observable` unless another controller disagrees. The MCP `confighub_live_status` tool reads no cluster and carries no `clusterCheck`; use `gitops_status` with ConfigHub evidence. |
| `liveStatuses[].clusterCheck.health` | Since v2.15.1; always present with `clusterCheck`: the recorded `healthStatus` beside the workloads the compared controllers list. `state` is `agrees`, `disagrees` or `not-observable`, with a `reason`; `workloadsListed` and `workloadsReady` count the Deployments, StatefulSets and DaemonSets found in a Flux Kustomization's `status.inventory` or an Argo CD Application's `status.resources`, and `notReady[]` names each one not found ready (`state`: `not-ready`, `unsettled`, `missing` or `unread`; `notReadySince` when a Deployment's `Available` condition says when it turned false). It is compared only when `clusterCheck.state` is `agrees` and the recorded sync state is `Synced`, because only then are the listed workloads this Release's, and only for controllers known to deliver into the cluster read: an Argo CD Application whose destination is not the in-cluster one, or a Flux Kustomization with a `kubeConfig`, makes it `not-observable` and no workload is looked up. Recorded `Healthy`: `agrees` when every listed workload is ready and settled on its current spec (a workload scaled to zero counts as ready); `disagrees` only when a Deployment's `Available` condition turned false at least a second before the status was recorded; `not-observable` when a workload became unavailable afterwards or in the same second, gives no time (a StatefulSet, a DaemonSet, a Deployment short of replicas but still available), is mid-rollout (replicas of an older spec remain, or the Deployment is not yet `Available`), is missing or could not be listed. Recorded `Degraded`: `agrees` only when a Deployment has been unavailable since before the status was recorded; `not-observable`, never disagreement, otherwise, since the report may concern a kind not read here or another moment. Any other recorded health is not compared. No pod, no other kind and nothing a controller does not list is read, and no workload is matched by label. |
| `liveStatuses[].freshness` | `fresh`, `stale`, or `unknown`, based on `observedAt` and `--confighub-stale-after`. Missing, invalid, zero, or future timestamps are `unknown`; they are never clamped to fresh. |
| `liveStatuses[].deliveryVerdict` | Delivery-facing verdict from sync/operation state, gated by timestamp freshness. Only fresh evidence can yield `PASS` or `BLOCK`; stale reported state yields `WATCH`, unknown freshness yields `INCONCLUSIVE`. Empty status stays `INCONCLUSIVE`. |
| `liveStatuses[].applicationHealthVerdict` | Application-health verdict from reported health, with the same freshness gate. Original health/sync/operation fields are preserved even when the verdict is inconclusive or asks for a recheck. |
| `eventConsumers[]` | Conservative, label-selected Kubernetes Deployment detection by `app=argobot` or `app.kubernetes.io/name=argobot`. cub-scout searches all namespaces when allowed and records an omission if RBAC forces namespace fallback. Absence is an omission, not proof no consumer exists. |
| `omissions[]` | Structured explanation for unavailable, missing, stale, malformed, disconnected, or RBAC-blocked evidence. |

The command never consumes ConfigHub event cursors and never mutates ConfigHub,
the event consumer, the delivery controller, or Kubernetes.

**v2.10.1 correction:** the freshness gate above fixes the
published v2.10 behavior that allowed unknown/future timestamps to accompany
`PASS`, and kept stale failures as `BLOCK`. Non-fresh reports now also produce
an omission with `layer: confighub.liveStatus.freshness` describing why current
state is unverified. The status row is retained, not discarded.

Fresh means `observedAt <= observation clock` and age `<= staleAfter`, with no
future-clock allowance. RFC3339 offsets and fractions are accepted; the legacy
`YYYY-MM-DD HH:MM:SS` form remains UTC. A zero clock or non-positive threshold
cannot establish freshness. `freshnessSeconds` is truncated for display; use
`freshness`, not that integer alone, at sub-second boundaries. Re-reading an
unchanged annotation does not renew its timestamp. This validates time bounds,
not producer authenticity or expected-release identity.

### Map activity delivery rows

`map activity --with-confighub --format json` keeps the normal activity payload
shape. ConfigHub-owned rows carry row-specific delivery evidence, and matching
`argocd.application` rows may carry additive live-status evidence when the
ConfigHub space is non-wildcard, an observed Application Space ID matches the
reported Space ID, and the Application name matches exactly and is unique.
Missing/conflicting Space ID metadata or ambiguous names/statuses produce
`deliveryEvidence.kind=omission` with `layer=confighub.correlation`.
Space IDs come from `confighub.com/space-id` or `confighub.com/SpaceID`
labels/annotations on the Application. An unjoined ConfigHub row looks like:

```json
{
  "activity": [
    {
      "time": "2026-09-10T11:59:00Z",
      "source": "confighub.liveStatus",
      "resource": "ConfigHubLiveStatus/prod/api",
      "action": "delivery-status",
      "result": "pending",
      "owner": "ConfigHub",
      "message": "app=api sync=OutOfSync health=Healthy op=Running delivery=WATCH app-health=PASS freshness=fresh revision=sha256:abc",
      "deliveryEvidence": {
        "kind": "liveStatus",
        "namespace": "prod",
        "space": "prod",
        "spaceId": "sp-123",
        "app": "api",
        "syncStatus": "OutOfSync",
        "healthStatus": "Healthy",
        "operationPhase": "Running",
        "freshness": "fresh",
        "deliveryVerdict": "WATCH",
        "applicationHealthVerdict": "PASS"
      }
    }
  ],
  "count": 1
}
```

ConfigHub activity row `source` values:

| Source | `deliveryEvidence.kind` | Meaning |
|---|---|---|
| `confighub.liveStatus` | `liveStatus` | Latest delivery/application-health writeback observed on a ConfigHub Space annotation. |
| `confighub.release` | `release` | Recent ConfigHub Release row within the bounded lookback window. `resource` is `Release/<space>/<bundleBaseName>#<releaseNum>` (the release ID when the server sends neither; it was a bare `Release/<space>/<uuid>` before). `action` is `release-published` only when ConfigHub reports `Published: true`. A Release that is no longer served to its Target (withdrawn) is `release-not-published`, and a server that does not report the field yields `release-recorded`. |
| `confighub.unitEvent` | `unitEvent` | No longer produced: ConfigHub no longer records unit events. The source and kind stay reserved. |
| `confighub.eventConsumer` | `eventConsumer` | Label-selected in-cluster event-consumer Deployment health. |
| `confighub.omission` | `omission` | Missing, inaccessible, malformed, stale, disconnected, or trimmed evidence surfaced as a timeline fact. |

Field rules:

| Field | Rule |
|---|---|
| `deliveryEvidence.kind` | One of `liveStatus`, `release`, `eventConsumer`, or `omission`. (`unitEvent` is reserved and no longer produced.) |
| `deliveryEvidence.namespace` | The explicit Kubernetes namespace scope used for the collection, when supplied. It is not inferred from ConfigHub space names. |
| `deliveryEvidence.matchedBy[]` | Optional exact join keys. Argo Application joins include `scope.space`, `argocdApplication.spaceId`, and `argocdApplication.name`. Absent on standalone ConfigHub status rows. |
| `deliveryEvidence.observedAt` | Original live-status report timestamp, also on joined Application rows. Omitted when absent; invalid strings are retained for inspection. A timeline row's `time` may fall back to collection time and must not be mistaken for the report timestamp. |
| `result` | Timeline rendering bucket: `success`, `pending`, `failed`, `inconclusive`, or `normal`, derived from the row's observed status/verdict only. |
| `owner` | `ConfigHub` for these rows so `--owner ConfigHub` can select them. |
| `source` | Stable row source; consumers should dispatch on `source` or `deliveryEvidence.kind`, not parse `message`. |

Namespace filtering remains conservative: ConfigHub rows match
`--namespace <ns>` only when the row carries that explicit namespace scope.
On joined `argocd.application` rows, `deliveryEvidence` is supporting context;
the Argo row's `result` remains controller-owned. The command never consumes
ConfigHub event cursors.

## Connected Read Scope: history, audit list, fleet outliers

Legacy resource `history`, `audit list`, `impact` and `fleet outliers` read the ConfigHub space
named by `--space` or `CUB_SPACE` (`*`, every space, where the command accepts
it) and report it in a `scope` block:

```json
{
  "scope": {"space": "payments-prod", "spaceSource": "CUB_SPACE"}
}
```

| Field | Rule |
|---|---|
| `scope.space` | `--space`, else `CUB_SPACE`. cub (v0.5.2 and later) has no default space; with neither, the command refuses. `history` and `audit list` accept `*`; `impact` and `fleet outliers` refuse it. |
| `scope.spaceSource` | `flag` or `CUB_SPACE`. |
| `scope` (history, audit list) | Omitted for fixture reads, which read no space. |

`fleet outliers` also reports:

| Field | Rule |
|---|---|
| `summary.comparedUnitCount` | Units found on two or more clusters, the only units a cluster is compared on. Within one ConfigHub space each unit has one target, so on data read from ConfigHub this is `0` (cross-space comparison: #562). |
| `notes[]` | Says that nothing was compared when `comparedUnitCount` is `0`. A consumer must not read an empty `byCluster[].outliers` as consistent in that case. |

`status --json` reports `space` and `space_source` only when `CUB_SPACE` is set.

## Resource Delivery Evidence Contract

When `trace --with-confighub --format json`,
`explain --with-confighub --format json`, or single-resource
`receipt verify --with-confighub --format json` is used, output may include an
additive `deliveryEvidence` object. Unlike `gitops status --with-confighub`,
this object is correlated to one resource and only includes release or
live-status rows when exact identifiers prove the join. A
non-wildcard `--confighub-space` may supply the exact space for live-status
application matching; wildcard `*` is never treated as exact object-level
space correlation.

### Schema Sketch

```json
{
  "deliveryEvidence": {
    "source": "confighub",
    "observedAt": "2026-09-10T12:00:00Z",
    "scope": {
      "namespace": "prod",
      "space": "payments-prod",
      "since": "24h",
      "staleAfter": "15m0s",
      "maxItems": 10
    },
    "correlation": {
      "unitSlug": "payments-api",
      "unitId": "u-123",
      "space": "payments-prod",
      "spaceId": "sp-123",
      "target": "prod",
      "targetId": "t-123",
      "application": "payments-app",
      "matchedBy": [
        "confighub.unitSlug",
        "chain.application",
        "chain.configHubOCI.target"
      ]
    },
    "liveStatus": {
      "app": "payments-app",
      "syncStatus": "Synced",
      "healthStatus": "Healthy",
      "operationPhase": "Succeeded",
      "freshness": "fresh",
      "deliveryVerdict": "PASS",
      "applicationHealthVerdict": "PASS",
      "matchedBy": [
        "spaceId",
        "liveStatus.app==chain.application"
      ]
    },
    "releases": [
      {
        "releaseId": "22222222-2222-4222-8222-222222222222",
        "space": "payments-prod",
        "spaceId": "sp-123",
        "targetId": "t-123",
        "digest": "sha256:abc",
        "bundleBaseName": "payments-prod",
        "releaseNum": 42,
        "published": true,
        "createdAt": "2026-09-10T11:50:00Z",
        "matchedBy": ["spaceId", "targetId"]
      }
    ],
    "eventConsumers": [
      {
        "kind": "Deployment",
        "namespace": "confighub-ops",
        "name": "argobot",
        "ready": true,
        "replicas": 1,
        "readyReplicas": 1,
        "evidenceLabel": "app=argobot"
      }
    ],
    "omissions": [
      {
        "layer": "confighub.releases",
        "reason": "no release row matched the traced resource by exact space plus target",
        "impact": "recent release publishing evidence is omitted for this object"
      }
    ]
  }
}
```

### Field Rules

| Field | Rule |
|---|---|
| `source` | Current value is `confighub`. |
| `scope.space` | Defaults to the resource's ConfigHub space or ConfigHub OCI source space. If neither exists, connected history reads are skipped unless `--confighub-space` is supplied. |
| `correlation.matchedBy[]` | Lists the exact identifiers used to form the resource correlation. |
| `correlation.ociSourceVerified` | Additive **v2.12.1** source-binding evidence. `true` when a fresh current Argo Application or Flux v1 OCIRepository read confirms consistent source/status identity. This is independent of registry verification; both must succeed before an exact release row can be attached. |
| `correlation.ociSourceRead` | Additive bounded read evidence for source verification: at most one discovery plus one object GET, with the existing 10-second read deadline and 2 MiB response cap. It is not a continuous or atomic observation. |
| `correlation.ociRegistryVerified` | Additive **v2.12.1** registry agreement from a fresh configured-registry lookup. Parser recognition may be cached for 30 seconds but is never authority for this join. |
| `correlation.ociSpace`, `correlation.ociRegistry`, `correlation.ociDigest` | The single source's exact space, registry, and controller-reported SHA-256 manifest revision. A configured URL pin is not a reported revision. |
| `correlation.ociIdentityStatus` | Explains exact, missing, conflicting, ambiguous, or unverified source identity. An `exact` revision alone is insufficient: source and registry verification are also required. |
| `liveStatus` | Included only when a live-status row matches by exact space plus Argo Application name or exact space plus ConfigHub unit slug. |
| `liveStatus.matchedBy[]` | Lists the exact live-status join keys, for example `spaceId` and `liveStatus.app==chain.application`. |
| `*.matchedBy[]` space key | `spaceId` when both sides carry a space ID, `space` when the resource itself names the space by slug, and `scope.space` when the resource names no space and `--confighub-space` supplied it. A `scope.space` join is weaker evidence: it shows the row is in the space the operator chose, not a space the resource declares. Rows matched this way reported `space` before. |
| ID conflicts | When the resource and a row both carry an ID for the same thing (space, target, unit) and the IDs differ, the row is not joined, even if the slugs are equal. Slugs are compared only when one side has no ID. |
| `releases[]` | Exact space plus target ID/slug joins remain scope context, not execution evidence. **v2.12.1:** a verified single OCI source can instead join by source space plus `Release.ManifestDigest`; a digest miss never falls back to a target match. Neither join proves the resource executed the release. `notes[]` names the distinction, and renderings retain published counts. Rows are matched before trimming to `maxItems`. |
| `releases[].manifestDigest` | Additive OCI manifest digest used for exact source correlation. Separate from `releases[].digest` (bundle content) and container-image digests. |
| `releases[].published` | `true` while ConfigHub serves the Release to its Target, `false` once it is withdrawn (the row is kept), omitted when the server does not report it. Omitted is not `false`. |
| `releases[].releaseNum` | The Release's sequence number within its space. ConfigHub Releases have no slug and no revision number, so `slug` and `revisionNum` are not reported by current servers; text output labels a row `bundleBaseName#releaseNum`. |
| Target known only by slug | A Release names its target by ID only. Without a verified OCI manifest join, a resource naming only a target slug has no shared target key and reports an omission, not a claim that no release exists. cub-scout does not look the ID up from a slug. A verified source-space/manifest join does not need a target key, but proves source correlation only. |
| `unitEvents[]` | Always empty, so never present: ConfigHub no longer records unit events. It stays in the contract, which never removes a field. |
| `eventConsumers[]` | Cluster-observed event-consumer Deployment health. This is contextual evidence, not proof that the traced object was synced. |
| `omissions[]` | Structured explanation for missing identity, missing scope, missing/malformed writeback, disconnected ConfigHub, non-matching rows, or RBAC/list failures. |

For the **v2.12.1** exact source join, `ociSourceRead` is a fresh bounded
current-object observation. Argo requires the current Application
`spec.source` to equal `status.sync.comparedTo.source` and its reported digest
to remain unchanged. Flux requires current generation and observed generation
to agree, a current Ready condition, and the current OCIRepository URL and
artifact revision to agree. If the source read, registry agreement, or any
consistency check fails, the exact release row is omitted.

The command never consumes ConfigHub event cursors and never mutates ConfigHub,
the event consumer, the delivery controller, or Kubernetes.

## MCP Structured Content Contract

When MCP tools return JSON-backed data, the gateway keeps the raw JSON string in `content[0].text`.
For the highest-value connected/read-only surfaces, it may also add `structuredContent`.

### Current Additive MCP Rule

- `compare_three_way` returns parsed CLI JSON under `structuredContent.data`
- `compare_three_way` may mirror `confighubUrl`, `confighubRevisionsUrl`, and `nextSteps` from the CLI JSON at the top level of `structuredContent`
- `compare_source_truth` returns parsed CLI JSON under `structuredContent.data`; its `strategy` enum matches the CLI strategy registry.
- `compare source-truth --kube-context <name>` binds both Kubernetes reads to the exact named kubeconfig context. Omitting the flag keeps the normal default loader; an invalid explicit name fails closed. Argo Applications are read as Kubernetes resources; an Argo CD server context is not a kubeconfig context.
- Source-truth evidence may include additive `context` (the selected context label, not stable cluster identity) and `collection_errors[]` fields. A failed or denied runtime/controller/ConfigHub fetch remains absent evidence and cannot produce PASS.
- `confighub_units`, `confighub_unit_get`, and `confighub_changesets` may add:
  - `structuredContent.data`
  - `structuredContent.nextSteps`
  - `structuredContent.confighubUrl` when an exact unit detail URL is known
  - `structuredContent.confighubRevisionsUrl` when an exact unit revisions URL is known
- `confighub_live_status` may add:
  - `structuredContent.data`
  - `structuredContent.liveStatuses[]`
  - `structuredContent.omissions[]`
- `confighub_k8s_resources`, `confighub_k8s_types`, and `confighub_resources` return parsed ConfigHub Resource-backed JSON under `structuredContent.data`; these are ConfigHub-stored intended-configuration reads, not live-cluster reads.
- `confighub_releases` returns parsed ConfigHub JSON under `structuredContent.data`
- `confighub_unit_events` is retired: ConfigHub no longer records unit events, so it runs nothing and `structuredContent.data` is always `[]`

Connected ConfigHub history/status MCP tools require an explicit `space`
argument. Passing `*` is supported only as an explicit all-spaces request.
The ConfigHub Kubernetes Resource MCP tools require an explicit `space` or
`target` scope; passing `space: "*"` is likewise an explicit all-spaces request.
The generic Resource entity MCP tool requires an explicit `space`; passing
`space: "*"` is likewise an explicit all-spaces request.

### Example MCP Result Shape

```json
{
  "isError": false,
  "content": [
    {
      "type": "text",
      "text": "{\"summary\":{\"agreement\":{\"state\":\"agreed\"}}}"
    }
  ],
  "structuredContent": {
    "data": {
      "summary": {
        "agreement": {
          "state": "agreed"
        }
      }
    },
    "confighubUrl": "https://confighub.com/units/sp-123/u-123",
    "confighubRevisionsUrl": "https://confighub.com/units/sp-123/u-123?tab=2",
    "nextSteps": [
      {
        "actionType": "human-decision",
        "reason": "Agreement is proven for this scope; open the governed unit to review the audit trail before sign-off.",
        "nextSurface": "https://confighub.com/units/sp-123/u-123"
      }
    ]
  }
}
```

## Trace and Explain Recent Events Contract

As of v1.10, `trace` and `explain` commands include recent Kubernetes events for the target resource. Events are bounded (top 5), prioritized by severity (warnings/errors first), and contain safe metadata only.

### TraceEvents Schema (trace --format json)

```json
{
  "events": {
    "events": [
      {
        "type": "Warning",
        "reason": "BackOff",
        "message": "Back-off restarting failed container",
        "count": 3,
        "age": "5m",
        "severity": "warning",
        "source": "kubelet",
        "firstSeen": "2026-04-09T10:00:00Z",
        "lastSeen": "2026-04-09T10:05:00Z"
      },
      {
        "type": "Normal",
        "reason": "WebAction",
        "message": "operator@example.com requested restart for Deployment/prod/api",
        "count": 1,
        "age": "1m",
        "severity": "info",
        "source": "controller-web",
        "lastSeen": "2026-07-09T10:05:00Z",
        "action": {
          "action": "restart",
          "actor": "operator@example.com",
          "groups": ["platform", "oncall"],
          "subject": "Deployment/prod/api",
          "raw": {
            "event.toolkit.fluxcd.io/change-token": "chg-123"
          }
        }
      }
    ],
    "totalCount": 10,
    "warningCount": 3,
    "errorCount": 1
  }
}
```

### ExplainSummary Events Schema (explain --format json)

```json
{
  "events": {
    "events": [...],
    "totalCount": 10,
    "warningCount": 3,
    "errorCount": 1
  }
}
```

### Field Reference

| Field | Type | Description |
|-------|------|-------------|
| `events.events[]` | TraceEvent[] | Bounded list of recent events (max 5) |
| `events.totalCount` | int | Total events found for the resource |
| `events.warningCount` | int | Number of Warning-type events |
| `events.errorCount` | int | Number of error-severity events |

### TraceEvent Fields

| Field | Type | Description |
|-------|------|-------------|
| `type` | string | Event type: `Normal` or `Warning` |
| `reason` | string | Event reason (e.g., `Pulled`, `BackOff`, `FailedScheduling`) |
| `message` | string | Human-readable message (truncated to 200 chars) |
| `count` | int | Number of occurrences |
| `age` | string | Human-readable age (e.g., `5m`, `2h`, `3d`) |
| `severity` | string | Derived severity: `info`, `warning`, or `error` |
| `source` | string | Component that generated the event |
| `firstSeen` | string | RFC3339 timestamp of first occurrence |
| `lastSeen` | string | RFC3339 timestamp of last occurrence |
| `action` | object | Optional audited action metadata when explicitly present on the Kubernetes Event |
| `action.action` | string | Action name from event annotations |
| `action.actor` | string | Actor/username from event annotations |
| `action.groups[]` | string[] | Actor groups from event annotations |
| `action.subject` | string | Target subject from event annotations |
| `action.raw` | object | Unknown action annotations preserved as raw evidence |

Action metadata is omitted for ordinary events. Missing actor, group, or subject
fields are omitted rather than guessed.

### Severity Mapping

| Severity | Condition |
|----------|-----------|
| `error` | Warning events with reasons: `CrashLoopBackOff`, `FailedScheduling`, `ImagePullBackOff`, `BackOff`, `FailedMount`, `FailedAttachVolume`, `ErrImagePull`, `Failed`, `FailedCreate`, `FailedKillPod` |
| `warning` | Other Warning-type events |
| `info` | Normal events |

### Sort Order

Events are sorted by:
1. Severity (error > warning > info)
2. Most recent first (by lastSeen timestamp)

Source: `pkg/agent/event_timeline.go`, `internal/mapsvc/jsonout.go`

<a id="configuration-release-check-unreleased"></a>

## Configuration Release Check

Available in v2.12.0. `release check --format json` and MCP `release_check` emit
a `version: "v1"` report, not an in-toto envelope. The shipped v2.12.0
running-image slice retains documented per-pod completeness gaps. The stricter
running-image fields described below are **v2.12.1** behavior.
Fields:

| Field | Meaning |
|---|---|
| `context`, `controllerContext`, `controller` | Explicit target and controller context/API identities |
| `startedAt`, `finishedAt` | Observation interval; sequential reads are not atomic |
| `bundle` | Supplied reference, manifest/layer digests, source (`registry` or `oci-layout`), verified flag, object count and actual registry request/body-byte counts |
| `stages[]` | Named `bundle`, `controller`, `configuration`, `workloads` checks, plus an optional `running-image` stage with `--check-running-image`, each with verdict and reason |
| `verdict`, `headline`, `nextStep` | Scoped aggregate and explanation; priority BLOCK > INCONCLUSIVE > WATCH > PASS |
| `controllerRevision` | Existing exact immutable report-comparison evidence; not a workload or execution-history claim |
| `configuration`, `convergence` | Optional existing fingerprinted object-set/workload receipt Statements |
| `runningImage` | Optional (`--check-running-image`): per-workload/per-container comparison of intended digests against pod-reported `.status.containerStatuses[].imageID`; `match`/`mismatch`/`unknown` with intended/reported digests. Current builders do not emit `BLOCK` for an unresolved digest difference; index/platform forms are `unknown` with `digest-form-unresolved`. Mutable tags stay `unknown`. The configuration-bundle digest is never compared to a container-image digest. |
| `reads[]`, `requestCounts`, `maxObjects` | Per-read scope, UID/resourceVersion, observation/expiry, actual discovery/object requests and selected object limit |
| `omissions[]` | Explicit claim boundaries, including application success, running-image identity, atomicity and release authority |

`NOT_ASSESSED` is allowed only for a non-required workload stage with no supported
workloads; when `--check-running-image` is requested and there are no supported
workloads, that running-image stage is `unknown` / `INCONCLUSIVE`, not
`NOT_ASSESSED`. Neither result implies a running application. Missing required evidence
is INCONCLUSIVE. A known configuration/runtime failure remains BLOCK even if
another stage is inconclusive. Read failures and excluded Secrets are represented
in configuration receipt coverage, not omitted from the desired object count.
The controller stage is downgraded if its object/source changes during the check.

The bundle manifest digest, layer digest and normalized desired-object-set
digest describe different content and are not interchangeable. Supplied OCI
source metadata is recorded in the nested receipts' `desiredSource` (`type:
"oci"`). Fingerprint integrity applies to each nested Statement, not the outer
report, and does not authenticate the intended release or registry publisher.
Running-image comparison is opt-in via `--check-running-image`. In the shipped
v2.12.0 behavior it adds one bounded, selector-scoped Pod read per eligible
workload; direct Pods reuse their live read and tag-only workloads skip the
extra read. The **v2.12.1** implementation uses a structured-selector Pod LIST,
one exact GET per distinct ReplicaSet owner, and a final Deployment re-read.
For Deployment workloads, `runningImage.workloads[].deployment` has:

`complete`, `reason`, `uid`, `generation`, `observedGeneration`,
`desiredReplicas`, `replicas`, `updatedReplicas`, `readyReplicas`,
`availableReplicas`, and `ownedPods`. `complete` means ownership and replica
coverage was proved; it does not by itself mean image equality. The same
workload has `pods[]` with Pod `name`, `uid`, `replicaSetName`,
`replicaSetUID`, and per-container results.
An optional workload `observedAt` is the Pod LIST time. A workload `verdict:
match` additionally requires every intended regular container in every Pod to
have an exact digest, `state.running`, and `ready=true`.

The Deployment proof checks Pod owner UID -> ReplicaSet UID -> Deployment UID,
the current ReplicaSet template, generation/status agreement, positive and
equal replica counts, exact Pod count, no duplicates/terminating/old/foreign
Pods, `phase=Running`, and `PodReady=True`. Direct Pods retain exact-object
evidence. Direct Pods independently require no deletion, `phase=Running`,
`PodReady=True`, and every intended regular container running and ready; they
receive no Deployment-completion claim. DaemonSet and Job
ownership is unsupported for this complete proof and remains `unknown` /
`INCONCLUSIVE`. Missing, ambiguous,
capped, RBAC, stale, race, and zero-replica evidence is unknown. Init and
ephemeral containers and application success are excluded. See
[the image deployment guide](../howto/is-this-image-deployed.md) before treating
an image-stage match as stronger evidence. No
application health policy, extra-object closure, fleet aggregation or
release-history authority lookup is implied.

### Release check answer (since v2.18)

`release check --format json`, the `--out` file and MCP `release_check` carry a
top-level `answer` block, the envelope `trace` carries. The report's own
fields beside it are unchanged. State words decided by the maintainer on
2026-11-19. They restate the report's weakest-link `verdict` and add no
observation.

| `verdict` | `state` | `reason` | When |
|---|---|---|---|
| `PASS` | `matches` | `bundle-reported-and-matches` | The controller reports the expected bundle and the authored configuration matches |
| `BLOCK` | `differs` | `configuration-differs` | The configuration stage is `BLOCK` |
| `BLOCK` | `differs` | `workload-reports-failure` | Otherwise, the workloads stage is `BLOCK` |
| `BLOCK` | `differs` | `running-image-differs` | Otherwise, the running-image stage is `BLOCK` |
| `WATCH` | `not-compared` | `controller-reports-other-revision` | Not yet: the controller reports a different bundle revision. Under Flux, both the OCIRepository and the Kustomization must report another revision; a source that moved while the Kustomization still reports the expected bundle is `INCONCLUSIVE` (after v2.18.0, the maintainer's decision of 2026-11-19; before, any other source revision was `INCONCLUSIVE`) |
| `WATCH` | `not-compared` | `workloads-converging` | Not yet: workloads are not reported converged |
| `WATCH` | `not-compared` | `stage-not-settled` | Not yet: another stage is `WATCH` |
| `INCONCLUSIVE` | `not-observable` | `evidence-incomplete` | Required evidence is missing or changed during the check |

`basis[]` has one claim per `PASS`, `BLOCK` or `WATCH` stage, its `reason`
quoted (it can carry a revision the controller reported). The controller and
workloads stages rest on `controller-report`; bundle, configuration and
running-image on `cub-scout-comparison`. `unknowns[]` has each `INCONCLUSIVE`
stage (`not-observable`), each `NOT_ASSESSED` stage (`not-requested`) and each
of the report's `omissions[]` (`not-compared`), so `matches` never claims
application success. `next[]` is empty. `cost` is the report's own
`requestCounts` (`coverage: "release-check-bounded-reads"`), timed from
`startedAt` to `finishedAt`; registry requests are in `bundle`, and response
bytes are not counted.

## Receipt Contract (`cub-scout receipt verify`)

> A **receipt** is a stamped, hand-offable record of one verification: an in-toto Statement v1 envelope around a verdict, evidence, omissions, and optional upstream receipt references. Its **proof** is the verifiable integrity property created by the fingerprint: SHA-256 over RFC 8785 canonical JSON of the full Statement, with only `predicate.fingerprint` removed before hashing. Any third party can recompute that fingerprint to confirm the receipt has not been edited since it was stamped. That is tamper-evidence, not producer authentication or formal proof of truth. A receipt without proof is a claim; a receipt with proof is evidence.

For the *vocabulary* — what "receipt" and "proof" mean in cub-scout, and how they relate to log / journal / record / ledger / provenance — see [docs/concepts/receipts-and-proofs.md](../concepts/receipts-and-proofs.md). This section documents the *wire format* of the artifact itself.

The receipt surface emits typed, fingerprinted, immutable evidence artifacts
wrapping cub-scout's existing field-level evidence (compareThreeWay,
attribution, sourceTruth, gitSource, and optional deliveryEvidence) into a
verifiable record. Current shipping releases use fingerprint-only integrity
(SHA-256 over RFC 8785 canonical JSON of the full in-toto Statement v1 envelope
minus only `predicate.fingerprint`). Cryptographic signing (e.g., DSSE wrapped
in a Sigstore Bundle, or a comparable scheme) is a future hardening direction —
purely additive to the wire format, no envelope change required.

Receipts are **historical, immutable records** of past events. Updates produce
new receipts, never mutate old ones. cub-scout never mutates the cluster or
ConfigHub.

### Wire Format

A cub-scout receipt is an in-toto Statement about observed live state. A
ConfigHub Attestation is an unsigned server entity about intended-config
revisions; it is not an in-toto Statement. With `--with-confighub`, exact
combined origin identity can attach direct claims under
`predicate.evidence.attestations` and `deliveryEvidence.attestations`. These
supporting facts are fingerprint covered and verdict neutral. Their
`coverage` is `direct-references-only`, or `direct-references-unavailable`
when revision GET omitted its reference map. Missing claims appear in
`omissions`; they are not negative approval evidence. `revoked: true` requires
a returned revocation entity; omitted `revoked` means unknown. `expired` is
computed relative to the evidence's explicit `observedAt` (the receipt's
`verifiedAt` for receipt evidence). `DataHash` in the claim block is reported
server metadata. The optional `confighub-unit://` receipt subject carries
`confighub-data-sha256` only after the exact revision data read's raw bytes hash
to that value. Its separate `sha256` hashes RFC 8785 canonical JSON with
`schema: confighub-unit-canonical.v1`, `spaceId`, `unitId`, `revisionId`, and
`objects` in served manifest order. Objects use the existing strict recorded
manifest parser; the input bytes and canonical representation are distinct
digest inputs. Data reads or parsing/hash failures leave the subject omitted
and preserve the runtime verdict. Effective
coverage and workflow evaluation remain unestablished by this read contract.

`confighub-data-sha256` is Scout's additional digest key for SHA-256 of the
exact served bytes, encoded as 64 lowercase hexadecimal characters. It is not
a standard algorithm key; generic consumers may ignore this extension under
the [in-toto DigestSet rules](https://github.com/in-toto/attestation/blob/main/spec/v1/digest_set.md).
Digest equality alone never joins claims across different revision identities.

The wire format is the **in-toto Statement v1 envelope** (`_type =
"https://in-toto.io/Statement/v1"`) wrapping the cub-scout predicate URI
`https://cub-scout.dev/receipt/v1`.

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "k8s-live://apps/v1/Deployment/prod/api",
      "digest": { "sha256": "..." }
    }
  ],
  "predicateType": "https://cub-scout.dev/receipt/v1",
  "predicate": {
    "version": "v1",
    "claim": "applied matches spec at apps/prod/api",
    "scope": { "kind": "Deployment", "name": "api", "namespace": "prod" },
    "verifier": { "tool": "cub-scout", "version": "vX.Y.Z" },
    "verifiedAt": "2026-05-21T10:30:00Z",
    "predicateName": "applied-matches-spec",
    "spec": {
      "anchor": {
        "type": "git",
        "repoUrl": "https://github.com/org/repo",
        "revision": "abc123",
        "path": "apps/prod/api"
      }
    },
    "verdict": "PASS",
    "evidence": {
      "attribution": { "...": "..." },
      "gitSource": { "...": "..." },
      "deliveryEvidence": { "...": "optional with --with-confighub" }
    },
    "omissions": [],
    "inputAttestations": [],
    "nextSteps": [
      {
        "actionType": "read-only",
        "reason": "controller is reconciling; spec anchor matches the resolved git source",
        "nextCommand": "cub-scout explain",
        "nextSurface": "cub-scout"
      }
    ],
    "fingerprint": "sha256:..."
  }
}
```

### Subjects

| Scheme | When Emitted | Digest Body |
|--------|--------------|-------------|
| `k8s-live://<apiVersion>/<kind>/<namespace>/<name>` | Always | SHA-256 over canonical JSON of the live object with dynamic fields pruned (`status`, `metadata.managedFields`, `metadata.resourceVersion`, `metadata.generation`, `metadata.uid`, `metadata.creationTimestamp`) |
| `confighub-unit://<slug>@rev=<n>` | Connected mode + ConfigHub-linked resource | SHA-256 over the unit canonical body returned by ConfigHub |
| `rendered-object-set://sha256/<id>` | `object-set-matches` and `object-set-diff` receipts | SHA-256 over the canonical desired rendered object set after dynamic fields are pruned |
| `k8s-live-object-set://namespace/<ns>` or `k8s-live-object-set://cluster` | `object-set-matches` and `object-set-diff` receipts | SHA-256 over the canonical live projection for the desired object identities |

Standalone-mode single-resource receipts emit only the `k8s-live://`
subject and record an `OmissionConfigHubUnitSubject` entry in
`predicate.omissions`. Connected mode with no ConfigHub linkage records
the same omission with a different reason string. Object-set receipts use
the rendered/live object-set subject pair instead.

### Verdicts

| Verdict | Meaning |
|---------|---------|
| `PASS` | Evidence supports the claim |
| `WATCH` | Evidence is ambiguous; situation needs monitoring |
| `BLOCK` | Evidence contradicts the claim |
| `INCONCLUSIVE` | Evidence is missing or unavailable; always carries one or more `omissions[]` entries explaining what's missing |

### v1 Predicates

| Predicate | Required signals | Verdict Logic |
|-----------|------------------|---------------|
| `applied-matches-spec` | Controller-resolved `gitSource` on the resource | `Spec missing` or `GitSource missing` → INCONCLUSIVE + `OmissionGitSourceAnchor`. `Anchor mismatch (repoUrl/revision/path)` → BLOCK. `Cause = manual-edit` → BLOCK. `Cause = controller-drift` → PASS. `Cause = unknown` or unrecognized → INCONCLUSIVE + `OmissionManagedFields`. |
| `source-truth-pass` | `--strategy` (one of nine) + connected-mode ConfigHub auth | `--strategy` empty → INCONCLUSIVE + `OmissionStrategyMissing`. No source-truth evidence body → INCONCLUSIVE + `OmissionSourceTruthEvidence`. Strategy mismatch between caller and evidence → BLOCK + `OmissionStrategyMismatch`. Otherwise: Status PASS → PASS, WATCH → WATCH, BLOCK → BLOCK, **ASK → WATCH** (per the locked synthesis; receipt-level INCONCLUSIVE is reserved for receipts that themselves can't be built — not for cases where the underlying source-truth derivation just couldn't classify). Source-truth `proof_gaps[]` are mirrored into `omissions[]` under `source-truth-complete` regardless of verdict. |
| `no-manual-edits-since` | `--since <RFC3339>` cutoff | `--since` zero → INCONCLUSIVE + `OmissionSinceMissing`. Live nil or no managedFields → INCONCLUSIVE + `OmissionManagedFields`. Any interactive (`kubectl-*`) manager with `Time > since` → BLOCK. Any interactive manager with nil `Time` → INCONCLUSIVE + `OmissionManagedFieldsTime`. Otherwise → PASS. |
| `object-set-matches` | `--file <manifest.yaml\|dir>` + live cluster access | PASS when every desired object identity is present live and every authored field still matches. BLOCK when any desired object is missing or any authored field differs. INCONCLUSIVE when an API mapping or live read could not be checked. Kubernetes server-added map fields and `status` are outside the claim. |
| `object-set-diff` | `compare object-set --dry-from <manifest.yaml\|dir>` + live cluster access | PASS when no authored-field, added-object, or removed-object deltas are present. WATCH when only closure deltas are present. BLOCK when any shared object has authored-field deltas. INCONCLUSIVE is reserved for load/build errors before receipt construction. |
| `workloads-converged` | `--file <manifest.yaml\|dir>` + live cluster access | PASS when every desired workload is present and kstatus reports it current. WATCH when any workload is still progressing, including stale generation status (`status.observedGeneration < metadata.generation`). BLOCK when a workload is missing, has terminal pod/container failure evidence, or has made no current-generation progress beyond `--grace-window`. INCONCLUSIVE when an API mapping or live read could not be checked. |
| `prerequisites-met` | `--prerequisites <yaml\|json>` + live cluster access | PASS when every declared fact is present. BLOCK when any declared fact is missing. INCONCLUSIVE when any fact could not be checked. |

#### `deliveryEvidence` supporting evidence

Single-resource `receipt verify <kind>/<name> --with-confighub` may attach
object-correlated delivery evidence under
`predicate.evidence.deliveryEvidence`:

```json
{
  "source": "confighub",
  "observedAt": "2026-09-10T12:00:00Z",
  "scope": {
    "namespace": "prod",
    "space": "payments-prod",
    "since": "24h",
    "staleAfter": "15m0s",
    "maxItems": 10
  },
  "correlation": {
    "application": "payments-api",
    "space": "payments-prod",
    "matchedBy": ["scope.space", "chain.application"]
  },
  "liveStatus": {
    "source": "argobot",
    "app": "payments-api",
    "syncStatus": "Synced",
    "healthStatus": "Healthy",
    "operationPhase": "Succeeded",
    "freshness": "fresh",
    "deliveryVerdict": "PASS",
    "applicationHealthVerdict": "PASS",
    "matchedBy": ["scope.space", "liveStatus.app==chain.application"]
  },
  "releases": [],
  "eventConsumers": [],
  "omissions": []
}
```

The shape is the resource-scoped `deliveryEvidence` model described in
[GitOps Delivery Evidence Contract](#gitops-delivery-evidence-contract).
Because it lives under `predicate.evidence`, it is covered by the receipt
fingerprint. The selected receipt predicate still owns the receipt-level
`predicate.verdict`; delivery evidence is additive supporting evidence and does
not make cub-scout the authority for delivery status or application health.

In this release, `--with-confighub` is supported only for single-resource
receipts. Aggregate, object-set, workload-convergence, and prerequisites
receipts reject the flag upfront rather than silently omitting the field.

#### `platformSubstrate` supporting evidence

Modelplane-owned resources with explicit Crossplane substrate signals may carry
the platform/substrate evidence under
`predicate.evidence.platformSubstrate`:

```json
{
  "platform": "modelplane",
  "substrate": "crossplane",
  "composite": "x-qwen",
  "claim": {
    "name": "qwen-claim",
    "namespace": "models"
  },
  "compositionResource": "engine",
  "fieldManager": "apiextensions.crossplane.io/composed-qwen",
  "sources": [
    "label:crossplane.io/composite",
    "label:crossplane.io/claim-name",
    "label:crossplane.io/claim-namespace",
    "annotation:crossplane.io/composition-resource-name",
    "managedFields:apiextensions.crossplane.io/composed-qwen"
  ]
}
```

Because it lives under `predicate.evidence`, it is covered by the receipt
fingerprint. It is substrate context only: `predicate.owner.type` remains
`modelplane`, and Crossplane evidence does not override ownership.

#### `object-set-matches` evidence

`object-set-matches` records its details under
`predicate.evidence.objectSet`:

```json
{
  "desiredSource": {
    "type": "directory",
    "ref": "out/manifests",
    "digest": "sha256-of-input-files",
    "objectCount": 14
  },
  "scope": {"kind": "namespace", "namespace": "redis"},
  "matchMode": "authored-fields",
  "desiredDigest": "sha256-of-normalized-rendered-set",
  "liveDigest": "sha256-of-live-projection",
  "summary": {
    "desired": 14,
    "matched": 14,
    "missing": 0,
    "mismatched": 0,
    "inconclusive": 0
  },
  "objects": [
    {
      "id": {
        "apiVersion": "apps/v1",
        "kind": "StatefulSet",
        "namespace": "redis",
        "name": "redis-master"
      },
      "status": "matched",
      "desiredDigest": "sha256...",
      "liveDigest": "sha256..."
    }
  ]
}
```

`matchMode: authored-fields` means cub-scout projects live objects onto
the desired manifest shape before comparing. Every field present in the
rendered YAML must match. Server-added map fields are ignored, but list
length changes are considered material. This catches missing objects,
changed images, changed replicas, changed RBAC rules, changed Service
ports, injected list items, and similar install drift without failing on
normal Kubernetes defaulting.

#### `object-set-diff` evidence

`object-set-diff` records its details under
`predicate.evidence.objectSetDiff`:

```json
{
  "desiredSource": {
    "type": "directory",
    "ref": "out/manifests",
    "digest": "sha256-of-input-files",
    "objectCount": 14
  },
  "scope": {"kind": "namespace", "namespace": "redis"},
  "desiredDigest": "sha256-of-normalized-rendered-set",
  "liveDigest": "sha256-of-live-projection",
  "changedObjects": [
    {
      "id": {
        "apiVersion": "apps/v1",
        "kind": "Deployment",
        "namespace": "redis",
        "name": "redis-master"
      },
      "desiredDigest": "sha256...",
      "liveDigest": "sha256...",
      "differences": [
        {
          "field": ".spec.template.spec.containers[0].image",
          "desired": "redis:7.2.4",
          "live": "redis:7.2.3",
          "cause": "controller-drift",
          "managerHint": "helm-controller"
        }
      ]
    }
  ],
  "addedObjects": [],
  "removedObjects": [],
  "summary": {"total": 14, "changed": 1, "added": 0, "removed": 0},
  "normalizationProfile": "k8s-zero-defaults/v1"
}
```

`changedObjects[]`, `addedObjects[]`, and `removedObjects[]` are sorted
deterministically before fingerprinting. `addedObjects[]` / `removedObjects[]`
are populated only when closed-world diffing is requested. Otherwise the receipt
records an `object-set-diff-closure` omission and makes no claim about objects
outside the desired identity set. Field-level `cause` and `managerHint` are
optional; omitted values mean cub-scout could not attribute that field delta
from live managedFields.

#### `workloads-converged` evidence

`workloads-converged` records its details under
`predicate.evidence.workloads`:

```json
{
  "desiredSource": {
    "type": "directory",
    "ref": "out/manifests",
    "digest": "sha256-of-input-files",
    "objectCount": 2
  },
  "scope": {"kind": "namespace", "namespace": "redis"},
  "graceWindow": "5m0s",
  "observedAt": "2026-06-24T10:30:00Z",
  "desiredDigest": "sha256-of-normalized-rendered-workloads",
  "liveDigest": "sha256-of-live-workload-status-projection",
  "summary": {
    "desired": 2,
    "converged": 1,
    "progressing": 1,
    "failed": 0,
    "missing": 0,
    "inconclusive": 0
  },
  "workloads": [
    {
      "id": {
        "apiVersion": "apps/v1",
        "kind": "Deployment",
        "namespace": "redis",
        "name": "redis-master"
      },
      "status": "progressing",
      "kstatusStatus": "InProgress",
      "kstatusMessage": "Deployment is waiting for updated replicas to become available",
      "generation": 2,
      "observedGeneration": 2,
      "ageSeconds": 86400,
      "progressAgeSeconds": 42,
      "progressClockSource": "status.conditions[Progressing].lastUpdateTime"
    }
  ]
}
```

`status` is one of `converged`, `progressing`, `failed`, `missing`, or
`inconclusive`. The receipt-level verdict is `PASS` only when every workload
is `converged`; `WATCH` when at least one workload is still `progressing`;
`BLOCK` when any workload is `failed` or `missing`; and `INCONCLUSIVE` when
any workload could not be classified.

The progress clock is deliberately generation-aware. If
`status.observedGeneration < metadata.generation`, cub-scout treats the
status as stale for timeout purposes and reports
`progressClockSource: "status.observedGeneration<metadata.generation"` with
no `progressAgeSeconds`; the workload remains `WATCH` rather than being
failed because the Kubernetes object itself is old. Otherwise cub-scout uses
the best available current-generation progress timestamp, preferring
`status.conditions[Progressing].lastUpdateTime`, then
`lastTransitionTime`, then the newest condition timestamp, and finally
`metadata.creationTimestamp` when no condition timestamp is available.

Terminal pod/container waiting reasons such as `CrashLoopBackOff`,
`ImagePullBackOff`, or `CreateContainerConfigError` are surfaced in
`podReasons[]` and make the workload `failed` without waiting for the rest of
the grace window.

For Deployment-style workloads, cub-scout treats kstatus `Current` as the
success snapshot. It does not expose a separate rollout-success knob; Kubernetes
already folds the workload's availability semantics into status, including
`availableReplicas` and any configured `minReadySeconds`.

#### `prerequisites-met` evidence

`prerequisites-met` records its details under
`predicate.evidence.prerequisites`:

```json
{
  "source": {
    "type": "file",
    "ref": "prereqs.yaml",
    "digest": "sha256-of-prereq-file",
    "objectCount": 3
  },
  "scope": {"kind": "namespace", "namespace": "redis"},
  "declaredDigest": "sha256-of-declared-facts",
  "liveDigest": "sha256-of-live-fact-statuses",
  "summary": {
    "required": 3,
    "present": 2,
    "missing": 1,
    "inconclusive": 0
  },
  "facts": [
    {
      "kind": "Secret",
      "namespace": "redis",
      "name": "app-db-secret",
      "status": "missing"
    }
  ]
}
```

### Auto-Detection Priority

When `--predicate` is not passed, cub-scout picks one from these signals
in priority order:

1. `OwnerArgo` / `OwnerFlux` / `OwnerConfigHub` **with** a resolved git
   anchor (`evidence.gitSource` non-nil) → `applied-matches-spec`
2. `--strategy` provided → `source-truth-pass`
3. `--since` provided → `no-manual-edits-since`
4. Same owners **without** a resolved git anchor, no other signals → `""`
   (no predicate) + `OmissionAutoDetectedPredicate` — the predicate
   evaluator could only emit INCONCLUSIVE anyway, so we record the
   *missing default* rather than masking the auto-detect-declined-here
   case as a different omission.
5. Other owners with no signals → `""` + `OmissionAutoDetectedPredicate`.

The result is always an INCONCLUSIVE receipt when auto-detect declines;
the omission entry names exactly which signal was missing.

Explicit `--predicate` always wins over auto-detect. The CLI also
rejects contradictory pairs upfront: `--predicate source-truth-pass`
without `--strategy` errors, and `--predicate no-manual-edits-since`
without `--since` errors — silently demoting either to INCONCLUSIVE
would hide the operator's intent from the receipt.

`--file <path>` is a separate install/object-set mode: it selects
`object-set-matches` and does not accept a positional resource subject.

### What "connected mode" means

Receipts, watch/bot events and stored summaries record whether the observation
was made in connected mode. That fact is the verdict of one gate: `cub` is on
`PATH`, `cub auth status` reports a session `cub` itself accepts, and ConfigHub
reads are not turned off (`CUB_SCOUT_OFFLINE=true`, telemetry disabled).

It is not a reachability probe of `hub.confighub.com`, and it is not
`cub auth get-token`, which prints a stored token and exits 0 after that token
has expired. A self-hosted or air-gapped ConfigHub that `cub` can reach counts
as connected; an expired session does not.

A command that ends asks the gate once, so a receipt, its omissions and the
`confighub_reads` field of `status` agree. A command that does not end asks
again at a boundary its user can see, because a session can expire — or be
restored by `cub auth login` in another terminal — while it is up:

| Surface | When the fact is read |
|---|---|
| One-shot commands (`receipt verify`, `audit list`, `history`, `compare`, `doctor`, `status`) | Once, at the first read, and reused for the rest of that command |
| `watch` / `bot` | Once per poll cycle that will build a receipt — an event type `--emit-receipt-on` asked for, that receipts support, with `--emit-receipt-batch-cap` above zero. A receipt records the session as of its own cycle, not as of start-up; an idle watch, or one building no receipts, asks nothing |
| `map` TUI | Each time the history panel is opened, so `cub auth login` in another terminal takes effect on the next keypress |
| `mcp serve` | Before each `tools/list` and each `tools/call`. The connected tools stop being offered when the session goes, and appear again after `cub auth login`, without restarting the server. A call to a connected tool that is not currently offered is answered with the gate's reason, not "unknown tool" |

### Omissions

Every receipt carries a required `omissions[]` array (possibly empty).
Each entry explicitly converts a silent PASS into an honest PASS:

| Omission `missing` | Meaning |
|--------------------|---------|
| `confighub-unit-subject` | No ConfigHub unit subject available (standalone mode, or connected mode but no linkage) |
| `managedFields` | Attribution layer returned `cause:unknown`, or no-manual-edits-since saw no entries on the live object |
| `managedFields-time` | An interactive `managedFields` entry has nil `Time`; no-manual-edits-since cannot place it on the timeline |
| `git-source-anchor` | No spec anchor or no controller-resolved git anchor |
| `auto-detected-predicate` | No signal supported a default predicate; pass `--predicate`, `--strategy`, or `--since` |
| `strategy` | source-truth-pass invoked without `--strategy`; cub-scout does not infer delivery strategy |
| `strategy-mismatch` | The receipt's declared strategy disagrees with the strategy recorded in the source-truth evidence body |
| `source-truth-evidence` | source-truth-pass invoked but no source-truth evidence body was attached |
| `source-truth-complete` | A proof gap from `compare source-truth` (e.g. `runtime.helm_chart_anchor`); mirrored into `omissions[]` regardless of receipt verdict |
| `since` | no-manual-edits-since invoked without `--since`; cub-scout does not invent a cutoff |
| `object-set-coverage` | One or more desired objects in an `object-set-matches` receipt could not be checked because API mapping or live lookup was inconclusive |
| `extra-live-object-coverage` | `object-set-matches` verified desired object identities and authored fields, but did not prove that no extra live resources exist outside the desired set |
| `extra-live-objects` | `object-set-matches --no-extras` found extra live objects of rendered kinds in scope that are not in the desired set |
| `object-set-diff-closure` | `object-set-diff` compared authored fields of the desired set but did not compute added/removed object closure because closed-world diffing was not requested |
| `workload-convergence-snapshot` | `workloads-converged` reflects readiness observed at `verifiedAt`; it does not prove workloads stay converged afterward |
| `workload-convergence-coverage` | One or more desired workloads in a `workloads-converged` receipt could not be checked because API mapping or live lookup was inconclusive |
| `prerequisites-snapshot` | `prerequisites-met` reflects required facts observed at `verifiedAt`; it does not prove they remain present afterward |
| `prerequisites-coverage` | One or more declared facts in a `prerequisites-met` receipt could not be checked because the live read failed |
| `next-step-allowed-action` | A nextStep with mutating `actionType` was dropped at receipt-emit time |
| `next-step-allowed-command` | A nextStep with mutating `nextCommand` (apply/edit/patch/delete/sync/create/update/replace/scale/rollout/reconcile/annotate/label/set/exec/debug/`helm install`/`helm upgrade`) was dropped |

### Read-Only Triad Lock

Receipts emit artifacts; they never mutate. Two static guards enforce this:

1. `TestReceiptPackageReadOnlyClient` (in `cmd/cub-scout/`) scans all
   `receipt*.go` sources and fails the build if any forbidden mutating
   K8s client method appears (`.Create(`, `.Update(`, `.UpdateStatus(`,
   `.Patch(`, `.Apply(`, `.ApplyStatus(`, `.Delete(`, `.DeleteCollection(`).
2. `FilterNextSteps` in `pkg/agent/receipt_predicates.go` is called on
   every receipt before fingerprint stamping, and drops any nextStep
   with a mutating `actionType` or `nextCommand`. Defense in depth.

### Fingerprint Scope

The fingerprint covers the **full Statement** (`_type` + `subject` +
`predicateType` + `predicate`) with only the `predicate.fingerprint`
field **removed from the JSON shape** (not zeroed in place). Hashing
predicate-only would leave `subject`, `predicateType`, and the in-toto
envelope unprotected; the full-Statement scope closes that. Zeroing the
field in place would leave a `"fingerprint":""` key in the canonical
bytes, which a third-party verifier following the contract prose would
compute differently — so the implementation parses to a generic map and
deletes the key before canonicalization.

Algorithm: SHA-256 over RFC 8785 JSON Canonicalization Scheme of the
Statement with the `predicate.fingerprint` key removed. The
canonicalizer is `github.com/gowebpki/jcs`, the reference Go
implementation of RFC 8785. The resulting digest is written back as
`predicate.fingerprint = "sha256:<hex>"`.

The implementation is conformance-tested against RFC 8785 reference
vectors (`TestCanonicalJSON_RFC8785_ReferenceVectors`) and tamper-
tested against subject, subject digest, predicateType, verdict,
omissions, and `_type` mutations.

`VerifyStatementFingerprint(stmt)` recomputes and compares; tamper
detection on any field except `predicate.fingerprint` will fail
verification.

### Output Formats

| `--format` | Behavior |
|------------|----------|
| `ascii` (default) | Concise one-screen human-readable summary (see `renderReceiptASCII` in `cmd/cub-scout/receipt_render.go`) |
| `json` | Full in-toto Statement v1 JSON envelope; the canonical machine-readable form |

`--out <path>` always writes the **JSON form** to disk regardless of console
`--format`. The on-disk artifact is the long-lived evidence; ASCII is for
human review.

### Receipt Management Surface (`show` / `validate` / `list`)

cub-scout ships three read-side subcommands that operate on receipt
artifacts produced earlier:

| Subcommand | Purpose | Exit code |
|------------|---------|-----------|
| `receipt show <path>` | Render an on-disk receipt as ASCII or JSON. Does NOT verify fingerprint. | 0 on success |
| `receipt validate <path>` | Recompute fingerprint and compare against stamped value. | 0 OK, 1 mismatch, 2 I/O |
| `receipt list [--dir <path>]` | Walk the store directory; one row per receipt. | 0 (partial list on parse failure with warning) |

#### Storage Convention

The receipt store is a flat directory of `*.receipt.json` files keyed
by a deterministic sortable name:

```
<verifiedAt-rfc3339-safe>__<predicateName>__<kind>-<name>__<short-fingerprint>.receipt.json
```

`verifiedAt-rfc3339-safe` replaces `:` with `-` (POSIX-portable);
`short-fingerprint` is the first 12 hex chars after the `sha256:`
prefix. The shape makes `ls` chronological and `ls | grep <predicate>`
useful.

Default store directory, resolved in priority order:

1. `--save-dir <path>` (on `receipt verify`) or `--dir <path>` (on `receipt list`)
2. `$CUB_SCOUT_RECEIPTS_DIR` env var
3. `$XDG_DATA_HOME/cub-scout/receipts`
4. `$HOME/.local/share/cub-scout/receipts`

`receipt verify --save` writes into the store. The store is
**immutable**: `SaveStatement` refuses to overwrite an existing
filename. A re-verify at the same instant on the same scope with the
same fingerprint produces the same name → "already saved" warning on
stderr, exit 0, the on-disk artifact unchanged.

#### `ReceiptListEntry` JSON Shape

`receipt list --format json` emits a sorted `ReceiptListEntry[]`:

```json
[
  {
    "path": "/home/user/.local/share/cub-scout/receipts/2026-05-22T10-30-00Z__applied-matches-spec__Deployment-api__a1b2c3d4e5f6.receipt.json",
    "verifiedAt": "2026-05-22T10:30:00Z",
    "predicateName": "applied-matches-spec",
    "scope": { "kind": "Deployment", "name": "api", "namespace": "prod" },
    "verdict": "PASS",
    "fingerprint": "sha256:a1b2c3d4e5f6...",
    "freshness": {
      "status": "fresh",
      "observedAt": "2026-05-22T10:30:00Z",
      "expiresAt": "2026-05-22T11:30:00Z",
      "ttl": "1h0m0s"
    }
  }
]
```

Sort order: `verifiedAt` descending (newest first).

`freshness.status` is a read-time summary derived from the saved
receipt's immutable `predicate.freshness` stamp:

| Value | Meaning |
|-------|---------|
| `fresh` | `predicate.freshness` exists and the list-time clock is before or equal to `expiresAt`. |
| `stale` | `predicate.freshness` exists and the list-time clock is after `expiresAt`. |
| `not-declared` | The receipt was created without `--ttl`; it makes no freshness claim. |
| `invalid` | The receipt contains malformed or incomplete freshness fields. |

When freshness is `not-declared`, `observedAt`, `expiresAt`, and `ttl`
are omitted from the list entry. Listing a receipt never rewrites the
on-disk Statement; this is an index over historical evidence, not a new
Kubernetes API read.

### v2 Extensions

The v1 envelope locks `inputAttestations[]`, the verdict enum, and the
receipt store. v2 layers three CI/agent-shaped extensions on top
without changing the wire format.

#### `--fail-on <verdict-list>` on `cub-scout receipt verify` (`#451`)

Exit non-zero (code 2) when the receipt's verdict matches one of the
listed values. The receipt is still printed / saved / written to
`--out` — the gate fires AFTER the artifact is durable.

Accepted values:

- `WATCH`, `BLOCK`, `INCONCLUSIVE` — exact match (comma-separated for multiple)
- `any-non-pass` — sugar for `WATCH,BLOCK,INCONCLUSIVE`
- `PASS` — rejected upfront (gating on a passing receipt is a no-op; treated as a workflow bug)

Exit codes:

| Exit | Meaning |
|------|---------|
| `0` | Verdict is PASS, or verdict not in the fail-on set |
| `2` | Verdict matches the fail-on set (CI gate fired) |
| `1` | Operational error (bad flag value, cluster unreachable, etc.) — same as everything else |

Implementation: `cmd/cub-scout/receipt.go` `parseReceiptFailOn` +
`exitCodeError` from `cmd/cub-scout/exit_code.go`.

#### `--input-attestation <path>` chained receipts (`#448` chained half)

A new receipt can reference prior receipts via `predicate.inputAttestations[]`
for chain / DAG semantics. Each `--input-attestation <path>` flag
(repeatable) loads a prior receipt, recomputes its fingerprint, and
attaches an `AttestationRef` to the new receipt's `inputAttestations[]`.

```json
"inputAttestations": [
  {
    "uri": "cub-scout-receipt://abc123def456",
    "digest": {
      "sha256": "abc123def456abc123def456abc123def456abc123def456abc123def456abcd"
    }
  }
]
```

URI scheme: `cub-scout-receipt://<short-fingerprint>` where the short
form is the first 12 hex chars after the `sha256:` prefix. The full
SHA-256 is in the `digest.sha256` field — that's what's cryptographically
meaningful; the URI is a readable label.

**Integrity check at chain-construction time:** `BuildAttestationRef`
calls `VerifyStatementFingerprint` on the referenced receipt and
**refuses** to chain a tampered receipt. The downstream receipt's
fingerprint covers the `inputAttestations[]` field by construction, so
tampering an upstream digest invalidates the downstream fingerprint too.

Implementation: `pkg/agent/receipt_inputattestations.go`
(`BuildAttestationRef`, `BuildAttestationRefsFromPaths`,
`AttestationURIScheme`); `cmd/cub-scout/receipt.go` flag plumbing.

#### `--scope` aggregate-with-discovery (`#448` aggregate half)

The aggregate-with-discovery half of `#448` adds two CLI shapes that
produce **one aggregate receipt** over **N per-resource receipts**:

```bash
# Namespace auto-discovery: walk Deployment / StatefulSet / DaemonSet /
# CronJob / Job in the namespace, build a per-resource receipt for
# each, then build the aggregate over them.
cub-scout receipt verify --scope namespace/<ns> --strategy <s> --save

# Comma-list batch: explicit set of resources (kinds normalized per
# the single-resource positional rules).
cub-scout receipt verify <kind>/<name>,<kind>/<name>,... -n <ns> --strategy <s>
```

In both shapes, the CLI emits N per-resource receipts to stdout as
JSONL lines, followed by 1 aggregate receipt as pretty-printed JSON.
`--fail-on` applies to the **aggregate** verdict.

Aggregate receipt wire shape:

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "synthetic-aggregate://sha256/1a2b3c4d5e6f7890",
      "digest": {"sha256": "1a2b3c4d5e6f7890..."}
    }
  ],
  "predicateType": "https://cub-scout.dev/receipt/v1",
  "predicate": {
    "version": "v1",
    "predicateName": "aggregate-verdict",
    "verdict": "BLOCK",
    "claim": "aggregate verdict BLOCK over 12 receipt(s) in namespace prod (policy=max-severity)",
    "scope": {"kind": "namespace", "namespace": "prod"},
    "evidence": {},
    "omissions": [
      {
        "missing": "aggregate-partial-coverage",
        "reason": "2 of 12 input attestation(s) carried verdict INCONCLUSIVE; aggregate verdict may not reflect full coverage",
        "severity": "warning"
      }
    ],
    "inputAttestations": [
      {"uri": "cub-scout-receipt://abc123def456", "digest": {"sha256": "abc123def456..."}},
      {"uri": "cub-scout-receipt://9e7d12fa11b2", "digest": {"sha256": "9e7d12fa11b2..."}}
    ],
    "nextSteps": [],
    "verifier": {"tool": "cub-scout", "version": "vX.Y.Z"},
    "verifiedAt": "2026-05-22T22:00:00Z",
    "fingerprint": "sha256:..."
  }
}
```

Key shape rules (verified against `pkg/agent/receipt_aggregate.go`):

- **Subject scheme:** `synthetic-aggregate://sha256/<aggregate-id>` where `<aggregate-id>` is the first 16 hex chars of the SHA-256 over the deterministically-sorted concatenation of input sha256 digest hex (one per line). The full SHA-256 lives in `subject[0].digest.sha256`. Reordering the inputs produces the **same subject digest** — the subject is set-shaped.
- **`predicateName`:** the literal string `"aggregate-verdict"` (distinct from the per-resource predicate names `applied-matches-spec` / `source-truth-pass` / `no-manual-edits-since`).
- **Verdict synthesis:** the default policy is **max-severity** (`BLOCK > INCONCLUSIVE > WATCH > PASS`). `--aggregate-policy max-severity` is explicit; future policies (`majority`, weighted) are wired through the same flag.
- **`omissions[]`:** any input attestation with verdict `INCONCLUSIVE` triggers an `aggregate-partial-coverage` omission entry so the consumer knows the aggregate verdict may not reflect full coverage. Per-resource verify failures (load errors, marshal errors) also surface here when discovery couldn't reach a resource.
- **`inputAttestations[]`:** one entry per per-resource receipt successfully verified, **emitted in caller order**. Each entry's fingerprint is **verified at chain-construction time** via the same `VerifiedAttestationRef` typed wrapper the single-resource chained path uses (per `#463` Codex round-6 P1 fix; `pkg/agent/receipt_aggregate.go:BuildAggregateReceipt` rejects zero-value wrappers).
- **Fingerprint coverage:** the aggregate's `fingerprint` covers every field including `inputAttestations[]`. Tampering with the input set (adding, removing, or reordering the entries) invalidates the recomputed fingerprint. Note that the **subject digest** is set-shaped (sorted-input concatenation; reordering is a no-op on the subject) but the **receipt-level fingerprint** is list-shaped (covers the wire-order array). A future correctness pass may sort `inputAttestations[]` before stamping so the receipt-level fingerprint also becomes set-shaped; the current contract only guarantees order-independence for the subject.

Per-resource receipt failures during discovery are **non-fatal**: the aggregate is composed from the successful subset, with an `aggregate-partial-coverage` omission entry recording the failure count.

Implementation: `pkg/agent/receipt_aggregate.go`
(`BuildSyntheticAggregateSubject`, `BuildAggregateReceipt`,
`MaxSeverityPolicy`, `PredicateAggregateVerdict`);
`cmd/cub-scout/receipt_aggregate.go`
(`runReceiptVerifyScoped`, `discoverNamespaceWorkloads`,
`parseAggregateScope`).

#### `watch` / `bot` `--emit-receipt-on <event-types>` + `--emit-receipt-batch-cap` (`#449`)

`cub-scout watch` and `cub-scout bot` accept a flag that attaches a receipt to
each matching event payload inline. Both commands use the same watch event shape
with an optional `receipt` field carrying the full in-toto Statement.

Receipt-supported event types (four resource/finding types):

| Event type | Receipt-build? | Notes |
|------------|---------------|-------|
| `drift.detected` | Yes — `applied-matches-spec` auto-detected | Highest signal: drift event already implies a verdict question |
| `ownership.changed` | Yes — `applied-matches-spec` auto-detected | Owner shifts often indicate a delivery-chain change worth attesting |
| `resource.discovered` | Yes — `applied-matches-spec` auto-detected | The discovery moment captures the live state at first observation; backpressure-gated via `--emit-receipt-batch-cap` |
| `scan.finding` | Yes — `applied-matches-spec` auto-detected | The receipt records the resource state at finding time; the finding detail lives on the event's `details` field; backpressure-gated |
| `resource.deleted` | No | Known deletion event; no current object read to receipt |
| `collection.partial` | No | Opt-in preview: collection omission, not an observed object |
| `all` | Sugar — accepts every known event type |

Selecting either unsupported type explicitly or through `all` emits the startup
warning and leaves its receipt field absent. See the
[event reference](watch-events.md#event-types).

**Backpressure (`--emit-receipt-batch-cap N`, default 10):** when a
single poll produces more receipt-eligible events than the cap, the
first N get receipts built; the remaining events still emit but with
the `receipt` key **omitted** (omitempty) and a single stderr summary
line ("backpressure: suppressed receipt-build for X events of N
eligible"). The cap is per-poll (one watch poll = one call), so a
long-running watch with quiet polls between bursts doesn't accumulate
suppression state. Set to 0 to disable receipt-build entirely while
keeping the flag explicit; set to a large value (e.g. 1000) to
effectively disable the cap.

The flag is **lenient on type, strict on receipt-build**: unsupported event
types pass through without a warning (so `--emit-receipt-on all` is
forward-compatible as new event types land — if a future type lands
without receipt-build support, the startup warning fires automatically).
Build failures on supported types emit a stderr warning and continue —
the underlying watch event still emits, but with the `receipt` key
**omitted** from the JSON (the field uses `omitempty`; consumers should
check for key presence rather than null-ness):

```python
# correct
if "receipt" in event:
    process(event["receipt"])

# incorrect — `event["receipt"]` raises KeyError when receipt-build
# was skipped or failed
```

Sample JSONL line with a receipt:

```json
{"type":"drift.detected","timestamp":"2026-05-22T10:30:00Z","resource":{"kind":"Deployment","name":"api","namespace":"prod"},"owner":{"type":"argo","name":"payments-api"},"severity":"warning","details":{"category":"DRIFT"},"receipt":{"_type":"https://in-toto.io/Statement/v1","subject":[...],"predicateType":"https://cub-scout.dev/receipt/v1","predicate":{...}}}
```

Implementation: `cmd/cub-scout/watch.go` (flag init + per-event
attachment loop) + `cmd/cub-scout/watch_receipt.go` (the
`parseWatchEmitReceiptOn` / `attachReceiptsIfRequested` /
`watchBuildReceiptForEvent` helpers + `watchReceiptBatchCap`).

Per-poll backpressure ships in `v2.3.0` via `--emit-receipt-batch-cap N`
(default 10). When a single poll produces more receipt-eligible events
than the cap, the first N get receipts; the rest emit with the
`receipt` key omitted plus a single stderr summary line per poll. The
cap is per-poll (not across-poll), so quiet polls between bursts don't
accumulate suppression state. See [`docs/reference/watch-events.md`](watch-events.md)
for the dedicated event-type reference.

Source: `pkg/agent/receipt*.go`, `cmd/cub-scout/receipt*.go`,
`cmd/cub-scout/watch*.go`. See
`docs/proposals/receipts-way-forward.md` for the full design synthesis and
the Codex review rounds that locked the wire format.

## Historical Note

`v0.14-json-schema.md` is preserved for historical reference. It should not be treated as the canonical contract for current releases.

## Related Repo Tooling (Codex Handoff)

The Codex task handoff schema added for automation handoffs lives at:

- `tools/codex-task-output/codex-task-output.schema.json`

### Recorded inventory (`map-list-recorded.v1`)

CLI `map list --recording` and the recorded MCP `map` tool return the same envelope:

| Field | Meaning |
|---|---|
| `schema` | `map-list-recorded.v1` |
| `provenance.kind` | `kubernetes-object-recording` |
| `provenance.sha256` | SHA-256 of all supplied bytes, before filtering |
| `provenance.bytes`, `documents`, `objectCount` | Bounded parser input counts |
| `provenance.captureTime`, `captureCompleteness` | Literal `unknown`; no timestamp or completeness inferred |
| `scope.apiVersion`, `scope.kind` | Required exact case-sensitive selection |
| `scope.namespace` | Optional exact namespace; explicit empty string is meaningful |
| `scope.namespacePrefix` | Optional literal prefix, mutually exclusive with namespace |
| `scope.owner` | Optional exact canonical built-in owner filter |
| `selectedCount`, `excludedFromScopeCount` | Selected and filtered-out parsed objects, not omitted cluster objects |
| `ownerCounts` | Counts by built-in owner classification for the selected objects |
| `resources[]` | Exact API version/Kind/namespace/name, owner, optional owner details, ownershipDetection |

`resources` is sorted by API version, Kind, namespace and name. Empty selections
produce `resources: []`, `ownerCounts: {}`, and zero selected count. Native means
no built-in marker, while a generic Kubernetes owner reference is `Kubernetes`.
Per-entry `ownershipDetection` uses the existing detector status/source/reason
contract. No health, cluster identity, capture-omission list, path, raw object
payload or current-time claim is emitted. All full identities must be unique,
even outside the requested scope. The original input hash changes when bytes
outside that scope change; scoped ownership may remain identical.

`map list --recording ... --summary` and recorded MCP `map` with `summary: true`
return `map-list-recorded-summary.v1`, a separate schema with `view: "summary"`,
the same provenance and combined scope counts, and owner counts. It deliberately
has no `resources` field; `perObjectEvidenceGuide` explains how to request rows.
This cannot be mistaken for an empty full inventory. `--owner` / MCP `owner`
accepts one exact canonical category (`Flux`, `ArgoCD`, `Sveltos`, `Modelplane`,
`Crossplane`, `kro`, `Helm`, `Terraform`, `ConfigHub`, `Kubernetes`, or `Native`).
Kubernetes denotes a built-in Kubernetes owner-reference marker; Native denotes
no supported built-in marker. Selected and excluded counts apply to the
combined API version, Kind, namespace and owner filters. The default full report
remains `map-list-recorded.v1`; an omitted owner does not add a field to its
scope.

### Recorded pages (`map-list-recorded-page.v1`)

Opt-in CLI `--page-size 1..500` and recorded MCP `page_size` return a separate
paged schema. All full-report fields remain, with full-scope counts and owner
totals; only `resources` is sliced. `pagination.pageSize`, `offset` and
`returnedCount` describe that slice. `pagination.nextCursor` appears only when
more rows remain. Empty selection has `resources: []`, offset/count zero and no
cursor. MCP also returns the report under `structuredContent.data`.

The opaque, canonical base64url cursor binds version, input SHA-256, scope SHA-256,
page size and aligned offset. Input/filter/size changes, malformed or noncanonical
fields, oversized cursors and invalid boundaries are errors. This is public
continuation data, not an authorization token. Summary and pagination are mutually
exclusive. Default full and summary schemas are unchanged. This bounds record
count only; bytes/tokens, input parsing and full-scope computation are not bounded
by page size. Capture time/completeness remain unknown. See the
[authored pagination example](../../examples/recorded-inventory/#recorded-pages-214-candidate).

## Exact-space ChangeOrder read

CLI `history changeorder --format json` and connected MCP
`confighub_changeorder_get` return the same `confighub.changeorderRead.v1`
projection. MCP returns this projection as JSON text; no new structured-content
schema is asserted. TUI, ASCII and Markdown show the same captured snapshot.

| Field | Meaning |
|---|---|
| `schema` | `confighub.changeorderRead.v1` |
| `readContract` | Inspected SDK v0.6.8 source commit `4c8d2fc3885fed0d7af6835f2aac0a24387b6221`; a pinned parser contract, not a runtime server version claim |
| `requested.order`, `requested.space` | Explicit exact selectors; a matching qualified order is normalized to its order component |
| `changeOrderId`, `slug`, `spaceId`, `spaceSlug` | Validated returned identity. Required IDs and slug must match requested selectors; slug-based space queries require reported exact space slug. Optional related Space identity must agree |
| `reportedStage`, `reportedState` | Reported strings only; missing/null fields are omitted and described in `omissions`. Empty strings also produce omissions |
| `workflowId` | Optional reported valid nonzero workflow UUID; not a governing or evaluated-outcome assertion |
| `workflowDeclaration` | Optional stored SDK-shaped declaration with original field presence, explicit false/zero/empty arrays and array order. PascalCase declaration fields follow pinned source, including Stages, Final, CustomPrerequisites and AttestationPrerequisites |
| `declarationCoverage` | `reported`, `partial` or `unavailable`: parsing/presence coverage, not governance evaluation or completeness of all server state |
| `evaluation` | Always `unknown`; this GET exposes no evaluated prerequisite, approval, gate, publication or advancement outcomes |
| `omissions` | Structured unavailable/partial evidence with reasons; missing workflow never means ungoverned or approved |
| `limitations` | Separates reported Stage/State, including Completed, from runtime health, live convergence and governance acceptance |

One read uses `cub changeorder get <order> -o json --space <space>`. Exact explicit
space is required independently of `CUB_SPACE`; wildcards, options and mismatched
qualified selectors are refused. Invalid UTF-8, duplicate JSON keys, contradictory identities,
unsupported workflow fields/types, nesting over 64 and responses over 1 MiB are
refused. Read failure or cancellation returns an error without a success
projection or inferred outcome. No controller observation, expression execution,
effective-default filling, mutation or cross-space fallback occurs.

[Authored example](../../examples/changeorder-read-contract/) documents offline
success criteria and the pending genuine capture and live CLI/TUI acceptance gates.


## Crossplane lineage ambiguity (opt-in preview)

The existing `CrossplaneLineage` shape is unchanged. Composite/claim nodes may
remain `present: false` with `evidence` markers `xr:ambiguous` or
`claim:ambiguous` when multiple eligible supplied objects match. Composite label
joins restrict parent candidates to the child's namespace or cluster scope;
they do not establish UID identity. Known-group ownerRef matches preserve exact
API version/Kind/name and check a nonempty supplied UID. If that UID has no
observed match, evidence adds `xr:owner_uid_not_observed`; with no supplied UID
and no eligible object, it adds `xr:unresolved`. No scope/GVK is invented for a label-only unresolved
parent. See the [authored control](../../examples/crossplane-system/#conservative-lineage-control-214-candidate).


## Recorded report JSON budget (opt-in preview)

CLI `--max-report-json-bytes` and recorded MCP `max_report_json_bytes` (integer
1..4194304) limit canonical UTF-8 JSON **report data** bytes: the report
serializer's compact JSON with its normal string escaping and no trailing newline.
The existing full,
summary and page schemas remain unchanged; no budget metadata is inserted into
those reports. An oversized report returns an explicit error with actual and
requested byte counts and guidance, without a clipped or empty inventory.
Invalid limits are refused; an empty selection still includes its envelope in
the check. TUI page failure leaves its loaded report and cursor unchanged.
This is not a cap on display, newline, duplicated MCP content, protocol envelopes,
transport, tokens or input work. Actual result bytes must be measured separately.
See the [example](../../examples/recorded-inventory/#report-json-budget-214-candidate).

## Composition tree reference collisions (opt-in preview)

`tree composition --json` retains its map of composition trees. Keys are opaque
presentation keys, not stable object IDs. Roots with a unique display reference
keep the existing `platform::display-reference` key. When distinct supplied
references share that display label, **all** members receive a deterministic
`::ref=` suffix containing unpadded base64url JSON of the platform, full
`ResourceRef` and present/partial state. Read `xr.ref` and `xr.present` rather
than reconstructing map keys from names. This preserves the unambiguous contract
while preventing unrelated API groups/served versions or partial observations
from sharing a present root.

Tuple equality does not establish physical object UID or cluster identity.
Unknown name-only parent buckets remain provisional and partial; missing
metadata is not filled. Same-name children of a different full reference remain
in `managed`. See the [authored collision control](../../examples/composition-root-collisions/).

## kro owner-reference lineage omissions (opt-in preview)

kro instance and definition owner-reference joins require a unique exact supplied
API version/Kind/name, legal namespace locality and matching UID when present.
Foreign, stale, duplicate, wrong-type or wrong-version evidence stays
`present: false`. Additional evidence strings are `instance:` or `definition:`
followed by `unresolved`, `ambiguous` or `owner_uid_not_observed`. A supplied UID
with no qualifying observed candidate produces the latter; it does not prove
that the parent was deleted or is orphaned.

Unobserved instance parent namespace is now empty rather than copied from the
child. With `present: false`, this means unknown scope, not observed cluster
scope. Metadata-only definition lookup is unchanged and separately bounded.
See the [authored control](../../examples/kro-composition/#conservative-owner-reference-control-214-candidate).

## Watch/bot polling identity (opt-in preview)

Opt-in `watch --cluster-identity` and `bot --cluster-identity` reuse the map
identity model. Each polling collection makes one bounded Namespace-instance
GET against the captured config and emits `cluster.observed`, including empty
inventory and denied identity. Every event carries `cluster` and
`clusterCostScope: "identity-reader"`; object events additionally carry the
map `resourceIdentity` verified observed reference/merge key or omission.
Finding joins with multiple eligible objects produce `object_identity_ambiguous`.
No object GET is added to collect identities. Defaults remain unchanged.

`cluster.observed` bypasses owner/severity filters, has the synthetic Collection
resource `cluster-identity`, and never receives a receipt. The same cycle's
identity cost is repeated on its resource events: **count it once per
`cluster.observed`, not once per event**. It excludes inventory, scanner,
receipt, credential and webhook work, and does not establish a Target binding.
The identity GET and inventory are separate dated reads, not an atomic snapshot.

Deletion events retain the previous identity observation and old object UID.
Only verified same-cluster UID replacement establishes recreation, producing
separate discovery/deletion events. Denied or changed cluster identity cannot
establish an old deletion. Missing/invalid UID, GVK or scope remains unverified.
`--watch-backed` is refused with this option until cache original-age evidence
is available. A canceled/failed collection still uses existing command error
behavior; this is not the complete #599 failure envelope or whole-cycle meter.

See [polling identity example](../../examples/watch-collection-omissions/#polling-identity-opt-in-preview).

## Recorded inventory output schema (opt-in preview)

[recorded-inventory.v1.schema.json](schemas/recorded-inventory.v1.schema.json)
validates the existing full, summary and paged report data using Draft 2020-12.
Schema variants are mutually exclusive: summary omits resources; full requires
resources and forbids pagination; pages require pagination. Source hashes and
unknown capture-time/completeness sentinels are explicit. Unknown fields and
invented current-state/cluster fields are refused. Structural schema validity
alone does not prove count equality, cursor binding, ownership, original capture
age or inventory completeness; executable checks retain those boundaries.

The JSON Schema describes report data, not an advertised MCP `outputSchema`
under a newer protocol. Default full/summary MCP content remains text-only;
recorded pages retain their existing `structuredContent.data`. No older-protocol
negotiation or response bytes are changed. See the [executable example](../../examples/recorded-inventory/#output-schema-and-executable-budget-controls-214-candidate).

### StatefulSet image coverage (opt-in preview, #795)

`release check --check-running-image` also checks `apps/v1` StatefulSets.
The opt-in report adds `runningImage.workloads[].statefulSet`: UID, generation,
observed generation, desired replicas, start ordinal, current/update revision,
revision UID, owned pod count, complete and reason. Equal current/update revisions
alone are insufficient: the exact ControllerRevision must belong to this
StatefulSet UID and retain its current template, and each selected Pod must have
that controlling owner, revision label and a unique in-range ordinal. Every
intended regular container must be Running/Ready at its pinned digest.

Reads add one bounded selector-scoped pod LIST, one exact ControllerRevision GET
and a final StatefulSet GET to the reused live configuration read. The
reader therefore needs `list` on pods and `get` on `controllerrevisions.apps` in
the namespace; a role that suffices for Deployments reports `read-denied` for
StatefulSets without it. No continuation pages are fetched. The template
comparison is exact and is verified only for a ControllerRevision written by the
cluster's current Kubernetes version: a revision retained across a control-plane
upgrade is untested and may stay `statefulset-revision-template-unconfirmed`
until the next rollout. Caps, denied/missing evidence, stale generations, partitions,
old/foreign/terminating pods, zero desired population and changes during the
check stay UNKNOWN. Mutable tags and unresolved index/platform digests also stay
UNKNOWN. CLI, MCP/plugin and the release TUI use the same report. Watch/bot do not
schedule this check. DaemonSet/Job image coverage and independently verified OCI
index resolution remain separate work. The supplied
[StatefulSet fixture](../../examples/oci-release-check/image-statefulset.yaml)
is authored test input, not a deployment or application-success proof.

Each StatefulSet pod also retains `statefulSetName`, `statefulSetUID` and
`controllerRevision` from its observed controlling owner and revision label.
ASCII/Markdown and the release TUI display these same observed references;
foreign or stale references remain visible when coverage is unknown. A revision
record must carry the native template `"$patch": "replace"` shape; unsupported
patch semantics do not establish a matching template.

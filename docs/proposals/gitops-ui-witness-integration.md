# ConfigHub `/gitops` UI × `cub-scout` Witness Integration Proposal

- **Status:** Proposal (all offline and in-cluster witness payloads shipped in `cub-scout` [v3.3.0](../releases/v3.3.0.md); connected publishing gated on upstream ConfigHub `D6` agreement)
- **Refs:** `#1053` (`/gitops` UI incremental steps), `#600` (observed facts), `#591` (attestation / revision-claim coverage), `#597` (`ChangeWorkflow` / `ChangeOrder` prerequisites), `#889` (signed receipts), `#856` (Flux `gitops tree`)
- **Runnable offline demo:** [`examples/gitops-ui-witness/`](../../examples/gitops-ui-witness/README.md)

---

## Plain-English Summary (60-second read)

Right now, `hub.confighub.com/gitops` shows your GitOps trees (Argo CD, Flux Kustomization, Sveltos) and whether the controller reported **Synced / Healthy**, **Out of sync**, or **Degraded**.

Four things it cannot tell you yet — that `cub-scout` ([v3.3.0](../releases/v3.3.0.md)) already knows from the cluster:

1. **Did the new image actually reach running Pods?** A controller saying "Synced" does not always mean every Pod is running the new digest. `cub-scout` checks the actual running Pods directly.
2. **Why is a card "Out of sync"?** Right now the side pane shows your intended YAML and a link to Argo/Flux. `cub-scout` tells you *who* changed it (a human `kubectl` edit vs the controller vs an agent), *which field* changed, and whether Flux `suspend` or an Argo sync window is blocking the rollout.
3. **What else is running on that cluster?** `/gitops` currently sees Argo CD Applications, Flux Kustomizations, and Sveltos Profiles. `cub-scout` also sees Flux HelmReleases, Argo Rollouts, Helm, kro, Crossplane, and unmanaged workloads that are not in ConfigHub yet.
4. **Did this change land across every cluster (`dev` → `staging` → `prod`)?** `cub-scout` can produce a signed proof file per cluster and check all of them together in one command.

### Four small steps we can add to `/gitops` (in order of effort)

1. **Copy-paste verify command in the side pane (UI-only, zero backend work):** Show a ready-to-run `cub scout` command for the selected app/target so anyone debugging a yellow/red card can check the live cluster in one command.
2. **Show "why it's out of sync" in the side pane:** Display the 1-line summary from `cub-scout` (e.g., *"manual `kubectl` edit on `.spec.replicas`, Argo self-heal will revert"*).
3. **Show a Pod-verified check next to controller status:** Let clusters running `cub-scout` report whether the new image actually reached running Pods — and warn if the controller says green while Pods disagree or the report is stale.
4. **Show a fleet rollout bar across Targets:** Roll up per-cluster checks across `dev`, `staging`, and `prod` at the top of `/gitops`.

Everything on the `cub-scout` side is already built and shipped in [v3.3.0](../releases/v3.3.0.md) (30-second offline demo: `./examples/gitops-ui-witness/demo.sh`). The sections below give the exact technical contracts and JSON schemas for each step.

---

## 1. Executive Summary & Architectural Split

ConfigHub's `/gitops` view (`DeliveryPage`) and `cub-scout` solve two halves of the same Kubernetes delivery question without overlapping or competing:

| Dimension | ConfigHub `/gitops` (`DeliveryPage`) — **Top-Down Authority** | `cub-scout` — **Bottom-Up Read-Only Witness** |
|---|---|---|
| **Direction** | Top-down from intended state (`Space`, `Unit`, `Release`, `Target`) toward controllers | Bottom-up from live Kubernetes objects, `managedFields`, controller status, and running `Pod`s |
| **Current controller scope** | Argo CD `Application`, Flux `OCIRepository` / `Kustomization`, Sveltos `Profile` / `ClusterProfile` | Flux (`Kustomization` + `HelmRelease`), Argo CD `Application`, Argo Rollouts `Rollout`, Sveltos, Helm v3/v4, kro, Crossplane, Modelplane, plus unmanaged/native workloads |
| **Live status source** | `Release.LiveStatus` (controller-reported sync/health, owned by `argobot`) | Independent read-only cluster observation + signed `signed-receipt/v1` + in-toto v1 `https://confighub.com/attestations/landed/v1` |
| **Write authority** | ConfigHub owns intended state, `Release.LiveStatus`, and `ChangeWorkflow` decisions | **Strictly read-only.** Never modifies cluster state, never writes to `Release.LiveStatus` (`#641` stays rejected), never maintains a second fleet database (`#539` stays not-planned) |
| **Determinism** | Server-side state model | Deterministic, zero LLM, compact `<= 700` B `answer` envelopes, offline-verifiable Ed25519 receipts |

**Why bridging them matters:** A GitOps controller reporting `Synced` / `Ready` in `Release.LiveStatus` only proves what the controller believes it applied. It does not independently prove that running Pods converged on the pinned container digest, why an `Out of sync` or `Degraded` workload drifted (human `kubectl` edit vs controller vs coding agent), what else in the namespace will block or revert a fix, or whether shadow workloads outside the 3-controller `/gitops` scope are running in the same cluster.

Every witness payload referenced in this proposal is **already shipped in `cub-scout` v3.3.0** — including Flux `Kustomization`/`HelmRelease` `gitops tree` walking (`#1049`), multi-cluster `receipt verify-fleet --export-attestation` (`https://confighub.com/attestations/fleet-landed/v1`, `#1047`), and optional Ed25519 `--sign-key` / `--target-slug` witness signing on `bot` and `watch` (`#1050`) — and can be generated and verified completely offline today.

---

## 2. Non-Negotiable Boundaries

This integration preserves every `cub-scout` 3.x boundary (`docs/proposals/vision-3.x.md`):

1. **No writer conflict on `Release.LiveStatus`:** `argobot` remains the sole writer of `Release.LiveStatus` (`#641` remains rejected). `cub-scout` witness evidence is surfaced *alongside* `Release.LiveStatus` via CLI links, `G4` Release Attestations (`https://confighub.com/attestations/landed/v1`), or opt-in `observed`-labelled ConfigHub objects once upstream `D6` (`#600`) is agreed.
2. **Single-cluster witness, zero second fleet DB:** Each cluster runs its own strictly read-only `cub-scout` witness (`get`, `list`, `watch`). Fleet views aggregate signed receipts offline (`receipt verify-fleet`) or read per-Target attestations stored in ConfigHub (`#600`, `G4`).
3. **Exact Pod-image proof wording:** Whenever `cub-scout landed --verify-pod-images` is used for digest-level Pod verification, the command **must pin `--image <image@sha256:...>`** (or `--digest <sha256:...>` without `--image`). With `--revision` or `--unit-revision` alone, `--verify-pod-images` compares running Pods against the workload's own template images, so a matching mutable tag passes even if Pods run different digests.
4. **Honest degradation & untrusted text quarantine:** `incomplete` and `not-observable` states are never mapped to healthy/green. Verbatim cluster strings in `answer.basis[].quoted` and `answer.unknowns[].quoted` are rendered strictly as escaped data, never executed or interpolated as instructions.

---

## 3. Five Concrete Value-Adds for ConfigHub `/gitops`

### Value-Add 1: Side-Pane "Verify live (read-only)" CLI Commands (Zero Backend Change)

**Problem:** Operators inspecting a `Target` or `Release` in `DeliveryPage` often need to confirm what is actually running on the cluster before approving, promoting, or debugging. Today they drop to ad-hoc `kubectl` commands that return tens of kilobytes of raw YAML.

**Integration (Zero ConfigHub backend changes):** Add a copyable **"Verify live (read-only)"** section to the `DeliveryPage` Target/Release side-pane pre-filled from the selected Target context, namespace, workload, Git revision, and pinned image digest.

**Exact shipped CLI commands:**

```bash
# 1. Prove the revision and pinned container image digest reached running Pods
#    (pinned --image <image@sha256:...> is required for digest-level Pod proof;
#    without --image, Pods are compared against the workload's own template tag)
cub scout landed deploy/api -n payments \
  --revision 7c9e2a4f \
  --verify-pod-images \
  --image ghcr.io/acme/payments-api@sha256:4f8b9c2e1d3a5b7c9e0f1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d \
  --kube-context prod-east \
  --wait 60s \
  --format json

# 2. Explain ownership, lineage, and field-level manager attribution
cub scout explain deploy/api -n payments \
  --kube-context prod-east \
  --field-path .spec.template.spec.containers[name=\"api\"].image \
  --format json

# 3. Pre-write safety check with bounded dependency blast radius (<= 5 workloads)
cub scout before-write deploy/api -n payments \
  --kube-context prod-east \
  --include-blast-radius \
  --format json
```

*(Standalone binary form substitutes `cub-scout` for `cub scout`.)*

**Shipped JSON contract (`landed --format json`):**
- `target`: `{ "apiVersion", "kind", "name", "namespace" }`
- `anchor`: `{ "kind": "git-sha" | "oci-digest" | "unit-revision", "value" }`
- `owner`: detected controller (`argo`, `flux`, `helm`, `kro`, `crossplane`, `rollout`, etc.)
- `fingerprint`: stable hash for `<= 89` B `--if-unchanged <hash>` delta polls
- `answer`: standard `<= 700` B envelope with `state` in `{ "landed", "converging", "not-landed", "not-observable" }`, `reason`, `summary`, `observedAt`, `basis[]`, `unknowns[]`, `next[]`, `cost`

---

### Value-Add 2: Per-Target Witness Attestation Badge Next to `Release.LiveStatus`

**Problem:** `Release.LiveStatus` reflects what the GitOps controller reported (`Synced`, `Healthy`). A controller can report `Synced` while a Pod still runs an older digest behind a mutable tag, while an admission webhook mutated the Pod spec, or when the controller's status is stale.

**Integration:** Display an independent **Witness** badge beside `Release.LiveStatus` on each Target row in `DeliveryPage`, backed by `cub-scout receipt export-attestation` emitting an in-toto Statement v1 document with `predicateType: "https://confighub.com/attestations/landed/v1"`.

**Exact shipped CLI command:**

```bash
# Offline, read-only: verifies the Ed25519 signature against --pubkey (fails closed on tamper)
# and emits an in-toto Statement v1 document for ConfigHub G4 attestation ingestion
cub scout receipt export-attestation \
  --input ./receipts/prod-east.json \
  --pubkey ./fleet-pub.pem \
  --release rel-7c9e2a4f \
  -o ./attestations/prod-east.att.json
```

**Exact shipped JSON payload contract (`https://confighub.com/attestations/landed/v1`):**

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "prod-east/Deployment/payments/api",
      "digest": {
        "sha256": "b1061550535b0e2a04c60af605304f3de443308cb6eca6754cf6a15e5f3b88d2"
      }
    }
  ],
  "predicateType": "https://confighub.com/attestations/landed/v1",
  "predicate": {
    "cluster": "prod-east",
    "target": "Deployment/payments/api",
    "release": "rel-7c9e2a4f",
    "revision": "7c9e2a4f",
    "state": "landed",
    "observedAt": "2026-11-27T08:15:00Z",
    "signedAt": "2026-11-27T08:45:54Z",
    "keyId": "df41b88d81b29aa5",
    "payloadDigest": "sha256:b1061550535b0e2a04c60af605304f3de443308cb6eca6754cf6a15e5f3b88d2",
    "signatureAlgorithm": "ed25519",
    "verified": true
  }
}
```

**UI badge truth table (controller vs witness):**

| `Release.LiveStatus` | Witness `predicate.state` & freshness | `/gitops` UI Badge | Why this matters |
|---|---|---|---|
| `Synced` / `Healthy` | `landed`, `verified: true`, within freshness SLA | **Witness Verified** | Independent cryptographic proof that the workload and Pod images converged |
| `Synced` / `Healthy` | `not-landed` (or `verified: false`) | **Disagreement: Controller Synced, Witness Not Landed** | Catches mutable-tag drift, broken links, or tampered receipts immediately |
| `Synced` / `Healthy` | `landed`, `observedAt` older than freshness SLA | **Witness Stale** | Prevents treating historical observations as current truth (`#591`) |
| `Progressing` | `converging` | **Converging** | Rollout still in progress |
| Any | `not-observable` or no attestation | **Not Observed** | Honest omission — never rendered as green |

---

### Value-Add 3: `< 1 KB` `Out of sync` / `Degraded` Root-Cause Attribution

**Problem:** When `DeliveryPage` marks a resource `Out of sync` or `Degraded`, the operator still has to determine *who* touched the live field (`manual-edit` via `kubectl`, `controller-drift`, or a coding agent via `agent/<tool>[/<run>]`), whether Flux `suspend` or Argo `syncWindows` / `selfHeal` is blocking or reverting reconciliation, and whether a `PodDisruptionBudget` constrains disruption.

**Integration:** Surface `cub-scout before-write --format json` (and `explain --field-path --format json`) directly inside the `DeliveryPage` drift/degraded drawer, or consume `cub-scout bot` / `cub-scout watch` JSONL/webhook events (`examples/bot/consumer-contract.md`). Both `before-write` and `bot`/`watch` `answer` envelopes are CI-enforced at **`<= 700` bytes** (`< 1 KB`).

**Exact shipped CLI commands:**

```bash
# Single sub-KB read-only call combining ownership, deployer settings, field attribution, and PDBs
cub scout before-write deploy/api -n payments \
  --field-path .spec.replicas \
  --kube-context prod-east \
  --include-blast-radius \
  --format json
```

**Shipped JSON contract fields (`before-write --format json`):**

| Field | Type / Values | What `/gitops` renders |
|---|---|---|
| `mutationCause` | `"manual-edit"` \| `"controller-drift"` \| `"unknown"` | Root-cause chip on `Out of sync` / `Degraded` rows (derived from verified `managedFields` managers; interactive `kubectl-*` → `manual-edit`, expected GitOps controller → `controller-drift`, unrecognized → `unknown`) |
| `mutationManager` | string (e.g. `kubectl-patch`, `argocd-controller`, `agent/codex/run-42`) | Exact field manager string, including G5 `agent/<tool>[/<run>]` multi-agent writer attribution |
| `deployer.suspended` | `*bool` | Flux `Kustomization` / `HelmRelease` `spec.suspend` indicator |
| `deployer.autoSync`, `deployer.selfHeal`, `deployer.prune` | `*bool` | Argo CD automated sync & self-heal revert-risk indicators |
| `deployer.syncWindows[]` | `{ kind, schedule, duration, timeZone, manualSync }` | Active Argo CD `AppProject` sync-window blocks |
| `pdbs[]` | `{ name, minAvailable?, maxUnavailable?, disruptionsAllowed? }` | Matching namespace `PodDisruptionBudget` constraints |
| `blastRadius` | `{ affectedWorkloadsCount, affectedWorkloads[], truncated }` | Bounded dependency fan-out (capped at 5 workloads when `--include-blast-radius` is set) |
| `answer` | standard `<= 700` B envelope (`state`, `reason`, `summary`, `basis[]`, `unknowns[]`, `next[]`) | Compact machine-routable verdict and safe read-only follow-up commands |

---

### Value-Add 4: Bottom-Up Coverage Outside `/gitops`'s Current 3-Controller Scope

**Problem:** Today's `DeliveryPage` tracks Argo CD `Application`, Flux `OCIRepository` / `Kustomization`, and Sveltos `Profile` / `ClusterProfile`. Real production clusters frequently run additional controllers and unmanaged/shadow workloads in the same namespaces:
- **Flux `HelmRelease`** (chart reconciliation outside `Kustomization`)
- **Argo Rollouts (`argoproj.io/v1alpha1` `Rollout`)** (canary/blue-green progression; proven in real-cluster CI `rollouts-lane.sh`)
- **Helm v3 / v4** direct releases
- **kro** (`ResourceGraphDefinition` / instance ownership)
- **Crossplane** (claims / composite / composed resources)
- **Modelplane** (`modelplane.ai` / `infrastructure.modelplane.ai` ownership)
- **Unmanaged / orphan / native workloads** (no GitOps owner labels)

**Integration:** Use `cub-scout`'s bottom-up read-only discovery to populate an **"Outside `/gitops` Scope (Observed)"** tab or summary strip per Target without extending `DeliveryPage`'s top-down controller writers.

**Exact shipped CLI commands:**

```bash
# Full bottom-up ownership inventory (Flux HelmRelease, Argo Rollouts, Helm, kro, Crossplane, Modelplane, Native)
cub scout map list --kube-context prod-east --format json

# Unmanaged / orphan workloads only
cub scout map orphans --kube-context prod-east --format json

# Verify landing on an Argo Rollout (same uniform contract as Deployment/StatefulSet/DaemonSet)
cub scout landed ro/checkout -n payments \
  --revision 7c9e2a4f \
  --verify-pod-images \
  --image ghcr.io/acme/checkout@sha256:4f8b9c2e1d3a5b7c9e0f1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d \
  --kube-context prod-east \
  --format json

# Continuous read-only event stream for ops bots / UI ingestion (<= 700 B answer per event)
cub scout bot --kube-context prod-east --output-file /var/run/cub-scout/events.jsonl
```

---

### Value-Add 5: Multi-Target Promotion Proof Matrix (`dev → staging → prod-east → prod-west`)

**Problem:** Platform teams promoting a release across `dev → staging → prod-east → prod-west` need a single deterministic matrix proving that every required Target converged on the exact revision `R` with valid cryptographic signatures and fresh timestamps — and that any tampered, stale, missing, or mismatched Target fails closed.

**Integration:** Render a promotion proof matrix in `/gitops` backed by `cub-scout receipt verify-fleet --format json` (schema `fleet-receipt-verification/v1`). Each cluster produces its own signed `signed-receipt/v1` receipt (`landed --verify-pod-images --image <digest>` → `receipt sign`), and `receipt verify-fleet` aggregates them deterministically offline or inside a ConfigHub `ChangeWorkflow` gate (`#597`, `G4`).

**Exact shipped CLI command:**

```bash
cub scout receipt verify-fleet \
  --inputs ./receipts \
  --pubkey ./fleet-pub.pem \
  --revision 7c9e2a4f \
  --require-clusters dev,staging,prod-east,prod-west \
  --max-age 30m \
  --format json
```

**Exact shipped JSON contract (`fleet-receipt-verification/v1`):**
- `schemaVersion`: `"fleet-receipt-verification/v1"`
- `expectedRevision`: `"7c9e2a4f"`
- `requiredClusters`: `["dev", "prod-east", "prod-west", "staging"]`
- `summary`: `{ "total", "validSignatures", "invalidReceipts", "landed", "converging", "notLanded", "notObservable", "missingClusters?", "staleReceipts?", "revisionMismatch?" }`
- `clusters[]`: per-cluster `{ "cluster", "file", "valid", "state", "reason", "target", "revision", "revisionMatch", "observedAt", "signedAt", "keyId", "payloadDigest", "stale?", "missing?" }`
- `answer`: compact `<= 700` B envelope (`state: "landed"`, `reason: "fleet-landed"`, `summary: "4/4 clusters verified and landed"`)

**Fail-closed exit & state contract:**
- Exits `0` only when `answer.state == "landed"` (all required clusters present, valid Ed25519 signatures, exact revision match, and `landed`).
- Exits `1` on tampered payload (`fleet-signature-invalid`), wrong key (`fleet-signature-invalid`), revision mismatch (`fleet-revision-mismatch`), cluster `not-landed` (`fleet-not-landed`), missing cluster (`not-observable` / `fleet-missing-clusters`), or `converging` (`fleet-converging`).
- When `--max-age` is set, stale observations set `stale: true`, increment `summary.staleReceipts`, and append an `answer.unknowns[]` entry with `kind: "stale"`.

---

## 4. Phased Rollout Path

| Phase | Scope | ConfigHub Backend Changes | What Ships |
|---|---|---|---|
| **Phase 1 (Today — Zero Backend)** | Side-pane CLI commands (Value-Add 1) + offline CI/auditor promotion proof (Value-Add 5) | **None** | Copyable read-only `landed --verify-pod-images --image`, `explain`, `before-write --include-blast-radius` commands in `DeliveryPage`; offline `receipt verify-fleet` + `receipt export-attestation` demo (`examples/gitops-ui-witness/`). |
| **Phase 2 (Gated on `D6` / `#600`, `#591`)** | Per-Target Witness Badge (Value-Add 2) + `< 1 KB` Attribution Drawer (Value-Add 3) + Shadow Workload Strip (Value-Add 4) | Opt-in ingestion of `https://confighub.com/attestations/landed/v1` Release Attestations (`G4`) and/or `observed`-labelled ConfigHub Units | `DeliveryPage` renders Witness badge beside `Release.LiveStatus` (never overwriting `Release.LiveStatus`), `< 1 KB` root-cause chips, and bottom-up coverage for controllers outside the 3-controller scope. |
| **Phase 3 (Gated on `#597` `ChangeWorkflow`)** | Automated multi-Target promotion gates (Value-Add 5) | `ChangeWorkflow` prerequisite evaluation over `G4` attestations | `dev → staging → prod-east → prod-west` promotion gates require fresh, verified `https://confighub.com/attestations/landed/v1` attestations for prior stages before authorizing promotion. |

---

## 5. Offline Verification

All witness payloads documented above can be generated and verified completely offline with zero cluster access, zero network calls, and zero private keys:

```bash
go build -o ./cub-scout ./cmd/cub-scout
./examples/gitops-ui-witness/demo.sh
```

See [`examples/gitops-ui-witness/README.md`](../../examples/gitops-ui-witness/README.md) for the full walkthrough and field-level assertions.

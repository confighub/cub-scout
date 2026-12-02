# cub-scout vs Radar (Skyhook) for Kubernetes + GitOps Visibility

> Status: Living document. Last updated: 2026-12-02 (cub-scout v3.2.0; Radar / `skyhook-io/radar` facts read from its README and MCP docs on 2026-11-08 and 2026-11-13, not tested and not re-checked for this revision).

## Overview

[Radar](https://radarhq.io/) (open-source, `skyhook-io/radar`, Apache-2.0, Go,
one binary) is a general-purpose Kubernetes UI — a Lens / k9s / Headlamp / Freelens-class
console. It ships a live web UI, a desktop app, and an MCP server, runs from your
laptop with a kubeconfig or in-cluster via Helm, and — by default — **can act on the
cluster**: restart, scale, apply, drain, Helm lifecycle, GitOps sync, plus
AI-driven investigations that apply fixes on approval.

cub-scout is an independent, **strictly read-only** witness for GitOps and AI agents
that works across delivery controllers. It answers questions a live dashboard
structurally does not: who owns a resource, where each field's value came from,
whether a change will be reverted before it is made, whether an anchored revision
reached running Pods after it is made, and whether you can *prove* it.

The two are complementary, not substitutes. Radar is the broad operator console —
and the thing you reach for to *act*. cub-scout is the read-only provenance and
evidence layer — the first stop to *diagnose* what diverged and *who* caused it, to
check a change before it is made and verify it after, and to produce a verifiable
artifact, all without touching the cluster. They overlap only at the edges:
cluster/GitOps visibility and a read-only MCP surface for agents.

## The one-line difference

Radar answers **"what's broken in my cluster right now — and do you want me to fix it?"**
cub-scout answers **"who owns this, where did each field's value come from, will a change
stick and did it land — and can I prove it, without touching anything?"**

## Current comparison

| Capability | Radar (Skyhook) | cub-scout |
|-----------|-----------------|-----------|
| Category | General-purpose K8s UI / operator console | Strictly read-only witness: ownership, provenance, delivery evidence |
| Primary interface | Web UI (live via SSE), desktop app, kubectl plugin | CLI + TUI + JSON + MCP (no web UI) |
| Cluster writes | **Yes, by default** — restart, scale, set-image, apply, node drain; Helm upgrade/rollback/uninstall; GitOps sync/suspend/resume/reconcile/rollback | **None** — read-only by construction (`Get`/`List`/`Watch` only) |
| Read-only mode | Opt-in: `/mcp-readonly`, `--mcp-read-only`, `--disable-exec`, `--disable-helm-write` (UI writes still possible) | The only mode; enforced in CI + static grep + runtime filter |
| Before a write | Performs the write (UI or MCP write tools); no pre-write check in the docs read | `before-write` (< 1 KB): owner, live field value, writer contention, revert risk (Flux `suspend`, Argo `syncWindows` / `selfHeal`), PDBs, optional `--include-blast-radius`; writes nothing |
| Did the change reach running Pods? | GitOps sync / health state and live Pods; no check against an expected revision in the docs read | `landed --verify-pod-images --image <image@sha256:…>`: each running Pod's `imageID` checked against the pinned digest; `not-landed` when a Pod is not on it, even if Flux or Argo CD reports `Synced` / `Ready`. Without `--image`, Pods are compared with the workload's own template images, so a matching tag passes |
| AI | AI investigations via your agent CLI (Claude Code / Codex / Cursor / OpenCode); applies fixes on approval | None — deterministic, no AI/ML in ownership logic |
| MCP | On by default; `/mcp` (full, incl. write tools) + `/mcp-readonly` | `mcp serve` — read-only-by-construction tool catalog, including `before_write`, `landed` and `graph_blast_radius` |
| Per-field change cause | Not modeled | `manual-edit` vs `controller-drift` vs `unknown`, from `managedFields` |
| Provenance (where a value came from) | App grouping via Helm / Argo / Flux / label / name evidence | per-field `gitSource` (repo + `file:line`) and ConfigHub `bindingSource` |
| Source-of-truth comparison | GitOps sync state + field drift vs the GitOps source | `compare source-truth` across 9 declared delivery strategies: what ConfigHub records, what the controller reports and what runs, with what was and was not compared stated |
| Intended vs rendered vs running | Resource compare + GitOps source-vs-live diff | `compare three-way` — DRY/WET/LIVE (connected) or standalone DRY-vs-LIVE from rendered YAML (`--dry-from`, #479) — plus `compare drift --file` and set-level `compare object-set` |
| Verifiable evidence | None — live dashboard (Radar Cloud retains ~30 days of history) | `receipt verify` → fingerprinted in-toto Statement v1, CI-gateable + chainable; offline Ed25519 `receipt sign` / `verify`, in-toto v1 `receipt export-attestation`, multi-cluster `receipt verify-fleet` |
| Cluster audit / checks | 44 best-practice checks | `scan` — 46 patterns (+ confighub-scan 3,513 catalog) + `doctor` summary |
| Topology | Live resource graph with real-time traffic (Hubble / Istio / Caretta / Beyla) | `graph export` / `trace` ownership lineage and `graph blast-radius` (no live traffic) |
| Metrics / cost | Prometheus metrics, OpenCost / Kubecost, Karpenter capacity | Out of scope |
| Controllers covered | Argo CD, Flux, Helm (+ Argo Rollouts, Flagger, Argo Workflows) | Argo CD, Argo Rollouts, Flux, Sveltos, Modelplane, Helm, Terraform, Crossplane (experimental), kro, ConfigHub, native |
| For AI agents | MCP designed for token cost (minified resources, deduplicated events, error-filtered logs); read and write tools; its own study reports diagnosis about 3x faster than raw kubectl | Read-only MCP; every tool has a declared catalog size; 13 commands and event streams carry an `answer` block (state, reason, whose word each claim rests on, what is not known, next read, read cost) under CI-enforced byte ceilings — answers 99.78% smaller than raw Kubernetes objects across 24 measured questions, ~89-byte `--if-unchanged` delta polls. Eval harness exists; no published agent benchmark yet |
| Offline / air-gapped | Live cluster connection; no offline replay in the docs read | Sanitized `snapshot` (Secret data and Pod env stripped); `--recording` evaluates `landed`, `trace`, `doctor`, `before-write` and `graph blast-radius` with no cluster access |
| In-cluster process | Helm install serves the shared UI + MCP | `bot` — a read-only observation producer feeding an approved sink; never deploys or triggers sync |
| Pod logs / exec / terminals | Yes (`exec_pod`, pod terminals) | Out of scope (read-only metadata) |
| Multi-cluster / fleet | Radar Cloud (free ≤ 3 clusters; alerts, fleet views, 30-day history) | Offline `receipt verify-fleet` promotion proof across named clusters; connected mode via ConfigHub for governed comparison and `history` |
| Works with no account | Yes — OSS binary, kubeconfig only | Yes — fully offline, kubectl context only; ConfigHub optional |
| Distribution | `curl \| sh`, brew, krew, PowerShell, desktop app, Helm in-cluster | `cub` plugin (primary), brew, krew, `go install`, kubectl plugin; a container image is published, but anonymous pulls are not yet a verified install route (#520) |
| License / stack | Apache-2.0, Go, single binary (~4.1k★) | Open source, Go, single binary |
| Access requirements | kubeconfig (OSS); RBAC + OIDC/proxy for shared in-cluster | kubectl context only |

## Where cub-scout wins today

These are differentiators that are **structurally out of reach for a live
dashboard**, not just things cub-scout also happens to do:

1. **"Synced" is not proof your code is running.** Radar shows the controller's sync and
   health state and the live Pods. `landed` takes the revision, digest or unit revision
   you expected and checks whether it reached the workload — Deployments, StatefulSets,
   DaemonSets, Jobs, CronJobs and Argo Rollouts under Flux, Argo CD, Helm, kro or
   Crossplane. With `--verify-pod-images` and a pinned `--image <image@sha256:…>`, it
   reads each running Pod's `status.containerStatuses[].imageID` and returns `not-landed`
   when a Pod is not on that digest, even if the controller reports `Synced` / `Ready`.
   Without `--image`, Pods are compared with the workload's own template images, so a
   matching tag passes. `--wait` polls read-only for a bounded time (at most 5 minutes).

2. **Know what a write will meet before it happens.** Radar performs the action.
   `before-write` answers in under 1 KB what the action would run into: the live field
   value, who else writes it (`managedFields`, including `agent/<tool>` writers), whether
   Flux `suspend` or Argo `syncWindows` / `selfHeal` would revert it, matching
   PodDisruptionBudgets and, with `--include-blast-radius`, what depends on it. It writes
   nothing, so a person or an agent can check first and then act with any tool.

3. **Who changed a field — human vs controller.** Radar shows live state and GitOps
   sync status; it does not attribute a divergent field to a *writer*. cub-scout reads
   `managedFields` and classifies each field as `manual-edit` (a `kubectl-*` writer),
   `controller-drift` (the controller itself), or `unknown`. That turns a noisy
   "out of sync" into "a human patched prod outside Git" vs "ignore it, the controller
   is mid-reconcile." (`pkg/agent/field_ownership.go`)

4. **Intended vs rendered vs running.** Radar can diff a GitOps *source* against live.
   It has no concept of a governed *intended* state that exists before rendering.
   `compare three-way` compares DRY (intended) / WET (rendered) / LIVE (running), so it
   catches render-time faults and drift that a source-vs-live diff cannot separate.
   DRY-vs-LIVE also runs standalone — no ConfigHub — when you pass rendered YAML via
   `compare three-way --dry-from` (#479); connected mode adds the governed WET stage.

5. **A comparison that says what it compared.** "Synced" means "the target revision
   was applied". `compare source-truth` takes a declared delivery strategy
   (`git-argo`, `helm-flux`, `oci-flux`, … nine in all) and sets three things side by
   side: what ConfigHub records, what the controller reports, and what runs. Its
   `answer` gives a state (`agreed`, `not-agreed`, `incomplete`, `not-observable`),
   a reason that names what was compared, and a list of what was not: under a
   ConfigHub OCI strategy, for example, revisions are compared and the digest is
   not, and the answer says so every time. It does not look for manual edits;
   that is `explain` and the receipt predicates. (`pkg/agent/source_truth.go`)

6. **"Has anyone touched this since the freeze?"** The `no-manual-edits-since` receipt
   predicate reads `managedFields` timestamps to assert that no interactive writer
   touched a resource after a cutoff — a question a live view has no way to answer.

7. **Signed, portable evidence.** A dashboard view is true-right-now and then gone
   (Radar Cloud retains ~30 days of history, but as data, not a verifiable claim).
   `receipt verify` wraps the verdict + evidence into a fingerprinted in-toto Statement
   you hand to a CI gate, an auditor, or an AI agent a year later — and they recompute
   the SHA-256 (over RFC 8785 canonical JSON) to confirm nothing was edited. Receipts
   chain, so each link re-verifies the one before it. Receipts and `landed` results can
   be signed offline with Ed25519 (`receipt sign` / `verify`) and exported as standard
   in-toto v1 attestations (`receipt export-attestation`), and `receipt verify-fleet`
   checks that one revision reached every required cluster — fail-closed, with no
   network or cluster calls.

8. **Read-only by guarantee, not by configuration.** Radar *can* be constrained
   (`/mcp-readonly`, `--mcp-read-only`, `--disable-exec`, `--disable-helm-write`), but
   its default surface — and its UI — write to the cluster. cub-scout *cannot* write at
   all: observation uses only `Get`/`List`/`Watch`, even `suggest-remedy` only
   describes a fix, and the in-cluster `bot` produces observations without deploying or
   triggering sync. The guarantee is enforced three ways (a CI gate, a static grep over
   receipt sources, and a runtime filter that strips mutating next-steps).

9. **Cross-controller provenance in one model.** Argo Rollouts, Sveltos, Modelplane,
   Terraform, Crossplane, kro, and ConfigHub are covered alongside Argo / Flux / Helm,
   with a single ownership model and a verified manager-string enumeration — so "is this
   Argo or Helm, and what owns the CRD under it?" is answered immediately in
   mixed-controller shops. (`pkg/agent/manager_strings.go`)

10. **Deterministic, citable automation.** `--format json` on most commands plus a
    read-only MCP catalog whose answers carry attribution — so an agent gets
    provenance-attributed, receipt-backed reads it can *cite*, not just correlated reads.
    Thirteen commands and event streams carry an `answer` block that says whose word
    each claim rests on (a controller's report, or the object's own metadata), what it
    could not establish and what its reads cost; answers stay small under CI-enforced
    byte ceilings, and sanitized snapshots let the same checks run air-gapped.

## Where Radar still wins

cub-scout is read-only and narrow by design. For these, Radar (or another console) is
the right tool:

1. **A real web UI + desktop app** — a shared screen a whole team can look at. cub-scout
   is CLI / TUI / JSON / MCP only.
2. **Writes and remediation** — restart, scale, apply, drain, Helm lifecycle, and GitOps
   sync/suspend/resume/rollback from the UI or MCP. cub-scout checks a change before and
   verifies it after, but will not make it.
3. **AI investigations that apply fixes** — LLM root-cause plus apply-on-approval.
   cub-scout *describes* a remedy (`suggest-remedy`) but never runs it.
4. **Breadth of live observability** — real-time traffic topology (Hubble / Istio /
   Caretta / Beyla), Prometheus metrics, cost (OpenCost / Kubecost), Karpenter capacity,
   TLS-cert expiry, network-path diagnosis, image-filesystem inspection, RBAC views.
   All out of scope for cub-scout.
5. **Pod logs, exec, and terminals** — cub-scout reads metadata only.
6. **Maturity and adoption** — a polished, widely adopted project (~4.1k★), a desktop
   app, and a hosted Cloud with alerts, fleet views, and shared history.
7. **An agent that has to find and fix a fault.** Radar's MCP server was designed
   around token cost, covers health, topology, events, logs and traffic, and can act.
   It publishes a number from its own study (about 3x faster than raw kubectl).
   cub-scout answers a narrower set of questions (ownership, delivery, provenance,
   whether a change will stick or has landed), cannot act, and has published no agent
   benchmark: its [eval harness](../../evals/README.md) exists and published results
   come next. Its measured answer sizes are in [answer-sizes.md](answer-sizes.md);
   nobody has run the two on the same questions.

## Gaps still open

| Gap | Why it matters | Status |
|-----|----------------|--------|
| Comparing against Helm / Kustomize sources | `compare three-way --dry-from` (#479, v2.4.0) and `compare object-set --dry-from` take **rendered** YAML; a plain-YAML checkout works as-is, and `--source-path` maps each mismatch back to `file:line` (raw YAML only) | cub-scout does not render: run `helm template` / `kustomize build` first and pass the output to `--dry-from` |
| No shared / web view | Teams want one screen to look at together — a real draw of Radar's UI | Out of scope today (CLI / TUI / JSON / MCP) |
| Live metrics / traffic / cost | Breadth Radar has and cub-scout intentionally lacks | Out of scope — cub-scout is not an observability console |
| Image-reference search | "Where is this image running?" when all you have is an image reference | Not available: `release check --check-running-image` needs a literal OCI configuration bundle, controller and target |
| Published agent benchmark | Radar publishes a speed number for agents; cub-scout publishes answer sizes, not agent outcomes | Eval harness exists; published results come next |

Closed since the previous revision: **receipt signing** — offline Ed25519
`receipt sign` / `verify` shipped in v3.1.0, and in-toto v1
`receipt export-attestation` in v3.2.0.

## When to use which

cub-scout is the read-only first stop for diagnosis, ownership, drift cause, and proof:

```
# cluster-wide health: what's broken?
cub-scout doctor
# why? (events, conditions, owner, sync state)
cub-scout explain deploy/app -n ns
# where from? (Git source, owner chain, secrets)
cub-scout trace deploy/app -n ns
# does live still match the source of truth?
cub-scout compare source-truth deploy/app -n ns --strategy git-argo
# prove it — portable, tamper-evident
cub-scout receipt verify deploy/app -n ns --strategy git-argo
```

Around a change — made by a person, a CI job, an agent, or Radar — it checks before
and verifies after:

```
# before: owner, writer contention, revert risk, PDBs, blast radius
cub-scout before-write deploy/app -n ns --field-path .spec.replicas \
  --include-blast-radius --format json
# after: did the revision land, with running Pods on the pinned digest?
cub-scout landed deploy/app -n ns --revision <sha> --verify-pod-images \
  --image <image@sha256:…> --wait 60s --format json > landed.json
# sign the evidence offline (Ed25519)
cub-scout receipt sign --input landed.json --key priv.pem -o receipts/prod.signed.json
# did the same revision land on every required cluster?
cub-scout receipt verify-fleet --inputs ./receipts --pubkey pub.pem \
  --revision <sha> --require-clusters dev,staging,prod
```

Reach for Radar when you want a **web console a team can share**, to **take an action**
(restart, scale, Helm, GitOps sync/rollback), **live metrics / traffic / cost**, or
**pod logs / exec**. Everything about *who owns this, where each field came from,
whether a change will stick and whether it landed, whether live matches the source of
truth, and verifiable evidence of it* is answerable from cub-scout — read-only,
offline-capable, and across every controller.

The two compose: both read from the same kubeconfig and both expose a read-only MCP
surface. An agent can take Radar's correlated reads and cub-scout's
provenance-attributed, receipt-backed reads of the same cluster side by side — and when
it acts through Radar, use `before-write` and `landed` to check the change first and
verify it after.

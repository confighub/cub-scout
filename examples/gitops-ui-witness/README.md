# ConfigHub `/gitops` UI Witness Integration (Offline Demo)

This self-contained, strictly offline demo shows the exact witness payloads
`cub-scout` already produces today to complement ConfigHub's top-down `/gitops`
(`DeliveryPage`) view — with zero cluster access, zero network calls, zero LLM,
and zero private keys.

Full integration proposal:
[`docs/proposals/gitops-ui-witness-integration.md`](../../docs/proposals/gitops-ui-witness-integration.md)

## What `cub-scout` Already Produces Today

1. **Per-Target in-toto v1 Witness Attestations (`receipt export-attestation`):**
   - Verifies each cluster's `signed-receipt/v1` Ed25519 signature against
     `examples/fleet-promotion-proof/test-pub.pem` (fails closed on tamper).
   - Emits an in-toto Statement v1 JSON document (`_type: "https://in-toto.io/Statement/v1"`,
     `predicateType: "https://confighub.com/attestations/landed/v1"`) ready to
     render beside `Release.LiveStatus` in `/gitops` or ingest as a ConfigHub
     `G4` Release Attestation (`#600`, `#591`).
2. **Multi-Target Promotion Proof Matrix (`receipt verify-fleet`):**
   - Aggregates the four signed cluster receipts (`dev`, `staging`, `prod-east`,
     `prod-west`) at revision `7c9e2a4f` into `fleet-receipt-verification/v1`
     with a compact `<= 700` B `answer` envelope (`answer.state: "landed"`,
     `answer.reason: "fleet-landed"`).
3. **Read-Only Live Verification & `< 1 KB` Drift Attribution (Side-Pane CLI):**
   - `cub scout landed deploy/api -n payments --revision 7c9e2a4f --verify-pod-images --image <image@sha256:...> --kube-context <cluster> --format json`
     *(Digest-level Pod verification requires a pinned `--image <image@sha256:...>`;
     without `--image`, Pods are compared against the workload's own template
     images so a matching tag passes.)*
   - `cub scout explain deploy/api -n payments --kube-context <cluster> --format json`
   - `cub scout before-write deploy/api -n payments --kube-context <cluster> --include-blast-radius --format json`

## Quick Start

From the repository root:

```bash
go build -o ./cub-scout ./cmd/cub-scout
./examples/gitops-ui-witness/demo.sh
```

Or pass an explicit binary path via `CUB_SCOUT_BIN`:

```bash
CUB_SCOUT_BIN=./cub-scout ./examples/gitops-ui-witness/demo.sh
```

## What `demo.sh` Verifies

1. Runs `cub-scout receipt verify-fleet --format json` offline against
   [`examples/fleet-promotion-proof/receipts`](../fleet-promotion-proof/receipts)
   and [`examples/fleet-promotion-proof/test-pub.pem`](../fleet-promotion-proof/test-pub.pem),
   writing the verified JSON into a temporary directory and asserting:
   - `schemaVersion == "fleet-receipt-verification/v1"`
   - `answer.state == "landed"`
2. Runs `cub-scout receipt export-attestation --pubkey ... --release rel-7c9e2a4f`
   for each of the 4 clusters (`dev`, `staging`, `prod-east`, `prod-west`),
   writing each in-toto Statement v1 JSON document into the temporary directory
   and asserting:
   - `_type == "https://in-toto.io/Statement/v1"`
   - `predicateType == "https://confighub.com/attestations/landed/v1"`
   - `predicate.state == "landed"`
   - `predicate.verified == true`
   - `predicate.revision == "7c9e2a4f"`
3. Confirms fail-closed tamper rejection: mutates a temporary copy of
   `prod-west.json` without re-signing and asserts `receipt export-attestation --pubkey`
   exits non-zero and writes no attestation file.

## Deterministic Unit Test

```bash
go test -v ./test/unit -run TestGitOpsUIWitness
```

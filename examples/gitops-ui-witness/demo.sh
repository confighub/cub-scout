#!/usr/bin/env bash
# Offline ConfigHub /gitops UI witness payload demo.
#
# Runs completely offline (zero cluster access, zero network calls, zero LLM)
# against examples/fleet-promotion-proof/ and emits verified JSON witness
# payloads into a temporary directory:
#   1. receipt verify-fleet --format json -> asserts answer.state == "landed"
#   2. receipt export-attestation --pubkey ... for dev, staging, prod-east, prod-west
#      -> asserts _type == "https://in-toto.io/Statement/v1",
#         predicateType == "https://confighub.com/attestations/landed/v1",
#         predicate.state == "landed", predicate.verified == true
#   3. Fail-closed tamper check on a mutated copy of prod-west.json -> non-zero exit,
#      no attestation file written.
#
# Refs #600, #591, #597

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

CUB_SCOUT_BIN="${CUB_SCOUT_BIN:-./cub-scout}"
if [[ ! -x "$CUB_SCOUT_BIN" ]]; then
  if [[ -x "${REPO_ROOT}/cub-scout" ]]; then
    CUB_SCOUT_BIN="${REPO_ROOT}/cub-scout"
  else
    echo "ERROR: cub-scout binary not found or not executable at: ${CUB_SCOUT_BIN}" >&2
    echo "Build it first with: go build -o ./cub-scout ./cmd/cub-scout" >&2
    exit 1
  fi
fi

FIXTURES_DIR="${REPO_ROOT}/examples/fleet-promotion-proof"
RECEIPTS_DIR="${FIXTURES_DIR}/receipts"
PUBKEY="${FIXTURES_DIR}/test-pub.pem"
EXPECTED_REVISION="7c9e2a4f"
RELEASE_ID="rel-7c9e2a4f"
CLUSTERS=("dev" "staging" "prod-east" "prod-west")
REQUIRED_CLUSTERS="dev,staging,prod-east,prod-west"

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

json_field() {
  local json_file="$1"
  local expr="$2"
  if command -v jq >/dev/null 2>&1; then
    jq -r "${expr} // empty" "$json_file"
  elif command -v python3 >/dev/null 2>&1; then
    python3 - "$json_file" "$expr" <<'PY'
import json, sys
with open(sys.argv[1], "r", encoding="utf-8") as f:
    doc = json.load(f)
path = [p for p in sys.argv[2].lstrip(".").split(".") if p]
cur = doc
for p in path:
    if isinstance(cur, dict) and p in cur:
        cur = cur[p]
    else:
        cur = None
        break
if cur is None:
    print("")
elif isinstance(cur, bool):
    print("true" if cur else "false")
else:
    print(cur)
PY
  else
    echo "ERROR: jq or python3 is required to assert JSON fields" >&2
    exit 1
  fi
}

assert_eq() {
  local label="$1"
  local actual="$2"
  local expected="$3"
  if [[ "$actual" != "$expected" ]]; then
    echo "ERROR: ${label}: expected '${expected}', got '${actual:-<empty>}'" >&2
    exit 1
  fi
}

echo "==> 1. Multi-Target promotion proof matrix (receipt verify-fleet)..."
FLEET_JSON="${TMP_DIR}/fleet-verify.json"
"$CUB_SCOUT_BIN" receipt verify-fleet \
  --inputs "$RECEIPTS_DIR" \
  --pubkey "$PUBKEY" \
  --revision "$EXPECTED_REVISION" \
  --require-clusters "$REQUIRED_CLUSTERS" \
  --format json > "$FLEET_JSON"

assert_eq "fleet schemaVersion" "$(json_field "$FLEET_JSON" '.schemaVersion')" "fleet-receipt-verification/v1"
assert_eq "fleet answer.state" "$(json_field "$FLEET_JSON" '.answer.state')" "landed"
assert_eq "fleet answer.reason" "$(json_field "$FLEET_JSON" '.answer.reason')" "fleet-landed"
assert_eq "fleet summary.landed" "$(json_field "$FLEET_JSON" '.summary.landed')" "4"

echo "    verified: schemaVersion=fleet-receipt-verification/v1 answer.state=landed (4/4 clusters)"

echo "==> 2. Per-Target in-toto v1 witness attestations (receipt export-attestation)..."
for cluster in "${CLUSTERS[@]}"; do
  ATT_JSON="${TMP_DIR}/${cluster}.attestation.json"
  "$CUB_SCOUT_BIN" receipt export-attestation \
    --input "${RECEIPTS_DIR}/${cluster}.json" \
    --pubkey "$PUBKEY" \
    --release "$RELEASE_ID" \
    -o "$ATT_JSON"

  assert_eq "${cluster} _type" "$(json_field "$ATT_JSON" '._type')" "https://in-toto.io/Statement/v1"
  assert_eq "${cluster} predicateType" "$(json_field "$ATT_JSON" '.predicateType')" "https://confighub.com/attestations/landed/v1"
  assert_eq "${cluster} predicate.cluster" "$(json_field "$ATT_JSON" '.predicate.cluster')" "$cluster"
  assert_eq "${cluster} predicate.release" "$(json_field "$ATT_JSON" '.predicate.release')" "$RELEASE_ID"
  assert_eq "${cluster} predicate.revision" "$(json_field "$ATT_JSON" '.predicate.revision')" "$EXPECTED_REVISION"
  assert_eq "${cluster} predicate.state" "$(json_field "$ATT_JSON" '.predicate.state')" "landed"
  assert_eq "${cluster} predicate.verified" "$(json_field "$ATT_JSON" '.predicate.verified')" "true"

  echo "    exported: ${cluster} -> _type=https://in-toto.io/Statement/v1 predicateType=https://confighub.com/attestations/landed/v1 state=landed verified=true"
done

echo "==> 3. Verifying fail-closed rejection on a tampered receipt..."
TAMPERED_RECEIPT="${TMP_DIR}/prod-west.tampered.json"
sed 's/Deployment\/api converged on the requested git-sha\./Deployment\/api forged summary./g' \
  "${RECEIPTS_DIR}/prod-west.json" > "$TAMPERED_RECEIPT"
if cmp -s "${RECEIPTS_DIR}/prod-west.json" "$TAMPERED_RECEIPT"; then
  echo "ERROR: failed to mutate temporary prod-west.json copy for tamper check" >&2
  exit 1
fi

TAMPERED_OUT="${TMP_DIR}/prod-west.tampered.attestation.json"
tamper_rc=0
"$CUB_SCOUT_BIN" receipt export-attestation \
  --input "$TAMPERED_RECEIPT" \
  --pubkey "$PUBKEY" \
  --release "$RELEASE_ID" \
  -o "$TAMPERED_OUT" >/dev/null 2>&1 || tamper_rc=$?

if [[ "$tamper_rc" -eq 0 ]]; then
  echo "ERROR: expected non-zero exit when exporting attestation from tampered receipt" >&2
  exit 1
fi
if [[ -e "$TAMPERED_OUT" ]]; then
  echo "ERROR: fail-closed violation: attestation output file was written for tampered receipt" >&2
  exit 1
fi

echo "PASS: /gitops UI witness demo verified (4/4 in-toto v1 attestations + fleet matrix landed; tampered receipt failed closed, exit ${tamper_rc})"

// Copyright (C) ConfigHub, Inc.
// SPDX-License-Identifier: MIT

package unit

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type gitopsWitnessAttestationStatement struct {
	Type          string `json:"_type"`
	PredicateType string `json:"predicateType"`
	Subject       []struct {
		Name   string            `json:"name"`
		Digest map[string]string `json:"digest"`
	} `json:"subject"`
	Predicate struct {
		Cluster            string `json:"cluster"`
		Target             string `json:"target"`
		Release            string `json:"release"`
		Revision           string `json:"revision"`
		State              string `json:"state"`
		ObservedAt         string `json:"observedAt"`
		SignedAt           string `json:"signedAt"`
		KeyID              string `json:"keyId"`
		PayloadDigest      string `json:"payloadDigest"`
		SignatureAlgorithm string `json:"signatureAlgorithm"`
		Verified           bool   `json:"verified"`
	} `json:"predicate"`
}

func buildCubScoutForGitOpsUIWitnessTest(t *testing.T, repoRoot string) string {
	t.Helper()
	binPath := filepath.Join(t.TempDir(), "cub-scout")
	cmd := exec.Command("go", "build", "-o", binPath, "./cmd/cub-scout")
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "go build failed:\n%s", string(out))
	return binPath
}

func TestGitOpsUIWitness_DemoScriptRunsOfflineAndPasses(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)

	binPath := buildCubScoutForGitOpsUIWitnessTest(t, repoRoot)
	scriptPath := filepath.Join(repoRoot, "examples", "gitops-ui-witness", "demo.sh")

	info, err := os.Stat(scriptPath)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&0o111, "examples/gitops-ui-witness/demo.sh must be executable")

	cmd := exec.Command("bash", scriptPath)
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "CUB_SCOUT_BIN="+binPath)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "examples/gitops-ui-witness/demo.sh failed:\n%s", string(out))
	require.Contains(t, string(out), "answer.state=landed")
	require.Contains(t, string(out), "predicateType=https://confighub.com/attestations/landed/v1")
	require.Contains(t, string(out), "PASS: /gitops UI witness demo verified")
}

func TestGitOpsUIWitness_ExportAttestationAndVerifyFleetSchemas(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)

	binPath := buildCubScoutForGitOpsUIWitnessTest(t, repoRoot)
	fixturesDir := filepath.Join(repoRoot, "examples", "fleet-promotion-proof")
	receiptsDir := filepath.Join(fixturesDir, "receipts")
	pubKeyPath := filepath.Join(fixturesDir, "test-pub.pem")

	// 1. Export attestation for dev receipt and verify exact in-toto v1 schema fields.
	attOutPath := filepath.Join(t.TempDir(), "dev.attestation.json")
	attCmd := exec.Command(
		binPath, "receipt", "export-attestation",
		"--input", filepath.Join(receiptsDir, "dev.json"),
		"--pubkey", pubKeyPath,
		"--release", "rel-7c9e2a4f",
		"-o", attOutPath,
	)
	attCmd.Dir = repoRoot
	attOut, err := attCmd.CombinedOutput()
	require.NoError(t, err, "receipt export-attestation failed:\n%s", string(attOut))

	rawAtt, err := os.ReadFile(attOutPath)
	require.NoError(t, err)

	var stmt gitopsWitnessAttestationStatement
	require.NoError(t, json.Unmarshal(rawAtt, &stmt), "unmarshal attestation json:\n%s", string(rawAtt))
	require.Equal(t, "https://in-toto.io/Statement/v1", stmt.Type)
	require.Equal(t, "https://confighub.com/attestations/landed/v1", stmt.PredicateType)
	require.Len(t, stmt.Subject, 1)
	require.Equal(t, "dev/Deployment/payments/api", stmt.Subject[0].Name)
	require.NotEmpty(t, stmt.Subject[0].Digest["sha256"])
	require.Equal(t, "dev", stmt.Predicate.Cluster)
	require.Equal(t, "rel-7c9e2a4f", stmt.Predicate.Release)
	require.Equal(t, "7c9e2a4f", stmt.Predicate.Revision)
	require.Equal(t, "landed", stmt.Predicate.State)
	require.Equal(t, "ed25519", stmt.Predicate.SignatureAlgorithm)
	require.True(t, stmt.Predicate.Verified)

	// 2. Verify fleet matrix output has answer.state == "landed".
	fleetCmd := exec.Command(
		binPath, "receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubKeyPath,
		"--revision", "7c9e2a4f",
		"--require-clusters", "dev,staging,prod-east,prod-west",
		"--format", "json",
	)
	fleetCmd.Dir = repoRoot
	fleetOut, err := fleetCmd.CombinedOutput()
	require.NoError(t, err, "receipt verify-fleet failed:\n%s", string(fleetOut))

	var fleetRes fleetVerifyJSONOutput
	require.NoError(t, json.Unmarshal(fleetOut, &fleetRes))
	require.Equal(t, "fleet-receipt-verification/v1", fleetRes.SchemaVersion)

	var fleetAns fleetVerifyAnswerEnvelope
	require.NoError(t, json.Unmarshal(fleetRes.Answer, &fleetAns))
	require.Equal(t, "landed", fleetAns.State)
	require.Equal(t, "fleet-landed", fleetAns.Reason)
}

func TestGitOpsUIWitness_ProposalAndDemoReadOnlyNoPrivateKeys(t *testing.T) {
	repoRoot, err := filepath.Abs(filepath.Join("..", ".."))
	require.NoError(t, err)

	proposalPath := filepath.Join(repoRoot, "docs", "proposals", "gitops-ui-witness-integration.md")
	exampleDir := filepath.Join(repoRoot, "examples", "gitops-ui-witness")

	proposalBytes, err := os.ReadFile(proposalPath)
	require.NoError(t, err)
	proposal := string(proposalBytes)

	// Verify all 5 value-adds, PR #1046 accuracy wording, and exact contract identifiers.
	for _, required := range []string{
		"DeliveryPage",
		"Release.LiveStatus",
		"--verify-pod-images",
		"--image",
		"before-write",
		"--include-blast-radius",
		"https://in-toto.io/Statement/v1",
		"https://confighub.com/attestations/landed/v1",
		"manual-edit",
		"controller-drift",
		"agent/",
		"syncWindows",
		"selfHeal",
		"HelmRelease",
		"Argo Rollouts",
		"Crossplane",
		"Modelplane",
		"receipt verify-fleet",
		"dev",
		"staging",
		"prod-east",
		"prod-west",
	} {
		require.Contains(t, proposal, required, "proposal missing required element %q", required)
	}

	// Ensure no private key material or write commands exist in proposal or demo directory.
	filesToCheck := []string{proposalPath}
	err = filepath.WalkDir(exampleDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		filesToCheck = append(filesToCheck, path)
		return nil
	})
	require.NoError(t, err)

	forbiddenWrites := []string{
		"kubectl apply",
		"kubectl patch",
		"kubectl delete",
		"kubectl create",
		"kubectl replace",
		"kubectl edit",
	}

	for _, path := range filesToCheck {
		raw, rErr := os.ReadFile(path)
		require.NoError(t, rErr)
		content := string(raw)
		require.NotContains(t, content, "PRIVATE KEY", "private key material must never be committed: %s", path)
		lower := strings.ToLower(content)
		for _, forbidden := range forbiddenWrites {
			require.NotContains(t, lower, forbidden, "%s must remain strictly read-only (found %q)", path, forbidden)
		}
	}
}

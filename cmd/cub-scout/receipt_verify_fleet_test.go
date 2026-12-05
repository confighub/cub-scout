// Copyright (C) ConfigHub, Inc.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/confighub/cub-scout/v3/internal/mapsvc"
	"github.com/confighub/cub-scout/v3/pkg/agent"
)

func resetReceiptVerifyFleetFlags(t *testing.T) {
	t.Helper()
	origNow := receiptVerifyFleetNow
	t.Cleanup(func() {
		receiptVerifyFleetInputs = nil
		receiptVerifyFleetPubKey = ""
		receiptVerifyFleetRevision = ""
		receiptVerifyFleetRequireClusters = nil
		receiptVerifyFleetMaxAge = 0
		receiptVerifyFleetFormat = "ascii"
		receiptVerifyFleetExportAttestation = ""
		receiptVerifyFleetNow = origNow
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		rootCmd.SetArgs(nil)
	})
	receiptVerifyFleetInputs = nil
	receiptVerifyFleetPubKey = ""
	receiptVerifyFleetRevision = ""
	receiptVerifyFleetRequireClusters = nil
	receiptVerifyFleetMaxAge = 0
	receiptVerifyFleetFormat = "ascii"
	receiptVerifyFleetExportAttestation = ""
}

func writeSignedLandedReceipt(t *testing.T, dir, filename, cluster, revision, state string, observedAt time.Time, privPEM []byte) string {
	t.Helper()
	payload := map[string]interface{}{
		"context": cluster,
		"target": map[string]interface{}{
			"kind":      "Deployment",
			"namespace": "prod",
			"name":      "api",
		},
		"anchor": map[string]interface{}{
			"kind":  "git-sha",
			"value": revision,
		},
		"answer": map[string]interface{}{
			"state":      state,
			"reason":     "test-" + state,
			"summary":    cluster + " is " + state,
			"observedAt": observedAt.UTC().Format(time.RFC3339),
			"cluster": map[string]interface{}{
				"context":  cluster,
				"idSource": "not-read",
			},
		},
	}
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	env, err := agent.SignReceiptAt(rawPayload, privPEM, observedAt)
	if err != nil {
		t.Fatalf("SignReceiptAt: %v", err)
	}
	rawEnv, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		t.Fatalf("marshal signed envelope: %v", err)
	}
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, rawEnv, 0o644); err != nil {
		t.Fatalf("write signed receipt %s: %v", fullPath, err)
	}
	return fullPath
}

func TestReceiptVerifyFleet_FourClusterAllLanded_Pass(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	receiptsDir := filepath.Join(tmp, "receipts")
	if err := os.MkdirAll(receiptsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
		t.Fatal(err)
	}

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	clusters := []string{"dev", "staging", "prod-east", "prod-west"}
	for _, c := range clusters {
		writeSignedLandedReceipt(t, receiptsDir, c+".signed.json", c, "a1b2c3d", agent.LandingStateLanded, fixedNow.Add(-2*time.Minute), privPEM)
	}

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--revision", "a1b2c3d",
		"--require-clusters", "dev,staging,prod-east,prod-west",
		"--max-age", "10m",
		"--format", "json",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("expected exit 0 on 4-cluster all-landed fleet, got err=%v\nout=%s", err, out.String())
	}

	var res fleetReceiptVerificationOutput
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal fleet json: %v\nraw: %s", err, out.String())
	}
	if res.Answer == nil {
		t.Fatal("expected non-nil answer envelope")
	}
	if res.Answer.State != agent.LandingStateLanded {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateLanded)
	}
	if res.Summary.Total != 4 || res.Summary.Landed != 4 || res.Summary.ValidSignatures != 4 {
		t.Errorf("unexpected summary counts: %+v", res.Summary)
	}
	if len(res.Answer.Unknowns) != 0 {
		t.Errorf("expected 0 unknowns, got %+v", res.Answer.Unknowns)
	}

	// Compact answer envelope byte ceiling check (<= 700 bytes).
	ansBytes, err := json.Marshal(res.Answer)
	if err != nil {
		t.Fatalf("marshal answer: %v", err)
	}
	if len(ansBytes) > 700 {
		t.Errorf("answer envelope is %d bytes, exceeds 700-byte ceiling: %s", len(ansBytes), string(ansBytes))
	}
}

func TestReceiptVerifyFleet_PartialRolloutConverging(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	_ = os.WriteFile(pubPath, pubPEM, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	receiptsDir := filepath.Join(tmp, "receipts")
	_ = os.MkdirAll(receiptsDir, 0o755)
	writeSignedLandedReceipt(t, receiptsDir, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "staging.signed.json", "staging", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "prod-east.signed.json", "prod-east", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "prod-west.signed.json", "prod-west", "a1b2c3d", agent.LandingStateConverging, fixedNow, privPEM)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--format", "json",
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit when prod-west is converging")
	}
	var ec interface{ ExitCode() int }
	if !errors.As(err, &ec) || ec.ExitCode() != 1 {
		t.Errorf("expected exit code 1, got err=%v", err)
	}

	var res fleetReceiptVerificationOutput
	if uErr := json.Unmarshal(out.Bytes(), &res); uErr != nil {
		t.Fatalf("unmarshal fleet json: %v", uErr)
	}
	if res.Answer.State != agent.LandingStateConverging {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateConverging)
	}
	if res.Summary.Converging != 1 || res.Summary.Landed != 3 {
		t.Errorf("unexpected summary: %+v", res.Summary)
	}
}

func TestReceiptVerifyFleet_TamperedPayload_FailsClosed(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	_ = os.WriteFile(pubPath, pubPEM, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	receiptsDir := filepath.Join(tmp, "receipts")
	_ = os.MkdirAll(receiptsDir, 0o755)
	writeSignedLandedReceipt(t, receiptsDir, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "staging.signed.json", "staging", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "prod-east.signed.json", "prod-east", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	tamperedPath := writeSignedLandedReceipt(t, receiptsDir, "prod-west.signed.json", "prod-west", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)

	// Tamper with prod-west payload after signing.
	raw, _ := os.ReadFile(tamperedPath)
	var env agent.SignedReceiptEnvelope
	_ = json.Unmarshal(raw, &env)
	env.Payload = json.RawMessage(`{"context":"prod-west","answer":{"state":"landed","summary":"forged"}}`)
	tamperedBytes, _ := json.MarshalIndent(env, "", "  ")
	_ = os.WriteFile(tamperedPath, tamperedBytes, 0o644)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--format", "json",
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit on tampered receipt")
	}
	var ec interface{ ExitCode() int }
	if !errors.As(err, &ec) || ec.ExitCode() != 1 {
		t.Errorf("expected exit code 1, got err=%v", err)
	}

	var res fleetReceiptVerificationOutput
	if uErr := json.Unmarshal(out.Bytes(), &res); uErr != nil {
		t.Fatalf("unmarshal fleet json: %v", uErr)
	}
	if res.Answer.State != agent.LandingStateNotLanded {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateNotLanded)
	}
	if res.Summary.InvalidReceipts != 1 || res.Summary.ValidSignatures != 3 {
		t.Errorf("unexpected summary: %+v", res.Summary)
	}
}

func TestReceiptVerifyFleet_WrongPubKey_FailsClosed(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	priv1, _, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	_, pub2, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pub2Path := filepath.Join(tmp, "wrong-pub.pem")
	_ = os.WriteFile(pub2Path, pub2, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, priv1)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1,
		"--pubkey", pub2Path,
		"--format", "json",
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit with wrong public key")
	}
	var res fleetReceiptVerificationOutput
	if uErr := json.Unmarshal(out.Bytes(), &res); uErr != nil {
		t.Fatalf("unmarshal fleet json: %v", uErr)
	}
	if res.Answer.State != agent.LandingStateNotLanded {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateNotLanded)
	}
	if res.Summary.InvalidReceipts != 1 {
		t.Errorf("expected 1 invalid receipt, got %+v", res.Summary)
	}
}

func TestReceiptVerifyFleet_MissingRequiredCluster_NotObservable(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	_ = os.WriteFile(pubPath, pubPEM, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	f2 := writeSignedLandedReceipt(t, tmp, "staging.signed.json", "staging", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1 + "," + f2,
		"--pubkey", pubPath,
		"--require-clusters", "dev,staging,prod-east",
		"--format", "json",
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit when required cluster prod-east is missing")
	}

	var res fleetReceiptVerificationOutput
	if uErr := json.Unmarshal(out.Bytes(), &res); uErr != nil {
		t.Fatalf("unmarshal fleet json: %v", uErr)
	}
	if res.Answer.State != agent.LandingStateNotObservable {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateNotObservable)
	}
	if res.Summary.MissingClusters != 1 {
		t.Errorf("expected MissingClusters=1, got %+v", res.Summary)
	}
	foundUnknown := false
	for _, u := range res.Answer.Unknowns {
		if u.Kind == mapsvc.UnknownNotObservable && strings.Contains(u.What, "prod-east") {
			foundUnknown = true
		}
	}
	if !foundUnknown {
		t.Errorf("expected explicit not-observable unknown for prod-east, got %+v", res.Answer.Unknowns)
	}
}

func TestReceiptVerifyFleet_RevisionMismatch_NotLanded(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	_ = os.WriteFile(pubPath, pubPEM, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	f2 := writeSignedLandedReceipt(t, tmp, "prod.signed.json", "prod", "9999999", agent.LandingStateLanded, fixedNow, privPEM)

	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1,
		"--inputs", f2,
		"--pubkey", pubPath,
		"--revision", "a1b2c3d",
		"--format", "json",
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit on revision mismatch")
	}

	var res fleetReceiptVerificationOutput
	if uErr := json.Unmarshal(out.Bytes(), &res); uErr != nil {
		t.Fatalf("unmarshal fleet json: %v", uErr)
	}
	if res.Answer.State != agent.LandingStateNotLanded {
		t.Errorf("answer.state = %q, want %q", res.Answer.State, agent.LandingStateNotLanded)
	}
	if res.Summary.RevisionMismatch != 1 {
		t.Errorf("expected RevisionMismatch=1, got %+v", res.Summary)
	}
}

func TestReceiptVerifyFleet_MaxAgeFlagsStaleUnknown_AndASCIIOutput(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	_ = os.WriteFile(pubPath, pubPEM, 0o644)

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow.Add(-2*time.Hour), privPEM)

	var jsonOut bytes.Buffer
	rootCmd.SetOut(&jsonOut)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1,
		"--pubkey", pubPath,
		"--max-age", "30m",
		"--format", "json",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var res fleetReceiptVerificationOutput
	if err := json.Unmarshal(jsonOut.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal json: %v", err)
	}
	if res.Summary.StaleReceipts != 1 {
		t.Errorf("expected StaleReceipts=1, got %+v", res.Summary)
	}
	foundStale := false
	for _, u := range res.Answer.Unknowns {
		if u.Kind == mapsvc.UnknownStale {
			foundStale = true
		}
	}
	if !foundStale {
		t.Errorf("expected explicit stale unknown, got %+v", res.Answer.Unknowns)
	}

	// Verify compact answer envelope byte ceiling even with a stale unknown.
	ansBytes, err := json.Marshal(res.Answer)
	if err != nil {
		t.Fatalf("marshal answer: %v", err)
	}
	if len(ansBytes) > 700 {
		t.Errorf("answer envelope with stale unknown is %d bytes, exceeds 700-byte ceiling: %s", len(ansBytes), string(ansBytes))
	}

	// Verify ASCII rendering works cleanly too.
	resetReceiptVerifyFleetFlags(t)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }
	var asciiOut bytes.Buffer
	rootCmd.SetOut(&asciiOut)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1,
		"--pubkey", pubPath,
		"--max-age", "30m",
		"--format", "ascii",
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("ascii verify-fleet failed: %v", err)
	}
	if !strings.Contains(asciiOut.String(), "FLEET VERIFY: landed") || !strings.Contains(asciiOut.String(), "[STALE]") {
		t.Errorf("unexpected ascii output:\n%s", asciiOut.String())
	}
}

func TestReceiptVerifyFleet_ExportAttestation_FourClusterAllLanded(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	receiptsDir := filepath.Join(tmp, "receipts")
	if err := os.MkdirAll(receiptsDir, 0o755); err != nil {
		t.Fatal(err)
	}

	privPEM, pubPEM, keyID, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
		t.Fatal(err)
	}

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	observedAt := fixedNow.Add(-2 * time.Minute)
	clusters := []string{"prod-west", "dev", "staging", "prod-east"}
	wantHexBySubject := make(map[string]string, len(clusters))
	for _, c := range clusters {
		p := writeSignedLandedReceipt(t, receiptsDir, c+".signed.json", c, "a1b2c3d", agent.LandingStateLanded, observedAt, privPEM)
		rawEnv, rErr := os.ReadFile(p)
		if rErr != nil {
			t.Fatal(rErr)
		}
		var env agent.SignedReceiptEnvelope
		if uErr := json.Unmarshal(rawEnv, &env); uErr != nil {
			t.Fatal(uErr)
		}
		wantHexBySubject[c+"/Deployment/prod/api"] = strings.TrimPrefix(env.PayloadDigest, "sha256:")
	}

	attPath := filepath.Join(tmp, "out", "fleet.att.json")
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--revision", "a1b2c3d",
		"--require-clusters", "prod-west,dev,staging,prod-east",
		"--max-age", "10m",
		"--format", "json",
		"--export-attestation", attPath,
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("expected exit 0 on 4-cluster all-landed fleet with --export-attestation, got err=%v\nout=%s", err, out.String())
	}

	var res fleetReceiptVerificationOutput
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("unmarshal fleet json: %v", err)
	}
	ansBytes, err := json.Marshal(res.Answer)
	if err != nil {
		t.Fatalf("marshal answer: %v", err)
	}
	if len(ansBytes) > 700 {
		t.Errorf("answer envelope is %d bytes, exceeds 700-byte ceiling: %s", len(ansBytes), string(ansBytes))
	}

	rawAtt, err := os.ReadFile(attPath)
	if err != nil {
		t.Fatalf("read exported attestation %s: %v", attPath, err)
	}
	var stmt fleetLandedAttestationStatement
	if err := json.Unmarshal(rawAtt, &stmt); err != nil {
		t.Fatalf("unmarshal exported attestation: %v\nraw:\n%s", err, string(rawAtt))
	}

	if stmt.Type != agent.StatementType {
		t.Errorf("_type = %q, want %q", stmt.Type, agent.StatementType)
	}
	if stmt.PredicateType != fleetLandedAttestationPredicateType {
		t.Errorf("predicateType = %q, want %q", stmt.PredicateType, fleetLandedAttestationPredicateType)
	}

	wantSubjectNames := []string{
		"dev/Deployment/prod/api",
		"prod-east/Deployment/prod/api",
		"prod-west/Deployment/prod/api",
		"staging/Deployment/prod/api",
	}
	if len(stmt.Subject) != len(wantSubjectNames) {
		t.Fatalf("len(subject) = %d, want %d", len(stmt.Subject), len(wantSubjectNames))
	}
	for i, wantName := range wantSubjectNames {
		if stmt.Subject[i].Name != wantName {
			t.Errorf("subject[%d].name = %q, want %q", i, stmt.Subject[i].Name, wantName)
		}
		if gotHex := stmt.Subject[i].Digest["sha256"]; gotHex != wantHexBySubject[wantName] {
			t.Errorf("subject[%d].digest.sha256 = %q, want %q", i, gotHex, wantHexBySubject[wantName])
		}
	}

	p := stmt.Predicate
	if p.Revision != "a1b2c3d" {
		t.Errorf("predicate.revision = %q, want %q", p.Revision, "a1b2c3d")
	}
	if p.State != agent.LandingStateLanded {
		t.Errorf("predicate.state = %q, want %q", p.State, agent.LandingStateLanded)
	}
	if len(p.MissingClusters) != 0 {
		t.Errorf("predicate.missingClusters = %v, want empty", p.MissingClusters)
	}
	wantClusters := []string{"dev", "prod-east", "prod-west", "staging"}
	if len(p.RequiredClusters) != len(wantClusters) {
		t.Fatalf("predicate.requiredClusters = %v, want %v", p.RequiredClusters, wantClusters)
	}
	if len(p.Clusters) != len(wantClusters) {
		t.Fatalf("len(predicate.clusters) = %d, want %d", len(p.Clusters), len(wantClusters))
	}
	for i, wantCluster := range wantClusters {
		c := p.Clusters[i]
		if c.Cluster != wantCluster {
			t.Errorf("predicate.clusters[%d].cluster = %q, want %q", i, c.Cluster, wantCluster)
		}
		if c.Target != "Deployment/prod/api" {
			t.Errorf("predicate.clusters[%d].target = %q, want %q", i, c.Target, "Deployment/prod/api")
		}
		if c.Revision != "a1b2c3d" {
			t.Errorf("predicate.clusters[%d].revision = %q, want %q", i, c.Revision, "a1b2c3d")
		}
		if c.State != agent.LandingStateLanded {
			t.Errorf("predicate.clusters[%d].state = %q, want %q", i, c.State, agent.LandingStateLanded)
		}
		if !c.Verified {
			t.Errorf("predicate.clusters[%d].verified = false, want true", i)
		}
		if c.Stale {
			t.Errorf("predicate.clusters[%d].stale = true, want false", i)
		}
		if c.KeyID != keyID {
			t.Errorf("predicate.clusters[%d].keyId = %q, want %q", i, c.KeyID, keyID)
		}
		if c.ObservedAt != observedAt.Format(time.RFC3339) {
			t.Errorf("predicate.clusters[%d].observedAt = %q, want %q", i, c.ObservedAt, observedAt.Format(time.RFC3339))
		}
		if !strings.HasPrefix(c.PayloadDigest, "sha256:") {
			t.Errorf("predicate.clusters[%d].payloadDigest = %q, want sha256: prefix", i, c.PayloadDigest)
		}
	}

	// Second run produces byte-identical attestation output.
	attPath2 := filepath.Join(tmp, "out", "fleet2.att.json")
	resetReceiptVerifyFleetFlags(t)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }
	var out2 bytes.Buffer
	rootCmd.SetOut(&out2)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--revision", "a1b2c3d",
		"--require-clusters", "dev,staging,prod-east,prod-west",
		"--max-age", "10m",
		"--format", "json",
		"--export-attestation", attPath2,
	})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("second run failed: %v", err)
	}
	rawAtt2, err := os.ReadFile(attPath2)
	if err != nil {
		t.Fatalf("read second exported attestation: %v", err)
	}
	if !bytes.Equal(rawAtt, rawAtt2) {
		t.Errorf("exported fleet attestation is not deterministic:\nrun1:\n%s\nrun2:\n%s", string(rawAtt), string(rawAtt2))
	}
}

func TestReceiptVerifyFleet_ExportAttestation_PartialRolloutConverging(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
		t.Fatal(err)
	}

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	receiptsDir := filepath.Join(tmp, "receipts")
	if err := os.MkdirAll(receiptsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeSignedLandedReceipt(t, receiptsDir, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "staging.signed.json", "staging", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "prod-east.signed.json", "prod-east", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	writeSignedLandedReceipt(t, receiptsDir, "prod-west.signed.json", "prod-west", "a1b2c3d", agent.LandingStateConverging, fixedNow, privPEM)

	attPath := filepath.Join(tmp, "converging.att.json")
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", receiptsDir,
		"--pubkey", pubPath,
		"--format", "json",
		"--export-attestation", attPath,
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit when prod-west is converging")
	}
	var ec interface{ ExitCode() int }
	if !errors.As(err, &ec) || ec.ExitCode() != 1 {
		t.Errorf("expected exit code 1, got err=%v", err)
	}

	rawAtt, err := os.ReadFile(attPath)
	if err != nil {
		t.Fatalf("expected honest attestation file to be written when all signatures are valid: %v", err)
	}
	var stmt fleetLandedAttestationStatement
	if err := json.Unmarshal(rawAtt, &stmt); err != nil {
		t.Fatalf("unmarshal attestation: %v\nraw:\n%s", err, string(rawAtt))
	}
	if stmt.Type != agent.StatementType {
		t.Errorf("_type = %q, want %q", stmt.Type, agent.StatementType)
	}
	if stmt.PredicateType != fleetLandedAttestationPredicateType {
		t.Errorf("predicateType = %q, want %q", stmt.PredicateType, fleetLandedAttestationPredicateType)
	}
	if stmt.Predicate.State != agent.LandingStateConverging {
		t.Errorf("predicate.state = %q, want %q", stmt.Predicate.State, agent.LandingStateConverging)
	}
	if len(stmt.Subject) != 4 {
		t.Errorf("len(subject) = %d, want 4", len(stmt.Subject))
	}
	foundProdWest := false
	for _, c := range stmt.Predicate.Clusters {
		if !c.Verified {
			t.Errorf("expected all signed clusters verified=true, got false for %s", c.Cluster)
		}
		if c.Cluster == "prod-west" {
			foundProdWest = true
			if c.State != agent.LandingStateConverging {
				t.Errorf("prod-west state = %q, want %q", c.State, agent.LandingStateConverging)
			}
		}
	}
	if !foundProdWest {
		t.Errorf("missing prod-west in predicate.clusters: %+v", stmt.Predicate.Clusters)
	}
}

func TestReceiptVerifyFleet_ExportAttestation_MissingRequiredCluster(t *testing.T) {
	resetReceiptVerifyFleetFlags(t)
	tmp := t.TempDir()
	privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubPath := filepath.Join(tmp, "pub.pem")
	if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
		t.Fatal(err)
	}

	fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	receiptVerifyFleetNow = func() time.Time { return fixedNow }

	f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
	f2 := writeSignedLandedReceipt(t, tmp, "staging.signed.json", "staging", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)

	attPath := filepath.Join(tmp, "missing-cluster.att.json")
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetArgs([]string{
		"receipt", "verify-fleet",
		"--inputs", f1 + "," + f2,
		"--pubkey", pubPath,
		"--require-clusters", "dev,staging,prod-east",
		"--format", "json",
		"--export-attestation", attPath,
	})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatal("expected non-zero exit when required cluster prod-east is missing")
	}

	rawAtt, err := os.ReadFile(attPath)
	if err != nil {
		t.Fatalf("expected honest attestation file to be written when all provided signatures are valid: %v", err)
	}
	var stmt fleetLandedAttestationStatement
	if err := json.Unmarshal(rawAtt, &stmt); err != nil {
		t.Fatalf("unmarshal attestation: %v", err)
	}
	if stmt.Predicate.State != agent.LandingStateNotObservable {
		t.Errorf("predicate.state = %q, want %q", stmt.Predicate.State, agent.LandingStateNotObservable)
	}
	if len(stmt.Subject) != 2 {
		t.Errorf("len(subject) = %d, want 2 verified subjects", len(stmt.Subject))
	}
	if len(stmt.Predicate.MissingClusters) != 1 || stmt.Predicate.MissingClusters[0] != "prod-east" {
		t.Errorf("predicate.missingClusters = %v, want [prod-east]", stmt.Predicate.MissingClusters)
	}
}

func TestReceiptVerifyFleet_ExportAttestation_TamperedAndWrongPubKey_FailsClosed(t *testing.T) {
	t.Run("tampered_payload", func(t *testing.T) {
		resetReceiptVerifyFleetFlags(t)
		tmp := t.TempDir()
		privPEM, pubPEM, _, err := agent.GenerateEd25519KeyPair()
		if err != nil {
			t.Fatal(err)
		}
		pubPath := filepath.Join(tmp, "pub.pem")
		if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
			t.Fatal(err)
		}

		fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
		receiptVerifyFleetNow = func() time.Time { return fixedNow }

		receiptsDir := filepath.Join(tmp, "receipts")
		if err := os.MkdirAll(receiptsDir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeSignedLandedReceipt(t, receiptsDir, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)
		tamperedPath := writeSignedLandedReceipt(t, receiptsDir, "prod-west.signed.json", "prod-west", "a1b2c3d", agent.LandingStateLanded, fixedNow, privPEM)

		raw, err := os.ReadFile(tamperedPath)
		if err != nil {
			t.Fatal(err)
		}
		var env agent.SignedReceiptEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			t.Fatal(err)
		}
		env.Payload = json.RawMessage(`{"context":"prod-west","answer":{"state":"landed","summary":"forged"}}`)
		tamperedBytes, err := json.MarshalIndent(env, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(tamperedPath, tamperedBytes, 0o644); err != nil {
			t.Fatal(err)
		}

		attPath := filepath.Join(tmp, "tampered.att.json")
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{
			"receipt", "verify-fleet",
			"--inputs", receiptsDir,
			"--pubkey", pubPath,
			"--format", "json",
			"--export-attestation", attPath,
		})
		err = rootCmd.Execute()
		if err == nil {
			t.Fatal("expected non-zero exit on tampered receipt")
		}
		if _, statErr := os.Stat(attPath); !os.IsNotExist(statErr) {
			t.Errorf("expected attestation file %s NOT to be created on tampered receipt", attPath)
		}
	})

	t.Run("wrong_pubkey", func(t *testing.T) {
		resetReceiptVerifyFleetFlags(t)
		tmp := t.TempDir()
		priv1, _, _, err := agent.GenerateEd25519KeyPair()
		if err != nil {
			t.Fatal(err)
		}
		_, pub2, _, err := agent.GenerateEd25519KeyPair()
		if err != nil {
			t.Fatal(err)
		}
		pub2Path := filepath.Join(tmp, "wrong-pub.pem")
		if err := os.WriteFile(pub2Path, pub2, 0o644); err != nil {
			t.Fatal(err)
		}

		fixedNow := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
		receiptVerifyFleetNow = func() time.Time { return fixedNow }

		f1 := writeSignedLandedReceipt(t, tmp, "dev.signed.json", "dev", "a1b2c3d", agent.LandingStateLanded, fixedNow, priv1)
		attPath := filepath.Join(tmp, "wrong-key.att.json")

		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{
			"receipt", "verify-fleet",
			"--inputs", f1,
			"--pubkey", pub2Path,
			"--format", "json",
			"--export-attestation", attPath,
		})
		err = rootCmd.Execute()
		if err == nil {
			t.Fatal("expected non-zero exit with wrong public key")
		}
		if _, statErr := os.Stat(attPath); !os.IsNotExist(statErr) {
			t.Errorf("expected attestation file %s NOT to be created with wrong public key", attPath)
		}
	})

	t.Run("malformed_json", func(t *testing.T) {
		resetReceiptVerifyFleetFlags(t)
		tmp := t.TempDir()
		_, pubPEM, _, err := agent.GenerateEd25519KeyPair()
		if err != nil {
			t.Fatal(err)
		}
		pubPath := filepath.Join(tmp, "pub.pem")
		if err := os.WriteFile(pubPath, pubPEM, 0o644); err != nil {
			t.Fatal(err)
		}

		badPath := filepath.Join(tmp, "bad.signed.json")
		if err := os.WriteFile(badPath, []byte(`{not valid json`), 0o644); err != nil {
			t.Fatal(err)
		}
		attPath := filepath.Join(tmp, "malformed.att.json")

		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetArgs([]string{
			"receipt", "verify-fleet",
			"--inputs", badPath,
			"--pubkey", pubPath,
			"--format", "json",
			"--export-attestation", attPath,
		})
		err = rootCmd.Execute()
		if err == nil {
			t.Fatal("expected non-zero exit on malformed receipt JSON")
		}
		if _, statErr := os.Stat(attPath); !os.IsNotExist(statErr) {
			t.Errorf("expected attestation file %s NOT to be created on malformed JSON", attPath)
		}
	})
}

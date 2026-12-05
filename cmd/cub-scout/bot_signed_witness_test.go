// Copyright (C) ConfigHub, Inc.
// SPDX-License-Identifier: MIT

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/confighub/cub-scout/v3/internal/mapsvc"
	"github.com/confighub/cub-scout/v3/pkg/agent"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

func testSignedWitnessStatement() *agent.Statement {
	return &agent.Statement{
		Type:          agent.StatementType,
		PredicateType: agent.PredicateTypeReceiptV1,
		Subject: []agent.Subject{
			{
				Name:   "k8s://cluster/prod/Deployment/payments",
				Digest: map[string]string{"sha256": strings.Repeat("a", 64)},
			},
		},
		Predicate: agent.Predicate{
			Version:       agent.PredicateVersion,
			Claim:         "applied matches spec",
			PredicateName: string(agent.PredicateAppliedMatchesSpec),
			Verdict:       agent.VerdictWATCH,
			Scope: agent.Scope{
				Kind:      "Deployment",
				Name:      "payments",
				Namespace: "prod",
			},
			Verifier: agent.Verifier{
				Tool:    "cub-scout",
				Version: "test",
			},
			VerifiedAt:        "2026-12-05T19:00:00Z",
			Omissions:         []agent.Omission{},
			InputAttestations: []agent.AttestationRef{},
		},
	}
}

func TestBotSignedWitness_SignsAttachedReceiptAndTagsTargetSlug(t *testing.T) {
	restore := overrideWatchDeps(t)
	defer restore()
	priorCap := watchReceiptBatchCap
	defer func() { watchReceiptBatchCap = priorCap }()
	priorBuildReceipt := watchBuildReceiptForEventFn
	defer func() { watchBuildReceiptForEventFn = priorBuildReceipt }()

	privPEM, pubPEM, keyID, err := agent.GenerateEd25519KeyPair()
	require.NoError(t, err)
	_, wrongPubPEM, _, err := agent.GenerateEd25519KeyPair()
	require.NoError(t, err)

	tmpDir := t.TempDir()
	privPath := filepath.Join(tmpDir, "witness-priv.pem")
	require.NoError(t, os.WriteFile(privPath, privPEM, 0o600))
	outputPath := filepath.Join(tmpDir, "signed-witness.jsonl")

	watchBuildConfig = func() (*rest.Config, error) {
		return &rest.Config{Host: "https://example.invalid"}, nil
	}
	watchCollectState = func(ctx context.Context, dynClient dynamic.Interface, namespace string) (watchState, error) {
		return watchState{
			context:   "prod-east",
			namespace: namespace,
			entriesByID: map[string]MapEntry{
				"id-1": {
					ID:        "id-1",
					Namespace: "prod",
					Kind:      "Deployment",
					Name:      "payments",
					Owner:     "Flux",
					Status:    "Ready",
				},
			},
			findings: map[string]watchFinding{
				"f1": {
					Key:       "f1",
					Category:  "DRIFT",
					Severity:  "warning",
					Kind:      "Deployment",
					Name:      "payments",
					Namespace: "prod",
					Message:   "replicas drifted from 3 to 1",
				},
			},
			omissions: []mapsvc.CollectionOmission{
				{
					APIVersion: "apps/v1",
					Resource:   "statefulsets",
					Namespace:  "prod",
					Reason:     "forbidden",
				},
			},
		}, nil
	}
	watchEventNow = func() time.Time {
		return time.Date(2026, 12, 5, 19, 0, 0, 0, time.UTC)
	}
	watchBuildReceiptForEventFn = func(ctx context.Context, event watchEvent, dynClient dynamic.Interface, connected bool) (*agent.Statement, error) {
		return testSignedWitnessStatement(), nil
	}

	cmd := &cobra.Command{Use: "bot"}
	cmd.SetContext(context.Background())

	err = runWatchWithOptions(cmd, watchOptions{
		OutputFile:          outputPath,
		Interval:            time.Second,
		Namespace:           "prod",
		Once:                true,
		MaxQueuedEvents:     100,
		EmitReceiptOn:       "drift.detected",
		EmitReceiptBatchCap: 10,
		SignKey:             privPath,
		TargetSlug:          "prod-east/payments",
		CommandName:         "cub-scout bot",
	})
	require.NoError(t, err)

	raw, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	require.GreaterOrEqual(t, len(lines), 4)

	sawDrift := false
	for _, line := range lines {
		var rawMap map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(line), &rawMap))

		// TargetSlug is attached to every event when configured.
		var slug string
		require.Contains(t, rawMap, "targetSlug")
		require.NoError(t, json.Unmarshal(rawMap["targetSlug"], &slug))
		require.Equal(t, "prod-east/payments", slug)

		// Answer envelope remains strictly within the 700-byte ceiling.
		ansRaw, hasAnswer := rawMap["answer"]
		require.True(t, hasAnswer)
		require.LessOrEqual(t, len(ansRaw), watchAnswerByteCeiling)

		var evType string
		require.NoError(t, json.Unmarshal(rawMap["type"], &evType))

		if evType == "drift.detected" {
			sawDrift = true
			require.Contains(t, rawMap, "receipt")
			signedRaw, hasSigned := rawMap["signedReceipt"]
			require.True(t, hasSigned, "drift.detected with receipt must carry signedReceipt")

			// Verify offline with matching public key.
			res, verifyErr := agent.VerifySignedReceipt(signedRaw, pubPEM)
			require.NoError(t, verifyErr)
			require.NotNil(t, res)
			require.True(t, res.Valid)
			require.Equal(t, agent.SignedReceiptSchemaVersion, res.SchemaVersion)
			require.Equal(t, agent.SignedReceiptAlgorithm, res.Algorithm)
			require.Equal(t, keyID, res.KeyID)
			require.Equal(t, "2026-12-05T19:00:00Z", res.SignedAt)

			// Verify fails with a wrong public key.
			badRes, badErr := agent.VerifySignedReceipt(signedRaw, wrongPubPEM)
			require.Error(t, badErr)
			require.NotNil(t, badRes)
			require.False(t, badRes.Valid)
		} else {
			_, hasReceipt := rawMap["receipt"]
			require.False(t, hasReceipt, "unexpected receipt on %s", evType)
			_, hasSigned := rawMap["signedReceipt"]
			require.False(t, hasSigned, "signedReceipt must be omitted when receipt is absent on %s", evType)
		}
	}
	require.True(t, sawDrift, "expected drift.detected event in output")
}

func TestBotSignedWitness_InvalidOrMissingSignKeyFailsFast(t *testing.T) {
	restore := overrideWatchDeps(t)
	defer restore()

	buildConfigCalled := false
	collectCalled := false
	watchBuildConfig = func() (*rest.Config, error) {
		buildConfigCalled = true
		return &rest.Config{Host: "https://example.invalid"}, nil
	}
	watchCollectState = func(ctx context.Context, dynClient dynamic.Interface, namespace string) (watchState, error) {
		collectCalled = true
		return watchState{}, nil
	}

	tmpDir := t.TempDir()

	// 1. Missing key file
	missingKeyPath := filepath.Join(tmpDir, "does-not-exist.pem")

	// 2. Malformed PEM containing a sentinel string that must never appear in errors
	const secretSentinel = "SUPER_SECRET_KEY_MATERIAL_DO_NOT_LEAK"
	badPEMPath := filepath.Join(tmpDir, "bad.pem")
	require.NoError(t, os.WriteFile(badPEMPath, []byte(secretSentinel), 0o600))

	// 3. Non-Ed25519 PKCS#8 private key (ECDSA P-256)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	ecDER, err := x509.MarshalPKCS8PrivateKey(ecKey)
	require.NoError(t, err)
	ecPEM := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: ecDER})
	ecKeyPath := filepath.Join(tmpDir, "ecdsa.pem")
	require.NoError(t, os.WriteFile(ecKeyPath, ecPEM, 0o600))

	cases := []struct {
		name           string
		signKeyPath    string
		wantErrSubstr  string
		forbidErrSubst string
	}{
		{
			name:          "missing file",
			signKeyPath:   missingKeyPath,
			wantErrSubstr: "--sign-key",
		},
		{
			name:           "not valid PEM",
			signKeyPath:    badPEMPath,
			wantErrSubstr:  "no PEM block",
			forbidErrSubst: secretSentinel,
		},
		{
			name:          "non-Ed25519 PKCS8 key",
			signKeyPath:   ecKeyPath,
			wantErrSubstr: "Ed25519",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buildConfigCalled = false
			collectCalled = false

			cmd := &cobra.Command{Use: "bot"}
			cmd.SetContext(context.Background())

			err := runWatchWithOptions(cmd, watchOptions{
				OutputFile:          filepath.Join(tmpDir, "out.jsonl"),
				Interval:            time.Second,
				Once:                true,
				MaxQueuedEvents:     10,
				EmitReceiptOn:       "drift.detected",
				EmitReceiptBatchCap: 10,
				SignKey:             tc.signKeyPath,
				CommandName:         "cub-scout bot",
			})
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantErrSubstr)
			if tc.forbidErrSubst != "" {
				require.NotContains(t, err.Error(), tc.forbidErrSubst)
			}
			require.False(t, buildConfigCalled, "must fail fast before building kubernetes config")
			require.False(t, collectCalled, "must fail fast before polling cluster")
		})
	}
}

func TestBotSignedWitness_WithoutSignKeyOmitsSignedReceiptAndTargetSlug(t *testing.T) {
	restore := overrideWatchDeps(t)
	defer restore()
	priorCap := watchReceiptBatchCap
	defer func() { watchReceiptBatchCap = priorCap }()
	priorBuildReceipt := watchBuildReceiptForEventFn
	defer func() { watchBuildReceiptForEventFn = priorBuildReceipt }()

	outputPath := filepath.Join(t.TempDir(), "unsigned.jsonl")
	watchBuildConfig = func() (*rest.Config, error) {
		return &rest.Config{Host: "https://example.invalid"}, nil
	}
	watchCollectState = func(ctx context.Context, dynClient dynamic.Interface, namespace string) (watchState, error) {
		return watchState{
			context:   "prod-east",
			namespace: namespace,
			entriesByID: map[string]MapEntry{
				"id-1": {
					ID:        "id-1",
					Namespace: "prod",
					Kind:      "Deployment",
					Name:      "payments",
					Owner:     "Flux",
					Status:    "Ready",
				},
			},
			findings: map[string]watchFinding{
				"f1": {
					Key:       "f1",
					Category:  "DRIFT",
					Severity:  "warning",
					Kind:      "Deployment",
					Name:      "payments",
					Namespace: "prod",
					Message:   "replicas drifted from 3 to 1",
				},
			},
		}, nil
	}
	watchEventNow = func() time.Time {
		return time.Date(2026, 12, 5, 19, 0, 0, 0, time.UTC)
	}
	watchBuildReceiptForEventFn = func(ctx context.Context, event watchEvent, dynClient dynamic.Interface, connected bool) (*agent.Statement, error) {
		return testSignedWitnessStatement(), nil
	}

	cmd := &cobra.Command{Use: "bot"}
	cmd.SetContext(context.Background())

	err := runWatchWithOptions(cmd, watchOptions{
		OutputFile:          outputPath,
		Interval:            time.Second,
		Namespace:           "prod",
		Once:                true,
		MaxQueuedEvents:     100,
		EmitReceiptOn:       "drift.detected",
		EmitReceiptBatchCap: 10,
		CommandName:         "cub-scout bot",
	})
	require.NoError(t, err)

	raw, err := os.ReadFile(outputPath)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	require.NotEmpty(t, lines)

	sawDriftReceipt := false
	for _, line := range lines {
		var rawMap map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(line), &rawMap))

		_, hasSigned := rawMap["signedReceipt"]
		require.False(t, hasSigned, "signedReceipt must be omitted when --sign-key is unset")
		_, hasSlug := rawMap["targetSlug"]
		require.False(t, hasSlug, "targetSlug must be omitted when --target-slug is unset")

		var evType string
		require.NoError(t, json.Unmarshal(rawMap["type"], &evType))
		if evType == "drift.detected" {
			_, hasReceipt := rawMap["receipt"]
			require.True(t, hasReceipt)
			sawDriftReceipt = true
		}
	}
	require.True(t, sawDriftReceipt, "expected drift.detected event with receipt")
}

func TestBotSignedWitness_EnvVarWiring(t *testing.T) {
	restore := overrideBotGlobals(t)
	defer restore()

	t.Setenv(botSignKeyEnv, "/etc/cub-scout/witness-priv.pem")
	t.Setenv(botTargetSlugEnv, "prod-eu/checkout")

	opts, err := botWatchOptionsFromFlags(&cobra.Command{})
	require.NoError(t, err)
	require.Equal(t, "/etc/cub-scout/witness-priv.pem", opts.SignKey)
	require.Equal(t, "prod-eu/checkout", opts.TargetSlug)

	// Explicit CLI flags override env vars.
	cmd := &cobra.Command{Use: "bot"}
	cmd.Flags().StringVar(&botSignKey, "sign-key", "", "")
	cmd.Flags().StringVar(&botTargetSlug, "target-slug", "", "")
	require.NoError(t, cmd.Flags().Set("sign-key", "/override/key.pem"))
	require.NoError(t, cmd.Flags().Set("target-slug", "staging/checkout"))

	optsOverride, err := botWatchOptionsFromFlags(cmd)
	require.NoError(t, err)
	require.Equal(t, "/override/key.pem", optsOverride.SignKey)
	require.Equal(t, "staging/checkout", optsOverride.TargetSlug)
}

// Copyright (C) ConfigHub, Inc.
// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/confighub/cub-scout/v3/internal/mapsvc"
	"github.com/confighub/cub-scout/v3/pkg/agent"
	"github.com/spf13/cobra"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
)

var (
	watchWebhookURL          string
	watchOutputFile          string
	watchInterval            time.Duration
	watchNamespace           string
	watchOwner               string
	watchSeverity            string
	watchOnce                bool
	watchMaxQueuedEvents     int
	watchEmitReceiptOn       string
	watchEmitReceiptBatchCap int
	watchWatchBacked         bool
	watchSignKey             string
	watchTargetSlug          string
)

type watchOptions struct {
	WebhookURL          string
	OutputFile          string
	Interval            time.Duration
	Namespace           string
	Owner               string
	Severity            string
	Once                bool
	MaxQueuedEvents     int
	EmitReceiptOn       string
	EmitReceiptBatchCap int
	WatchBacked         bool
	SignKey             string
	TargetSlug          string
	CommandName         string
}

type watchEvent struct {
	Cluster          *agent.ClusterIdentityEvidence      `json:"cluster,omitempty"`
	ClusterCostScope string                              `json:"clusterCostScope,omitempty"`
	TargetSlug       string                              `json:"targetSlug,omitempty"`
	ResourceIdentity *mapResourceIdentityEvidence        `json:"resourceIdentity,omitempty"`
	Collection       *mapsvc.OwnershipEvidenceCollection `json:"collection,omitempty"`
	Type             string                              `json:"type"`
	Timestamp        time.Time                           `json:"timestamp"`
	Observation      *agent.ObservationEvidence          `json:"observation,omitempty"`
	Resource         watchEventResource                  `json:"resource"`
	Owner            *watchEventOwner                    `json:"owner,omitempty"`
	Severity         string                              `json:"severity,omitempty"`
	Details          map[string]interface{}              `json:"details,omitempty"`

	// Receipt is the in-toto Statement v1 envelope (a cub-scout receipt)
	// built when `--emit-receipt-on` is enabled and this event's type
	// matches. Nil otherwise. Inlined into the event payload so JSONL
	// sinks emit one line per event regardless of whether the event
	// carries a receipt; webhook sinks see the same structured shape.
	//
	// Wire shape: `omitempty`. When Receipt is nil, the JSON `receipt`
	// key is OMITTED entirely (not emitted as `"receipt": null`).
	// Consumers should check key presence rather than null-ness:
	//
	//	if "receipt" in event:           # idiomatic
	//	    process(event["receipt"])
	//	# NOT: if event["receipt"] is not None
	//
	// Receipt-build failures are NOT fatal to event emission — the
	// underlying watch event is still emitted (with the receipt key
	// absent) and a warning is written to stderr. This keeps the watch
	// loop robust against transient cluster-read hiccups.
	//
	// Four resource/finding event types support receipts; deletion and
	// collection omissions do not. Receipt-build volume is controlled by
	// --emit-receipt-batch-cap.
	Receipt *agent.Statement `json:"receipt,omitempty"`

	// SignedReceipt is the offline-verifiable signed-receipt/v1 Ed25519
	// envelope wrapping Receipt when --sign-key is configured alongside
	// --emit-receipt-on. Omitted when signing is not configured or when
	// Receipt is nil.
	SignedReceipt *agent.SignedReceiptEnvelope `json:"signedReceipt,omitempty"`

	// Answer is the additive, read-only answer envelope (#596) derived
	// deterministically from this event's existing observation.
	Answer *mapsvc.Answer `json:"answer,omitempty"`
}

type watchEventResource struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
}

type watchEventOwner struct {
	Type     string                           `json:"type,omitempty"`
	Name     string                           `json:"name,omitempty"`
	Evidence *agent.PlatformSubstrateEvidence `json:"evidence,omitempty"`
}

type watchFinding struct {
	Key       string
	Category  string
	Severity  string
	Kind      string
	Name      string
	Namespace string
	Message   string
}

type watchState struct {
	context         string
	clusterIdentity *agent.ClusterIdentityEvidence
	omissions       []mapsvc.CollectionOmission
	entryScopes     map[string]watchInventoryScope
	namespace       string
	entriesByID     map[string]MapEntry
	findings        map[string]watchFinding
	// observedMode records how inventory for this cycle was read (per-cycle live
	// polling vs the watch-backed informer cache). Empty defaults to watch-poll.
	observedMode string
}

type watchEventSink interface {
	Name() string
	Retryable() bool
	Write(ctx context.Context, event watchEvent) error
}

type watchWebhookSink struct {
	url string
}

func (s *watchWebhookSink) Name() string    { return "webhook" }
func (s *watchWebhookSink) Retryable() bool { return true }
func (s *watchWebhookSink) Write(ctx context.Context, event watchEvent) error {
	return watchPostEvent(ctx, s.url, event)
}

type watchFileSink struct {
	path string
	file *os.File
}

func (s *watchFileSink) Name() string    { return "file" }
func (s *watchFileSink) Retryable() bool { return false }

func (s *watchFileSink) Write(ctx context.Context, event watchEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	if _, err := s.file.Write(append(body, '\n')); err != nil {
		return fmt.Errorf("write %q: %w", s.path, err)
	}
	return nil
}

var (
	watchBuildConfig   = buildConfig
	watchCollectState  = collectWatchState
	watchPostEvent     = postWatchEvent
	watchEventNow      = time.Now
	watchSleepWithCtx  = sleepWithContext
	watchDefaultClient = &http.Client{Timeout: 10 * time.Second}
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Stream observation events to webhook/file sinks",
	Long: `Watch cluster observation changes and stream JSON events to configured sinks.

Event types:
  - resource.discovered
  - resource.deleted
  - collection.partial (unreadable inventory lists; opt-in preview)
  - cluster.observed (opt-in --cluster-identity polling evidence; opt-in preview)
  - ownership.changed
  - drift.detected
  - scan.finding
`,
	RunE: runWatch,
}

func init() {
	rootCmd.AddCommand(watchCmd)
	watchCmd.Flags().Bool("cluster-identity", false, "Emit verified cluster/object identity with identity-only read cost (one Namespace GET per polling cycle)")
	watchCmd.Flags().String("kube-context", "", "Kubernetes context to inspect (strict explicit selection)")
	watchCmd.Flags().StringVar(&watchWebhookURL, "webhook", "", "Webhook URL to receive events")
	watchCmd.Flags().StringVar(&watchOutputFile, "output-file", "", "Append JSONL events to a local file path")
	watchCmd.Flags().DurationVar(&watchInterval, "interval", 20*time.Second, "Polling interval (for example 20s, 1m)")
	watchCmd.Flags().StringVarP(&watchNamespace, "namespace", "n", "", "Filter events to a namespace")
	watchCmd.Flags().StringVar(&watchOwner, "owner", "", "Filter events by owner display name (for example Flux, ArgoCD, Internal Platform)")
	watchCmd.Flags().StringVar(&watchSeverity, "severity", "", "Filter finding/drift events by severity (comma-separated: critical,warning,info)")
	watchCmd.Flags().BoolVar(&watchOnce, "once", false, "Run one collection cycle and exit")
	watchCmd.Flags().IntVar(&watchMaxQueuedEvents, "max-queued-events", 1000, "Maximum buffered events when webhook is unavailable")
	watchCmd.Flags().BoolVar(&watchWatchBacked, "watch-backed", false, "Back inventory and the state scan's reads with Kubernetes watch informers so idle cycles read from an in-process cache instead of re-listing each interval. Long-running only. Only served types whose informer syncs are cached; on any setup failure it falls back to per-cycle polling.")
	watchCmd.Flags().StringVar(&watchEmitReceiptOn, "emit-receipt-on", "", "Comma-separated watch event types to attach a cub-scout receipt to (e.g. 'drift.detected,ownership.changed' or 'all' for all known types). Receipt-build failures are non-fatal — the underlying event still emits but the receipt key is omitted (omitempty) and a stderr warning fires. Receipt-supported event types: drift.detected, ownership.changed, resource.discovered, scan.finding. Deletion and collection.partial do not build receipts. Per-poll cap controlled by --emit-receipt-batch-cap.")
	watchCmd.Flags().IntVar(&watchEmitReceiptBatchCap, "emit-receipt-batch-cap", 10, "Per-poll cap on receipt-build attempts (#449 backpressure). When a single poll produces more receipt-eligible events than the cap, the first N get receipts attached and the rest emit with the receipt key omitted plus a single stderr summary line. Set to 0 to disable receipt-build entirely while keeping the flag explicit; set to a large value (e.g. 1000) to effectively disable the cap. Default 10.")
	watchCmd.Flags().StringVar(&watchSignKey, "sign-key", "", "Path to an Ed25519 PKCS#8 private key PEM file used to sign attached event receipts offline as signed-receipt/v1")
	watchCmd.Flags().StringVar(&watchTargetSlug, "target-slug", "", "Optional ConfigHub target slug to tag emitted events with (additive targetSlug field)")
}

func runWatch(cmd *cobra.Command, args []string) error {
	return runWatchWithOptions(cmd, watchOptionsFromGlobals())
}

func watchOptionsFromGlobals() watchOptions {
	return watchOptions{
		WebhookURL:          watchWebhookURL,
		OutputFile:          watchOutputFile,
		Interval:            watchInterval,
		Namespace:           watchNamespace,
		Owner:               watchOwner,
		Severity:            watchSeverity,
		Once:                watchOnce,
		MaxQueuedEvents:     watchMaxQueuedEvents,
		EmitReceiptOn:       watchEmitReceiptOn,
		EmitReceiptBatchCap: watchEmitReceiptBatchCap,
		WatchBacked:         watchWatchBacked,
		SignKey:             watchSignKey,
		TargetSlug:          watchTargetSlug,
		CommandName:         "cub-scout watch",
	}
}

func runWatchWithOptions(cmd *cobra.Command, opts watchOptions) error {
	webhookURL := strings.TrimSpace(opts.WebhookURL)
	outputFile := strings.TrimSpace(opts.OutputFile)
	if webhookURL == "" && outputFile == "" {
		return fmt.Errorf("missing destination: provide either --webhook or --output-file")
	}
	if opts.Interval <= 0 {
		return fmt.Errorf("--interval must be > 0")
	}
	if opts.MaxQueuedEvents <= 0 {
		return fmt.Errorf("--max-queued-events must be > 0")
	}

	// Parse --emit-receipt-on upfront so a bad value fails before the
	// long-running watch loop starts. Empty input disables the feature.
	emitReceiptOn, err := parseWatchEmitReceiptOn(opts.EmitReceiptOn)
	if err != nil {
		return err
	}

	// Apply the per-poll backpressure cap (#449). 0 disables receipt-
	// build entirely while keeping the --emit-receipt-on flag explicit;
	// >0 is the cap.
	if opts.EmitReceiptBatchCap < 0 {
		return fmt.Errorf("--emit-receipt-batch-cap must be >= 0 (got %d)", opts.EmitReceiptBatchCap)
	}
	watchReceiptBatchCap = opts.EmitReceiptBatchCap

	// Validate --sign-key upfront before touching kubeconfig or polling so a
	// missing or invalid Ed25519 private key fails fast without leaking key material.
	signKeyPEM, err := loadWatchSignKeyPEM(opts.SignKey)
	if err != nil {
		return err
	}
	targetSlug := strings.TrimSpace(opts.TargetSlug)

	// Codex round-6 P2 fix (#463): emit a one-time startup warning when
	// --emit-receipt-on includes event types that the mapping does NOT
	// build receipts for. Deletion and collection omissions deliberately
	// lack receipt support; future unsupported types use the same warning.
	if len(emitReceiptOn) > 0 {
		unsupported := unsupportedEmitReceiptTypes(emitReceiptOn)
		if len(unsupported) > 0 {
			fmt.Fprintf(os.Stderr,
				"Warning: --emit-receipt-on includes event types that don't yet build a receipt: %s. "+
					"The flag accepts these for forward-compat (so `--emit-receipt-on all` keeps working as new types land), "+
					"but receipt-build is skipped for them. Currently supported: %s.\n",
				strings.Join(unsupported, ", "),
				strings.Join(supportedEmitReceiptTypesSorted(), ", "),
			)
		}
	}

	includeIdentity := mapClusterIdentityRequested(cmd)
	if includeIdentity && opts.WatchBacked {
		return fmt.Errorf("--cluster-identity cannot be combined with --watch-backed until original object age is available")
	}
	contextLabel := ""
	selection, err := clusterContextSelectionFromFlag(cmd)
	if err != nil {
		return err
	}
	var cfg *rest.Config
	var explicitBinding *localClusterBinding
	if selection.explicit {
		binding := resolveLocalClusterBindingForSelection(selection)
		cfg, err = binding.config, binding.err
		contextLabel = binding.context
		explicitBinding = binding
	} else if includeIdentity {
		binding := resolveLocalClusterBindingForSelection(selection)
		cfg, err = binding.config, binding.err
		contextLabel = binding.context
	} else {
		cfg, err = watchBuildConfig()
	}
	if err != nil {
		return withKubeRecoveryHint(fmt.Errorf("build kubernetes config: %w", err), firstNonEmpty(opts.CommandName, "cub-scout watch"))
	}
	sinks, cleanup, err := buildWatchSinks(webhookURL, outputFile)
	if err != nil {
		return err
	}
	defer cleanup()

	var dynClient dynamic.Interface
	dynClient, err = dynamic.NewForConfig(cfg)
	if err != nil {
		return withKubeRecoveryHint(fmt.Errorf("create dynamic client: %w", err), firstNonEmpty(opts.CommandName, "cub-scout watch"))
	}

	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	if explicitBinding != nil && explicitBinding.err == nil {
		// Receipts built for watch events take their Git source evidence from
		// tracers bound to this selection, never the ambient context (#812).
		ctx = context.WithValue(ctx, treeBindingKey{}, explicitBinding)
	}
	defer stop()

	var (
		prevState watchState
		queue     []watchEvent
	)

	baseWarnFn := func(format string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "Warning: "+format+"\n", args...)
	}
	// Codex round-6 P2 (#463): rate-limit receipt-build warnings. A
	// long-running watch with transient cluster-read failures (e.g.,
	// an API-server hiccup hitting every poll) would otherwise spam
	// stderr indefinitely. First N pass through; after that, periodic
	// summary.
	warnFn := makeReceiptWarnFn(baseWarnFn, watchReceiptWarnFirstN, watchReceiptWarnSummaryEvery)

	namespace := strings.TrimSpace(opts.Namespace)
	severityFilter := parseWatchSeverityFilter(opts.Severity)
	ownerFilter := strings.TrimSpace(opts.Owner)

	// Slice 2 (#539): back inventory with watch informers so idle cycles read
	// from an in-process cache instead of re-listing. Long-running only; on any
	// setup failure fall back to per-cycle polling rather than degrade coverage.
	watchBackedActive := false
	if opts.WatchBacked && !opts.Once {
		if toWatch, scopes, derr := watchableGVRs(cfg, watchBackedCandidateGVRs()); derr != nil {
			fmt.Fprintf(os.Stderr, "Warning: --watch-backed discovery failed; falling back to per-cycle polling: %v\n", derr)
		} else if len(toWatch) == 0 {
			fmt.Fprintln(os.Stderr, "Warning: --watch-backed found no watchable resource types; falling back to per-cycle polling")
		} else if wb, syncedGVRs, stopWB, werr := newWatchBackedClient(ctx, dynClient, toWatch, scopes, namespace); werr != nil {
			fmt.Fprintf(os.Stderr, "Warning: --watch-backed setup failed; falling back to per-cycle polling: %v\n", werr)
		} else {
			defer stopWB()
			dynClient = wb
			watchBackedActive = true
			fmt.Fprintf(os.Stderr, "Note: watch-backed observation active for %d/%d resource types; idle cycles read from the informer cache.\n", len(syncedGVRs), len(toWatch))
		}
	} else if opts.WatchBacked && opts.Once {
		fmt.Fprintln(os.Stderr, "Note: --watch-backed has no effect with --once; running a single per-cycle read.")
	}

	collect := func() (watchState, error) {
		cycleCtx := ctx
		var identity *agent.ClusterIdentityEvidence
		if includeIdentity {
			identity = observeMapClusterIdentity(ctx, cfg, contextLabel)
			cycleCtx = context.WithValue(ctx, watchClusterIdentityKey{}, identity)
		}
		state, err := watchCollectState(cycleCtx, dynClient, namespace)
		state.context = contextLabel
		state.clusterIdentity = identity
		return state, err
	}

	if opts.Once {
		curr, err := collect()
		if err != nil {
			return err
		}
		events := buildWatchEvents(prevState, curr, severityFilter, ownerFilter, watchEventNow)
		events = attachReceiptsIfRequested(ctx, events, emitReceiptOn, dynClient, watchCycleConnected(emitReceiptOn, events), warnFn)
		events = applyWatchEventWitness(events, targetSlug, signKeyPEM, watchEventNow, warnFn)
		queue = appendWatchQueue(queue, events, opts.MaxQueuedEvents)
		_, err = flushWatchQueue(ctx, sinks, queue)
		return err
	}

	// Prime baseline to avoid spamming initial full-state events in long-running mode.
	initial, err := collect()
	if err != nil {
		return err
	}
	prevState = initial
	// Initial inventory stays quiet, but missing coverage must be visible now.
	if len(initial.omissions) > 0 || includeIdentity {
		events := buildWatchEvents(initial, initial, severityFilter, ownerFilter, watchEventNow)
		events = applyWatchEventWitness(events, targetSlug, signKeyPEM, watchEventNow, warnFn)
		queue = appendWatchQueue(queue, events, opts.MaxQueuedEvents)
		remaining, deliveryErr := flushWatchQueue(ctx, sinks, queue)
		queue = remaining
		if deliveryErr != nil {
			fmt.Fprintf(os.Stderr, "Warning: event delivery failed (buffered %d events): %v\n", len(queue), deliveryErr)
		}
	}

	ticker := time.NewTicker(opts.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			curr, err := collect()
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: watch collection failed: %v\n", err)
				continue
			}
			if watchBackedActive {
				curr.observedMode = agent.ObservationModeWatchInformer
			}
			events := buildWatchEvents(prevState, curr, severityFilter, ownerFilter, watchEventNow)
			events = attachReceiptsIfRequested(ctx, events, emitReceiptOn, dynClient, watchCycleConnected(emitReceiptOn, events), warnFn)
			events = applyWatchEventWitness(events, targetSlug, signKeyPEM, watchEventNow, warnFn)
			queue = appendWatchQueue(queue, events, opts.MaxQueuedEvents)
			remaining, err := flushWatchQueue(ctx, sinks, queue)
			queue = remaining
			prevState = watchDiffBaseline(prevState, curr)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: event delivery failed (buffered %d events): %v\n", len(queue), err)
				continue
			}
		}
	}
}

// watchCycleConnected is the connected fact this cycle's receipts record.
//
// A watch runs for days, and a session can expire or be restored while it does,
// so the gate is asked again each cycle rather than stamping every receipt with
// the verdict read at start-up. It is asked only when this cycle will build a
// receipt to record it on, which is the eligibility attachReceiptsIfRequested
// applies: an event type --emit-receipt-on asked for, that receipts support,
// and a batch cap above zero (--emit-receipt-batch-cap 0 disables receipt-build
// while keeping the flag explicit). An idle watch, a watch without
// --emit-receipt-on, a cycle whose events are all of other types, and a watch
// with the cap at zero therefore spend no `cub` process at all. A cycle that
// does build receipts spends one, whatever the event count.
func watchCycleConnected(emitOn map[string]bool, events []watchEvent) bool {
	if watchReceiptBatchCap <= 0 {
		return false
	}
	for _, ev := range events {
		if emitOn[ev.Type] && watchEventTypesWithReceiptSupport[ev.Type] {
			return refreshConfigHubReadsAvailable()
		}
	}
	return false
}

func collectWatchState(ctx context.Context, dynClient dynamic.Interface, namespace string) (watchState, error) {
	// Coalesce duplicate LISTs across the inventory sweep and the state scan
	// within this one cycle. The wrapper is created per cycle and discarded, so
	// it never serves data across cycles; it also gives both sweeps one
	// consistent point-in-time view per type.
	cached := newCycleCachingDynamicClient(dynClient)
	entries, scopes, omissions, err := collectWatchEntriesWithDiagnostics(ctx, cached, namespace)
	if err != nil {
		return watchState{}, err
	}
	findings, err := collectWatchFindings(ctx, cached, namespace)
	if err != nil {
		return watchState{}, err
	}

	state := watchState{
		omissions: omissions, entryScopes: scopes, namespace: namespace,
		entriesByID: make(map[string]MapEntry, len(entries)),
		findings:    make(map[string]watchFinding, len(findings)),
	}
	for _, entry := range entries {
		state.entriesByID[entry.ID] = entry
	}
	for _, finding := range findings {
		state.findings[finding.Key] = finding
	}
	return state, nil
}

func collectWatchEntries(ctx context.Context, dynClient dynamic.Interface, namespace string) ([]MapEntry, error) {
	entries, _, _, err := collectWatchEntriesWithDiagnostics(ctx, dynClient, namespace)
	return entries, err
}

func collectWatchEntriesWithDiagnostics(ctx context.Context, dynClient dynamic.Interface, namespace string) ([]MapEntry, map[string]watchInventoryScope, []mapsvc.CollectionOmission, error) {
	clusterName := os.Getenv("CLUSTER_NAME")
	if clusterName == "" {
		clusterName = "default"
	}

	resources := collectWatchResourceList()

	scopes := map[string]watchInventoryScope{}
	var omissions []mapsvc.CollectionOmission
	appSetLookup, appSetErr := loadMapApplicationSetLookupWithError(ctx, dynClient, namespace)
	if appSetErr != nil {
		omissions = append(omissions, mapListCollectionOmission(schema.GroupVersionResource{Group: "argoproj.io", Version: "v1alpha1", Resource: "applicationsets"}, namespace, appSetErr))
	}

	entries := make([]MapEntry, 0, 256)
	byOwner := map[string]int{}
	for _, gvr := range resources {
		if namespace != "" {
			l, err := dynClient.Resource(gvr).Namespace(namespace).List(ctx, v1.ListOptions{})
			if err != nil {
				omissions = append(omissions, mapListCollectionOmission(gvr, namespace, err))
				continue
			}
			for _, item := range l.Items {
				before := len(entries)
				entries = processResourceWithIdentity(&item, gvr, clusterName, entries, byOwner, appSetLookup, watchClusterIdentityFromContext(ctx))
				for _, entry := range entries[before:] {
					scopes[entry.ID] = watchInventoryScope{APIVersion: gvr.GroupVersion().String(), Resource: gvr.Resource, Namespace: namespace}
				}
			}
			continue
		}

		l, err := dynClient.Resource(gvr).List(ctx, v1.ListOptions{})
		if err != nil {
			omissions = append(omissions, mapListCollectionOmission(gvr, namespace, err))
			continue
		}
		for _, item := range l.Items {
			before := len(entries)
			entries = processResourceWithIdentity(&item, gvr, clusterName, entries, byOwner, appSetLookup, watchClusterIdentityFromContext(ctx))
			for _, entry := range entries[before:] {
				scopes[entry.ID] = watchInventoryScope{APIVersion: gvr.GroupVersion().String(), Resource: gvr.Resource, Namespace: namespace}
			}
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Namespace != entries[j].Namespace {
			return entries[i].Namespace < entries[j].Namespace
		}
		if entries[i].Kind != entries[j].Kind {
			return entries[i].Kind < entries[j].Kind
		}
		return entries[i].Name < entries[j].Name
	})
	return entries, scopes, omissions, nil
}

func collectWatchFindings(ctx context.Context, dynClient dynamic.Interface, namespace string) ([]watchFinding, error) {
	scanner := agent.NewStateScannerWithClient(dynClient)

	var (
		res *agent.StateScanResult
		err error
	)
	if namespace != "" {
		res, err = scanner.ScanNamespace(ctx, namespace)
	} else {
		res, err = scanner.Scan(ctx)
	}
	if err != nil {
		return nil, err
	}

	out := make([]watchFinding, 0, len(res.Findings)+len(res.RuntimeFindings))
	for _, finding := range res.Findings {
		key := fmt.Sprintf("%s|%s|%s|%s|%s", finding.CCVEID, finding.Kind, finding.Namespace, finding.Name, finding.Reason)
		out = append(out, watchFinding{
			Key:       key,
			Category:  finding.Category,
			Severity:  normalizeFindingSeverity(finding.Severity),
			Kind:      finding.Kind,
			Name:      finding.Name,
			Namespace: finding.Namespace,
			Message:   finding.Message,
		})
	}
	for _, finding := range res.RuntimeFindings {
		key := fmt.Sprintf("%s|%s|%s|%s|%s", finding.CCVEID, finding.Kind, finding.Namespace, finding.Name, finding.FailureType)
		out = append(out, watchFinding{
			Key:       key,
			Category:  finding.Category,
			Severity:  normalizeFindingSeverity(finding.Severity),
			Kind:      finding.Kind,
			Name:      finding.Name,
			Namespace: finding.Namespace,
			Message:   finding.Message,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

func buildWatchEvents(prev, curr watchState, severityFilter map[string]struct{}, ownerFilter string, nowFn func() time.Time) []watchEvent {
	ts := nowFn().UTC()
	events := make([]watchEvent, 0)
	if len(curr.omissions) > 0 {
		collection := mapsvc.BuildOwnershipEvidenceOutput(nil, curr.omissions).Collection
		events = append(events, watchEvent{Type: "collection.partial", Timestamp: ts, Resource: watchEventResource{Kind: "Collection", Name: "inventory", Namespace: curr.namespace}, Collection: &collection})
	}

	for id, entry := range curr.entriesByID {
		prevEntry, existed := prev.entriesByID[id]
		if existed && watchVerifiedRecreation(prevEntry, entry) {
			existed = false
		}
		if !existed {
			resource := watchEventResource{
				Kind:      entry.Kind,
				Name:      entry.Name,
				Namespace: entry.Namespace,
			}
			event := watchEvent{
				Type:        "resource.discovered",
				Timestamp:   ts,
				Observation: watchObservationForResource(ts, curr.observedMode, entry, resource),
				Resource:    resource,
				Owner:       watchOwnerFromEntry(entry),
				Details: map[string]interface{}{
					"status": entry.Status,
				},
			}
			if shouldEmitWatchEvent(event, severityFilter, ownerFilter) {
				events = append(events, event)
			}
			continue
		}

		if prevEntry.Owner != entry.Owner {
			resource := watchEventResource{
				Kind:      entry.Kind,
				Name:      entry.Name,
				Namespace: entry.Namespace,
			}
			event := watchEvent{
				Type:        "ownership.changed",
				Timestamp:   ts,
				Observation: watchObservationForResource(ts, curr.observedMode, entry, resource),
				Resource:    resource,
				Owner:       watchOwnerFromEntry(entry),
				Details: map[string]interface{}{
					"before": prevEntry.Owner,
					"after":  entry.Owner,
				},
			}
			if shouldEmitWatchEvent(event, severityFilter, ownerFilter) {
				events = append(events, event)
			}
		}
	}

	// Deletions: an entry present last cycle and absent now. Previously silent
	// (the loop above only iterates curr); Slice 2 (#539) surfaces it, and it is
	// how watch-backed mode reports DELETE events. Applies in both modes.
	for id, prevEntry := range prev.entriesByID {
		currentEntry, stillPresent := curr.entriesByID[id]
		if (stillPresent && !watchVerifiedRecreation(prevEntry, currentEntry)) || watchInventoryUnreadable(prev, curr, id) {
			continue
		}
		resource := watchEventResource{Kind: prevEntry.Kind, Name: prevEntry.Name, Namespace: prevEntry.Namespace}
		event := watchEvent{
			Type:        "resource.deleted",
			Timestamp:   ts,
			Observation: watchObservationForResource(ts, curr.observedMode, prevEntry, resource),
			Resource:    resource,
			Owner:       watchOwnerFromEntry(prevEntry),
			Details: map[string]interface{}{
				"lastOwner":  prevEntry.Owner,
				"lastStatus": prevEntry.Status,
			},
		}
		if shouldEmitWatchEvent(event, severityFilter, ownerFilter) {
			events = append(events, event)
		}
	}

	for key, finding := range curr.findings {
		if _, alreadySeen := prev.findings[key]; alreadySeen {
			continue
		}
		entry := findWatchEntryForResource(curr.entriesByID, finding.Namespace, finding.Kind, finding.Name)
		owner := watchOwnerFromEntry(entry)
		resource := watchEventResource{Kind: finding.Kind, Name: finding.Name, Namespace: finding.Namespace}

		scanEvent := watchEvent{
			Type:        "scan.finding",
			Timestamp:   ts,
			Observation: watchObservationForResource(ts, curr.observedMode, entry, resource),
			Resource:    resource,
			Owner:       owner,
			Severity:    finding.Severity,
			Details: map[string]interface{}{
				"category": finding.Category,
				"message":  finding.Message,
			},
		}
		if shouldEmitWatchEvent(scanEvent, severityFilter, ownerFilter) {
			events = append(events, scanEvent)
		}

		if strings.EqualFold(finding.Category, "STATE") || strings.EqualFold(finding.Category, "DRIFT") {
			driftEvent := watchEvent{
				Type:        "drift.detected",
				Timestamp:   ts,
				Observation: watchObservationForResource(ts, curr.observedMode, entry, resource),
				Resource:    resource,
				Owner:       owner,
				Severity:    finding.Severity,
				Details: map[string]interface{}{
					"category": finding.Category,
					"message":  finding.Message,
				},
			}
			if shouldEmitWatchEvent(driftEvent, severityFilter, ownerFilter) {
				events = append(events, driftEvent)
			}
		}
	}

	events = attachWatchIdentity(events, prev, curr, ts)
	for i := range events {
		events[i].Answer = buildWatchEventAnswer(events[i], curr)
	}
	sort.Slice(events, func(i, j int) bool {
		if events[i].Type != events[j].Type {
			return events[i].Type < events[j].Type
		}
		if events[i].Resource.Namespace != events[j].Resource.Namespace {
			return events[i].Resource.Namespace < events[j].Resource.Namespace
		}
		if events[i].Resource.Kind != events[j].Resource.Kind {
			return events[i].Resource.Kind < events[j].Resource.Kind
		}
		return events[i].Resource.Name < events[j].Resource.Name
	})

	return events
}

func watchObservationForResource(ts time.Time, mode string, entry MapEntry, resource watchEventResource) *agent.ObservationEvidence {
	if mode == "" {
		mode = agent.ObservationModeWatchPoll
	}
	return agent.NewObservationEvidence(
		agent.ObservationSourceKubernetesAPI,
		mode,
		ts,
		agent.ObservationScope{Cluster: entry.ClusterName, Namespace: resource.Namespace, Kind: resource.Kind},
	)
}

func watchOwnerFromEntry(entry MapEntry) *watchEventOwner {
	if entry.Owner == "" {
		return nil
	}
	owner := &watchEventOwner{Type: entry.Owner}
	if entry.OwnerDetails != nil {
		owner.Name = strings.TrimSpace(entry.OwnerDetails["name"])
	}
	if entry.OwnerEvidence != nil {
		owner.Evidence = entry.OwnerEvidence
	}
	return owner
}

func findWatchEntryForResource(entriesByID map[string]MapEntry, namespace, kind, name string) MapEntry {
	for _, entry := range entriesByID {
		if entry.Namespace == namespace && entry.Kind == kind && entry.Name == name {
			return entry
		}
	}
	return MapEntry{}
}

func normalizeFindingSeverity(severity string) string {
	s := strings.ToLower(strings.TrimSpace(severity))
	if s == "" {
		return "warning"
	}
	return s
}

func parseWatchSeverityFilter(raw string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, token := range strings.Split(raw, ",") {
		v := strings.ToLower(strings.TrimSpace(token))
		if v == "" {
			continue
		}
		out[v] = struct{}{}
	}
	return out
}

func shouldEmitWatchEvent(event watchEvent, severityFilter map[string]struct{}, ownerFilter string) bool {
	if ownerFilter != "" {
		if event.Owner == nil || !strings.EqualFold(strings.TrimSpace(event.Owner.Type), ownerFilter) {
			return false
		}
	}
	if len(severityFilter) == 0 || event.Severity == "" {
		return true
	}
	_, ok := severityFilter[strings.ToLower(event.Severity)]
	return ok
}

func appendWatchQueue(queue, events []watchEvent, maxQueued int) []watchEvent {
	if len(events) == 0 {
		return queue
	}
	queue = append(queue, events...)
	if len(queue) <= maxQueued {
		return queue
	}
	return append([]watchEvent(nil), queue[len(queue)-maxQueued:]...)
}

func buildWatchSinks(webhookURL, outputFile string) ([]watchEventSink, func(), error) {
	sinks := make([]watchEventSink, 0, 2)
	cleanup := func() {}

	if webhookURL != "" {
		sinks = append(sinks, &watchWebhookSink{url: webhookURL})
	}
	if outputFile != "" {
		sink, err := newWatchFileSink(outputFile)
		if err != nil {
			return nil, cleanup, err
		}
		sinks = append(sinks, sink)
		cleanup = func() {
			_ = sink.file.Close()
		}
	}
	if len(sinks) == 0 {
		return nil, cleanup, fmt.Errorf("missing destination: provide either --webhook or --output-file")
	}
	return sinks, cleanup, nil
}

func newWatchFileSink(outputFile string) (*watchFileSink, error) {
	path := strings.TrimSpace(outputFile)
	if path == "" {
		return nil, fmt.Errorf("invalid --output-file: empty path")
	}
	dir := filepath.Dir(path)
	if dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create output directory %q: %w", dir, err)
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("open output file %q: %w", path, err)
	}
	return &watchFileSink{path: path, file: file}, nil
}

func flushWatchQueue(ctx context.Context, sinks []watchEventSink, queue []watchEvent) ([]watchEvent, error) {
	for i, event := range queue {
		for _, sink := range sinks {
			if err := sink.Write(ctx, event); err != nil {
				if sink.Retryable() {
					return append([]watchEvent(nil), queue[i:]...), fmt.Errorf("%s sink: %w", sink.Name(), err)
				}
				return queue[:0], fmt.Errorf("%s sink: %w", sink.Name(), err)
			}
		}
	}
	return queue[:0], nil
}

func postWatchEvent(ctx context.Context, webhookURL string, event watchEvent) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	var lastErr error
	backoff := 500 * time.Millisecond
	for attempt := 0; attempt < 4; attempt++ {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(body))
		if reqErr != nil {
			return fmt.Errorf("build webhook request: %w", reqErr)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, doErr := watchDefaultClient.Do(req)
		if doErr == nil {
			respBody, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("webhook returned %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
		} else {
			lastErr = doErr
		}

		if attempt == 3 {
			break
		}
		if err := watchSleepWithCtx(ctx, backoff); err != nil {
			return err
		}
		backoff *= 2
	}
	return fmt.Errorf("post webhook event failed after retries: %w", lastErr)
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

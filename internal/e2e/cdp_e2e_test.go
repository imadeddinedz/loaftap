// Package e2e executes live headless Chromium CDP integration tests across
// platform, cdp, capture, sourcemap, analysis, report, and server packages
// using the zero-internet multi-port loopback fixtures.
package e2e

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/imadeddinedz/loaftap/internal/analysis"
	"github.com/imadeddinedz/loaftap/internal/capture"
	"github.com/imadeddinedz/loaftap/internal/cdp"
	"github.com/imadeddinedz/loaftap/internal/platform"
	"github.com/imadeddinedz/loaftap/internal/report"
	"github.com/imadeddinedz/loaftap/internal/server"
	"github.com/imadeddinedz/loaftap/internal/types"
	"github.com/imadeddinedz/loaftap/testdata/fixtures"
)

func requireChromium(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping live Chromium E2E test in -short mode")
	}
	bin, err := platform.FindBrowser("")
	if err != nil {
		t.Skipf("skipping live Chromium E2E test: %v", err)
	}
	return bin
}

func TestE2E_ChromiumLoAFAndSourceMapBlame(t *testing.T) {
	bin := requireChromium(t)
	s := fixtures.StartSuite(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cfg := types.AuditConfig{
		TargetURL:         s.BloatedURL(),
		CDP:               true,
		BrowserPath:       bin,
		Iterations:        1,
		Width:             1280,
		Height:            800,
		TimeoutMs:         45000,
		SettleMs:          600,
		ResolveSourceMaps: true,
		Journey: []types.JourneyStep{
			{Action: "click", Selector: "#checkout-btn", WaitMs: 250},
		},
	}

	trace, _, err := capture.RunMultiIteration(ctx, cfg)
	if err != nil {
		t.Fatalf("capture.RunMultiIteration: %v", err)
	}

	if len(trace.LoAFEntries) == 0 {
		t.Fatalf("expected >= 1 W3C LoAF entry from bloated page + click journey, got 0")
	}
	if trace.Metrics.TotalBlockingMs <= 0 {
		t.Fatalf("expected TotalBlockingMs > 0, got %.2f", trace.Metrics.TotalBlockingMs)
	}

	var resolvedCartDrawer bool
	for _, entry := range trace.LoAFEntries {
		for _, sc := range entry.Scripts {
			if sc.OriginalFile == "src/components/CartDrawer.ts" && sc.OriginalLine == 42 {
				resolvedCartDrawer = true
				break
			}
		}
	}
	if !resolvedCartDrawer {
		t.Fatalf("expected inline Base64 VLQ source map blame to resolve to src/components/CartDrawer.ts:42; entries=%+v", trace.LoAFEntries)
	}

	var sawVendor, sawRogue bool
	for _, tr := range trace.Transfers {
		if strings.Contains(tr.URL, s.Vendor3PHost()+"/tag-manager.js") {
			sawVendor = true
			if tr.Category != "3p" {
				t.Fatalf("expected vendor script Category=3p, got %q (host=%s)", tr.Category, tr.Host)
			}
		}
		if strings.Contains(tr.URL, s.Rogue3PHost()+"/pixel.js") {
			sawRogue = true
			if tr.Category != "3p" {
				t.Fatalf("expected rogue pixel Category=3p, got %q (host=%s)", tr.Category, tr.Host)
			}
		}
	}
	if !sawVendor || !sawRogue {
		t.Fatalf("expected both vendor (%v) and transitive rogue pixel (%v) transfers", sawVendor, sawRogue)
	}

	analysis.EnrichTrace(trace, s.BaseOrigin(), nil)
	if len(trace.InitiatorGraph) == 0 {
		t.Fatal("expected non-empty InitiatorGraph after EnrichTrace")
	}

	var foundTransitiveEdge bool
	for _, edge := range trace.InitiatorGraph {
		if strings.Contains(edge.ParentURL, "tag-manager.js") && strings.Contains(edge.ChildURL, "pixel.js") {
			foundTransitiveEdge = true
			if edge.Depth < 2 {
				t.Fatalf("expected transitive rogue pixel edge depth >= 2, got %d", edge.Depth)
			}
		}
	}
	if !foundTransitiveEdge {
		t.Fatalf("expected transitive InitiatorGraph edge tag-manager.js -> pixel.js; edges=%+v", trace.InitiatorGraph)
	}

	termOut := report.RenderTerminal(trace, true)
	if !strings.Contains(termOut, "CartDrawer.ts") {
		t.Fatalf("terminal report missing CartDrawer.ts blame:\n%s", termOut)
	}
	mdOut := report.RenderAuditMarkdown(trace)
	if !strings.Contains(mdOut, "CartDrawer.ts") {
		t.Fatalf("markdown report missing CartDrawer.ts blame")
	}
	sarifBytes, err := report.RenderSARIF(trace, nil)
	if err != nil || !strings.Contains(string(sarifBytes), "2.1.0") {
		t.Fatalf("RenderSARIF failed: err=%v len=%d", err, len(sarifBytes))
	}
	if fg := report.RenderFlamegraphSVG(trace); !strings.Contains(fg, "<svg") {
		t.Fatal("RenderFlamegraphSVG did not return SVG")
	}
	if dag := report.RenderOriginDAGSVG(trace); !strings.Contains(dag, "<svg") {
		t.Fatal("RenderOriginDAGSVG did not return SVG")
	}
}

func TestE2E_ChromiumShadowPruneInvariant(t *testing.T) {
	bin := requireChromium(t)
	s := fixtures.StartSuite(t)

	ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
	defer cancel()

	cfg := types.AuditConfig{
		TargetURL:   s.BloatedURL(),
		CDP:         true,
		BrowserPath: bin,
		Iterations:  1,
		Width:       1280,
		Height:      800,
		TimeoutMs:   45000,
		SettleMs:    500,
		Prune:       true,
		Journey: []types.JourneyStep{
			{Action: "click", Selector: "#checkout-btn", WaitMs: 200},
		},
	}

	trace, harCache, err := capture.RunMultiIteration(ctx, cfg)
	if err != nil {
		t.Fatalf("capture.RunMultiIteration: %v", err)
	}
	if len(trace.CSSCoverage) == 0 {
		t.Fatal("expected non-empty CSSCoverage from bloated page")
	}

	preview := analysis.PruneUnusedCSS(trace.CSSCoverage, types.LayoutInvariantReport{})
	if preview.RulesRemoved == 0 || preview.TotalSavedBytes <= 0 {
		t.Fatalf("expected unused CSS rules removed and bytes saved, got rules=%d saved=%d",
			preview.RulesRemoved, preview.TotalSavedBytes)
	}
	if len(preview.PrunedOverrides) == 0 {
		t.Fatal("expected PrunedOverrides for shadow verification")
	}
	if !strings.Contains(preview.UnifiedDiff, "---") || !strings.Contains(preview.UnifiedDiff, "+++") {
		t.Fatalf("expected unified diff in PruneReport, got:\n%s", preview.UnifiedDiff)
	}

	// Dynamic interaction selectors must be preserved across pruning.
	var sawPrunedTheme string
	for u, content := range preview.PrunedOverrides {
		if strings.Contains(u, "/assets/theme.css") {
			sawPrunedTheme = content
		}
	}
	if sawPrunedTheme == "" {
		t.Fatalf("expected /assets/theme.css in PrunedOverrides, got keys=%v", preview.PrunedOverrides)
	}
	if !strings.Contains(sawPrunedTheme, ".btn:hover") {
		t.Fatal("expected .btn:hover dynamic rule to be preserved in pruned CSS")
	}
	if strings.Contains(sawPrunedTheme, ".admin-dashboard-shell") {
		t.Fatal("expected dead .admin-dashboard-shell rule to be removed from pruned CSS")
	}

	invariant, err := capture.RunShadowVerify(ctx, s.BloatedURL(), preview.PrunedOverrides, harCache, cfg.Journey)
	if err != nil {
		t.Fatalf("capture.RunShadowVerify: %v", err)
	}
	finalPrune := analysis.PruneUnusedCSS(trace.CSSCoverage, invariant)

	if !finalPrune.LayoutInvariant.Verified {
		t.Fatalf("expected LayoutInvariant.Verified=true, failures=%v maxBoxDelta=%.2f styleMismatches=%d consoleErrs=%d",
			invariant.Failures, invariant.MaxBoxDeltaPx, invariant.StyleMismatches, invariant.NewConsoleErrors)
	}
	if invariant.ElementsChecked == 0 {
		t.Fatal("expected ElementsChecked > 0")
	}
	if invariant.MaxBoxDeltaPx > 2.0 {
		t.Fatalf("expected MaxBoxDeltaPx <= 2.0, got %.2f", invariant.MaxBoxDeltaPx)
	}
}

func TestE2E_ChromiumQuarantineAndDiff(t *testing.T) {
	bin := requireChromium(t)
	s := fixtures.StartSuite(t)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	bloatedCfg := types.AuditConfig{
		TargetURL:         s.BloatedURL(),
		CDP:               true,
		BrowserPath:       bin,
		Iterations:        1,
		Width:             1280,
		Height:            800,
		TimeoutMs:         45000,
		SettleMs:          500,
		Quarantine:        true,
		ResolveSourceMaps: true,
	}

	onePTrace, harCache, err := capture.RunSingleCDP(ctx, bloatedCfg, true, nil)
	if err != nil {
		t.Fatalf("RunSingleCDP(1p_only): %v", err)
	}
	with3PTrace, _, err := capture.RunSingleCDP(ctx, bloatedCfg, false, nil)
	if err != nil {
		t.Fatalf("RunSingleCDP(1p_plus_3p): %v", err)
	}

	var vendorBlockedIn1P bool
	for _, tr := range onePTrace.Transfers {
		if strings.Contains(tr.URL, s.Vendor3PHost()) && tr.BlockedByGate {
			vendorBlockedIn1P = true
		}
	}
	if !vendorBlockedIn1P {
		t.Fatalf("expected vendor 3P script to be BlockedByGate in 1p_only quarantine pass; transfers=%+v", onePTrace.Transfers)
	}

	onePSample := []types.IterationMetrics{{
		Iteration:       1,
		Mode:            "1p_only",
		LCPMs:           onePTrace.Metrics.LCPMs,
		TotalBlockingMs: onePTrace.Metrics.TotalBlockingMs,
		LoAFCount:       onePTrace.Metrics.LoAFCount,
		TransferBytes:   onePTrace.Metrics.TransferBytes,
	}}
	threePSample := []types.IterationMetrics{{
		Iteration:       1,
		Mode:            "1p_plus_3p",
		LCPMs:           with3PTrace.Metrics.LCPMs,
		TotalBlockingMs: with3PTrace.Metrics.TotalBlockingMs,
		LoAFCount:       with3PTrace.Metrics.LoAFCount,
		TransferBytes:   with3PTrace.Metrics.TransferBytes,
	}}

	qRes := analysis.BuildQuarantine(nil, onePSample, threePSample, onePTrace.OriginLedger, with3PTrace.OriginLedger, len(harCache))
	if !qRes.Enabled {
		t.Fatal("expected QuarantineResult.Enabled=true")
	}
	if qRes.With3P.TotalBlockingMs <= qRes.OnePOnly.TotalBlockingMs {
		t.Fatalf("expected 1P+3P blocking (%.2fms) > 1P-only blocking (%.2fms)",
			qRes.With3P.TotalBlockingMs, qRes.OnePOnly.TotalBlockingMs)
	}

	// Compare /clean (base) vs /bloated (PR) across statistical diff gate.
	cleanCfg := bloatedCfg
	cleanCfg.TargetURL = s.CleanURL()
	cleanCfg.Quarantine = false
	cleanTrace, _, err := capture.RunMultiIteration(ctx, cleanCfg)
	if err != nil {
		t.Fatalf("RunMultiIteration(clean): %v", err)
	}
	bloatedFullCfg := bloatedCfg
	bloatedFullCfg.Quarantine = false
	bloatedFullCfg.Journey = []types.JourneyStep{{Action: "click", Selector: "#checkout-btn", WaitMs: 200}}
	bloatedTrace, _, err := capture.RunMultiIteration(ctx, bloatedFullCfg)
	if err != nil {
		t.Fatalf("RunMultiIteration(bloated): %v", err)
	}

	diffRep := analysis.CompareTraces(cleanTrace, bloatedTrace, types.DiffThresholds{
		Alpha:              0.05,
		MinCliffsDelta:     0.33,
		MaxBlockingDeltaMs: 10,
	})
	if diffRep.Passed {
		t.Fatalf("expected clean -> bloated diff gate to FAIL, but Passed=true; comparisons=%+v", diffRep.Comparisons)
	}
	if len(diffRep.FailureReasons) == 0 {
		t.Fatal("expected non-empty FailureReasons on clean -> bloated regression")
	}

	if dt := report.RenderDiffTerminal(diffRep, true); !strings.Contains(dt, "FAIL") {
		t.Fatalf("expected FAIL in RenderDiffTerminal:\n%s", dt)
	}
	if dm := report.RenderDiffMarkdown(diffRep); !strings.Contains(dm, "total_blocking_ms") {
		t.Fatalf("expected total_blocking_ms in RenderDiffMarkdown:\n%s", dm)
	}
}

func TestE2E_EmbeddedUIServerChromium(t *testing.T) {
	bin := requireChromium(t)
	s := fixtures.StartSuite(t)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	trace, _, err := capture.RunMultiIteration(ctx, types.AuditConfig{
		TargetURL:         s.BloatedURL(),
		CDP:               true,
		BrowserPath:       bin,
		Iterations:        1,
		Width:             1280,
		Height:            800,
		TimeoutMs:         45000,
		SettleMs:          400,
		ResolveSourceMaps: true,
	})
	if err != nil {
		t.Fatalf("capture.RunMultiIteration: %v", err)
	}
	analysis.EnrichTrace(trace, s.BaseOrigin(), nil)

	srv, err := server.New(server.Config{
		Addr:   "127.0.0.1:0",
		Traces: []*types.AuditTrace{trace},
		RunAudit: func(runCtx context.Context, cfg types.AuditConfig) (*types.AuditTrace, error) {
			tr, _, rerr := capture.RunMultiIteration(runCtx, cfg)
			return tr, rerr
		},
		RunDiff: analysis.CompareTraces,
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	errCh := make(chan error, 1)
	go func() {
		if lerr := srv.ListenAndServe(); lerr != nil && !errors.Is(lerr, http.ErrServerClosed) {
			errCh <- lerr
		}
	}()
	t.Cleanup(func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer shutCancel()
		_ = srv.Shutdown(shutCtx)
	})

	bp, err := platform.LaunchBrowser(ctx, bin, 1280, 800, false)
	if err != nil {
		t.Fatalf("platform.LaunchBrowser: %v", err)
	}
	defer bp.Close()

	_, pageWS, err := cdp.DiscoverPageTarget(ctx, bp.DebugHTTPURL)
	if err != nil {
		t.Fatalf("cdp.DiscoverPageTarget: %v", err)
	}
	client, err := cdp.Dial(ctx, pageWS)
	if err != nil {
		t.Fatalf("cdp.Dial: %v", err)
	}
	defer client.Close()

	var jsErrors []string
	client.On("Runtime.exceptionThrown", func(_ string, raw json.RawMessage) {
		jsErrors = append(jsErrors, string(raw))
	})

	if err := client.Call(ctx, "", "Page.enable", nil, nil); err != nil {
		t.Fatalf("Page.enable: %v", err)
	}
	if err := client.Call(ctx, "", "Runtime.enable", nil, nil); err != nil {
		t.Fatalf("Runtime.enable: %v", err)
	}

	uiURL := "http://" + srv.Addr() + "/"
	if err := client.Call(ctx, "", "Page.navigate", map[string]any{"url": uiURL}, nil); err != nil {
		t.Fatalf("Page.navigate(%s): %v", uiURL, err)
	}

	// Poll until SPA hydrates #kpi-cards and #trace-select from /api/traces.
	deadline := time.Now().Add(12 * time.Second)
	type uiState struct {
		Badge      string `json:"badge"`
		KpiCount   int    `json:"kpiCount"`
		TraceCount int    `json:"traceCount"`
	}
	var st uiState
	for time.Now().Before(deadline) {
		select {
		case serr := <-errCh:
			t.Fatalf("server ListenAndServe failed: %v", serr)
		default:
		}
		var evalOut struct {
			Result struct {
				Value uiState `json:"value"`
			} `json:"result"`
		}
		err := client.Call(ctx, "", "Runtime.evaluate", map[string]any{
			"expression": `(() => ({
				badge: (document.getElementById("source-badge")?.textContent || "").trim(),
				kpiCount: document.querySelectorAll("#kpi-cards > *").length,
				traceCount: document.querySelectorAll("#trace-select option").length
			}))()`,
			"returnByValue": true,
		}, &evalOut)
		if err == nil {
			st = evalOut.Result.Value
			if st.KpiCount > 0 && st.TraceCount > 0 && st.Badge != "" && st.Badge != "Initializing…" {
				break
			}
		}
		time.Sleep(150 * time.Millisecond)
	}

	if st.KpiCount == 0 || st.TraceCount == 0 {
		t.Fatalf("embedded UI did not hydrate KPI cards / traces cleanly: %+v (jsErrors=%v)", st, jsErrors)
	}
	if len(jsErrors) > 0 {
		t.Fatalf("unexpected JS runtime exceptions on embedded UI: %v", jsErrors)
	}
}

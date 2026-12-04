package analysis

import (
	"math"
	"strings"
	"testing"

	"github.com/imadeddinedz/loaftap/internal/types"
)

func TestMedianAndMAD(t *testing.T) {
	if got := Median(nil); got != 0 {
		t.Fatalf("Median(nil) = %v, want 0", got)
	}
	if m, mad := MedianMAD(nil); m != 0 || mad != 0 {
		t.Fatalf("MedianMAD(nil) = (%v, %v), want (0, 0)", m, mad)
	}

	orig := []float64{9, 1, 5, 3, 7}
	snap := append([]float64(nil), orig...)
	if got := Median(orig); got != 5 {
		t.Fatalf("Median(odd) = %v, want 5", got)
	}
	for i := range orig {
		if orig[i] != snap[i] {
			t.Fatalf("Median mutated input slice at index %d", i)
		}
	}

	if got := Median([]float64{10, 2, 4, 8}); got != 6 {
		t.Fatalf("Median(even) = %v, want 6", got)
	}

	m, mad := MedianMAD([]float64{1, 1, 2, 2, 4, 6, 9})
	if m != 2 {
		t.Fatalf("MedianMAD median = %v, want 2", m)
	}
	// Deviations from 2: [1, 1, 0, 0, 2, 4, 7] -> sorted [0, 0, 1, 1, 2, 4, 7] -> MAD = 1
	if mad != 1 {
		t.Fatalf("MedianMAD mad = %v, want 1", mad)
	}

	m2, mad2 := MedianMAD([]float64{42, 42, 42})
	if m2 != 42 || mad2 != 0 {
		t.Fatalf("MedianMAD constant = (%v, %v), want (42, 0)", m2, mad2)
	}
}

func TestMannWhitneyUAndCliffMagnitude(t *testing.T) {
	// Edge case: empty input.
	u, p, d := MannWhitneyU(nil, []float64{1, 2, 3})
	if u != 0 || p != 1.0 || d != 0 {
		t.Fatalf("empty input = (%v, %v, %v), want (0, 1, 0)", u, p, d)
	}

	// Edge case: all tied values (zero variance).
	u, p, d = MannWhitneyU([]float64{5, 5, 5}, []float64{5, 5, 5})
	if p != 1.0 || d != 0 || math.Abs(u-4.5) > 1e-9 {
		t.Fatalf("all tied = (%v, %v, %v), want (4.5, 1, 0)", u, p, d)
	}

	// Edge case: n1=1, n2=1 exact p=1.0.
	u, p, d = MannWhitneyU([]float64{10}, []float64{20})
	if u != 0 || p != 1.0 || d != -1.0 {
		t.Fatalf("n=1,1 = (%v, %v, %v), want (0, 1, -1)", u, p, d)
	}

	// Separated samples (n=6 vs n=6): should be strongly significant.
	a := []float64{10, 11, 12, 13, 14, 15}
	b := []float64{50, 52, 54, 56, 58, 60}
	u, p, d = MannWhitneyU(b, a)
	if u != 0 {
		t.Fatalf("separated U = %v, want 0", u)
	}
	if p >= 0.01 {
		t.Fatalf("separated pValue = %v, want < 0.01", p)
	}
	if d != 1.0 {
		t.Fatalf("separated cliffsDelta = %v, want 1.0", d)
	}

	// Tied samples with clear shift.
	x := []float64{1, 2, 2, 3, 3, 3}
	y := []float64{3, 4, 4, 5, 5, 6}
	_, pTie, dTie := MannWhitneyU(y, x)
	if pTie >= 0.05 || dTie <= 0.7 {
		t.Fatalf("tied shift p=%v cliff=%v, expected significant positive shift", pTie, dTie)
	}

	cases := []struct {
		d    float64
		want string
	}{
		{0.0, "negligible"},
		{-0.146, "negligible"},
		{0.147, "small"},
		{-0.329, "small"},
		{0.33, "medium"},
		{-0.473, "medium"},
		{0.474, "large"},
		{-1.0, "large"},
	}
	for _, tc := range cases {
		if got := CliffMagnitude(tc.d); got != tc.want {
			t.Errorf("CliffMagnitude(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}

func TestVendorNameAndAllowlist(t *testing.T) {
	if got := VendorName("https://www.googletagmanager.com/gtag/js?id=G-123"); got != "Google Tag Manager" {
		t.Fatalf("VendorName(GTM) = %q", got)
	}
	if got := VendorName("connect.facebook.net"); got != "Meta Pixel" {
		t.Fatalf("VendorName(Meta) = %q", got)
	}
	if got := VendorName("https://cdn.unknown-vendor.example:8443/a.js"); got != "cdn.unknown-vendor.example" {
		t.Fatalf("VendorName(unknown) = %q", got)
	}

	allow := []string{"*.trusted-cdn.com", "analytics.example.org", ".widget.io"}
	if !HostMatchesAllowlist("edge.trusted-cdn.com", allow) {
		t.Fatal("expected wildcard subdomain match")
	}
	if !HostMatchesAllowlist("deep.edge.trusted-cdn.com", allow) {
		t.Fatal("expected multi-level wildcard subdomain match")
	}
	if HostMatchesAllowlist("trusted-cdn.com", allow) {
		t.Fatal("wildcard *.trusted-cdn.com should not match bare apex")
	}
	if !HostMatchesAllowlist("ANALYTICS.EXAMPLE.ORG:443", allow) {
		t.Fatal("expected case-insensitive exact match ignoring port")
	}
	if !HostMatchesAllowlist("widget.io", allow) || !HostMatchesAllowlist("cdn.widget.io", allow) {
		t.Fatal("expected leading-dot allowlist entry to match apex and subdomain")
	}
	if HostMatchesAllowlist("evil-trusted-cdn.com", allow) {
		t.Fatal("suffix spoofing domain must not match")
	}
}

func TestEnrichTraceAttributionCycleSafeAndMetrics(t *testing.T) {
	trace := &types.AuditTrace{
		TargetURL: "https://shop.example.com/",
		IterationSamples: []types.IterationMetrics{
			{Iteration: 1, TTFBMs: 50, FCPMs: 400, LCPMs: 1200, CLS: 0.01, INPMs: 80, LoAFCount: 2, TotalLoAFDurationMs: 150, TotalBlockingMs: 100, TransferBytes: 500000, UnusedJSBytes: 100000, UnusedCSSBytes: 20000},
			{Iteration: 2, TTFBMs: 60, FCPMs: 450, LCPMs: 1500, CLS: 0.02, INPMs: 110, LoAFCount: 4, TotalLoAFDurationMs: 250, TotalBlockingMs: 180, TransferBytes: 600000, UnusedJSBytes: 120000, UnusedCSSBytes: 25000},
			{Iteration: 3, TTFBMs: 55, FCPMs: 420, LCPMs: 1300, CLS: 0.015, INPMs: 95, LoAFCount: 3, TotalLoAFDurationMs: 200, TotalBlockingMs: 140, TransferBytes: 550000, UnusedJSBytes: 110000, UnusedCSSBytes: 22000},
		},
		Transfers: []types.ResourceTransfer{
			{RequestID: "1", URL: "https://shop.example.com/", ResourceType: "Document", EncodedBytes: 20000},
			{RequestID: "2", URL: "https://cdn.example.com/app.js", ResourceType: "Script", EncodedBytes: 120000, InitiatorURL: "https://shop.example.com/"},
			{RequestID: "3", URL: "https://www.googletagmanager.com/gtm.js", ResourceType: "Script", EncodedBytes: 90000, InitiatorChain: []string{"https://shop.example.com/", "https://cdn.example.com/app.js"}},
			{RequestID: "4", URL: "https://static.hotjar.com/c/hotjar.js", ResourceType: "Script", EncodedBytes: 300000, InitiatorURL: "https://www.googletagmanager.com/gtm.js"},
			// Deliberate cycle in initiator graph to test cycle safety:
			{RequestID: "5", URL: "https://cycle-a.test/a.js", ResourceType: "Script", EncodedBytes: 1000, InitiatorURL: "https://cycle-b.test/b.js"},
			{RequestID: "6", URL: "https://cycle-b.test/b.js", ResourceType: "Script", EncodedBytes: 1000, InitiatorURL: "https://cycle-a.test/a.js"},
		},
		JSCoverage: []types.ScriptCoverage{
			{ScriptID: "js1", URL: "https://www.googletagmanager.com/gtm.js", TotalBytes: 200000, UnusedBytes: 160000, UnusedPct: 80},
		},
		CSSCoverage: []types.StylesheetCoverage{
			{StyleSheetID: "css1", SourceURL: "https://cdn.example.com/app.css", TotalBytes: 80000, UnusedBytes: 48000, UnusedPct: 60},
		},
		LoAFEntries: []types.LoAFEntry{
			{
				ID:                 "l1",
				DurationMs:         180,
				BlockingDurationMs: 130,
				Scripts: []types.LoAFScript{
					{SourceURL: "https://www.googletagmanager.com/gtm.js", SourceCharPosition: 420, DurationMs: 120},
					{SourceURL: "https://cdn.example.com/app.js", SourceCharPosition: 10, DurationMs: 60},
				},
			},
			{
				ID:                 "l2",
				DurationMs:         270,
				BlockingDurationMs: 220,
				Scripts: []types.LoAFScript{
					{SourceURL: "https://static.hotjar.com/c/hotjar.js", SourceCharPosition: 88, DurationMs: 220},
				},
			},
		},
		ReflowEvents: []types.ReflowEvent{
			{TimestampMs: 100, DurationMs: 12, ScriptURL: "https://cdn.example.com/app.js", LineNumber: 12, ColumnNumber: 4},
			{TimestampMs: 120, DurationMs: 14, ScriptURL: "https://cdn.example.com/app.js", LineNumber: 15, ColumnNumber: 4},
			{TimestampMs: 140, DurationMs: 10, ScriptURL: "https://cdn.example.com/app.js", LineNumber: 18, ColumnNumber: 4},
		},
	}

	resolver := func(scriptURL string, charPos int) (string, int, int, string, string, bool) {
		if strings.Contains(scriptURL, "app.js") && charPos == 10 {
			return "src/cart.ts", 45, 9, "recalcTotals", "el.getBoundingClientRect()", true
		}
		return "", 0, 0, "", "", false
	}

	EnrichTrace(trace, "shop.example.com", resolver)

	// Verify 1p/3p classification.
	if trace.Transfers[1].Category != "1p" {
		t.Fatalf("cdn.example.com category = %q, want 1p", trace.Transfers[1].Category)
	}
	if trace.Transfers[2].Category != "3p" || trace.Transfers[3].Category != "3p" {
		t.Fatalf("expected 3p classification for GTM and Hotjar")
	}

	// Verify source-map resolution on LoAF script.
	appScript := trace.LoAFEntries[0].Scripts[1]
	if appScript.OriginalFile != "src/cart.ts" || appScript.OriginalLine != 45 || appScript.OriginalSymbol != "recalcTotals" {
		t.Fatalf("source resolution failed: %+v", appScript)
	}

	// Verify transitive InitiatorGraph depths and cycle termination.
	depthByChild := make(map[string]int)
	for _, e := range trace.InitiatorGraph {
		depthByChild[e.ChildURL] = e.Depth
	}
	if depthByChild["https://cdn.example.com/app.js"] != 1 {
		t.Fatalf("app.js depth = %d, want 1", depthByChild["https://cdn.example.com/app.js"])
	}
	if depthByChild["https://www.googletagmanager.com/gtm.js"] != 2 {
		t.Fatalf("gtm.js depth = %d, want 2", depthByChild["https://www.googletagmanager.com/gtm.js"])
	}
	if depthByChild["https://static.hotjar.com/c/hotjar.js"] != 3 {
		t.Fatalf("hotjar.js depth = %d, want 3", depthByChild["https://static.hotjar.com/c/hotjar.js"])
	}

	// Verify OriginLedger ordering (LoAFBlockingMs desc: Hotjar 220ms > GTM 86.67ms > cdn 43.33ms).
	if len(trace.OriginLedger) < 3 {
		t.Fatalf("OriginLedger length = %d, want >= 3", len(trace.OriginLedger))
	}
	if trace.OriginLedger[0].Host != "static.hotjar.com" || trace.OriginLedger[0].VendorName != "Hotjar" {
		t.Fatalf("top blocking origin = %+v, want Hotjar", trace.OriginLedger[0])
	}
	if trace.OriginLedger[1].Host != "www.googletagmanager.com" {
		t.Fatalf("second blocking origin = %+v, want GTM", trace.OriginLedger[1])
	}
	if len(trace.OriginLedger[1].InitiatedHosts) != 1 || trace.OriginLedger[1].InitiatedHosts[0] != "static.hotjar.com" {
		t.Fatalf("GTM InitiatedHosts = %v, want [static.hotjar.com]", trace.OriginLedger[1].InitiatedHosts)
	}

	var shareSum float64
	for _, o := range trace.OriginLedger {
		shareSum += o.ShareOfBlockingPct
	}
	if math.Abs(shareSum-100.0) > 1e-6 {
		t.Fatalf("ShareOfBlockingPct sum = %v, want 100", shareSum)
	}

	// Verify median summary metrics + P95LoAFBlockingMs.
	if trace.Metrics.LCPMs != 1300 || trace.Metrics.TotalBlockingMs != 140 {
		t.Fatalf("unexpected summarized medians: %+v", trace.Metrics)
	}
	if trace.Metrics.P95LoAFBlockingMs != 220 {
		t.Fatalf("P95LoAFBlockingMs = %v, want 220", trace.Metrics.P95LoAFBlockingMs)
	}

	// Verify Findings generated and sorted with critical/high first.
	if len(trace.Findings) < 4 {
		t.Fatalf("expected >= 4 findings, got %d", len(trace.Findings))
	}
	if trace.Findings[0].Severity != "critical" {
		t.Fatalf("expected top finding severity critical, got %q", trace.Findings[0].Severity)
	}
}

func TestBuildQuarantineAndDiffTransitiveHosts(t *testing.T) {
	added, removed, unauth := DiffTransitiveHosts(
		[]string{"cdn.allowed.com", "old-tracker.com"},
		[]string{"sub.allowed.com", "evil-ad.net", "cdn.allowed.com"},
		[]string{"*.allowed.com"},
	)
	if strings.Join(added, ",") != "evil-ad.net,sub.allowed.com" {
		t.Fatalf("added = %v", added)
	}
	if strings.Join(removed, ",") != "old-tracker.com" {
		t.Fatalf("removed = %v", removed)
	}
	if strings.Join(unauth, ",") != "evil-ad.net" {
		t.Fatalf("unauthorized = %v", unauth)
	}

	onePSamples := []types.IterationMetrics{
		{Iteration: 1, LCPMs: 1000, TotalBlockingMs: 40, LoAFCount: 1, TransferBytes: 200000},
		{Iteration: 2, LCPMs: 1050, TotalBlockingMs: 45, LoAFCount: 1, TransferBytes: 205000},
		{Iteration: 3, LCPMs: 1020, TotalBlockingMs: 42, LoAFCount: 1, TransferBytes: 202000},
		{Iteration: 4, LCPMs: 1030, TotalBlockingMs: 44, LoAFCount: 1, TransferBytes: 201000},
		{Iteration: 5, LCPMs: 1010, TotalBlockingMs: 41, LoAFCount: 1, TransferBytes: 203000},
	}
	threePSamples := []types.IterationMetrics{
		{Iteration: 1, LCPMs: 1600, TotalBlockingMs: 240, LoAFCount: 4, TransferBytes: 500000},
		{Iteration: 2, LCPMs: 1650, TotalBlockingMs: 260, LoAFCount: 5, TransferBytes: 510000},
		{Iteration: 3, LCPMs: 1620, TotalBlockingMs: 250, LoAFCount: 4, TransferBytes: 505000},
		{Iteration: 4, LCPMs: 1640, TotalBlockingMs: 255, LoAFCount: 5, TransferBytes: 508000},
		{Iteration: 5, LCPMs: 1610, TotalBlockingMs: 245, LoAFCount: 4, TransferBytes: 502000},
	}

	onePOrigins := []types.OriginSummary{
		{Origin: "https://example.com", Host: "example.com", Category: "1p"},
	}
	threePOrigins := []types.OriginSummary{
		{Origin: "https://example.com", Host: "example.com", Category: "1p", InitiatedHosts: []string{"cdn.allowed.com"}},
		{Origin: "https://rogue.ads.net", Host: "rogue.ads.net", Category: "3p"},
	}

	qr := BuildQuarantine([]string{"*.allowed.com"}, onePSamples, threePSamples, onePOrigins, threePOrigins, 14)
	if !qr.Enabled || qr.IterationsPerArm != 5 || qr.PinnedAssetCount != 14 {
		t.Fatalf("unexpected quarantine metadata: %+v", qr)
	}
	if qr.BlockingDeltaMs <= 200 || qr.LCPDeltaMs <= 500 {
		t.Fatalf("unexpected deltas: blocking=%v lcp=%v", qr.BlockingDeltaMs, qr.LCPDeltaMs)
	}
	if qr.BlockingStat == nil || !qr.BlockingStat.Regressed || !qr.BlockingStat.Significant {
		t.Fatalf("expected significant BlockingStat regression: %+v", qr.BlockingStat)
	}
	if qr.LCPStat == nil || !qr.LCPStat.Regressed {
		t.Fatalf("expected LCPStat regression: %+v", qr.LCPStat)
	}
	if strings.Join(qr.UnauthorizedHosts, ",") != "rogue.ads.net" {
		t.Fatalf("UnauthorizedHosts = %v, want [rogue.ads.net]", qr.UnauthorizedHosts)
	}
}

func TestPruneUnusedCSS(t *testing.T) {
	cssSrc := strings.Join([]string{
		"@charset \"UTF-8\";",
		"@import url('base.css');",
		"@layer base;",
		"@font-face { font-family: 'Inter'; src: url(inter.woff2); }",
		"@keyframes spin { to { transform: rotate(360deg); } }",
		"@property --accent { syntax: '<color>'; inherits: false; initial-value: #000; }",
		".hero { color: #111; }",
		".dead-banner { display: none; }",
		".btn:hover { color: #fff; }",
		".input:focus { outline: 2px solid blue; }",
		".btn:active { opacity: 0.8; }",
		".chk:checked { background: green; }",
		"[aria-expanded=\"true\"] { display: block; }",
		".drawer.is-open { transform: none; }",
		".tab.active { font-weight: bold; }",
		".modal.open { visibility: visible; }",
		".toast.show { opacity: 1; }",
		".dead-footer { margin-top: 99px; }",
	}, "\n") + "\n"

	type ruleSpec struct {
		prefix string
		used   bool
	}
	specs := []ruleSpec{
		{"@charset", false},
		{"@import", false},
		{"@layer", false},
		{"@font-face", false},
		{"@keyframes", false},
		{"@property", false},
		{".hero", true},
		{".dead-banner", false},
		{".btn:hover", false},
		{".input:focus", false},
		{".btn:active", false},
		{".chk:checked", false},
		{"[aria-expanded", false},
		{".drawer.is-open", false},
		{".tab.active", false},
		{".modal.open", false},
		{".toast.show", false},
		{".dead-footer", false},
	}

	var rules []types.CSSRuleSpan
	for _, sp := range specs {
		idx := strings.Index(cssSrc, sp.prefix)
		if idx < 0 {
			t.Fatalf("missing test rule %q", sp.prefix)
		}
		nl := strings.IndexByte(cssSrc[idx:], '\n')
		end := idx + nl
		sel := cssSrc[idx:end]
		if brace := strings.IndexByte(sel, '{'); brace > 0 {
			sel = strings.TrimSpace(sel[:brace])
		}
		rules = append(rules, types.CSSRuleSpan{
			StartOffset: idx,
			EndOffset:   end,
			Selector:    sel,
			Used:        sp.used,
		})
	}

	layout := types.LayoutInvariantReport{
		Verified:        true,
		ElementsChecked: 42,
	}

	rep := PruneUnusedCSS([]types.StylesheetCoverage{
		{
			StyleSheetID: "ss1",
			SourceURL:    "https://example.com/assets/main.css",
			SourceText:   cssSrc,
			Rules:        rules,
		},
	}, layout)

	if !rep.Generated || rep.FilesModified != 1 || rep.RulesRemoved != 2 {
		t.Fatalf("unexpected prune report summary: %+v", rep)
	}
	if len(rep.Hunks) != 1 || rep.Hunks[0].SkippedDynamic != 9 {
		t.Fatalf("expected SkippedDynamic=9, got %+v", rep.Hunks)
	}
	pruned := rep.PrunedOverrides["https://example.com/assets/main.css"]
	if pruned == "" {
		t.Fatal("missing PrunedOverrides entry")
	}
	for _, mustKeep := range []string{
		"@charset", "@import", "@layer", "@font-face", "@keyframes", "@property",
		".hero", ".btn:hover", ".input:focus", ".btn:active", ".chk:checked",
		"[aria-expanded", ".drawer.is-open", ".tab.active", ".modal.open", ".toast.show",
	} {
		if !strings.Contains(pruned, mustKeep) {
			t.Fatalf("expected pruned CSS to preserve %q", mustKeep)
		}
	}
	for _, mustRemove := range []string{".dead-banner", ".dead-footer"} {
		if strings.Contains(pruned, mustRemove) {
			t.Fatalf("expected pruned CSS to remove %q", mustRemove)
		}
	}
	if !strings.Contains(rep.UnifiedDiff, "--- a/assets/main.css\n+++ b/assets/main.css\n") {
		t.Fatalf("invalid unified diff header:\n%s", rep.UnifiedDiff)
	}
	if !strings.Contains(rep.UnifiedDiff, "@@ -") || !strings.Contains(rep.UnifiedDiff, "-.dead-banner") || !strings.Contains(rep.UnifiedDiff, "-.dead-footer") {
		t.Fatalf("invalid unified diff hunks:\n%s", rep.UnifiedDiff)
	}
	if !rep.LayoutInvariant.Verified || rep.LayoutInvariant.ElementsChecked != 42 {
		t.Fatalf("layout invariant not propagated: %+v", rep.LayoutInvariant)
	}
}

func TestCompareTraces(t *testing.T) {
	makeTrace := func(url string, blkBase, lcpBase float64, origins []types.OriginSummary) *types.AuditTrace {
		samples := make([]types.IterationMetrics, 5)
		for i := range samples {
			samples[i] = types.IterationMetrics{
				Iteration:       i + 1,
				TTFBMs:          50,
				FCPMs:           300,
				LCPMs:           lcpBase + float64(i*5),
				CLS:             0.01,
				INPMs:           80,
				LoAFCount:       2,
				TotalBlockingMs: blkBase + float64(i*2),
				TransferBytes:   250000,
			}
		}
		return &types.AuditTrace{
			TargetURL:        url,
			IterationSamples: samples,
			OriginLedger:     origins,
		}
	}

	baseOrigins := []types.OriginSummary{
		{Origin: "https://example.com", Host: "example.com", Category: "1p", LoAFBlockingMs: 40, TransferBytes: 150000},
		{Origin: "https://cdn.trusted.com", Host: "cdn.trusted.com", Category: "3p", LoAFBlockingMs: 20, TransferBytes: 100000},
	}
	prPassOrigins := []types.OriginSummary{
		{Origin: "https://example.com", Host: "example.com", Category: "1p", LoAFBlockingMs: 42, TransferBytes: 150000},
		{Origin: "https://cdn.trusted.com", Host: "cdn.trusted.com", Category: "3p", LoAFBlockingMs: 21, TransferBytes: 100000},
	}

	base := makeTrace("https://example.com", 50, 1000, baseOrigins)
	prSmallShift := makeTrace("https://example.com", 56, 1010, prPassOrigins)

	// Cap tolerance should allow small +6ms blocking shift within 50ms budget.
	passRep := CompareTraces(base, prSmallShift, types.DiffThresholds{
		Alpha:              0.05,
		MinCliffsDelta:     0.33,
		MaxBlockingDeltaMs: 50,
		MaxLCPDeltaMs:      100,
		FailOn3PDrift:      true,
		Allowed3PHosts:     []string{"cdn.trusted.com"},
	})
	if !passRep.Passed {
		t.Fatalf("expected passing report within tolerance, got reasons: %v", passRep.FailureReasons)
	}

	// Regression + unauthorized 3P host should fail with clear reasons.
	prFailOrigins := []types.OriginSummary{
		{Origin: "https://example.com", Host: "example.com", Category: "1p", LoAFBlockingMs: 40, TransferBytes: 150000},
		{Origin: "https://unauth-tracker.io", Host: "unauth-tracker.io", Category: "3p", LoAFBlockingMs: 200, TransferBytes: 300000},
	}
	prRegressed := makeTrace("https://pr.example.com", 260, 1800, prFailOrigins)
	failRep := CompareTraces(base, prRegressed, types.DiffThresholds{
		Alpha:              0.05,
		MinCliffsDelta:     0.33,
		MaxBlockingDeltaMs: 50,
		MaxLCPDeltaMs:      100,
		FailOn3PDrift:      true,
		Allowed3PHosts:     []string{"cdn.trusted.com"},
	})
	if failRep.Passed {
		t.Fatal("expected failing DiffReport for regression + 3P drift")
	}
	if len(failRep.FailureReasons) < 3 {
		t.Fatalf("expected >= 3 failure reasons (blocking, lcp, 3p), got %v", failRep.FailureReasons)
	}
	if strings.Join(failRep.TransitiveHostsAdded, ",") != "unauth-tracker.io" {
		t.Fatalf("TransitiveHostsAdded = %v", failRep.TransitiveHostsAdded)
	}
	if strings.Join(failRep.TransitiveHostsRemoved, ",") != "cdn.trusted.com" {
		t.Fatalf("TransitiveHostsRemoved = %v", failRep.TransitiveHostsRemoved)
	}
	if strings.Join(failRep.UnauthorizedHosts, ",") != "unauth-tracker.io" {
		t.Fatalf("UnauthorizedHosts = %v", failRep.UnauthorizedHosts)
	}
}

package report

import (
	"encoding/json"
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"github.com/imadeddinedz/loaftap/internal/types"
)

func sampleTrace() *types.AuditTrace {
	return &types.AuditTrace{
		Version:         "0.2.0",
		TargetURL:       "https://shop.example.com/checkout?a=1&b=2",
		CapturedAt:      time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
		Mode:            "quarantine",
		Viewport:        types.ViewportInfo{Width: 1280, Height: 800, Mobile: false},
		Iterations:      5,
		ChromiumVersion: "HeadlessChrome/131.0",
		StaticAudit: &types.StaticAuditResult{
			HTTPStatus:           200,
			HTMLBytes:            42100,
			BlockingHeadScripts:  []string{"https://cdn.vendor.test/tag.js"},
			AsyncDeferScripts:    []string{"https://shop.example.com/app.js"},
			BlockingStylesheets:  []string{"https://shop.example.com/main.css"},
			PreloadHints:         []string{"https://shop.example.com/hero.woff2"},
			MissingImgDimensions: []string{"/hero.png"},
			JSONLDCount:          1,
			InlineScriptBytes:    1200,
			InlineStyleBytes:     400,
			VendorSignatures:     []string{"Google Tag Manager", "Meta Pixel"},
			ExternalOrigins:      []string{"https://www.googletagmanager.com", "https://connect.facebook.net"},
			HasViewportMeta:      true,
		},
		Metrics: types.SummaryMetrics{
			TTFBMs:              95.2,
			FCPMs:               620.0,
			LCPMs:               1840.5,
			LCPElement:          "img.hero-banner",
			CLS:                 0.042,
			INPMs:               240.0,
			LoAFCount:           3,
			TotalLoAFDurationMs: 410.0,
			TotalBlockingMs:     260.0,
			P95LoAFBlockingMs:   145.0,
			ForcedReflowCount:   2,
			DOMNodes:            1420,
			JSHeapUsedBytes:     18 * 1024 * 1024,
			TransferBytes:       980 * 1024,
			TotalJSBytes:        640 * 1024,
			UnusedJSBytes:       310 * 1024,
			TotalCSSBytes:       120 * 1024,
			UnusedCSSBytes:      75 * 1024,
			ConsoleErrors:       1,
		},
		LoAFEntries: []types.LoAFEntry{
			{
				ID:                 "loaf-1",
				StartTimeMs:        120.0,
				DurationMs:         210.0,
				BlockingDurationMs: 160.0,
				RenderStartMs:      300.0,
				StyleAndLayoutMs:   310.0,
				InteractionTrigger: "pointerdown",
				Scripts: []types.LoAFScript{
					{
						Invoker:                "DIV.onclick",
						InvokerType:            "event-listener",
						SourceURL:              "https://shop.example.com/assets/bundle.js",
						Origin:                 "https://shop.example.com",
						Category:               "1p",
						ExecutionStartMs:       125.0,
						DurationMs:             130.0,
						ForcedStyleAndLayoutMs: 28.0,
						OriginalFile:           "src/checkout/CartButton.tsx",
						OriginalLine:           42,
						OriginalCol:            9,
						OriginalSymbol:         "handleCheckoutClick",
					},
					{
						Invoker:          "https://www.googletagmanager.com/gtm.js?id=GTM-1&x=<y>",
						InvokerType:      "classic-script",
						SourceURL:        "https://www.googletagmanager.com/gtm.js",
						Origin:           "https://www.googletagmanager.com",
						Category:         "3p",
						ExecutionStartMs: 260.0,
						DurationMs:       55.0,
					},
				},
			},
			{
				ID:                 "loaf-2",
				StartTimeMs:        420.0,
				DurationMs:         85.0,
				BlockingDurationMs: 35.0,
				InteractionTrigger: "scroll",
			},
		},
		OriginLedger: []types.OriginSummary{
			{
				Origin:             "https://shop.example.com",
				Host:               "shop.example.com",
				Category:           "1p",
				ResourceCount:      6,
				TransferBytes:      480 * 1024,
				UnusedJSBytes:      90 * 1024,
				LoAFCount:          1,
				LoAFBlockingMs:     130.0,
				ShareOfBlockingPct: 68.4,
			},
			{
				Origin:             "https://www.googletagmanager.com",
				Host:               "www.googletagmanager.com",
				Category:           "3p",
				VendorName:         "Google Tag Manager",
				ResourceCount:      3,
				TransferBytes:      220 * 1024,
				UnusedJSBytes:      140 * 1024,
				LoAFCount:          1,
				LoAFBlockingMs:     60.0,
				ShareOfBlockingPct: 31.6,
				InitiatedHosts:     []string{"connect.facebook.net"},
			},
		},
		InitiatorGraph: []types.InitiatorEdge{
			{
				ParentOrigin: "https://shop.example.com",
				ChildOrigin:  "https://www.googletagmanager.com",
				ParentURL:    "https://shop.example.com/checkout",
				ChildURL:     "https://www.googletagmanager.com/gtm.js",
				ResourceType: "Script",
				Depth:        1,
			},
			{
				ParentOrigin: "https://www.googletagmanager.com",
				ChildOrigin:  "https://connect.facebook.net",
				ParentURL:    "https://www.googletagmanager.com/gtm.js",
				ChildURL:     "https://connect.facebook.net/en_US/fbevents.js",
				ResourceType: "Script",
				Depth:        2,
				Blocked:      true,
			},
		},
		Quarantine: &types.QuarantineResult{
			Enabled:            true,
			IterationsPerArm:   5,
			PinnedAssetCount:   14,
			Allowed3PHosts:     []string{"www.googletagmanager.com"},
			Observed3PHosts:    []string{"www.googletagmanager.com", "connect.facebook.net"},
			UnauthorizedHosts:  []string{"connect.facebook.net"},
			OnePOnly:           types.SummaryMetrics{LCPMs: 1210, TotalBlockingMs: 110, LoAFCount: 1, TransferBytes: 480 * 1024},
			With3P:             types.SummaryMetrics{LCPMs: 1840, TotalBlockingMs: 260, LoAFCount: 3, TransferBytes: 980 * 1024},
			LCPDeltaMs:         630,
			BlockingDeltaMs:    150,
			LoAFCountDelta:     2,
			TransferDeltaBytes: 500 * 1024,
			BlockingStat: &types.MetricComparison{
				Name:        "TotalBlockingMs",
				PValue:      0.0079,
				CliffsDelta: 0.92,
				Magnitude:   "large",
				Significant: true,
			},
		},
		Prune: &types.PruneReport{
			Generated:       true,
			TotalSavedBytes: 48000,
			RulesRemoved:    142,
			FilesModified:   1,
			Hunks: []types.PatchHunk{
				{
					TargetURL:     "https://shop.example.com/main.css",
					FilePath:      "main.css",
					Kind:          "css",
					OriginalBytes: 120000,
					PrunedBytes:   72000,
					SavedBytes:    48000,
					RemovedRules:  142,
				},
			},
			LayoutInvariant: types.LayoutInvariantReport{
				Verified:         true,
				ElementsChecked:  310,
				MaxBoxDeltaPx:    0.25,
				StyleMismatches:  0,
				NewConsoleErrors: 0,
			},
		},
		Findings: []types.Finding{
			{
				RuleID:      "loaftap/loaf-blocking",
				Severity:    "critical",
				Title:       "Long Animation Frame blocks checkout interaction",
				Detail:      "CartButton click handler blocked main thread for 160ms",
				Origin:      "https://shop.example.com",
				SourceFile:  "src/checkout/CartButton.tsx",
				Line:        42,
				Column:      9,
				ImpactMs:    160,
				ImpactBytes: 0,
			},
			{
				RuleID:      "loaftap/unused-js",
				Severity:    "medium",
				Title:       "High unused JS in GTM bundle",
				Detail:      "140KB unused JS evaluated on initial load",
				Origin:      "https://www.googletagmanager.com",
				ImpactBytes: 140 * 1024,
			},
			{
				RuleID:   "loaftap/preload-ok",
				Severity: "info",
				Title:    "Hero font preload detected",
				Detail:   "hero.woff2 preloaded cleanly",
			},
		},
		Timing: types.CaptureTiming{TotalMs: 2350},
	}
}

func sampleDiff(passed bool) *types.DiffReport {
	d := &types.DiffReport{
		BaseURL:        "https://base.example.com",
		PRURL:          "https://pr.example.com",
		BaseIterations: 5,
		PRIterations:   5,
		Passed:         passed,
		Comparisons: []types.MetricComparison{
			{
				Name:          "TotalBlockingMs",
				Unit:          "ms",
				HigherIsWorse: true,
				BaseMedian:    110,
				PRMedian:      245,
				Delta:         135,
				DeltaPct:      122.7,
				PValue:        0.0079,
				CliffsDelta:   0.88,
				Magnitude:     "large",
				Significant:   true,
				Regressed:     !passed,
			},
			{
				Name:          "TransferBytes",
				Unit:          "bytes",
				HigherIsWorse: true,
				BaseMedian:    512 * 1024,
				PRMedian:      480 * 1024,
				Delta:         -32 * 1024,
				DeltaPct:      -6.25,
				PValue:        0.0317,
				CliffsDelta:   -0.60,
				Magnitude:     "large",
				Significant:   true,
				Improved:      true,
			},
		},
		OriginDeltas: []types.OriginDelta{
			{
				Origin:          "https://connect.facebook.net",
				Category:        "3p",
				BaseBlockingMs:  0,
				PRBlockingMs:    95,
				BlockingDeltaMs: 95,
				BaseBytes:       0,
				PRBytes:         120 * 1024,
				BytesDelta:      120 * 1024,
				Status:          "added",
			},
		},
	}
	if !passed {
		d.TransitiveHostsAdded = []string{"connect.facebook.net"}
		d.UnauthorizedHosts = []string{"connect.facebook.net"}
		d.FailureReasons = []string{
			"TotalBlockingMs regressed (+135.0ms, p=0.0079)",
			"Unauthorized 3P host added: connect.facebook.net",
		}
	}
	return d
}

func TestRenderTerminal_ColorAndNoColor(t *testing.T) {
	trace := sampleTrace()

	plain := RenderTerminal(trace, true)
	if strings.Contains(plain, "\033[") {
		t.Fatalf("expected no ANSI escape codes when noColor=true, got:\n%s", plain)
	}
	for _, want := range []string{
		"shop.example.com",
		"Summary Metrics",
		"Origin Attribution Ledger",
		"Top Long Animation Frames",
		"src/checkout/CartButton.tsx:42:9 handleCheckoutClick",
		"3P Quarantine Scorecard",
		"Dead-Code Pruner",
		"VERIFIED",
		"Findings (3)",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("RenderTerminal missing %q", want)
		}
	}

	colored := RenderTerminal(trace, false)
	if !strings.Contains(colored, "\033[") {
		t.Fatalf("expected ANSI escape codes when noColor=false")
	}

	if got := RenderTerminal(nil, true); !strings.Contains(got, "no audit trace") {
		t.Fatalf("unexpected nil trace output: %q", got)
	}
}

func TestRenderDiffTerminal(t *testing.T) {
	failOut := RenderDiffTerminal(sampleDiff(false), true)
	for _, want := range []string{"FAIL", "REGRESSED", "IMPROVED", "connect.facebook.net", "Failure Reasons"} {
		if !strings.Contains(failOut, want) {
			t.Errorf("RenderDiffTerminal(fail) missing %q", want)
		}
	}

	passOut := RenderDiffTerminal(sampleDiff(true), false)
	if !strings.Contains(passOut, "PASS") {
		t.Errorf("RenderDiffTerminal(pass) missing PASS")
	}
	if !strings.Contains(RenderDiffTerminal(nil, true), "no diff report") {
		t.Errorf("unexpected nil diff output")
	}
}

func TestRenderMarkdown(t *testing.T) {
	md := RenderAuditMarkdown(sampleTrace())
	for _, want := range []string{
		"## loaftap Audit:",
		"| Metric | Value |",
		"### Origin Attribution Ledger",
		"### 3P Quarantine Scorecard",
		"### Layout-Verified Dead-Code Prune",
		"src/checkout/CartButton.tsx:42",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("RenderAuditMarkdown missing %q", want)
		}
	}

	diffMD := RenderDiffMarkdown(sampleDiff(false))
	for _, want := range []string{
		"## loaftap Regression Diff: **FAIL**",
		"### Gate Failures",
		"**REGRESSED**",
		"### Third-Party Host Drift",
		"connect.facebook.net",
	} {
		if !strings.Contains(diffMD, want) {
			t.Errorf("RenderDiffMarkdown missing %q", want)
		}
	}

	if !strings.Contains(RenderAuditMarkdown(nil), "No audit trace") {
		t.Errorf("expected nil audit markdown placeholder")
	}
	if !strings.Contains(RenderDiffMarkdown(nil), "No diff report") {
		t.Errorf("expected nil diff markdown placeholder")
	}
}

func TestRenderSARIF_ValidSchemaAndContents(t *testing.T) {
	trace := sampleTrace()
	diff := sampleDiff(false)

	raw, err := RenderSARIF(trace, diff)
	if err != nil {
		t.Fatalf("RenderSARIF error: %v", err)
	}

	var parsed struct {
		Schema  string `json:"$schema"`
		Version string `json:"version"`
		Runs    []struct {
			Tool struct {
				Driver struct {
					Name  string `json:"name"`
					Rules []struct {
						ID string `json:"id"`
					} `json:"rules"`
				} `json:"driver"`
			} `json:"tool"`
			Results []struct {
				RuleID    string `json:"ruleId"`
				Level     string `json:"level"`
				Message   struct {
					Text string `json:"text"`
				} `json:"message"`
				Locations []struct {
					PhysicalLocation struct {
						ArtifactLocation struct {
							URI string `json:"uri"`
						} `json:"artifactLocation"`
						Region *struct {
							StartLine   int `json:"startLine"`
							StartColumn int `json:"startColumn"`
						} `json:"region"`
					} `json:"physicalLocation"`
				} `json:"locations"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("RenderSARIF returned invalid JSON: %v", err)
	}
	if parsed.Version != "2.1.0" || !strings.Contains(parsed.Schema, "sarif-schema-2.1.0") {
		t.Fatalf("unexpected SARIF version/schema: %s / %s", parsed.Version, parsed.Schema)
	}
	if len(parsed.Runs) != 1 || parsed.Runs[0].Tool.Driver.Name != "loaftap" {
		t.Fatalf("unexpected SARIF runs/driver: %+v", parsed.Runs)
	}

	// 3 trace findings + 1 diff regression + 1 unauthorized 3P host = 5 results
	if len(parsed.Runs[0].Results) != 5 {
		t.Fatalf("expected 5 SARIF results, got %d", len(parsed.Runs[0].Results))
	}

	levels := map[string]string{}
	for _, r := range parsed.Runs[0].Results {
		levels[r.RuleID] = r.Level
		if r.RuleID == "loaftap/loaf-blocking" {
			loc := r.Locations[0].PhysicalLocation
			if loc.ArtifactLocation.URI != "src/checkout/CartButton.tsx" {
				t.Errorf("unexpected artifact URI: %s", loc.ArtifactLocation.URI)
			}
			if loc.Region == nil || loc.Region.StartLine != 42 || loc.Region.StartColumn != 9 {
				t.Errorf("unexpected region: %+v", loc.Region)
			}
		}
	}
	if levels["loaftap/loaf-blocking"] != "error" || levels["loaftap/unused-js"] != "warning" || levels["loaftap/preload-ok"] != "note" {
		t.Errorf("unexpected severity->level mappings: %+v", levels)
	}
	if levels["loaftap/diff-regression"] != "error" || levels["loaftap/3p-drift"] != "error" {
		t.Errorf("expected error level for diff regressions/drift: %+v", levels)
	}

	// Verify nil inputs still yield valid SARIF 2.1.0
	emptyRaw, err := RenderSARIF(nil, nil)
	if err != nil {
		t.Fatalf("RenderSARIF(nil, nil) failed: %v", err)
	}
	if err := json.Unmarshal(emptyRaw, &parsed); err != nil || len(parsed.Runs) != 1 {
		t.Fatalf("RenderSARIF(nil, nil) invalid: %v", err)
	}
}

func TestRenderSVGs_ValidXMLAndContent(t *testing.T) {
	trace := sampleTrace()

	for _, tc := range []struct {
		name string
		svg  string
		want []string
	}{
		{
			name: "flamegraph",
			svg:  RenderFlamegraphSVG(trace),
			want: []string{"#0d1117", "loaftap LoAF Flamegraph", "CartButton.tsx:42:9", "&lt;y&gt;"},
		},
		{
			name: "origin_dag",
			svg:  RenderOriginDAGSVG(trace),
			want: []string{"#0d1117", "loaftap Origin Initiator DAG", "shop.example.com", "connect.facebook.net", "stroke-dasharray"},
		},
		{
			name: "empty_flamegraph",
			svg:  RenderFlamegraphSVG(nil),
			want: []string{"No Long Animation Frames"},
		},
		{
			name: "empty_dag",
			svg:  RenderOriginDAGSVG(nil),
			want: []string{"No initiator graph"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var doc any
			if err := xml.Unmarshal([]byte(tc.svg), &doc); err != nil {
				t.Fatalf("%s produced invalid XML: %v\n%s", tc.name, err, tc.svg)
			}
			for _, w := range tc.want {
				if !strings.Contains(tc.svg, w) {
					t.Errorf("%s SVG missing %q", tc.name, w)
				}
			}
		})
	}
}

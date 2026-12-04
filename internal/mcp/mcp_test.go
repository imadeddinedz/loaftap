package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/imadeddinedz/loaftap/internal/types"
)

func mockService() Service {
	return Service{
		Audit: func(ctx context.Context, cfg types.AuditConfig) (*types.AuditTrace, error) {
			if strings.Contains(cfg.TargetURL, "fail.invalid") {
				return nil, errors.New("connection refused")
			}
			blocking := 120.0
			if strings.Contains(cfg.TargetURL, "pr.example.com") {
				blocking = 260.0
			}
			return &types.AuditTrace{
				Version:    "0.2.0",
				TargetURL:  cfg.TargetURL,
				Mode:       "cdp",
				Iterations: cfg.Iterations,
				Viewport:   types.ViewportInfo{Width: 1280, Height: 800, Mobile: cfg.Mobile},
				Metrics: types.SummaryMetrics{
					LCPMs:           1420,
					LoAFCount:       2,
					TotalBlockingMs: blocking,
				},
				OriginLedger: []types.OriginSummary{
					{
						Origin:             "https://www.googletagmanager.com",
						Host:               "www.googletagmanager.com",
						Category:           "3p",
						VendorName:         "Google Tag Manager",
						ResourceCount:      2,
						TransferBytes:      180 * 1024,
						UnusedJSBytes:      96 * 1024,
						LoAFCount:          1,
						LoAFBlockingMs:     85.0,
						ShareOfBlockingPct: 70.8,
						InitiatedHosts:     []string{"connect.facebook.net"},
					},
				},
				InitiatorGraph: []types.InitiatorEdge{
					{
						ParentOrigin: cfg.TargetURL,
						ChildOrigin:  "https://www.googletagmanager.com",
						ChildURL:     "https://www.googletagmanager.com/gtm.js",
						ResourceType: "Script",
						Depth:        1,
					},
				},
				LoAFEntries: []types.LoAFEntry{
					{
						ID:                 "loaf-1",
						StartTimeMs:        100,
						DurationMs:         135,
						BlockingDurationMs: 85,
						Scripts: []types.LoAFScript{
							{
								Invoker:        "https://www.googletagmanager.com/gtm.js",
								InvokerType:    "classic-script",
								SourceURL:      "https://www.googletagmanager.com/gtm.js",
								Origin:         "https://www.googletagmanager.com",
								Category:       "3p",
								DurationMs:     85,
								OriginalFile:   "gtm/container.js",
								OriginalLine:   12,
								OriginalCol:    4,
								OriginalSymbol: "evalTags",
							},
						},
					},
				},
			}, nil
		},
		Diff: func(base, pr *types.AuditTrace, thresh types.DiffThresholds) *types.DiffReport {
			return &types.DiffReport{
				BaseURL:        base.TargetURL,
				PRURL:          pr.TargetURL,
				BaseIterations: base.Iterations,
				PRIterations:   pr.Iterations,
				Thresholds:     thresh,
				Passed:         false,
				FailureReasons: []string{"TotalBlockingMs regressed (+140.0ms)"},
				Comparisons: []types.MetricComparison{
					{
						Name:        "TotalBlockingMs",
						Unit:        "ms",
						BaseMedian:  base.Metrics.TotalBlockingMs,
						PRMedian:    pr.Metrics.TotalBlockingMs,
						Delta:       pr.Metrics.TotalBlockingMs - base.Metrics.TotalBlockingMs,
						DeltaPct:    116.7,
						PValue:      0.0079,
						CliffsDelta: 0.90,
						Magnitude:   "large",
						Significant: true,
						Regressed:   true,
					},
				},
			}
		},
		LoadStats: func() ([]types.StatsEntry, error) {
			return []types.StatsEntry{
				{
					Timestamp:         time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC),
					Command:           "audit",
					TargetURL:         "https://shop.example.com",
					Mode:              "cdp",
					DurationMs:        1500,
					LoAFBlockingMs:    120.5,
					DeadBytesFound:    98304,
					PruneBytesSaved:   40960,
					UnauthorizedHosts: 1,
				},
			}, nil
		},
	}
}

func runRPC(t *testing.T, svc Service, lines ...string) []rpcResponse {
	t.Helper()
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out bytes.Buffer
	srv := NewServer(in, &out, svc)
	if err := srv.Serve(context.Background()); err != nil {
		t.Fatalf("Serve returned error: %v", err)
	}
	var resps []rpcResponse
	for _, rawLine := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if strings.TrimSpace(rawLine) == "" {
			continue
		}
		var r rpcResponse
		if err := json.Unmarshal([]byte(rawLine), &r); err != nil {
			t.Fatalf("failed to unmarshal response line %q: %v", rawLine, err)
		}
		resps = append(resps, r)
	}
	return resps
}

func TestMCP_HandshakeAndToolsList(t *testing.T) {
	resps := runRPC(t, mockService(),
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
	)

	// Notification must produce no response -> expect exactly 3 responses
	if len(resps) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(resps))
	}
	if resps[0].Error != nil || resps[1].Error != nil || resps[2].Error != nil {
		t.Fatalf("unexpected RPC errors: %+v", resps)
	}

	rawTools, _ := json.Marshal(resps[2].Result)
	var listRes struct {
		Tools []toolDefinition `json:"tools"`
	}
	if err := json.Unmarshal(rawTools, &listRes); err != nil {
		t.Fatalf("unmarshal tools/list: %v", err)
	}
	if len(listRes.Tools) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(listRes.Tools))
	}
	gotNames := map[string]bool{}
	for _, tool := range listRes.Tools {
		gotNames[tool.Name] = true
	}
	for _, want := range []string{"loaftap_audit", "loaftap_diff", "loaftap_stats", "loaftap_explain_origin"} {
		if !gotNames[want] {
			t.Errorf("missing tool %q in tools/list", want)
		}
	}
}

func TestMCP_ToolCalls(t *testing.T) {
	resps := runRPC(t, mockService(),
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"loaftap_audit","arguments":{"url":"https://shop.example.com","quarantine":true,"iterations":3}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"loaftap_audit","arguments":{"url":"https://shop.example.com","format":"json"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"loaftap_diff","arguments":{"baseUrl":"https://base.example.com","prUrl":"https://pr.example.com","iterations":5,"failOn3pDrift":true}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"loaftap_stats","arguments":{"limit":5}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"loaftap_explain_origin","arguments":{"url":"https://shop.example.com","origin":"googletagmanager.com","cdp":true}}}`,
	)
	if len(resps) != 5 {
		t.Fatalf("expected 5 responses, got %d", len(resps))
	}

	extractText := func(r rpcResponse) callToolResult {
		raw, _ := json.Marshal(r.Result)
		var res callToolResult
		if err := json.Unmarshal(raw, &res); err != nil {
			t.Fatalf("unmarshal callToolResult: %v", err)
		}
		return res
	}

	// 1. Audit markdown
	r1 := extractText(resps[0])
	if r1.IsError || !strings.Contains(r1.Content[0].Text, "## loaftap Audit:") {
		t.Errorf("unexpected loaftap_audit markdown response: %+v", r1)
	}

	// 2. Audit JSON
	r2 := extractText(resps[1])
	var trace types.AuditTrace
	if err := json.Unmarshal([]byte(r2.Content[0].Text), &trace); err != nil || trace.TargetURL != "https://shop.example.com" {
		t.Errorf("expected valid AuditTrace JSON, got err=%v text=%s", err, r2.Content[0].Text)
	}

	// 3. Diff
	r3 := extractText(resps[2])
	if r3.IsError || !strings.Contains(r3.Content[0].Text, "FAIL") || !strings.Contains(r3.Content[0].Text, "REGRESSED") {
		t.Errorf("unexpected loaftap_diff response: %+v", r3)
	}

	// 4. Stats
	r4 := extractText(resps[3])
	if r4.IsError || !strings.Contains(r4.Content[0].Text, "Total Runs:** 1") || !strings.Contains(r4.Content[0].Text, "40960") {
		t.Errorf("unexpected loaftap_stats response: %+v", r4)
	}

	// 5. Explain origin
	r5 := extractText(resps[4])
	if r5.IsError || !strings.Contains(r5.Content[0].Text, "Google Tag Manager") || !strings.Contains(r5.Content[0].Text, "gtm/container.js:12:4 (evalTags)") {
		t.Errorf("unexpected loaftap_explain_origin response: %+v", r5)
	}
}

func TestMCP_ErrorHandlingAndContentLengthFraming(t *testing.T) {
	resps := runRPC(t, mockService(),
		`{not-valid-json`,
		`{"jsonrpc":"2.0","id":10,"method":"unknown/method"}`,
		`{"jsonrpc":"2.0","id":11,"method":"tools/call","params":{"name":"does_not_exist"}}`,
		`{"jsonrpc":"2.0","id":12,"method":"tools/call","params":{"name":"loaftap_audit","arguments":{"url":"https://fail.invalid"}}}`,
		`{"jsonrpc":"2.0","id":13,"method":"tools/call","params":{"name":"loaftap_audit","arguments":{}}}`,
	)
	if len(resps) != 5 {
		t.Fatalf("expected 5 responses, got %d", len(resps))
	}
	if resps[0].Error == nil || resps[0].Error.Code != -32700 {
		t.Errorf("expected -32700 parse error, got %+v", resps[0].Error)
	}
	if resps[1].Error == nil || resps[1].Error.Code != -32601 {
		t.Errorf("expected -32601 method not found, got %+v", resps[1].Error)
	}
	if resps[2].Error == nil || resps[2].Error.Code != -32602 {
		t.Errorf("expected -32602 unknown tool, got %+v", resps[2].Error)
	}

	raw12, _ := json.Marshal(resps[3].Result)
	if !strings.Contains(string(raw12), `"isError":true`) || !strings.Contains(string(raw12), "connection refused") {
		t.Errorf("expected tool isError=true for failed audit, got %s", raw12)
	}
	raw13, _ := json.Marshal(resps[4].Result)
	if !strings.Contains(string(raw13), `"isError":true`) || !strings.Contains(string(raw13), "url is required") {
		t.Errorf("expected tool isError=true for missing url, got %s", raw13)
	}

	// Test Content-Length framing
	msg := `{"jsonrpc":"2.0","id":99,"method":"ping"}`
	framedIn := fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(msg), msg)
	var out bytes.Buffer
	srv := NewServer(strings.NewReader(framedIn), &out, mockService())
	if err := srv.Serve(context.Background()); err != nil {
		t.Fatalf("Serve Content-Length error: %v", err)
	}
	if !strings.HasPrefix(out.String(), "Content-Length:") || !strings.Contains(out.String(), `"id":99`) {
		t.Fatalf("expected Content-Length framed response, got %q", out.String())
	}
}

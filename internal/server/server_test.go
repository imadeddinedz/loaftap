package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/imadeddinedz/loaftap/internal/types"
)

func sampleTrace(target string, lcpMs, blockingMs float64) *types.AuditTrace {
	return &types.AuditTrace{
		Version:    "1.0.0",
		TargetURL:  target,
		CapturedAt: time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
		Mode:       "cdp",
		Iterations: 3,
		Viewport:   types.ViewportInfo{Width: 1280, Height: 800, Mobile: false},
		Metrics: types.SummaryMetrics{
			LCPMs:           lcpMs,
			TotalBlockingMs: blockingMs,
			LoAFCount:       2,
		},
		LoAFEntries: []types.LoAFEntry{
			{
				ID:                 "loaf-1",
				StartTimeMs:        100,
				DurationMs:         120,
				BlockingDurationMs: 70,
			},
		},
		Quarantine: &types.QuarantineResult{Enabled: true},
		Prune:      &types.PruneReport{Generated: true, LayoutInvariant: types.LayoutInvariantReport{Verified: true}},
		Findings:   []types.Finding{{RuleID: "LOAF-1", Severity: "high", Title: "Slow script"}},
	}
}

func TestNewRejectsNonLoopbackAndReservedPorts(t *testing.T) {
	cases := []struct {
		name string
		addr string
	}{
		{"wildcard ipv4", "0.0.0.0:8080"},
		{"wildcard ipv6", "[::]:8080"},
		{"empty host", ":8080"},
		{"lan ip", "192.168.1.42:8080"},
		{"external hostname", "example.com:8080"},
		{"reserved 45157 ipv4", "127.0.0.1:45157"},
		{"reserved 45158 ipv4", "127.0.0.1:45158"},
		{"reserved 45157 localhost", "localhost:45157"},
		{"reserved 45158 ipv6", "[::1]:45158"},
		{"malformed addr", "127.0.0.1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv, err := New(Config{Addr: tc.addr})
			if err == nil {
				_ = srv.Shutdown(context.Background())
				t.Fatalf("expected error for addr %q, got nil", tc.addr)
			}
		})
	}
}

func TestDefaultBindAndLifecycle(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New(Config{}) failed: %v", err)
	}
	if !strings.HasPrefix(srv.Addr(), "127.0.0.1:") {
		t.Fatalf("expected default 127.0.0.1:<port>, got %q", srv.Addr())
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	resp, err := http.Get("http://" + srv.Addr() + "/api/health")
	if err != nil {
		t.Fatalf("GET /api/health failed: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", resp.StatusCode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	serveErr := <-errCh
	if !errors.Is(serveErr, http.ErrServerClosed) {
		t.Fatalf("expected ErrServerClosed, got %v", serveErr)
	}
}

func TestHostHeaderDNSRebindingGuard(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

	allowedHosts := []string{
		"localhost",
		"localhost:8080",
		"LOCALHOST:3000",
		"127.0.0.1",
		"127.0.0.1:9000",
		"[::1]",
		"[::1]:8080",
	}
	for _, host := range allowedHosts {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("expected 200 for allowed Host %q, got %d", host, rec.Code)
		}
	}

	rejectedHosts := []string{
		"",
		"evil.com",
		"evil.com:8080",
		"127.0.0.1.evil.com",
		"localhost.evil.com:8080",
		"0.0.0.0:8080",
		"[::]:8080",
		"127.0.0.2:8080",
		"[::1]:notaport",
		"::1",
	}
	for _, host := range rejectedHosts {
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("expected 403 for spoofed Host %q, got %d", host, rec.Code)
		}
	}
}

func TestEmbeddedStaticAssetsAndNoExternalCDNs(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

	assets := []struct {
		path        string
		wantSubstr  string
		wantTypePfx string
	}{
		{"/", "<title>loaftap", "text/html"},
		{"/styles.css", "--font-sans:", "text/css"},
		{"/app.js", "DEMO_TRACE", "javascript"},
		{"/logo.svg", "<svg", "image/svg+xml"},
	}

	for _, a := range assets {
		req := httptest.NewRequest(http.MethodGet, a.path, nil)
		req.Host = "127.0.0.1:8080"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d, expected 200", a.path, rec.Code)
		}
		ct := strings.ToLower(rec.Header().Get("Content-Type"))
		if !strings.Contains(ct, a.wantTypePfx) {
			t.Errorf("GET %s Content-Type = %q, want substring %q", a.path, ct, a.wantTypePfx)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("GET %s missing nosniff header", a.path)
		}
		body := rec.Body.String()
		if !strings.Contains(body, a.wantSubstr) {
			t.Errorf("GET %s body missing %q", a.path, a.wantSubstr)
		}
		if strings.Contains(body, "fonts.googleapis.com") || strings.Contains(body, "cdn.jsdelivr.net") || strings.Contains(body, "unpkg.com") {
			t.Errorf("GET %s contains prohibited external CDN reference", a.path)
		}
	}
}

func TestAPITracesAuditAndDiff(t *testing.T) {
	baseTrace := sampleTrace("https://base.example.local", 1200, 90)
	prTrace := sampleTrace("https://pr.example.local", 1900, 260)

	srv, err := New(Config{
		Traces: []*types.AuditTrace{baseTrace, prTrace},
		RunAudit: func(ctx context.Context, cfg types.AuditConfig) (*types.AuditTrace, error) {
			return sampleTrace(cfg.TargetURL, 1500, 140), nil
		},
		RunDiff: func(base, pr *types.AuditTrace, thresh types.DiffThresholds) *types.DiffReport {
			return &types.DiffReport{
				BaseURL:        base.TargetURL,
				PRURL:          pr.TargetURL,
				BaseIterations: base.Iterations,
				PRIterations:   pr.Iterations,
				Thresholds:     thresh,
				Passed:         false,
				FailureReasons: []string{"blocking regression"},
			}
		},
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

	doReq := func(method, path string, body any) *httptest.ResponseRecorder {
		var rdr *bytes.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, rdr)
		req.Host = "127.0.0.1:8080"
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		return rec
	}

	// 1. /api/health
	rec := doReq(http.MethodGet, "/api/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d", rec.Code)
	}
	var health map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health["status"] != "ok" || int(health["traces"].(float64)) != 2 {
		t.Fatalf("unexpected health payload: %#v", health)
	}

	// 2. /api/traces
	rec = doReq(http.MethodGet, "/api/traces", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("traces status = %d", rec.Code)
	}
	var listResp struct {
		Count  int              `json:"count"`
		Traces []map[string]any `json:"traces"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode traces: %v", err)
	}
	if listResp.Count != 2 || len(listResp.Traces) != 2 {
		t.Fatalf("expected 2 trace summaries, got %#v", listResp)
	}

	// 3. /api/traces/{idx}
	rec = doReq(http.MethodGet, "/api/traces/1", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("trace/1 status = %d", rec.Code)
	}
	var gotTrace types.AuditTrace
	if err := json.Unmarshal(rec.Body.Bytes(), &gotTrace); err != nil {
		t.Fatalf("decode trace/1: %v", err)
	}
	if gotTrace.TargetURL != "https://pr.example.local" {
		t.Fatalf("unexpected trace/1 targetUrl: %s", gotTrace.TargetURL)
	}

	if rec := doReq(http.MethodGet, "/api/traces/abc", nil); rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for non-int trace idx, got %d", rec.Code)
	}
	if rec := doReq(http.MethodGet, "/api/traces/99", nil); rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for out-of-range trace idx, got %d", rec.Code)
	}

	// 4. POST /api/audit
	rec = doReq(http.MethodPost, "/api/audit", types.AuditConfig{TargetURL: "https://new.example.local", CDP: true})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/audit status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Trace-Index") != "2" {
		t.Errorf("expected X-Trace-Index=2, got %q", rec.Header().Get("X-Trace-Index"))
	}
	if rec := doReq(http.MethodGet, "/api/traces/2", nil); rec.Code != http.StatusOK {
		t.Errorf("expected newly audited trace at /api/traces/2, got %d", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/audit", types.AuditConfig{TargetURL: "ftp://bad"}); rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid targetUrl scheme, got %d", rec.Code)
	}

	// 5. POST /api/diff (by index and inline)
	idx0, idx1 := 0, 1
	rec = doReq(http.MethodPost, "/api/diff", diffRequest{BaseIndex: &idx0, PRIndex: &idx1})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/diff status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var diffRep types.DiffReport
	if err := json.Unmarshal(rec.Body.Bytes(), &diffRep); err != nil {
		t.Fatalf("decode diff report: %v", err)
	}
	if diffRep.BaseURL != "https://base.example.local" || diffRep.PRURL != "https://pr.example.local" || diffRep.Passed {
		t.Fatalf("unexpected diff report: %#v", diffRep)
	}

	// Method & unknown endpoint checks
	if rec := doReq(http.MethodGet, "/api/audit", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405 for GET /api/audit, got %d", rec.Code)
	}
	if rec := doReq(http.MethodGet, "/api/unknown", nil); rec.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown API endpoint, got %d", rec.Code)
	}
}

func TestUnconfiguredRunnersReturn501(t *testing.T) {
	srv, err := New(Config{})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

	reqAudit := httptest.NewRequest(http.MethodPost, "/api/audit", strings.NewReader(`{"targetUrl":"https://example.com"}`))
	reqAudit.Host = "localhost"
	recAudit := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recAudit, reqAudit)
	if recAudit.Code != http.StatusNotImplemented {
		t.Errorf("expected 501 when RunAudit nil, got %d", recAudit.Code)
	}

	reqDiff := httptest.NewRequest(http.MethodPost, "/api/diff", strings.NewReader(`{}`))
	reqDiff.Host = "localhost"
	recDiff := httptest.NewRecorder()
	srv.Handler().ServeHTTP(recDiff, reqDiff)
	if recDiff.Code != http.StatusNotImplemented {
		t.Errorf("expected 501 when RunDiff nil, got %d", recDiff.Code)
	}
}

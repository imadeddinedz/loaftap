package fixtures

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/imadeddinedz/loaftap/internal/sourcemap"
	"github.com/imadeddinedz/loaftap/internal/static"
)

func TestSuitePortsAndEndpoints(t *testing.T) {
	s := StartSuite(t)

	baseURL, err := url.Parse(s.BaseOrigin())
	if err != nil {
		t.Fatalf("parse BaseOrigin: %v", err)
	}
	if baseURL.Hostname() != "127.0.0.1" {
		t.Fatalf("expected 127.0.0.1 BaseOrigin, got %q", s.BaseOrigin())
	}
	if !strings.HasPrefix(s.Vendor3PHost(), "127.0.0.1:") {
		t.Fatalf("expected 127.0.0.1:<port> Vendor3PHost, got %q", s.Vendor3PHost())
	}
	if !strings.HasPrefix(s.Rogue3PHost(), "127.0.0.1:") {
		t.Fatalf("expected 127.0.0.1:<port> Rogue3PHost, got %q", s.Rogue3PHost())
	}
	if baseURL.Host == s.Vendor3PHost() || baseURL.Host == s.Rogue3PHost() || s.Vendor3PHost() == s.Rogue3PHost() {
		t.Fatalf("expected 3 distinct ports: base=%s vendor=%s rogue=%s", baseURL.Host, s.Vendor3PHost(), s.Rogue3PHost())
	}

	client := &http.Client{Timeout: 5 * time.Second}

	// Verify /clean and /bloated
	for _, tc := range []struct {
		url      string
		contains string
	}{
		{s.CleanURL(), "Clean Storefront"},
		{s.BloatedURL(), `id="checkout-btn"`},
		{s.BaseOrigin() + "/assets/theme.css", `.drawer.is-open`},
		{"http://" + s.Vendor3PHost() + "/tag-manager.js", "http://" + s.Rogue3PHost() + "/pixel.js"},
		{"http://" + s.Rogue3PHost() + "/pixel.js", "__roguePixelLoaded"},
	} {
		resp, err := client.Get(tc.url)
		if err != nil {
			t.Fatalf("GET %s: %v", tc.url, err)
		}
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d, want 200", tc.url, resp.StatusCode)
		}
		if !strings.Contains(string(raw), tc.contains) {
			t.Fatalf("GET %s missing %q", tc.url, tc.contains)
		}
	}

	// Verify favicon 204
	favResp, err := client.Get(s.BaseOrigin() + "/favicon.ico")
	if err != nil {
		t.Fatalf("GET favicon: %v", err)
	}
	favResp.Body.Close()
	if favResp.StatusCode != http.StatusNoContent {
		t.Fatalf("favicon status=%d, want 204", favResp.StatusCode)
	}
}

func TestSuiteStaticAuditCleanVsBloated(t *testing.T) {
	s := StartSuite(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cleanRes, cleanFindings, err := static.Audit(ctx, s.CleanURL(), nil)
	if err != nil {
		t.Fatalf("static.Audit(clean): %v", err)
	}
	if len(cleanRes.BlockingHeadScripts) != 0 {
		t.Fatalf("clean page should have 0 blocking head scripts, got %v", cleanRes.BlockingHeadScripts)
	}
	if len(cleanRes.MissingImgDimensions) != 0 {
		t.Fatalf("clean page should have 0 missing img dimensions, got %v", cleanRes.MissingImgDimensions)
	}
	if len(cleanRes.ExternalOrigins) != 0 {
		t.Fatalf("clean page should have 0 external origins, got %v", cleanRes.ExternalOrigins)
	}
	if len(cleanFindings) != 0 {
		t.Fatalf("clean page should have 0 static findings, got %+v", cleanFindings)
	}

	bloatedRes, bloatedFindings, err := static.Audit(ctx, s.BloatedURL(), nil)
	if err != nil {
		t.Fatalf("static.Audit(bloated): %v", err)
	}
	if len(bloatedRes.BlockingHeadScripts) < 2 {
		t.Fatalf("bloated page expected >=2 blocking head scripts, got %v", bloatedRes.BlockingHeadScripts)
	}
	wantVendorScript := "http://" + s.Vendor3PHost() + "/tag-manager.js"
	foundVendorScript := false
	for _, src := range bloatedRes.BlockingHeadScripts {
		if src == wantVendorScript {
			foundVendorScript = true
		}
	}
	if !foundVendorScript {
		t.Fatalf("bloated page blocking head scripts=%v, want %s", bloatedRes.BlockingHeadScripts, wantVendorScript)
	}
	if len(bloatedRes.MissingImgDimensions) != 1 {
		t.Fatalf("bloated page expected 1 missing img dimension, got %v", bloatedRes.MissingImgDimensions)
	}
	if len(bloatedFindings) < 2 {
		t.Fatalf("bloated page expected >=2 static findings, got %+v", bloatedFindings)
	}
}

func TestSuiteCartDrawerInlineSourceMap(t *testing.T) {
	s := StartSuite(t)
	scriptURL := s.BaseOrigin() + "/assets/cart-drawer.js"

	resp, err := http.Get(scriptURL)
	if err != nil {
		t.Fatalf("GET cart-drawer.js: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	res := sourcemap.NewResolver(nil, 0)
	res.AddScriptSource(scriptURL, string(raw))

	for _, pos := range []int{0, 12, 45, 120} {
		file, line, _, sym, snip, ok := res.LookupCharPos(scriptURL, pos)
		if !ok {
			t.Fatalf("LookupCharPos(%d) returned ok=false", pos)
		}
		if file != "src/components/CartDrawer.ts" {
			t.Fatalf("LookupCharPos(%d) file=%q, want src/components/CartDrawer.ts", pos, file)
		}
		if line != 42 {
			t.Fatalf("LookupCharPos(%d) line=%d, want 42", pos, line)
		}
		if sym != "openCartDrawer" {
			t.Fatalf("LookupCharPos(%d) sym=%q, want openCartDrawer", pos, sym)
		}
		if !strings.Contains(snip, "offsetHeight") {
			t.Fatalf("LookupCharPos(%d) snippet=%q missing offsetHeight", pos, snip)
		}
	}
}

func TestSuiteThemeCSSHasDeadAndDynamicRules(t *testing.T) {
	css := buildThemeCSS()
	idx := strings.Index(css, "/* Unused legacy modal / admin CSS */")
	if idx < 0 {
		t.Fatal("missing dead CSS marker")
	}
	usedLen := idx
	deadLen := len(css) - idx
	deadPct := float64(deadLen) / float64(len(css)) * 100
	if deadPct < 65 {
		t.Fatalf("expected ~70%%+ dead CSS, got %.1f%% (used=%d, dead=%d)", deadPct, usedLen, deadLen)
	}
	if !strings.Contains(css, ".drawer.is-open") || !strings.Contains(css, ".btn:hover") {
		t.Fatal("expected .drawer.is-open and .btn:hover rules")
	}
}

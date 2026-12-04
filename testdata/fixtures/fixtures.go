// Package fixtures provides a zero-internet multi-port loopback HTTP test harness
// for deterministic static, CDP LoAF, source-map, CSS pruning, and 3P quarantine tests.
package fixtures

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

// Suite runs three isolated loopback HTTP servers on distinct 127.0.0.1 ports:
//   - appServer (1P): serves /clean, /bloated, /assets/theme.css, /assets/head-boot.js, /assets/cart-drawer.js, /assets/hero.svg
//   - vendorServer (Vendor 3P): serves /tag-manager.js (~60ms blocking work + dynamic injection of Rogue 3P pixel)
//   - rogueServer (Rogue 3P): serves /pixel.js (multi-hop transitive 3P chain target)
type Suite struct {
	appServer    *httptest.Server
	vendorServer *httptest.Server
	rogueServer  *httptest.Server

	vendorHost string
	rogueHost  string

	cartDrawerJS string
	themeCSS     string

	closeOnce sync.Once
}

// StartSuite boots a fresh multi-port loopback fixture suite and registers t.Cleanup to close it.
func StartSuite(t *testing.T) *Suite {
	t.Helper()
	s, err := NewSuite()
	if err != nil {
		t.Fatalf("fixtures.StartSuite: %v", err)
	}
	t.Cleanup(func() {
		s.Close()
	})
	return s
}

// NewSuite starts three independent 127.0.0.1 HTTP servers on ephemeral loopback ports.
func NewSuite() (*Suite, error) {
	s := &Suite{}

	rogueSrv, err := startLoopbackServer(http.HandlerFunc(s.handleRogue))
	if err != nil {
		return nil, fmt.Errorf("start rogue 3p server: %w", err)
	}
	s.rogueServer = rogueSrv
	s.rogueHost = mustHost(rogueSrv.URL)

	vendorSrv, err := startLoopbackServer(http.HandlerFunc(s.handleVendor))
	if err != nil {
		rogueSrv.Close()
		return nil, fmt.Errorf("start vendor 3p server: %w", err)
	}
	s.vendorServer = vendorSrv
	s.vendorHost = mustHost(vendorSrv.URL)

	s.cartDrawerJS = buildCartDrawerJS()
	s.themeCSS = buildThemeCSS()

	appSrv, err := startLoopbackServer(http.HandlerFunc(s.handleApp))
	if err != nil {
		vendorSrv.Close()
		rogueSrv.Close()
		return nil, fmt.Errorf("start 1p app server: %w", err)
	}
	s.appServer = appSrv

	return s, nil
}

func startLoopbackServer(h http.Handler) (*httptest.Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	srv := httptest.NewUnstartedServer(h)
	srv.Listener = ln
	srv.Start()
	return srv, nil
}

func mustHost(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Host
}

// BaseOrigin returns the first-party app origin (e.g. "http://127.0.0.1:12345").
func (s *Suite) BaseOrigin() string {
	return s.appServer.URL
}

// Vendor3PHost returns host:port of the direct third-party vendor server.
func (s *Suite) Vendor3PHost() string {
	return s.vendorHost
}

// Rogue3PHost returns host:port of the transitive rogue third-party server.
func (s *Suite) Rogue3PHost() string {
	return s.rogueHost
}

// CleanURL returns the URL of the fast, clean first-party page.
func (s *Suite) CleanURL() string {
	return s.appServer.URL + "/clean"
}

// BloatedURL returns the URL of the bloated storefront fixture page.
func (s *Suite) BloatedURL() string {
	return s.appServer.URL + "/bloated"
}

// Close shuts down all three loopback test servers.
func (s *Suite) Close() {
	s.closeOnce.Do(func() {
		if s.appServer != nil {
			s.appServer.Close()
		}
		if s.vendorServer != nil {
			s.vendorServer.Close()
		}
		if s.rogueServer != nil {
			s.rogueServer.Close()
		}
	})
}

func (s *Suite) handleApp(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/clean":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(cleanHTML))
	case "/bloated":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, bloatedHTMLTemplate, s.vendorServer.URL)
	case "/assets/theme.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write([]byte(s.themeCSS))
	case "/assets/head-boot.js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write([]byte(headBootJS))
	case "/assets/cart-drawer.js":
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write([]byte(s.cartDrawerJS))
	case "/assets/hero.svg":
		w.Header().Set("Content-Type", "image/svg+xml")
		_, _ = w.Write([]byte(heroSVG))
	case "/favicon.ico":
		w.WriteHeader(http.StatusNoContent)
	default:
		http.NotFound(w, r)
	}
}

func (s *Suite) handleVendor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Timing-Allow-Origin", "*")
	if r.URL.Path == "/tag-manager.js" {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		// Execute ~60ms synchronous main-thread work (crosses 50ms LoAF threshold)
		// and dynamically inject a transitive rogue 3P script from 127.0.0.1:C.
		js := fmt.Sprintf(`(function vendorTagManager() {
  var start = performance.now();
  while (performance.now() - start < 60) {
    Math.imul(1337, 42);
  }
  window.__vendorTagLoaded = true;
  var el = document.createElement("script");
  el.async = true;
  el.src = %q;
  (document.head || document.documentElement).appendChild(el);
})();
`, s.rogueServer.URL+"/pixel.js")
		_, _ = w.Write([]byte(js))
		return
	}
	http.NotFound(w, r)
}

func (s *Suite) handleRogue(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Timing-Allow-Origin", "*")
	if r.URL.Path == "/pixel.js" {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		_, _ = w.Write([]byte(`(function roguePixel() {
  window.__roguePixelLoaded = true;
  if (document.documentElement) {
    document.documentElement.setAttribute("data-rogue-pixel", "1");
  }
})();
`))
		return
	}
	http.NotFound(w, r)
}

func buildCartDrawerJS() string {
	// Keep generated JS on line 0 so any W3C LoAF sourceCharPosition resolves
	// to generated (line=0, col=charPos), matching segment at genCol=0 -> CartDrawer.ts:42.
	genCode := `(function(){function openCartDrawer(){var d=document.getElementById("cart-drawer");if(!d)return;var s=performance.now();while(performance.now()-s<92){Math.imul(99,73);}d.style.padding="18px";void d.offsetHeight;d.style.marginTop="4px";void d.offsetHeight;d.classList.add("is-open");d.setAttribute("aria-hidden","false");}window.__loaftapOpenDrawer=openCartDrawer;var b=document.getElementById("checkout-btn");if(b){b.addEventListener("click",openCartDrawer);}})();`

	// Build 46-line TypeScript source so line 42 is the blocking loop + forced reflow.
	tsLines := make([]string, 46)
	for i := 0; i < 46; i++ {
		tsLines[i] = fmt.Sprintf("// CartDrawer.ts line %d", i+1)
	}
	tsLines[0] = "export interface CartItem { id: string; title: string; priceCents: number; qty: number; }"
	tsLines[38] = "export function openCartDrawer(): void {"
	tsLines[39] = `  const drawer = document.getElementById("cart-drawer");`
	tsLines[40] = "  if (!drawer) return;"
	tsLines[41] = `  const start = performance.now(); while (performance.now() - start < 92) {} drawer.style.padding = "18px"; void drawer.offsetHeight;` // Line 42 (1-based)
	tsLines[42] = `  drawer.classList.add("is-open");`
	tsLines[43] = `  drawer.setAttribute("aria-hidden", "false");`
	tsLines[44] = "}"

	// VLQ [genCol=0, srcIdx=0, origLine=41 (1-based 42), origCol=2, nameIdx=0] => "AAyCEA"
	smPayload := map[string]any{
		"version":        3,
		"file":           "cart-drawer.js",
		"sources":        []string{"src/components/CartDrawer.ts"},
		"sourcesContent": []string{strings.Join(tsLines, "\n")},
		"names":          []string{"openCartDrawer"},
		"mappings":       "AAyCEA",
	}
	rawMap, _ := json.Marshal(smPayload)
	encoded := base64.StdEncoding.EncodeToString(rawMap)
	return genCode + "\n//# sourceMappingURL=data:application/json;base64," + encoded + "\n"
}

func buildThemeCSS() string {
	used := `/* Used storefront base + interactive drawer styles */
body {
  margin: 0;
  font-family: system-ui, -apple-system, sans-serif;
  background: #f8fafc;
  color: #0f172a;
  line-height: 1.5;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 24px;
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
}
.brand {
  font-weight: 700;
  font-size: 18px;
}
.hero {
  max-width: 960px;
  margin: 24px auto;
  padding: 24px;
  background: #ffffff;
  border-radius: 12px;
  border: 1px solid #e2e8f0;
}
.product-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
  margin-top: 16px;
}
.product-card {
  padding: 16px;
  border: 1px solid #cbd5e1;
  border-radius: 8px;
  background: #f1f5f9;
}
.btn {
  display: inline-block;
  padding: 10px 18px;
  border-radius: 8px;
  border: none;
  background: #2563eb;
  color: #ffffff;
  font-weight: 600;
  cursor: pointer;
}
.btn:hover {
  background: #1d4ed8;
}
.drawer {
  position: fixed;
  top: 0;
  right: 0;
  width: 320px;
  height: 100%;
  background: #ffffff;
  border-left: 1px solid #cbd5e1;
  transform: translateX(100%);
  opacity: 0;
}
.drawer.is-open {
  transform: translateX(0);
  opacity: 1;
}
.footer {
  max-width: 960px;
  margin: 24px auto;
  padding: 16px 24px;
  color: #475569;
  font-size: 13px;
}
`
	// Dead modal, legacy admin dashboard, and unused promo CSS (>70% of total bytes).
	deadRules := []string{
		`.admin-dashboard-shell { display: grid; grid-template-columns: 260px 1fr; min-height: 100vh; background: #0b1120; color: #e2e8f0; }`,
		`.admin-sidebar-nav { padding: 24px 16px; border-right: 1px solid #1e293b; display: flex; flex-direction: column; gap: 10px; }`,
		`.admin-sidebar-link { padding: 10px 12px; border-radius: 6px; color: #94a3b8; text-decoration: none; font-size: 14px; }`,
		`.admin-sidebar-link-active { background: #1e293b; color: #f8fafc; font-weight: 600; }`,
		`.admin-table-container { margin: 20px; border: 1px solid #334155; border-radius: 10px; overflow: hidden; }`,
		`.admin-table-row { display: grid; grid-template-columns: 1fr 120px 140px 90px; padding: 12px 16px; border-bottom: 1px solid #1e293b; }`,
		`.admin-audit-log-entry { font-family: monospace; font-size: 12px; padding: 8px 12px; background: #0f172a; color: #38bdf8; }`,
		`.admin-kpi-banner { display: flex; gap: 16px; padding: 18px; background: #1e293b; border-radius: 10px; }`,
		`.admin-kpi-metric-value { font-size: 28px; font-weight: 700; color: #22c55e; }`,
		`.legacy-modal-backdrop { position: fixed; inset: 0; background: rgba(15, 23, 42, 0.72); z-index: 9999; display: flex; align-items: center; justify-content: center; }`,
		`.legacy-modal-dialog { width: 540px; max-width: 92vw; background: #ffffff; border-radius: 14px; box-shadow: 0 25px 50px rgba(0, 0, 0, 0.25); }`,
		`.legacy-modal-header { display: flex; justify-content: space-between; align-items: center; padding: 18px 22px; border-bottom: 1px solid #e2e8f0; }`,
		`.legacy-modal-body { padding: 22px; font-size: 15px; color: #334155; line-height: 1.65; }`,
		`.legacy-modal-footer { padding: 14px 22px; background: #f8fafc; border-top: 1px solid #e2e8f0; display: flex; justify-content: flex-end; gap: 10px; }`,
		`.legacy-modal-close-btn { background: transparent; border: none; font-size: 20px; color: #64748b; cursor: pointer; }`,
		`.promo-carousel-v1-wrapper { position: relative; overflow: hidden; border-radius: 16px; margin: 24px auto; max-width: 1120px; }`,
		`.promo-carousel-v1-track { display: flex; transition: transform 350ms cubic-bezier(0.22, 1, 0.36, 1); }`,
		`.promo-carousel-v1-slide { min-width: 100%; padding: 48px 36px; background: linear-gradient(135deg, #1d4ed8, #7c3aed); color: #ffffff; }`,
		`.promo-carousel-v1-dots { display: flex; justify-content: center; gap: 8px; margin-top: 12px; }`,
		`.mega-menu-legacy-panel { position: absolute; top: 64px; left: 0; right: 0; background: #ffffff; border-bottom: 2px solid #cbd5e1; padding: 28px 40px; }`,
		`.mega-menu-legacy-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 24px; }`,
		`.mega-menu-legacy-heading { font-size: 13px; text-transform: uppercase; letter-spacing: 0.08em; color: #64748b; margin-bottom: 10px; }`,
		`.checkout-wizard-legacy-stepper { display: flex; align-items: center; justify-content: space-between; margin: 20px 0; padding: 12px 16px; background: #f8fafc; }`,
		`.checkout-wizard-legacy-step { display: flex; align-items: center; gap: 8px; font-size: 14px; color: #475569; }`,
		`.checkout-wizard-legacy-badge { width: 26px; height: 26px; border-radius: 9999px; background: #cbd5e1; color: #0f172a; text-align: center; line-height: 26px; }`,
		`.tooltip-legacy-popover { position: absolute; max-width: 240px; padding: 8px 12px; border-radius: 6px; background: #0f172a; color: #f8fafc; font-size: 12px; }`,
		`.legacy-newsletter-ribbon { padding: 28px 20px; background: #fef3c7; border-top: 1px solid #fcd34d; border-bottom: 1px solid #fcd34d; text-align: center; }`,
		`.legacy-cookie-banner-v2 { position: fixed; bottom: 16px; left: 16px; max-width: 420px; padding: 16px; border-radius: 10px; background: #1e293b; color: #f8fafc; }`,
		`.legacy-pricing-matrix-tier { border: 1px solid #e2e8f0; border-radius: 12px; padding: 24px; background: #ffffff; display: flex; flex-direction: column; gap: 14px; }`,
		`.legacy-pricing-matrix-ribbon { font-size: 11px; font-weight: 700; letter-spacing: 0.1em; color: #1d4ed8; text-transform: uppercase; }`,
	}

	var b strings.Builder
	b.WriteString(used)
	b.WriteString("\n/* Unused legacy modal / admin CSS */\n")
	for _, r := range deadRules {
		b.WriteString(r)
		b.WriteByte('\n')
	}
	return b.String()
}

const headBootJS = `(function(){
  var t0 = performance.now();
  while (performance.now() - t0 < 12) {}
  window.__headBootDone = true;
})();
`

const heroSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="180" viewBox="0 0 320 180">
  <rect width="320" height="180" rx="12" fill="#dbeafe"/>
  <circle cx="80" cy="90" r="36" fill="#2563eb"/>
  <rect x="136" y="64" width="144" height="18" rx="4" fill="#1e3a8a"/>
  <rect x="136" y="94" width="108" height="14" rx="4" fill="#3b82f6"/>
</svg>`

const cleanHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>LoafTap Clean Storefront</title>
  <style>
    body { margin: 0; font-family: system-ui, sans-serif; background: #f8fafc; color: #0f172a; }
    main { max-width: 720px; margin: 32px auto; padding: 24px; background: #fff; border-radius: 12px; }
  </style>
</head>
<body>
  <main>
    <h1>Clean Storefront</h1>
    <p>Fast initial render, explicit media dimensions, zero third-party blocking scripts.</p>
    <img src="/assets/hero.svg" width="320" height="180" alt="Clean storefront hero">
  </main>
</body>
</html>
`

const bloatedHTMLTemplate = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>LoafTap Bloated Storefront</title>
  <link rel="stylesheet" href="/assets/theme.css">
  <script src="/assets/head-boot.js"></script>
  <script src="%s/tag-manager.js"></script>
</head>
<body>
  <header class="header">
    <span class="brand">LoafTap Demo Store</span>
    <button id="checkout-btn" class="btn" type="button">Checkout Drawer</button>
  </header>
  <main class="hero">
    <h1>Featured Drop</h1>
    <p>Intentional storefront fixture with render-blocking head scripts, unused CSS, and interactive LoAF.</p>
    <img src="/assets/hero.svg" alt="Storefront hero without dimensions">
    <section class="product-grid">
      <article class="product-card">
        <h2>Mechanical Keyboard</h2>
        <p>$149.00</p>
      </article>
      <article class="product-card">
        <h2>USB-C Audio DAC</h2>
        <p>$89.00</p>
      </article>
    </section>
  </main>
  <aside id="cart-drawer" class="drawer" aria-hidden="true">
    <h2>Your Cart</h2>
    <p>1 item ready for checkout.</p>
  </aside>
  <footer class="footer">LoafTap Deterministic Loopback Fixture</footer>
  <script defer src="/assets/cart-drawer.js"></script>
</body>
</html>
`

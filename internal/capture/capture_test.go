package capture

import (
	"strings"
	"testing"

	"github.com/imadeddinedz/loaftap/internal/types"
)

func TestSameSiteOrLoopbackHostDistinguishesPorts(t *testing.T) {
	if !sameSiteOrLoopbackHost("127.0.0.1:8080", "127.0.0.1:8080") {
		t.Fatal("same port on 127.0.0.1 must be 1p")
	}
	if sameSiteOrLoopbackHost("127.0.0.1:8080", "127.0.0.1:9090") {
		t.Fatal("distinct ports on 127.0.0.1 must be treated as distinct origins (3p)")
	}
	if !sameSiteOrLoopbackHost("shop.example.com", "cdn.shop.example.com") {
		t.Fatal("subdomain of shop.example.com should count as 1p")
	}
}

func TestMergeSpans(t *testing.T) {
	spans := []types.ByteSpan{
		{StartOffset: 10, EndOffset: 25},
		{StartOffset: 0, EndOffset: 5},
		{StartOffset: 4, EndOffset: 12},
	}
	got := mergeSpans(spans)
	if len(got) != 1 || got[0].StartOffset != 0 || got[0].EndOffset != 25 {
		t.Fatalf("unexpected merged spans: %+v", got)
	}
}

func TestHostAllowedWildcard(t *testing.T) {
	allow := buildAllowSet([]string{"*.trusted-cdn.com", "127.0.0.1:5001"})
	if !hostAllowed("sub.trusted-cdn.com", allow) {
		t.Fatal("wildcard host should match")
	}
	if !hostAllowed("127.0.0.1:5001", allow) {
		t.Fatal("exact host:port should match")
	}
	if hostAllowed("rogue.attacker.example", allow) {
		t.Fatal("rogue host must not match")
	}
}

func TestExtractCSSRuleSpansReconcilesBlinkUsedOnly(t *testing.T) {
	css := `/* theme header */
.hero { color: #111; }
.unused-modal { display: none; width: 400px; }
@media (max-width: 768px) {
  .btn:hover { opacity: 0.9; }
  .dead-mobile { padding: 99px; }
}
`
	heroStart := strings.Index(css, ".hero")
	heroEnd := heroStart + len(`.hero { color: #111; }`)
	// Simulate Blink CSS.stopRuleUsageTracking emitting ONLY Used:true slice inside .hero
	cdpUsed := []types.CSSRuleSpan{
		{StartOffset: heroStart + 6, EndOffset: heroEnd, Used: true},
	}
	got := extractCSSRuleSpans(css, cdpUsed)
	if len(got) != 4 {
		t.Fatalf("expected 4 parsed CSS rules, got %d: %+v", len(got), got)
	}
	if got[0].Selector != ".hero" || !got[0].Used {
		t.Fatalf("expected .hero Used=true, got %+v", got[0])
	}
	if got[1].Selector != ".unused-modal" || got[1].Used {
		t.Fatalf("expected .unused-modal Used=false, got %+v", got[1])
	}
	if got[2].Selector != ".btn:hover" || got[2].Used {
		t.Fatalf("expected .btn:hover Used=false, got %+v", got[2])
	}
	if got[3].Selector != ".dead-mobile" || got[3].Used {
		t.Fatalf("expected .dead-mobile Used=false, got %+v", got[3])
	}
}

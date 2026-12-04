package static

import (
	"context"
	"testing"
)

func TestStaticAuditHeadBlockersAndVendors(t *testing.T) {
	htmlDoc := []byte(`<!doctype html>
<html>
<head>
  <title>Shop Demo</title>
  <script src="/app.js"></script>
  <script defer src="https://cdn.shopify.com/theme.js"></script>
  <script async src="https://www.googletagmanager.com/gtm.js?id=GTM-XYZ"></script>
  <link rel="stylesheet" href="/theme.css">
  <script type="application/ld+json">{"@type":"Product"}</script>
</head>
<body>
  <img src="/hero.jpg">
  <img src="/badge.png" width="120" height="40">
</body>
</html>`)

	res, findings, err := Audit(context.Background(), "https://store.example.com/", htmlDoc)
	if err != nil {
		t.Fatalf("Audit failed: %v", err)
	}
	if len(res.BlockingHeadScripts) != 1 || res.BlockingHeadScripts[0] != "/app.js" {
		t.Fatalf("BlockingHeadScripts = %+v, want [/app.js]", res.BlockingHeadScripts)
	}
	if len(res.BlockingStylesheets) != 1 {
		t.Fatalf("BlockingStylesheets = %+v, want 1", res.BlockingStylesheets)
	}
	if len(res.MissingImgDimensions) != 1 || res.MissingImgDimensions[0] != "/hero.jpg" {
		t.Fatalf("MissingImgDimensions = %+v, want [/hero.jpg]", res.MissingImgDimensions)
	}
	if res.JSONLDCount != 1 {
		t.Fatalf("JSONLDCount = %d, want 1", res.JSONLDCount)
	}
	if len(res.VendorSignatures) != 1 || res.VendorSignatures[0] != "Google Tag Manager" {
		t.Fatalf("VendorSignatures = %+v, want [Google Tag Manager]", res.VendorSignatures)
	}
	if res.HasViewportMeta {
		t.Fatal("expected HasViewportMeta=false")
	}
	if len(findings) < 3 {
		t.Fatalf("expected >= 3 findings, got %d", len(findings))
	}
}

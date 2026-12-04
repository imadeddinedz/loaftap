// Package static performs Tier-1 pure-Go HTML5 static performance, head-order,
// image dimension, JSON-LD, and vendor script detection with zero browser dependencies.
package static

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/net/html"

	"github.com/imadeddinedz/loaftap/internal/platform"
	"github.com/imadeddinedz/loaftap/internal/types"
)

type vendorPattern struct {
	needle string
	name   string
}

var knownVendors = []vendorPattern{
	{"googletagmanager.com", "Google Tag Manager"},
	{"google-analytics.com", "Google Analytics"},
	{"connect.facebook.net", "Meta Pixel"},
	{"analytics.tiktok.com", "TikTok Pixel"},
	{"static.klaviyo.com", "Klaviyo"},
	{"klaviyo.com", "Klaviyo"},
	{"cdn.optimizely.com", "Optimizely"},
	{"static.hotjar.com", "Hotjar"},
	{"clarity.ms", "Microsoft Clarity"},
	{"widget.intercom.io", "Intercom"},
	{"static.zdassets.com", "Zendesk"},
	{"js.stripe.com", "Stripe.js"},
	{"static.cloudflareinsights.com", "Cloudflare Web Analytics"},
	{"browser.sentry-cdn.com", "Sentry"},
	{"cdn.judge.me", "Judge.me"},
	{"loox.io", "Loox"},
	{"staticw2.yotpo.com", "Yotpo"},
	{"cdn.attn.tv", "Attentive"},
	{"script.hotjar.com", "Hotjar"},
}

// IdentifyVendor maps a script/asset URL to a known third-party vendor name when recognized.
func IdentifyVendor(urlStr string) (string, bool) {
	lower := strings.ToLower(urlStr)
	for _, vp := range knownVendors {
		if strings.Contains(lower, vp.needle) {
			return vp.name, true
		}
	}
	return "", false
}

// Audit runs a sub-second static HTML5 DOM/head/bloat analysis against targetURL (or htmlOverride).
func Audit(ctx context.Context, targetURL string, htmlOverride []byte) (*types.StaticAuditResult, []types.Finding, error) {
	var status int
	body := htmlOverride
	if body == nil {
		var err error
		status, body, err = fetchHTML(ctx, targetURL)
		if err != nil {
			return nil, nil, err
		}
	} else {
		status = http.StatusOK
	}

	pageHost := ""
	if u, err := url.Parse(targetURL); err == nil {
		pageHost = strings.ToLower(u.Host)
	}

	doc, err := html.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, nil, fmt.Errorf("parse html: %w", err)
	}

	res := &types.StaticAuditResult{
		HTTPStatus: status,
		HTMLBytes:  len(body),
	}

	vendorSet := make(map[string]struct{})
	originSet := make(map[string]struct{})

	var walk func(n *html.Node, inHead bool)
	walk = func(n *html.Node, inHead bool) {
		if n.Type == html.ElementNode {
			nextHead := inHead || n.Data == "head"
			if n.Data == "body" {
				nextHead = false
			}
			switch n.Data {
			case "title":
				if inHead && n.FirstChild != nil && res.Title == "" {
					res.Title = strings.TrimSpace(n.FirstChild.Data)
				}
			case "meta":
				if hasAttrVal(n, "name", "viewport") {
					res.HasViewportMeta = true
				}
			case "link":
				rel := strings.ToLower(getAttr(n, "rel"))
				href := strings.TrimSpace(getAttr(n, "href"))
				if strings.Contains(rel, "preload") && href != "" {
					res.PreloadHints = append(res.PreloadHints, href)
				}
				if strings.Contains(rel, "stylesheet") && href != "" && nextHead {
					media := strings.TrimSpace(getAttr(n, "media"))
					if media == "" || media == "all" || media == "screen" {
						res.BlockingStylesheets = append(res.BlockingStylesheets, href)
					}
					recordOrigin(href, targetURL, pageHost, originSet, vendorSet)
				}
			case "script":
				stype := strings.ToLower(strings.TrimSpace(getAttr(n, "type")))
				src := strings.TrimSpace(getAttr(n, "src"))
				if stype == "application/ld+json" {
					res.JSONLDCount++
				} else if src != "" {
					_, hasAsync := findAttr(n, "async")
					_, hasDefer := findAttr(n, "defer")
					if nextHead && !hasAsync && !hasDefer && stype != "module" {
						res.BlockingHeadScripts = append(res.BlockingHeadScripts, src)
					} else {
						res.AsyncDeferScripts = append(res.AsyncDeferScripts, src)
					}
					recordOrigin(src, targetURL, pageHost, originSet, vendorSet)
				} else if n.FirstChild != nil {
					res.InlineScriptBytes += len(n.FirstChild.Data)
				}
			case "style":
				if n.FirstChild != nil {
					res.InlineStyleBytes += len(n.FirstChild.Data)
				}
			case "img":
				src := strings.TrimSpace(getAttr(n, "src"))
				if src == "" {
					src = strings.TrimSpace(getAttr(n, "data-src"))
				}
				w := strings.TrimSpace(getAttr(n, "width"))
				h := strings.TrimSpace(getAttr(n, "height"))
				if src != "" && (w == "" || h == "") {
					res.MissingImgDimensions = append(res.MissingImgDimensions, src)
				}
			}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				walk(c, nextHead)
			}
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, inHead)
		}
	}
	walk(doc, false)

	for v := range vendorSet {
		res.VendorSignatures = append(res.VendorSignatures, v)
	}
	sort.Strings(res.VendorSignatures)
	for o := range originSet {
		res.ExternalOrigins = append(res.ExternalOrigins, o)
	}
	sort.Strings(res.ExternalOrigins)

	var findings []types.Finding
	if len(res.BlockingHeadScripts) > 0 {
		findings = append(findings, types.Finding{
			RuleID:   "RENDER_BLOCKING_HEAD",
			Severity: "high",
			Title:    fmt.Sprintf("%d render-blocking script(s) in <head>", len(res.BlockingHeadScripts)),
			Detail:   fmt.Sprintf("Scripts without async/defer/module in <head> stall FCP/LCP: %s", strings.Join(res.BlockingHeadScripts, ", ")),
		})
	}
	if len(res.MissingImgDimensions) > 0 {
		findings = append(findings, types.Finding{
			RuleID:   "CLS_MISSING_IMG_DIMENSIONS",
			Severity: "medium",
			Title:    fmt.Sprintf("%d <img> tag(s) omit explicit width/height", len(res.MissingImgDimensions)),
			Detail:   "Explicit width and height attributes reserve layout space before image decode, preventing Cumulative Layout Shift.",
		})
	}
	if !res.HasViewportMeta {
		findings = append(findings, types.Finding{
			RuleID:   "MISSING_VIEWPORT_META",
			Severity: "medium",
			Title:    "Missing <meta name=\"viewport\"> tag",
			Detail:   "Pages without a responsive viewport tag suffer mobile layout scaling delays and 300ms input penalties.",
		})
	}
	return res, findings, nil
}

func fetchHTML(ctx context.Context, targetURL string) (int, []byte, error) {
	if strings.HasPrefix(targetURL, "file://") || !strings.Contains(targetURL, "://") {
		p := strings.TrimPrefix(targetURL, "file://")
		abs, _ := filepath.Abs(p)
		data, err := os.ReadFile(abs)
		if err != nil {
			return 0, nil, fmt.Errorf("read local html %s: %w", abs, err)
		}
		return http.StatusOK, data, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("User-Agent", "loaftap/0.1 (pure-go-static-probe)")
	resp, err := platform.HTTPClient().Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
	return resp.StatusCode, body, err
}

func recordOrigin(rawRef, baseURL, pageHost string, origins, vendors map[string]struct{}) {
	if v, ok := IdentifyVendor(rawRef); ok {
		vendors[v] = struct{}{}
	}
	b, berr := url.Parse(baseURL)
	r, rerr := url.Parse(rawRef)
	if rerr != nil {
		return
	}
	if berr == nil {
		r = b.ResolveReference(r)
	}
	h := strings.ToLower(r.Host)
	if h == "" {
		h = strings.ToLower(r.Hostname())
	}
	if h != "" && h != pageHost {
		if berr == nil && !sameOriginHost(pageHost, h) {
			origins[strings.ToLower(r.Scheme)+"://"+h] = struct{}{}
		} else if berr != nil && h != pageHost {
			origins[strings.ToLower(r.Scheme)+"://"+h] = struct{}{}
		}
	}
}

func sameOriginHost(a, b string) bool {
	if a == b {
		return true
	}
	ah, _, _ := strings.Cut(a, ":")
	bh, _, _ := strings.Cut(b, ":")
	if ah == "127.0.0.1" || ah == "localhost" || bh == "127.0.0.1" || bh == "localhost" {
		return false
	}
	return ah == bh
}

func getAttr(n *html.Node, key string) string {
	val, _ := findAttr(n, key)
	return val
}

func findAttr(n *html.Node, key string) (string, bool) {
	for _, a := range n.Attr {
		if strings.EqualFold(a.Key, key) {
			return a.Val, true
		}
	}
	return "", false
}

func hasAttrVal(n *html.Node, key, expected string) bool {
	val, ok := findAttr(n, key)
	return ok && strings.EqualFold(strings.TrimSpace(val), expected)
}

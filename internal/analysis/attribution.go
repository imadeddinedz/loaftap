package analysis

import (
	"fmt"
	"math"
	"net"
	"net/url"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

// SourceResolverFunc maps a bundled script URL and character offset to an
// original source-mapped file location, symbol, and code snippet.
type SourceResolverFunc func(scriptURL string, charPos int) (file string, origLine, origCol int, sym, snip string, ok bool)

type vendorEntry struct {
	suffix string
	name   string
}

// vendorRegistry maps known third-party host suffixes to canonical vendor names.
// More specific suffixes appear before broader parent domains.
var vendorRegistry = []vendorEntry{
	{"googletagmanager.com", "Google Tag Manager"},
	{"google-analytics.com", "Google Analytics"},
	{"analytics.google.com", "Google Analytics"},
	{"googlesyndication.com", "Google Ads / DoubleClick"},
	{"googleadservices.com", "Google Ads / DoubleClick"},
	{"doubleclick.net", "Google Ads / DoubleClick"},
	{"connect.facebook.net", "Meta Pixel"},
	{"facebook.com", "Meta Pixel"},
	{"fbcdn.net", "Meta Pixel"},
	{"analytics.tiktok.com", "TikTok Pixel"},
	{"tiktok.com", "TikTok Pixel"},
	{"hotjar.com", "Hotjar"},
	{"intercom.io", "Intercom"},
	{"intercomcdn.com", "Intercom"},
	{"segment.com", "Segment"},
	{"segment.io", "Segment"},
	{"mixpanel.com", "Mixpanel"},
	{"amplitude.com", "Amplitude"},
	{"sentry-cdn.com", "Sentry"},
	{"sentry.io", "Sentry"},
	{"datadoghq-browser-agent.com", "Datadog"},
	{"datadoghq.com", "Datadog"},
	{"nr-data.net", "New Relic"},
	{"newrelic.com", "New Relic"},
	{"clarity.ms", "Microsoft Clarity"},
	{"js.stripe.com", "Stripe"},
	{"stripe.com", "Stripe"},
	{"hs-scripts.com", "HubSpot"},
	{"hs-analytics.net", "HubSpot"},
	{"hsforms.net", "HubSpot"},
	{"hubspot.com", "HubSpot"},
	{"driftt.com", "Drift"},
	{"drift.com", "Drift"},
	{"zdassets.com", "Zendesk"},
	{"zendesk.com", "Zendesk"},
	{"crisp.chat", "Crisp"},
	{"licdn.com", "LinkedIn Insight"},
	{"linkedin.com", "LinkedIn Insight"},
	{"sc-static.net", "Snap Pixel"},
	{"snapchat.com", "Snap Pixel"},
	{"pinimg.com", "Pinterest Tag"},
	{"pinterest.com", "Pinterest Tag"},
	{"ads-twitter.com", "X / Twitter Ads"},
	{"twitter.com", "X / Twitter Ads"},
	{"cloudflareinsights.com", "Cloudflare Web Analytics"},
	{"cdnjs.cloudflare.com", "cdnjs"},
	{"cdn.jsdelivr.net", "jsDelivr"},
	{"jsdelivr.net", "jsDelivr"},
	{"unpkg.com", "unpkg"},
	{"fonts.googleapis.com", "Google Fonts"},
	{"fonts.gstatic.com", "Google Fonts"},
	{"youtube.com", "YouTube"},
	{"ytimg.com", "YouTube"},
	{"vimeo.com", "Vimeo"},
	{"vimeocdn.com", "Vimeo"},
	{"optimizely.com", "Optimizely"},
	{"launchdarkly.com", "LaunchDarkly"},
	{"fullstory.com", "FullStory"},
	{"heapanalytics.com", "Heap"},
	{"heap.io", "Heap"},
	{"klaviyo.com", "Klaviyo"},
	{"shopifycdn.com", "Shopify"},
	{"shopify.com", "Shopify"},
	{"cookielaw.org", "OneTrust"},
	{"onetrust.com", "OneTrust"},
	{"cookiebot.com", "Cookiebot"},
	{"recaptcha.net", "Google reCAPTCHA"},
	{"gstatic.com", "Google Static"},
	{"bugsnag.com", "Bugsnag"},
	{"rollbar.com", "Rollbar"},
	{"algolianet.com", "Algolia"},
	{"algolia.net", "Algolia"},
	{"posthog.com", "PostHog"},
	{"plausible.io", "Plausible"},
}

// normalizeAuthority extracts a lowercase host (preserving explicit :port when present).
func normalizeAuthority(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Host != "" {
			s = u.Host
		}
	} else if idx := strings.IndexAny(s, "/?#"); idx >= 0 {
		s = s[:idx]
	}
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
}

// hostForAttribution keeps :port for loopback hosts (so multi-port localhost origins
// remain distinct), and otherwise returns the portless lowercase hostname.
func hostForAttribution(raw string) string {
	auth := normalizeAuthority(raw)
	host := normalizeHost(raw)
	if host != "" && isLoopbackHost(host) && strings.Contains(auth, ":") {
		return auth
	}
	return host
}

// normalizeHost extracts and normalizes a lowercase hostname without port or trailing dot.
func normalizeHost(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil && u.Hostname() != "" {
			s = u.Hostname()
		}
	} else {
		// Strip any path/query/fragment if passed host/path.
		if idx := strings.IndexAny(s, "/?#"); idx >= 0 {
			s = s[:idx]
		}
		if host, _, err := net.SplitHostPort(s); err == nil {
			s = host
		} else if strings.Count(s, ":") == 1 {
			if idx := strings.LastIndex(s, ":"); idx > 0 {
				s = s[:idx]
			}
		}
	}
	s = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(s)), ".")
	return s
}

// originFromURL returns scheme://host (including port if non-empty) or normalized fallback.
func originFromURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if u, err := url.Parse(s); err == nil && u.Scheme != "" && u.Host != "" {
		return strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
	}
	h := normalizeHost(s)
	if h == "" {
		return ""
	}
	return "https://" + h
}

// VendorName resolves a known third-party hostname or URL to a human-readable vendor name.
// Unknown hosts are returned normalized as-is.
func VendorName(hostOrURL string) string {
	host := normalizeHost(hostOrURL)
	if host == "" {
		return ""
	}
	for _, entry := range vendorRegistry {
		if host == entry.suffix || strings.HasSuffix(host, "."+entry.suffix) {
			return entry.name
		}
	}
	return host
}

// HostMatchesAllowlist reports whether host matches any entry in allowlist.
// Entries support exact hostnames and wildcard prefixes such as "*.example.com" or ".example.com".
func HostMatchesAllowlist(host string, allowlist []string) bool {
	auth := normalizeAuthority(host)
	h := normalizeHost(host)
	if h == "" || len(allowlist) == 0 {
		return false
	}
	for _, rawPattern := range allowlist {
		p := strings.TrimSpace(strings.ToLower(rawPattern))
		if p == "" {
			continue
		}
		if p == "*" {
			return true
		}
		if strings.HasPrefix(p, "*.") {
			suffix := normalizeHost(strings.TrimPrefix(p, "*."))
			if suffix != "" && strings.HasSuffix(h, "."+suffix) {
				return true
			}
			continue
		}
		if strings.HasPrefix(p, ".") {
			suffix := normalizeHost(strings.TrimPrefix(p, "."))
			if suffix != "" && (h == suffix || strings.HasSuffix(h, "."+suffix)) {
				return true
			}
			continue
		}
		if strings.Contains(p, ":") {
			if normAuth := normalizeAuthority(p); normAuth != "" && auth == normAuth {
				return true
			}
			continue
		}
		if norm := normalizeHost(p); norm != "" && h == norm {
			return true
		}
	}
	return false
}

// classifyHost returns "1p" if host belongs to pageHost (same host, same registrable domain,
// or same loopback port), else "3p".
func classifyHost(host, pageHost string) string {
	hAuth := normalizeAuthority(host)
	pAuth := normalizeAuthority(pageHost)
	h := normalizeHost(host)
	p := normalizeHost(pageHost)
	if h == "" || p == "" {
		if h == "" {
			return "1p"
		}
		return "3p"
	}
	if isLoopbackHost(h) && isLoopbackHost(p) {
		_, hPort, hHasPort := strings.Cut(hAuth, ":")
		_, pPort, pHasPort := strings.Cut(pAuth, ":")
		if hHasPort && pHasPort {
			if hPort == pPort && h == p {
				return "1p"
			}
			return "3p"
		}
		return "1p"
	}
	if h == p {
		return "1p"
	}
	pBase := strings.TrimPrefix(p, "www.")
	hBase := strings.TrimPrefix(h, "www.")
	if hBase == pBase {
		return "1p"
	}
	if strings.HasSuffix(h, "."+pBase) || strings.HasSuffix(p, "."+hBase) {
		return "1p"
	}
	if rH, rP := registrableSite(h), registrableSite(p); rH != "" && rH == rP {
		return "1p"
	}
	return "3p"
}

var multiTenantSuffixes = map[string]bool{
	"github.io":          true,
	"githubusercontent.com": true,
	"herokuapp.com":      true,
	"cloudfront.net":     true,
	"netlify.app":        true,
	"vercel.app":         true,
	"pages.dev":          true,
	"workers.dev":        true,
	"appspot.com":        true,
	"amazonaws.com":      true,
	"azurewebsites.net":  true,
	"firebaseapp.com":    true,
	"web.app":            true,
}

var commonSecondLevel = map[string]bool{
	"co": true, "com": true, "org": true, "net": true, "ac": true, "gov": true, "edu": true,
}

func registrableSite(host string) string {
	if net.ParseIP(host) != nil {
		return host
	}
	parts := strings.Split(host, ".")
	if len(parts) <= 2 {
		return host
	}
	last2 := parts[len(parts)-2] + "." + parts[len(parts)-1]
	if multiTenantSuffixes[last2] {
		return parts[len(parts)-3] + "." + last2
	}
	if len(parts[len(parts)-1]) == 2 && commonSecondLevel[parts[len(parts)-2]] && len(parts) >= 3 {
		return parts[len(parts)-3] + "." + last2
	}
	return last2
}

func isLoopbackHost(h string) bool {
	return h == "localhost" || h == "127.0.0.1" || h == "::1"
}

// EnrichTrace classifies 1p/3p resources, resolves LoAF source positions via resolver,
// constructs a cycle-safe InitiatorGraph with transitive depths, aggregates an
// OriginLedger, computes summary medians + P95LoAFBlockingMs, and generates Findings.
func EnrichTrace(trace *types.AuditTrace, pageHost string, resolver SourceResolverFunc) {
	if trace == nil {
		return
	}
	normPageHost := hostForAttribution(pageHost)
	if normPageHost == "" && trace.TargetURL != "" {
		normPageHost = hostForAttribution(trace.TargetURL)
	}

	// 1. Classify Transfers and normalize Origin/Host/InitiatorHost.
	for i := range trace.Transfers {
		t := &trace.Transfers[i]
		if t.Host == "" && t.URL != "" {
			t.Host = hostForAttribution(t.URL)
		} else if t.Host != "" {
			t.Host = hostForAttribution(t.Host)
		}
		if t.Origin == "" && t.URL != "" {
			t.Origin = originFromURL(t.URL)
		}
		if t.InitiatorHost == "" && t.InitiatorURL != "" {
			t.InitiatorHost = hostForAttribution(t.InitiatorURL)
		}
		if t.Host != "" || t.Category == "" {
			t.Category = classifyHost(t.Host, normPageHost)
		}
	}

	// 2. Classify JSCoverage and CSSCoverage.
	for i := range trace.JSCoverage {
		js := &trace.JSCoverage[i]
		if js.Origin == "" && js.URL != "" {
			js.Origin = originFromURL(js.URL)
		}
		host := hostForAttribution(js.URL)
		if host == "" {
			host = hostForAttribution(js.Origin)
		}
		if host != "" || js.Category == "" {
			js.Category = classifyHost(host, normPageHost)
		}
	}
	for i := range trace.CSSCoverage {
		css := &trace.CSSCoverage[i]
		if css.Origin == "" && css.SourceURL != "" {
			css.Origin = originFromURL(css.SourceURL)
		}
		host := hostForAttribution(css.SourceURL)
		if host == "" {
			host = hostForAttribution(css.Origin)
		}
		if host != "" || css.Category == "" {
			css.Category = classifyHost(host, normPageHost)
		}
	}

	// 3. Classify LoAF scripts and resolve source maps.
	for i := range trace.LoAFEntries {
		entry := &trace.LoAFEntries[i]
		for j := range entry.Scripts {
			s := &entry.Scripts[j]
			if s.Origin == "" && s.SourceURL != "" {
				s.Origin = originFromURL(s.SourceURL)
			}
			host := hostForAttribution(s.SourceURL)
			if host == "" {
				host = hostForAttribution(s.Origin)
			}
			if host != "" || s.Category == "" {
				s.Category = classifyHost(host, normPageHost)
			}
			if resolver != nil && s.SourceURL != "" {
				if file, line, col, sym, snip, ok := resolver(s.SourceURL, s.SourceCharPosition); ok {
					s.OriginalFile = file
					s.OriginalLine = line
					s.OriginalCol = col
					s.OriginalSymbol = sym
					s.SourceSnippet = snip
				}
			}
		}
	}

	// 4. Build cycle-safe InitiatorGraph with transitive Depth.
	trace.InitiatorGraph = buildInitiatorGraph(trace.TargetURL, trace.Transfers)

	// 5. Build OriginLedger sorted by LoAFBlockingMs desc, TransferBytes desc.
	trace.OriginLedger = buildOriginLedger(trace, normPageHost)

	// 6. Summarize Metrics medians and P95LoAFBlockingMs.
	summarizeTraceMetrics(trace)

	// 7. Generate actionable Findings.
	trace.Findings = generateFindings(trace)
}

func buildInitiatorGraph(targetURL string, transfers []types.ResourceTransfer) []types.InitiatorEdge {
	type edgeKey struct {
		parent string
		child  string
	}
	edgesMap := make(map[edgeKey]types.InitiatorEdge)
	resourceTypeByURL := make(map[string]string, len(transfers))
	for _, t := range transfers {
		if t.URL != "" && t.ResourceType != "" {
			resourceTypeByURL[t.URL] = t.ResourceType
		}
	}

	addEdge := func(parentURL, childURL, resType string, blocked bool) {
		if parentURL == "" || childURL == "" || parentURL == childURL {
			return
		}
		key := edgeKey{parent: parentURL, child: childURL}
		if existing, ok := edgesMap[key]; ok {
			existing.Blocked = existing.Blocked || blocked
			if existing.ResourceType == "" && resType != "" {
				existing.ResourceType = resType
			}
			edgesMap[key] = existing
			return
		}
		if resType == "" {
			resType = resourceTypeByURL[childURL]
		}
		edgesMap[key] = types.InitiatorEdge{
			ParentOrigin: originFromURL(parentURL),
			ChildOrigin:  originFromURL(childURL),
			ParentURL:    parentURL,
			ChildURL:     childURL,
			ResourceType: resType,
			Blocked:      blocked,
		}
	}

	for _, t := range transfers {
		if t.URL == "" {
			continue
		}
		chain := make([]string, 0, len(t.InitiatorChain))
		for _, u := range t.InitiatorChain {
			if u != "" && u != t.URL {
				chain = append(chain, u)
			}
		}
		if len(chain) == 0 {
			if t.InitiatorURL != "" {
				addEdge(t.InitiatorURL, t.URL, t.ResourceType, t.BlockedByGate)
			}
			continue
		}

		// Detect chain orientation: child-to-root if chain[0] == InitiatorURL, else root-to-child.
		if t.InitiatorURL != "" && chain[0] == t.InitiatorURL && len(chain) > 1 {
			for i := len(chain) - 1; i > 0; i-- {
				addEdge(chain[i], chain[i-1], resourceTypeByURL[chain[i-1]], false)
			}
			addEdge(chain[0], t.URL, t.ResourceType, t.BlockedByGate)
		} else {
			for i := 0; i+1 < len(chain); i++ {
				addEdge(chain[i], chain[i+1], resourceTypeByURL[chain[i+1]], false)
			}
			last := chain[len(chain)-1]
			if t.InitiatorURL != "" && last != t.InitiatorURL {
				addEdge(last, t.InitiatorURL, resourceTypeByURL[t.InitiatorURL], false)
				addEdge(t.InitiatorURL, t.URL, t.ResourceType, t.BlockedByGate)
			} else {
				addEdge(last, t.URL, t.ResourceType, t.BlockedByGate)
			}
		}
	}

	if len(edgesMap) == 0 {
		return nil
	}

	// Build adjacency and in-degree maps for cycle-safe BFS depth calculation.
	adj := make(map[string][]string)
	inDegree := make(map[string]int)
	nodesSet := make(map[string]struct{})
	for k := range edgesMap {
		adj[k.parent] = append(adj[k.parent], k.child)
		inDegree[k.child]++
		nodesSet[k.parent] = struct{}{}
		nodesSet[k.child] = struct{}{}
	}
	for p := range adj {
		sort.Strings(adj[p])
	}

	nodes := make([]string, 0, len(nodesSet))
	for n := range nodesSet {
		nodes = append(nodes, n)
	}
	sort.Strings(nodes)

	depth := make(map[string]int, len(nodes))
	queue := make([]string, 0, len(nodes))

	if targetURL != "" {
		if _, ok := nodesSet[targetURL]; ok {
			depth[targetURL] = 0
			queue = append(queue, targetURL)
		}
	}
	for _, n := range nodes {
		if inDegree[n] == 0 {
			if _, seen := depth[n]; !seen {
				depth[n] = 0
				queue = append(queue, n)
			}
		}
	}

	runBFS := func() {
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			d := depth[cur]
			for _, nxt := range adj[cur] {
				if _, seen := depth[nxt]; !seen {
					depth[nxt] = d + 1
					queue = append(queue, nxt)
				}
			}
		}
	}

	runBFS()

	// Handle disconnected cyclic components with no zero-in-degree node.
	for _, n := range nodes {
		if _, seen := depth[n]; !seen {
			depth[n] = 0
			queue = append(queue, n)
			runBFS()
		}
	}

	edges := make([]types.InitiatorEdge, 0, len(edgesMap))
	for _, e := range edgesMap {
		d := depth[e.ParentURL] + 1
		if d < 1 {
			d = 1
		}
		e.Depth = d
		edges = append(edges, e)
	}

	sort.Slice(edges, func(i, j int) bool {
		if edges[i].Depth != edges[j].Depth {
			return edges[i].Depth < edges[j].Depth
		}
		if edges[i].ParentOrigin != edges[j].ParentOrigin {
			return edges[i].ParentOrigin < edges[j].ParentOrigin
		}
		if edges[i].ChildOrigin != edges[j].ChildOrigin {
			return edges[i].ChildOrigin < edges[j].ChildOrigin
		}
		if edges[i].ParentURL != edges[j].ParentURL {
			return edges[i].ParentURL < edges[j].ParentURL
		}
		return edges[i].ChildURL < edges[j].ChildURL
	})
	return edges
}

func buildOriginLedger(trace *types.AuditTrace, pageHost string) []types.OriginSummary {
	ledgerMap := make(map[string]*types.OriginSummary)

	ensureOrigin := func(origin, rawURL, cat string) *types.OriginSummary {
		if origin == "" && rawURL != "" {
			origin = originFromURL(rawURL)
		}
		if origin == "" {
			if pageHost != "" {
				origin = "https://" + pageHost
			} else {
				origin = "inline"
			}
		}
		if s, ok := ledgerMap[origin]; ok {
			return s
		}
		host := hostForAttribution(origin)
		if host == "" && rawURL != "" {
			host = hostForAttribution(rawURL)
		}
		if cat == "" {
			cat = classifyHost(host, pageHost)
		}
		s := &types.OriginSummary{
			Origin:     origin,
			Host:       host,
			Category:   cat,
			VendorName: VendorName(host),
		}
		ledgerMap[origin] = s
		return s
	}

	for _, t := range trace.Transfers {
		s := ensureOrigin(t.Origin, t.URL, t.Category)
		s.ResourceCount++
		s.TransferBytes += t.EncodedBytes
	}

	for _, js := range trace.JSCoverage {
		s := ensureOrigin(js.Origin, js.URL, js.Category)
		s.TotalJSBytes += js.TotalBytes
		s.UnusedJSBytes += js.UnusedBytes
	}

	for _, css := range trace.CSSCoverage {
		s := ensureOrigin(css.Origin, css.SourceURL, css.Category)
		s.TotalCSSBytes += css.TotalBytes
		s.UnusedCSSBytes += css.UnusedBytes
	}

	var totalEntryBlocking float64
	for _, entry := range trace.LoAFEntries {
		totalEntryBlocking += entry.BlockingDurationMs
		if len(entry.Scripts) == 0 {
			continue
		}
		originDur := make(map[string]float64)
		originCat := make(map[string]string)
		originURL := make(map[string]string)
		var totalScriptDur float64
		for _, sc := range entry.Scripts {
			orig := sc.Origin
			if orig == "" && sc.SourceURL != "" {
				orig = originFromURL(sc.SourceURL)
			}
			if orig == "" {
				if pageHost != "" {
					orig = "https://" + pageHost
				} else {
					orig = "inline"
				}
			}
			dur := sc.DurationMs
			if dur < 0 {
				dur = 0
			}
			originDur[orig] += dur
			totalScriptDur += dur
			if originCat[orig] == "" {
				originCat[orig] = sc.Category
			}
			if originURL[orig] == "" {
				originURL[orig] = sc.SourceURL
			}
		}

		numOrigins := float64(len(originDur))
		for orig, dur := range originDur {
			s := ensureOrigin(orig, originURL[orig], originCat[orig])
			s.LoAFCount++
			if totalScriptDur > 0 {
				s.LoAFDurationMs += dur
				s.LoAFBlockingMs += entry.BlockingDurationMs * (dur / totalScriptDur)
			} else if numOrigins > 0 {
				s.LoAFDurationMs += entry.DurationMs / numOrigins
				s.LoAFBlockingMs += entry.BlockingDurationMs / numOrigins
			}
		}
	}

	for _, rf := range trace.ReflowEvents {
		orig := originFromURL(rf.ScriptURL)
		s := ensureOrigin(orig, rf.ScriptURL, "")
		s.ReflowCount++
	}

	initiatedByOrigin := make(map[string]map[string]struct{})
	for _, edge := range trace.InitiatorGraph {
		if edge.ParentOrigin == "" || edge.ChildOrigin == "" {
			continue
		}
		childHost := hostForAttribution(edge.ChildOrigin)
		if childHost == "" {
			childHost = hostForAttribution(edge.ChildURL)
		}
		parentHost := hostForAttribution(edge.ParentOrigin)
		if childHost == "" || childHost == parentHost {
			continue
		}
		set := initiatedByOrigin[edge.ParentOrigin]
		if set == nil {
			set = make(map[string]struct{})
			initiatedByOrigin[edge.ParentOrigin] = set
		}
		set[childHost] = struct{}{}
	}

	var sumOriginBlocking float64
	for _, s := range ledgerMap {
		sumOriginBlocking += s.LoAFBlockingMs
	}
	blockingDenom := math.Max(totalEntryBlocking, sumOriginBlocking)

	out := make([]types.OriginSummary, 0, len(ledgerMap))
	for _, s := range ledgerMap {
		if blockingDenom > 0 {
			s.ShareOfBlockingPct = (s.LoAFBlockingMs / blockingDenom) * 100.0
		}
		if hostSet := initiatedByOrigin[s.Origin]; len(hostSet) > 0 {
			hosts := make([]string, 0, len(hostSet))
			for h := range hostSet {
				hosts = append(hosts, h)
			}
			sort.Strings(hosts)
			s.InitiatedHosts = hosts
		}
		out = append(out, *s)
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].LoAFBlockingMs != out[j].LoAFBlockingMs {
			return out[i].LoAFBlockingMs > out[j].LoAFBlockingMs
		}
		if out[i].TransferBytes != out[j].TransferBytes {
			return out[i].TransferBytes > out[j].TransferBytes
		}
		return out[i].Origin < out[j].Origin
	})
	return out
}

func summarizeTraceMetrics(trace *types.AuditTrace) {
	if len(trace.IterationSamples) > 0 {
		m := summarizeIterations(trace.IterationSamples)
		// Preserve non-iteration fields already populated on trace.Metrics.
		m.LCPElement = trace.Metrics.LCPElement
		m.DOMNodes = trace.Metrics.DOMNodes
		m.JSHeapUsedBytes = trace.Metrics.JSHeapUsedBytes
		m.ConsoleErrors = trace.Metrics.ConsoleErrors
		m.ForcedReflowCount = trace.Metrics.ForcedReflowCount
		m.TotalJSBytes = trace.Metrics.TotalJSBytes
		m.TotalCSSBytes = trace.Metrics.TotalCSSBytes
		trace.Metrics = m
	} else {
		if trace.Metrics.LoAFCount == 0 && len(trace.LoAFEntries) > 0 {
			trace.Metrics.LoAFCount = len(trace.LoAFEntries)
		}
		if trace.Metrics.TotalLoAFDurationMs == 0 && len(trace.LoAFEntries) > 0 {
			var dur float64
			for _, e := range trace.LoAFEntries {
				dur += e.DurationMs
			}
			trace.Metrics.TotalLoAFDurationMs = dur
		}
		if trace.Metrics.TotalBlockingMs == 0 && len(trace.LoAFEntries) > 0 {
			var blk float64
			for _, e := range trace.LoAFEntries {
				blk += e.BlockingDurationMs
			}
			trace.Metrics.TotalBlockingMs = blk
		}
		if trace.Metrics.TransferBytes == 0 && len(trace.Transfers) > 0 {
			var bytes int64
			for _, t := range trace.Transfers {
				bytes += t.EncodedBytes
			}
			trace.Metrics.TransferBytes = bytes
		}
		if trace.Metrics.UnusedJSBytes == 0 && len(trace.JSCoverage) > 0 {
			var unused int64
			for _, js := range trace.JSCoverage {
				unused += js.UnusedBytes
			}
			trace.Metrics.UnusedJSBytes = unused
		}
		if trace.Metrics.UnusedCSSBytes == 0 && len(trace.CSSCoverage) > 0 {
			var unused int64
			for _, css := range trace.CSSCoverage {
				unused += css.UnusedBytes
			}
			trace.Metrics.UnusedCSSBytes = unused
		}
	}

	if trace.Metrics.ForcedReflowCount == 0 && len(trace.ReflowEvents) > 0 {
		trace.Metrics.ForcedReflowCount = len(trace.ReflowEvents)
	}
	if trace.Metrics.TotalJSBytes == 0 && len(trace.JSCoverage) > 0 {
		var total int64
		for _, js := range trace.JSCoverage {
			total += js.TotalBytes
		}
		trace.Metrics.TotalJSBytes = total
	}
	if trace.Metrics.TotalCSSBytes == 0 && len(trace.CSSCoverage) > 0 {
		var total int64
		for _, css := range trace.CSSCoverage {
			total += css.TotalBytes
		}
		trace.Metrics.TotalCSSBytes = total
	}

	trace.Metrics.P95LoAFBlockingMs = computeP95LoAFBlocking(trace.LoAFEntries)
}

func summarizeIterations(samples []types.IterationMetrics) types.SummaryMetrics {
	if len(samples) == 0 {
		return types.SummaryMetrics{}
	}
	n := len(samples)
	ttfb := make([]float64, n)
	fcp := make([]float64, n)
	lcp := make([]float64, n)
	cls := make([]float64, n)
	inp := make([]float64, n)
	loafCount := make([]float64, n)
	loafDur := make([]float64, n)
	blocking := make([]float64, n)
	transfer := make([]float64, n)
	unusedJS := make([]float64, n)
	unusedCSS := make([]float64, n)

	for i, s := range samples {
		ttfb[i] = s.TTFBMs
		fcp[i] = s.FCPMs
		lcp[i] = s.LCPMs
		cls[i] = s.CLS
		inp[i] = s.INPMs
		loafCount[i] = float64(s.LoAFCount)
		loafDur[i] = s.TotalLoAFDurationMs
		blocking[i] = s.TotalBlockingMs
		transfer[i] = float64(s.TransferBytes)
		unusedJS[i] = float64(s.UnusedJSBytes)
		unusedCSS[i] = float64(s.UnusedCSSBytes)
	}

	return types.SummaryMetrics{
		TTFBMs:              Median(ttfb),
		FCPMs:               Median(fcp),
		LCPMs:               Median(lcp),
		CLS:                 Median(cls),
		INPMs:               Median(inp),
		LoAFCount:           int(math.Round(Median(loafCount))),
		TotalLoAFDurationMs: Median(loafDur),
		TotalBlockingMs:     Median(blocking),
		TransferBytes:       int64(math.Round(Median(transfer))),
		UnusedJSBytes:       int64(math.Round(Median(unusedJS))),
		UnusedCSSBytes:      int64(math.Round(Median(unusedCSS))),
	}
}

// computeP95LoAFBlocking returns the nearest-rank 95th percentile of BlockingDurationMs.
func computeP95LoAFBlocking(entries []types.LoAFEntry) float64 {
	if len(entries) == 0 {
		return 0
	}
	vals := make([]float64, len(entries))
	for i, e := range entries {
		vals[i] = e.BlockingDurationMs
	}
	sort.Float64s(vals)
	idx := int(math.Ceil(0.95*float64(len(vals)))) - 1
	if idx < 0 {
		idx = 0
	} else if idx >= len(vals) {
		idx = len(vals) - 1
	}
	return vals[idx]
}

func generateFindings(trace *types.AuditTrace) []types.Finding {
	var findings []types.Finding

	// 1. LoAF blocking script attribution findings.
	type scriptAgg struct {
		origin     string
		sourceFile string
		line       int
		col        int
		sym        string
		impactMs   float64
		count      int
	}
	scriptMap := make(map[string]*scriptAgg)
	for _, entry := range trace.LoAFEntries {
		if entry.BlockingDurationMs < 50 && entry.DurationMs < 100 {
			continue
		}
		var totalDur float64
		for _, sc := range entry.Scripts {
			if sc.DurationMs > 0 {
				totalDur += sc.DurationMs
			}
		}
		for _, sc := range entry.Scripts {
			src := sc.OriginalFile
			if src == "" {
				src = sc.SourceURL
			}
			key := fmt.Sprintf("%s|%s|%d|%d", sc.Origin, src, sc.OriginalLine, sc.OriginalCol)
			agg, ok := scriptMap[key]
			if !ok {
				agg = &scriptAgg{
					origin:     sc.Origin,
					sourceFile: src,
					line:       sc.OriginalLine,
					col:        sc.OriginalCol,
					sym:        sc.OriginalSymbol,
				}
				if agg.sym == "" {
					agg.sym = sc.SourceFunctionName
				}
				scriptMap[key] = agg
			}
			agg.count++
			if totalDur > 0 && sc.DurationMs > 0 {
				agg.impactMs += entry.BlockingDurationMs * (sc.DurationMs / totalDur)
			} else if len(entry.Scripts) > 0 {
				agg.impactMs += entry.BlockingDurationMs / float64(len(entry.Scripts))
			}
		}
	}
	for _, agg := range scriptMap {
		if agg.impactMs < 50 {
			continue
		}
		sev := "medium"
		if agg.impactMs >= 200 {
			sev = "critical"
		} else if agg.impactMs >= 100 {
			sev = "high"
		}
		loc := agg.sourceFile
		if agg.line > 0 {
			loc = fmt.Sprintf("%s:%d:%d", agg.sourceFile, agg.line, agg.col)
		}
		symPart := ""
		if agg.sym != "" {
			symPart = fmt.Sprintf(" in %s", agg.sym)
		}
		findings = append(findings, types.Finding{
			RuleID:     "LOAF_SCRIPT_BLOCKING",
			Severity:   sev,
			Title:      fmt.Sprintf("Long animation frame blocking script%s (%.0fms)", symPart, agg.impactMs),
			Detail:     fmt.Sprintf("Attributed %.1fms of main-thread blocking across %d LoAF(s) at %s.", agg.impactMs, agg.count, loc),
			Origin:     agg.origin,
			SourceFile: agg.sourceFile,
			Line:       agg.line,
			Column:     agg.col,
			ImpactMs:   agg.impactMs,
		})
	}

	// 2. Third-party origin blocking / payload findings.
	for _, orig := range trace.OriginLedger {
		if orig.Category != "3p" {
			continue
		}
		if orig.LoAFBlockingMs < 50 && orig.TransferBytes < 250*1024 {
			continue
		}
		sev := "medium"
		if orig.LoAFBlockingMs >= 200 {
			sev = "critical"
		} else if orig.LoAFBlockingMs >= 100 || orig.TransferBytes >= 500*1024 {
			sev = "high"
		}
		label := orig.VendorName
		if label == "" {
			label = orig.Host
		}
		findings = append(findings, types.Finding{
			RuleID:      "THIRD_PARTY_BLOCKING",
			Severity:    sev,
			Title:       fmt.Sprintf("Third-party overhead from %s (%s)", label, orig.Host),
			Detail:      fmt.Sprintf("%s caused %.1fms LoAF blocking (%.1f%% of blocking) and %d bytes across %d resource(s).", label, orig.LoAFBlockingMs, orig.ShareOfBlockingPct, orig.TransferBytes, orig.ResourceCount),
			Origin:      orig.Origin,
			ImpactMs:    orig.LoAFBlockingMs,
			ImpactBytes: orig.TransferBytes,
		})
	}

	// 3. Unused JS bloat findings.
	for _, js := range trace.JSCoverage {
		if js.UnusedBytes < 50*1024 || js.UnusedPct < 40 {
			continue
		}
		sev := "medium"
		if js.UnusedBytes >= 150*1024 {
			sev = "high"
		}
		findings = append(findings, types.Finding{
			RuleID:      "UNUSED_JS_BLOAT",
			Severity:    sev,
			Title:       fmt.Sprintf("Unused JavaScript in %s (%.0f%% unused)", js.URL, js.UnusedPct),
			Detail:      fmt.Sprintf("%d of %d bytes (%.1f%%) never executed during capture.", js.UnusedBytes, js.TotalBytes, js.UnusedPct),
			Origin:      js.Origin,
			SourceFile:  js.URL,
			ImpactBytes: js.UnusedBytes,
		})
	}

	// 4. Unused CSS bloat findings.
	for _, css := range trace.CSSCoverage {
		if css.UnusedBytes < 20*1024 || css.UnusedPct < 50 {
			continue
		}
		findings = append(findings, types.Finding{
			RuleID:      "UNUSED_CSS_BLOAT",
			Severity:    "medium",
			Title:       fmt.Sprintf("Unused CSS in %s (%.0f%% unused)", css.SourceURL, css.UnusedPct),
			Detail:      fmt.Sprintf("%d of %d bytes (%.1f%%) matched no DOM elements during capture.", css.UnusedBytes, css.TotalBytes, css.UnusedPct),
			Origin:      css.Origin,
			SourceFile:  css.SourceURL,
			ImpactBytes: css.UnusedBytes,
		})
	}

	// 5. Forced synchronous reflow findings.
	if len(trace.ReflowEvents) > 0 {
		var totalReflowMs float64
		for _, rf := range trace.ReflowEvents {
			totalReflowMs += rf.DurationMs
		}
		if len(trace.ReflowEvents) >= 3 || totalReflowMs >= 16 {
			first := trace.ReflowEvents[0]
			src := first.OriginalFile
			if src == "" {
				src = first.ScriptURL
			}
			line := first.OriginalLine
			if line == 0 {
				line = first.LineNumber
			}
			sev := "medium"
			if totalReflowMs >= 50 || len(trace.ReflowEvents) >= 10 {
				sev = "high"
			}
			findings = append(findings, types.Finding{
				RuleID:     "FORCED_REFLOW",
				Severity:   sev,
				Title:      fmt.Sprintf("Forced synchronous reflows detected (%d events, %.1fms)", len(trace.ReflowEvents), totalReflowMs),
				Detail:     fmt.Sprintf("Detected %d forced layout recalculation(s) totaling %.1fms (first at %s).", len(trace.ReflowEvents), totalReflowMs, src),
				Origin:     originFromURL(first.ScriptURL),
				SourceFile: src,
				Line:       line,
				Column:     first.ColumnNumber,
				ImpactMs:   totalReflowMs,
			})
		}
	}

	// 6. Static head audit findings.
	if trace.StaticAudit != nil {
		if len(trace.StaticAudit.BlockingHeadScripts) > 0 {
			findings = append(findings, types.Finding{
				RuleID:     "BLOCKING_HEAD_SCRIPT",
				Severity:   "high",
				Title:      fmt.Sprintf("Render-blocking head scripts (%d)", len(trace.StaticAudit.BlockingHeadScripts)),
				Detail:     fmt.Sprintf("Found %d synchronous <script> tag(s) in <head> without async/defer.", len(trace.StaticAudit.BlockingHeadScripts)),
				SourceFile: trace.StaticAudit.BlockingHeadScripts[0],
			})
		}
		if !trace.StaticAudit.HasViewportMeta {
			findings = append(findings, types.Finding{
				RuleID:   "MISSING_VIEWPORT_META",
				Severity: "medium",
				Title:    "Missing responsive viewport meta tag",
				Detail:   "Document <head> lacks a <meta name=\"viewport\"> tag, harming mobile rendering and INP.",
			})
		}
	}

	severityRank := func(sev string) int {
		switch sev {
		case "critical":
			return 0
		case "high":
			return 1
		case "medium":
			return 2
		default:
			return 3
		}
	}

	sort.Slice(findings, func(i, j int) bool {
		ri, rj := severityRank(findings[i].Severity), severityRank(findings[j].Severity)
		if ri != rj {
			return ri < rj
		}
		if findings[i].ImpactMs != findings[j].ImpactMs {
			return findings[i].ImpactMs > findings[j].ImpactMs
		}
		if findings[i].ImpactBytes != findings[j].ImpactBytes {
			return findings[i].ImpactBytes > findings[j].ImpactBytes
		}
		if findings[i].RuleID != findings[j].RuleID {
			return findings[i].RuleID < findings[j].RuleID
		}
		return findings[i].Title < findings[j].Title
	})

	return findings
}

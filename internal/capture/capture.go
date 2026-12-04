package capture

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/imadeddinedz/loaftap/internal/cdp"
	"github.com/imadeddinedz/loaftap/internal/platform"
	"github.com/imadeddinedz/loaftap/internal/sourcemap"
	"github.com/imadeddinedz/loaftap/internal/static"
	"github.com/imadeddinedz/loaftap/internal/types"
)

type rawObserverData struct {
	TTFBMs     float64 `json:"ttfbMs"`
	FCPMs      float64 `json:"fcpMs"`
	LCPMs      float64 `json:"lcpMs"`
	LCPElement string  `json:"lcpElement"`
	CLS        float64 `json:"cls"`
	INPMs      float64 `json:"inpMs"`
	DOMNodes   int     `json:"domNodes"`
	LoAFs      []struct {
		StartTime             float64 `json:"startTime"`
		Duration              float64 `json:"duration"`
		BlockingDuration      float64 `json:"blockingDuration"`
		RenderStart           float64 `json:"renderStart"`
		StyleAndLayoutStart   float64 `json:"styleAndLayoutStart"`
		FirstUIEventTimestamp float64 `json:"firstUIEventTimestamp"`
		Scripts               []struct {
			Invoker                      string  `json:"invoker"`
			InvokerType                  string  `json:"invokerType"`
			SourceURL                    string  `json:"sourceURL"`
			SourceFunctionName           string  `json:"sourceFunctionName"`
			SourceCharPosition           int     `json:"sourceCharPosition"`
			ExecutionStart               float64 `json:"executionStart"`
			Duration                     float64 `json:"duration"`
			ForcedStyleAndLayoutDuration float64 `json:"forcedStyleAndLayoutDuration"`
			PauseDuration                float64 `json:"pauseDuration"`
		} `json:"scripts"`
	} `json:"loafs"`
}

type layoutBox struct {
	X               float64 `json:"x"`
	Y               float64 `json:"y"`
	W               float64 `json:"w"`
	H               float64 `json:"h"`
	Display         string  `json:"display"`
	Visibility      string  `json:"visibility"`
	FontSize        string  `json:"fontSize"`
	Color           string  `json:"color"`
	BackgroundColor string  `json:"backgroundColor"`
	Position        string  `json:"position"`
}

type parsedScriptMeta struct {
	ScriptID     string
	URL          string
	SourceMapURL string
}

type netTracker struct {
	mu           sync.Mutex
	pageHost     string
	transfers    map[string]*types.ResourceTransfer
	order        []string
	urlToReqID   map[string]string
	scripts      map[string]parsedScriptMeta
	sheets       map[string]string // styleSheetId -> sourceURL
	consoleErrs  int
	harSnapshots map[string]types.HARSnapshot
}

// RunMultiIteration executes Tier-1 static audit and zero or more Tier-2 Chromium CDP iterations.
func RunMultiIteration(ctx context.Context, cfg types.AuditConfig) (*types.AuditTrace, map[string]types.HARSnapshot, error) {
	t0 := time.Now()
	if cfg.TargetURL == "" {
		return nil, nil, errors.New("target URL is required")
	}
	if cfg.Iterations <= 0 {
		cfg.Iterations = 1
	}
	if cfg.Width <= 0 {
		if cfg.Mobile {
			cfg.Width = 390
		} else {
			cfg.Width = 1280
		}
	}
	if cfg.Height <= 0 {
		if cfg.Mobile {
			cfg.Height = 844
		} else {
			cfg.Height = 800
		}
	}
	if cfg.TimeoutMs <= 0 {
		cfg.TimeoutMs = 30000
	}
	if cfg.SettleMs <= 0 {
		cfg.SettleMs = 600
	}

	staticRes, staticFindings, sErr := static.Audit(ctx, cfg.TargetURL, nil)
	staticDur := time.Since(t0).Milliseconds()

	if !cfg.CDP {
		if sErr != nil {
			return nil, nil, sErr
		}
		trace := &types.AuditTrace{
			Version:     "1.0",
			TargetURL:   cfg.TargetURL,
			CapturedAt:  time.Now().UTC(),
			Mode:        "static",
			Viewport:    types.ViewportInfo{Width: cfg.Width, Height: cfg.Height, Mobile: cfg.Mobile},
			Iterations:  1,
			StaticAudit: staticRes,
			Findings:    staticFindings,
			Timing:      types.CaptureTiming{StaticMs: staticDur, TotalMs: staticDur},
		}
		return trace, nil, nil
	}

	// Verify browser binary exists cleanly; honor --best-effort fallback when requested
	if _, bErr := platform.FindBrowser(cfg.BrowserPath); bErr != nil {
		if cfg.BestEffort && sErr == nil {
			trace := &types.AuditTrace{
				Version:     "1.0",
				TargetURL:   cfg.TargetURL,
				CapturedAt:  time.Now().UTC(),
				Mode:        "static",
				Viewport:    types.ViewportInfo{Width: cfg.Width, Height: cfg.Height, Mobile: cfg.Mobile},
				Iterations:  1,
				StaticAudit: staticRes,
				Findings: append(staticFindings, types.Finding{
					RuleID:   "BROWSER_UNAVAILABLE_FALLBACK",
					Severity: "info",
					Title:    "Chromium not found; degraded gracefully to Tier-1 static probe",
					Detail:   bErr.Error(),
				}),
				Timing: types.CaptureTiming{StaticMs: staticDur, TotalMs: staticDur},
			}
			return trace, nil, nil
		}
		return nil, nil, bErr
	}

	capStart := time.Now()
	var master *types.AuditTrace
	var harCache map[string]types.HARSnapshot

	samples := make([]types.IterationMetrics, 0, cfg.Iterations)
	for i := 1; i <= cfg.Iterations; i++ {
		wantHAR := i == 1 && cfg.Quarantine
		tr, capturedHAR, err := runCDPIteration(ctx, cfg, i, false, nil, wantHAR)
		if err != nil {
			return nil, nil, fmt.Errorf("cdp iteration %d: %w", i, err)
		}
		if i == 1 && len(capturedHAR) > 0 {
			harCache = capturedHAR
		}
		samples = append(samples, metricsToSample(i, "default", tr))
		master = tr
	}

	if master == nil {
		return nil, nil, errors.New("no trace captured")
	}
	master.Mode = "cdp"
	if cfg.Quarantine {
		master.Mode = "quarantine"
	}
	master.Iterations = cfg.Iterations
	master.IterationSamples = samples
	if staticRes != nil {
		master.StaticAudit = staticRes
		master.Findings = append(staticFindings, master.Findings...)
	}
	master.Timing.StaticMs = staticDur
	master.Timing.CaptureMs = time.Since(capStart).Milliseconds()
	master.Timing.TotalMs = time.Since(t0).Milliseconds()
	return master, harCache, nil
}

// RunSingleCDP captures one full Chromium CDP telemetry trace (with optional 3P blocking or HAR replay).
func RunSingleCDP(ctx context.Context, cfg types.AuditConfig, block3P bool, harOverrides map[string]types.HARSnapshot) (*types.AuditTrace, map[string]types.HARSnapshot, error) {
	return runCDPIteration(ctx, cfg, 1, block3P, harOverrides, false)
}

func runCDPIteration(
	ctx context.Context,
	cfg types.AuditConfig,
	iterNum int,
	block3P bool,
	harCache map[string]types.HARSnapshot,
	recordHAR bool,
) (*types.AuditTrace, map[string]types.HARSnapshot, error) {
	runCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
	defer cancel()

	bp, err := platform.LaunchBrowser(runCtx, cfg.BrowserPath, cfg.Width, cfg.Height, cfg.Mobile)
	if err != nil {
		return nil, nil, err
	}
	defer bp.Close()

	_, pageWS, err := cdp.DiscoverPageTarget(runCtx, bp.DebugHTTPURL)
	if err != nil {
		return nil, nil, fmt.Errorf("discover page target: %w", err)
	}

	client, err := cdp.Dial(runCtx, pageWS)
	if err != nil {
		return nil, nil, fmt.Errorf("dial page ws: %w", err)
	}
	defer client.Close()

	pageHost := extractHost(cfg.TargetURL)
	tr := &netTracker{
		pageHost:     pageHost,
		transfers:    make(map[string]*types.ResourceTransfer),
		urlToReqID:   make(map[string]string),
		scripts:      make(map[string]parsedScriptMeta),
		sheets:       make(map[string]string),
		harSnapshots: make(map[string]types.HARSnapshot),
	}

	allowMap := buildAllowSet(cfg.Allowed3PHosts)

	// Event subscriptions before enabling domains
	loadDone := make(chan struct{}, 1)
	client.On("Page.loadEventFired", func(_ string, _ json.RawMessage) {
		select {
		case loadDone <- struct{}{}:
		default:
		}
	})

	client.On("Runtime.exceptionThrown", func(_ string, _ json.RawMessage) {
		tr.mu.Lock()
		tr.consoleErrs++
		tr.mu.Unlock()
	})
	client.On("Runtime.consoleAPICalled", func(_ string, raw json.RawMessage) {
		var p struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(raw, &p) == nil && p.Type == "error" {
			tr.mu.Lock()
			tr.consoleErrs++
			tr.mu.Unlock()
		}
	})

	client.On("Debugger.scriptParsed", func(_ string, raw json.RawMessage) {
		var p struct {
			ScriptID     string `json:"scriptId"`
			URL          string `json:"url"`
			SourceMapURL string `json:"sourceMapURL"`
		}
		if json.Unmarshal(raw, &p) == nil && p.URL != "" {
			tr.mu.Lock()
			tr.scripts[p.ScriptID] = parsedScriptMeta{
				ScriptID:     p.ScriptID,
				URL:          p.URL,
				SourceMapURL: p.SourceMapURL,
			}
			tr.mu.Unlock()
		}
	})

	client.On("CSS.styleSheetAdded", func(_ string, raw json.RawMessage) {
		var p struct {
			Header struct {
				StyleSheetID string `json:"styleSheetId"`
				SourceURL    string `json:"sourceURL"`
			} `json:"header"`
		}
		if json.Unmarshal(raw, &p) == nil && p.Header.StyleSheetID != "" {
			tr.mu.Lock()
			tr.sheets[p.Header.StyleSheetID] = p.Header.SourceURL
			tr.mu.Unlock()
		}
	})

	client.On("Network.requestWillBeSent", func(_ string, raw json.RawMessage) {
		var p struct {
			RequestID string `json:"requestId"`
			Type      string `json:"type"`
			Request   struct {
				URL string `json:"url"`
			} `json:"request"`
			Initiator struct {
				Type  string `json:"type"`
				URL   string `json:"url"`
				Stack *struct {
					CallFrames []struct {
						URL string `json:"url"`
					} `json:"callFrames"`
				} `json:"stack"`
			} `json:"initiator"`
		}
		if json.Unmarshal(raw, &p) != nil || p.Request.URL == "" {
			return
		}
		host := extractHost(p.Request.URL)
		origin := extractOrigin(p.Request.URL)
		cat := "1p"
		if host != "" && !sameSiteOrLoopbackHost(pageHost, host) {
			cat = "3p"
		}
		initURL := p.Initiator.URL
		var chain []string
		if p.Initiator.Stack != nil {
			seen := make(map[string]bool)
			for _, cf := range p.Initiator.Stack.CallFrames {
				if cf.URL != "" && !seen[cf.URL] {
					seen[cf.URL] = true
					chain = append(chain, cf.URL)
				}
			}
			if initURL == "" && len(chain) > 0 {
				initURL = chain[0]
			}
		}
		rt := &types.ResourceTransfer{
			RequestID:      p.RequestID,
			URL:            p.Request.URL,
			Origin:         origin,
			Host:           host,
			Category:       cat,
			ResourceType:   p.Type,
			InitiatorType:  p.Initiator.Type,
			InitiatorURL:   initURL,
			InitiatorHost:  extractHost(initURL),
			InitiatorChain: chain,
		}
		tr.mu.Lock()
		tr.transfers[p.RequestID] = rt
		tr.urlToReqID[p.Request.URL] = p.RequestID
		tr.order = append(tr.order, p.RequestID)
		tr.mu.Unlock()
	})

	client.On("Network.responseReceived", func(_ string, raw json.RawMessage) {
		var p struct {
			RequestID string `json:"requestId"`
			Response  struct {
				Status            int    `json:"status"`
				MimeType          string `json:"mimeType"`
				EncodedDataLength int64  `json:"encodedDataLength"`
			} `json:"response"`
		}
		if json.Unmarshal(raw, &p) != nil {
			return
		}
		tr.mu.Lock()
		if item, ok := tr.transfers[p.RequestID]; ok {
			item.StatusCode = p.Response.Status
			item.MimeType = p.Response.MimeType
			if p.Response.EncodedDataLength > 0 {
				item.EncodedBytes = p.Response.EncodedDataLength
			}
		}
		tr.mu.Unlock()
	})

	client.On("Network.loadingFinished", func(_ string, raw json.RawMessage) {
		var p struct {
			RequestID         string `json:"requestId"`
			EncodedDataLength int64  `json:"encodedDataLength"`
		}
		if json.Unmarshal(raw, &p) != nil {
			return
		}
		tr.mu.Lock()
		if item, ok := tr.transfers[p.RequestID]; ok && p.EncodedDataLength > 0 {
			item.EncodedBytes = p.EncodedDataLength
		}
		tr.mu.Unlock()
	})

	useFetch := block3P || len(harCache) > 0
	if useFetch {
		client.On("Fetch.requestPaused", func(_ string, raw json.RawMessage) {
			var p struct {
				RequestID string `json:"requestId"`
				Request   struct {
					URL    string `json:"url"`
					Method string `json:"method"`
				} `json:"request"`
			}
			if json.Unmarshal(raw, &p) != nil {
				return
			}
			reqHost := extractHost(p.Request.URL)
			is3P := reqHost != "" && !sameSiteOrLoopbackHost(pageHost, reqHost)
			if block3P && is3P && !hostAllowed(reqHost, allowMap) {
				tr.mu.Lock()
				if reqID, ok := tr.urlToReqID[p.Request.URL]; ok {
					if item, ok2 := tr.transfers[reqID]; ok2 {
						item.BlockedByGate = true
					}
				}
				tr.mu.Unlock()
				_ = client.Call(runCtx, "", "Fetch.failRequest", map[string]any{
					"requestId":   p.RequestID,
					"errorReason": "BlockedByClient",
				}, nil)
				return
			}
			if snap, ok := harCache[p.Request.URL]; ok && snap.StatusCode >= 200 && snap.StatusCode < 400 && len(snap.Body) > 0 {
				hdrs := []map[string]string{
					{"name": "Content-Type", "value": snap.MimeType},
					{"name": "Cache-Control", "value": "no-store"},
				}
				if err := client.Call(runCtx, "", "Fetch.fulfillRequest", map[string]any{
					"requestId":       p.RequestID,
					"responseCode":    snap.StatusCode,
					"responseHeaders": hdrs,
					"body":            base64.StdEncoding.EncodeToString(snap.Body),
				}, nil); err == nil {
					return
				}
			}
			_ = client.Call(runCtx, "", "Fetch.continueRequest", map[string]any{
				"requestId": p.RequestID,
			}, nil)
		})
	}

	// Enable domains deterministically
	for _, m := range []string{"Page.enable", "Runtime.enable", "Network.enable", "DOM.enable", "CSS.enable", "Debugger.enable", "Profiler.enable", "Performance.enable"} {
		if err := client.Call(runCtx, "", m, nil, nil); err != nil {
			return nil, nil, fmt.Errorf("enable %s: %w", m, err)
		}
	}
	dsf := cfg.DeviceScaleFactor
	if dsf <= 0 {
		dsf = 1
	}
	_ = client.Call(runCtx, "", "Emulation.setDeviceMetricsOverride", map[string]any{
		"width":             cfg.Width,
		"height":            cfg.Height,
		"deviceScaleFactor": dsf,
		"mobile":            cfg.Mobile,
	}, nil)

	if useFetch {
		if err := client.Call(runCtx, "", "Fetch.enable", map[string]any{
			"patterns": []map[string]any{{"urlPattern": "*"}},
		}, nil); err != nil {
			return nil, nil, fmt.Errorf("Fetch.enable: %w", err)
		}
	}

	if err := client.Call(runCtx, "", "Page.addScriptToEvaluateOnNewDocument", map[string]any{
		"source": observerScript,
	}, nil); err != nil {
		return nil, nil, fmt.Errorf("inject observer: %w", err)
	}

	if err := client.Call(runCtx, "", "Profiler.startPreciseCoverage", map[string]any{
		"callCount": false,
		"detailed":  true,
	}, nil); err != nil {
		return nil, nil, fmt.Errorf("start V8 coverage: %w", err)
	}

	if err := client.Call(runCtx, "", "CSS.startRuleUsageTracking", nil, nil); err != nil {
		return nil, nil, fmt.Errorf("start CSS rule tracking: %w", err)
	}

	// Navigate
	if err := client.Call(runCtx, "", "Page.navigate", map[string]any{"url": cfg.TargetURL}, nil); err != nil {
		return nil, nil, fmt.Errorf("navigate: %w", err)
	}

	select {
	case <-loadDone:
	case <-time.After(15 * time.Second):
	case <-runCtx.Done():
		return nil, nil, runCtx.Err()
	}
	time.Sleep(time.Duration(cfg.SettleMs) * time.Millisecond)

	// Execute deterministic user journey interactions
	if err := runJourneySteps(runCtx, client, cfg.Journey); err != nil {
		return nil, nil, fmt.Errorf("journey steps: %w", err)
	}
	time.Sleep(350 * time.Millisecond)

	// Collect JS/observer metrics
	obsData, err := collectObserverData(runCtx, client)
	if err != nil {
		return nil, nil, err
	}

	// Collect Performance.getMetrics (JSHeapUsedSize)
	var perfRes struct {
		Metrics []struct {
			Name  string  `json:"name"`
			Value float64 `json:"value"`
		} `json:"metrics"`
	}
	var jsHeap int64
	if client.Call(runCtx, "", "Performance.getMetrics", nil, &perfRes) == nil {
		for _, m := range perfRes.Metrics {
			if m.Name == "JSHeapUsedSize" {
				jsHeap = int64(m.Value)
			}
		}
	}

	// Stop V8 JS coverage
	var jsCovRes struct {
		Result []struct {
			ScriptID  string `json:"scriptId"`
			URL       string `json:"url"`
			Functions []struct {
				Ranges []struct {
					StartOffset int `json:"startOffset"`
					EndOffset   int `json:"endOffset"`
					Count       int `json:"count"`
				} `json:"ranges"`
			} `json:"functions"`
		} `json:"result"`
	}
	_ = client.Call(runCtx, "", "Profiler.takePreciseCoverage", nil, &jsCovRes)
	_ = client.Call(runCtx, "", "Profiler.stopPreciseCoverage", nil, nil)

	// Stop CSS rule usage tracking
	var cssCovRes struct {
		RuleUsage []struct {
			StyleSheetID string `json:"styleSheetId"`
			StartOffset  int    `json:"startOffset"`
			EndOffset    int    `json:"endOffset"`
			Used         bool   `json:"used"`
		} `json:"ruleUsage"`
	}
	_ = client.Call(runCtx, "", "CSS.stopRuleUsageTracking", nil, &cssCovRes)

	// Snapshot sources & maps for detail passes
	smResolver := sourcemap.NewResolver(platform.HTTPClient(), cfg.MaxSourceMapBytes)
	tr.mu.Lock()
	scriptList := make([]parsedScriptMeta, 0, len(tr.scripts))
	for _, s := range tr.scripts {
		scriptList = append(scriptList, s)
	}
	sheetCopy := make(map[string]string, len(tr.sheets))
	for k, v := range tr.sheets {
		sheetCopy[k] = v
	}
	tr.mu.Unlock()

	scriptLengths := make(map[string]int64)
	scriptHasMap := make(map[string]bool)
	scriptSourcesMap := make(map[string][]string)

	if cfg.ResolveSourceMaps || iterNum == 1 {
		for _, sc := range scriptList {
			if strings.HasPrefix(sc.URL, "chrome") || sc.URL == "" {
				continue
			}
			var srcOut struct {
				ScriptSource string `json:"scriptSource"`
			}
			if client.Call(runCtx, "", "Debugger.getScriptSource", map[string]any{"scriptId": sc.ScriptID}, &srcOut) == nil && srcOut.ScriptSource != "" {
				scriptLengths[sc.ScriptID] = int64(len(srcOut.ScriptSource))
				if cfg.ResolveSourceMaps {
					smResolver.FetchAndLoad(runCtx, sc.URL, sc.SourceMapURL, srcOut.ScriptSource)
				} else {
					smResolver.AddScriptSource(sc.URL, srcOut.ScriptSource)
				}
				if sc.SourceMapURL != "" || sourcemap.ExtractSourceMappingURL(srcOut.ScriptSource) != "" {
					scriptHasMap[sc.URL] = true
				}
			}
		}
	}

	// Build CSS coverage per stylesheet
	sheetRules := make(map[string][]types.CSSRuleSpan)
	for _, ru := range cssCovRes.RuleUsage {
		sheetRules[ru.StyleSheetID] = append(sheetRules[ru.StyleSheetID], types.CSSRuleSpan{
			StartOffset: ru.StartOffset,
			EndOffset:   ru.EndOffset,
			Used:        ru.Used,
		})
	}
	var cssCov []types.StylesheetCoverage
	var totalCSSBytes, unusedCSSBytes int64
	for sid, srcURL := range sheetCopy {
		if strings.HasPrefix(srcURL, "chrome") {
			continue
		}
		var textOut struct {
			Text string `json:"text"`
		}
		if client.Call(runCtx, "", "CSS.getStyleSheetText", map[string]any{"styleSheetId": sid}, &textOut) != nil {
			continue
		}
		tot := int64(len(textOut.Text))
		if tot == 0 {
			continue
		}
		rules := extractCSSRuleSpans(textOut.Text, sheetRules[sid])
		var usedBytes, unBytes int64
		for i := range rules {
			spanLen := int64(rules[i].EndOffset - rules[i].StartOffset)
			if spanLen < 0 {
				spanLen = 0
			}
			if rules[i].StartOffset >= 0 && rules[i].EndOffset <= len(textOut.Text) {
				rawRule := textOut.Text[rules[i].StartOffset:rules[i].EndOffset]
				if brace := strings.IndexByte(rawRule, '{'); brace > 0 {
					rules[i].Selector = strings.TrimSpace(rawRule[:brace])
				}
			}
			if rules[i].Used {
				usedBytes += spanLen
			} else {
				unBytes += spanLen
			}
		}
		if unBytes > tot {
			unBytes = tot
		}
		totalCSSBytes += tot
		unusedCSSBytes += unBytes
		pct := 0.0
		if tot > 0 {
			pct = float64(unBytes) * 100.0 / float64(tot)
		}
		h := extractHost(srcURL)
		cat := "1p"
		if h != "" && !sameSiteOrLoopbackHost(pageHost, h) {
			cat = "3p"
		}
		cssCov = append(cssCov, types.StylesheetCoverage{
			StyleSheetID: sid,
			SourceURL:    srcURL,
			Origin:       extractOrigin(srcURL),
			Category:     cat,
			SourceText:   textOut.Text,
			TotalBytes:   tot,
			UsedBytes:    usedBytes,
			UnusedBytes:  unBytes,
			UnusedPct:    pct,
			Rules:        rules,
		})
	}

	// Build JS coverage summary
	var jsCov []types.ScriptCoverage
	var totalJSBytes, unusedJSBytes int64
	for _, sc := range jsCovRes.Result {
		if sc.URL == "" || strings.HasPrefix(sc.URL, "chrome") || strings.HasPrefix(sc.URL, "extensions::") {
			continue
		}
		tot := scriptLengths[sc.ScriptID]
		var used int64
		// Approximate top-level used bytes accurately via merged covered intervals
		var covered []types.ByteSpan
		var maxEnd int
		for _, fn := range sc.Functions {
			for _, rg := range fn.Ranges {
				if rg.EndOffset > maxEnd {
					maxEnd = rg.EndOffset
				}
				if rg.Count > 0 && rg.EndOffset > rg.StartOffset {
					covered = append(covered, types.ByteSpan{StartOffset: rg.StartOffset, EndOffset: rg.EndOffset})
				}
			}
		}
		if tot == 0 && maxEnd > 0 {
			tot = int64(maxEnd)
		}
		mergedCov := mergeSpans(covered)
		for _, sp := range mergedCov {
			used += int64(sp.EndOffset - sp.StartOffset)
		}
		if used > tot && tot > 0 {
			used = tot
		}
		unused := tot - used
		if unused < 0 {
			unused = 0
		}
		totalJSBytes += tot
		unusedJSBytes += unused
		pct := 0.0
		if tot > 0 {
			pct = float64(unused) * 100.0 / float64(tot)
		}
		h := extractHost(sc.URL)
		cat := "1p"
		if h != "" && !sameSiteOrLoopbackHost(pageHost, h) {
			cat = "3p"
		}
		jsCov = append(jsCov, types.ScriptCoverage{
			ScriptID:     sc.ScriptID,
			URL:          sc.URL,
			Origin:       extractOrigin(sc.URL),
			Category:     cat,
			TotalBytes:   tot,
			UsedBytes:    used,
			UnusedBytes:  unused,
			UnusedPct:    pct,
			HasSourceMap: scriptHasMap[sc.URL],
			SourceFiles:  scriptSourcesMap[sc.URL],
		})
	}

	// Capture HAR bodies when recording baseline for deterministic quarantine/shadow runs
	if recordHAR {
		tr.mu.Lock()
		orderedIDs := append([]string(nil), tr.order...)
		tr.mu.Unlock()
		for _, rid := range orderedIDs {
			tr.mu.Lock()
			item := tr.transfers[rid]
			tr.mu.Unlock()
			if item == nil || item.StatusCode < 200 || item.StatusCode >= 400 {
				continue
			}
			var bodyOut struct {
				Body          string `json:"body"`
				Base64Encoded bool   `json:"base64Encoded"`
			}
			if client.Call(runCtx, "", "Network.getResponseBody", map[string]any{"requestId": rid}, &bodyOut) == nil {
				var raw []byte
				if bodyOut.Base64Encoded {
					raw, _ = base64.StdEncoding.DecodeString(bodyOut.Body)
				} else {
					raw = []byte(bodyOut.Body)
				}
				if len(raw) > 0 && len(raw) <= 4*1024*1024 {
					tr.harSnapshots[item.URL] = types.HARSnapshot{
						URL:        item.URL,
						Method:     "GET",
						StatusCode: item.StatusCode,
						Body:       raw,
						MimeType:   item.MimeType,
						Is3P:       item.Category == "3p",
					}
				}
			}
		}
	}

	// Build LoAF & Forced Reflow structures
	loafEntries := make([]types.LoAFEntry, 0, len(obsData.LoAFs))
	var reflows []types.ReflowEvent
	var totalLoAFDur, totalBlocking float64

	for idx, rawLoaf := range obsData.LoAFs {
		entry := types.LoAFEntry{
			ID:                 fmt.Sprintf("loaf-%d-%d", iterNum, idx+1),
			StartTimeMs:        rawLoaf.StartTime,
			DurationMs:         rawLoaf.Duration,
			BlockingDurationMs: rawLoaf.BlockingDuration,
			RenderStartMs:      rawLoaf.RenderStart,
			StyleAndLayoutMs:   rawLoaf.StyleAndLayoutStart,
			FirstUIEventMs:     rawLoaf.FirstUIEventTimestamp,
		}
		totalLoAFDur += rawLoaf.Duration
		totalBlocking += rawLoaf.BlockingDuration

		for _, sc := range rawLoaf.Scripts {
			h := extractHost(sc.SourceURL)
			cat := "1p"
			if h != "" && !sameSiteOrLoopbackHost(pageHost, h) {
				cat = "3p"
			}
			ls := types.LoAFScript{
				Invoker:                sc.Invoker,
				InvokerType:            sc.InvokerType,
				SourceURL:              sc.SourceURL,
				SourceFunctionName:     sc.SourceFunctionName,
				SourceCharPosition:     sc.SourceCharPosition,
				ExecutionStartMs:       sc.ExecutionStart,
				DurationMs:             sc.Duration,
				ForcedStyleAndLayoutMs: sc.ForcedStyleAndLayoutDuration,
				PauseDurationMs:        sc.PauseDuration,
				Origin:                 extractOrigin(sc.SourceURL),
				Category:               cat,
			}
			if f, oLine, oCol, sym, snip, ok := smResolver.LookupCharPos(sc.SourceURL, sc.SourceCharPosition); ok {
				ls.OriginalFile = f
				ls.OriginalLine = oLine
				ls.OriginalCol = oCol
				ls.OriginalSymbol = sym
				ls.SourceSnippet = snip
			}
			entry.Scripts = append(entry.Scripts, ls)

			if sc.ForcedStyleAndLayoutDuration > 0 {
				reflows = append(reflows, types.ReflowEvent{
					TimestampMs:  sc.ExecutionStart,
					DurationMs:   sc.ForcedStyleAndLayoutDuration,
					ScriptURL:    sc.SourceURL,
					FunctionName: sc.SourceFunctionName,
					OriginalFile: ls.OriginalFile,
					OriginalLine: ls.OriginalLine,
				})
			}
		}
		loafEntries = append(loafEntries, entry)
	}

	// Collect transfers ordered cleanly
	tr.mu.Lock()
	var transfers []types.ResourceTransfer
	var transferBytes int64
	for _, rid := range tr.order {
		if t := tr.transfers[rid]; t != nil {
			transfers = append(transfers, *t)
			transferBytes += t.EncodedBytes
		}
	}
	errCnt := tr.consoleErrs
	harOut := tr.harSnapshots
	tr.mu.Unlock()

	trace := &types.AuditTrace{
		Version:         "1.0",
		TargetURL:       cfg.TargetURL,
		CapturedAt:      time.Now().UTC(),
		Mode:            "cdp",
		Viewport:        types.ViewportInfo{Width: cfg.Width, Height: cfg.Height, Mobile: cfg.Mobile},
		Iterations:      1,
		ChromiumVersion: bp.Version,
		Metrics: types.SummaryMetrics{
			TTFBMs:              obsData.TTFBMs,
			FCPMs:               obsData.FCPMs,
			LCPMs:               obsData.LCPMs,
			LCPElement:          obsData.LCPElement,
			CLS:                 obsData.CLS,
			INPMs:               obsData.INPMs,
			LoAFCount:           len(loafEntries),
			TotalLoAFDurationMs: totalLoAFDur,
			TotalBlockingMs:     totalBlocking,
			ForcedReflowCount:   len(reflows),
			DOMNodes:            obsData.DOMNodes,
			JSHeapUsedBytes:     jsHeap,
			TransferBytes:       transferBytes,
			TotalJSBytes:        totalJSBytes,
			UnusedJSBytes:       unusedJSBytes,
			TotalCSSBytes:       totalCSSBytes,
			UnusedCSSBytes:      unusedCSSBytes,
			ConsoleErrors:       errCnt,
		},
		LoAFEntries:  loafEntries,
		ReflowEvents: reflows,
		Transfers:    transfers,
		JSCoverage:   jsCov,
		CSSCoverage:  cssCov,
	}

	return trace, harOut, nil
}

// RunShadowVerify compares baseline DOM landmark geometry & computed styles against a shadow pass
// where pruned stylesheets in overrides (`url -> prunedCSS`) are fulfilled via CDP Fetch.
func RunShadowVerify(
	ctx context.Context,
	targetURL string,
	overrides map[string]string,
	baselineTransfers map[string]types.HARSnapshot,
	steps []types.JourneyStep,
) (types.LayoutInvariantReport, error) {
	if len(overrides) == 0 {
		return types.LayoutInvariantReport{Verified: true, ViewportsChecked: []string{"1280x800"}}, nil
	}
	viewports := [][2]int{{1280, 800}, {390, 844}}
	report := types.LayoutInvariantReport{
		Verified: true,
	}

	for _, vp := range viewports {
		baseBoxes, baseErrs, err := captureLayoutAtViewport(ctx, targetURL, vp[0], vp[1], vp[0] < 500, nil, baselineTransfers, steps)
		if err != nil {
			return report, fmt.Errorf("shadow baseline %dx%d: %w", vp[0], vp[1], err)
		}
		shadowBoxes, shadowErrs, err := captureLayoutAtViewport(ctx, targetURL, vp[0], vp[1], vp[0] < 500, overrides, baselineTransfers, steps)
		if err != nil {
			return report, fmt.Errorf("shadow pruned %dx%d: %w", vp[0], vp[1], err)
		}
		report.ViewportsChecked = append(report.ViewportsChecked, fmt.Sprintf("%dx%d", vp[0], vp[1]))
		if shadowErrs > baseErrs {
			report.NewConsoleErrors += shadowErrs - baseErrs
		}

		for k, b := range baseBoxes {
			report.ElementsChecked++
			s, ok := shadowBoxes[k]
			if !ok {
				report.StyleMismatches++
				report.Failures = append(report.Failures, fmt.Sprintf("[%dx%d] missing element %s after pruning", vp[0], vp[1], k))
				continue
			}
			for _, d := range []float64{
				math.Abs(b.X - s.X),
				math.Abs(b.Y - s.Y),
				math.Abs(b.W - s.W),
				math.Abs(b.H - s.H),
			} {
				if d > report.MaxBoxDeltaPx {
					report.MaxBoxDeltaPx = d
				}
			}
			if b.Display != s.Display || b.Visibility != s.Visibility || b.FontSize != s.FontSize || b.Position != s.Position {
				report.StyleMismatches++
				report.Failures = append(report.Failures, fmt.Sprintf("[%dx%d] style drift on %s", vp[0], vp[1], k))
			}
		}
	}

	if report.MaxBoxDeltaPx > 2.0 || report.StyleMismatches > 0 || report.NewConsoleErrors > 0 {
		report.Verified = false
	}
	return report, nil
}

func captureLayoutAtViewport(
	ctx context.Context,
	targetURL string,
	width, height int,
	mobile bool,
	cssOverrides map[string]string,
	har map[string]types.HARSnapshot,
	steps []types.JourneyStep,
) (map[string]layoutBox, int, error) {
	runCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	bp, err := platform.LaunchBrowser(runCtx, "", width, height, mobile)
	if err != nil {
		return nil, 0, err
	}
	defer bp.Close()

	_, pageWS, err := cdp.DiscoverPageTarget(runCtx, bp.DebugHTTPURL)
	if err != nil {
		return nil, 0, err
	}
	client, err := cdp.Dial(runCtx, pageWS)
	if err != nil {
		return nil, 0, err
	}
	defer client.Close()

	var errCnt int
	var mu sync.Mutex
	loadDone := make(chan struct{}, 1)
	client.On("Page.loadEventFired", func(_ string, _ json.RawMessage) {
		select {
		case loadDone <- struct{}{}:
		default:
		}
	})
	client.On("Runtime.exceptionThrown", func(_ string, _ json.RawMessage) {
		mu.Lock()
		errCnt++
		mu.Unlock()
	})
	if len(cssOverrides) > 0 || len(har) > 0 {
		client.On("Fetch.requestPaused", func(_ string, raw json.RawMessage) {
			var p struct {
				RequestID string `json:"requestId"`
				Request   struct {
					URL string `json:"url"`
				} `json:"request"`
			}
			if json.Unmarshal(raw, &p) != nil {
				return
			}
			if body, ok := cssOverrides[p.Request.URL]; ok {
				_ = client.Call(runCtx, "", "Fetch.fulfillRequest", map[string]any{
					"requestId":    p.RequestID,
					"responseCode": 200,
					"responseHeaders": []map[string]string{
						{"name": "Content-Type", "value": "text/css; charset=utf-8"},
					},
					"body": base64.StdEncoding.EncodeToString([]byte(body)),
				}, nil)
				return
			}
			if snap, ok := har[p.Request.URL]; ok && len(snap.Body) > 0 {
				_ = client.Call(runCtx, "", "Fetch.fulfillRequest", map[string]any{
					"requestId":    p.RequestID,
					"responseCode": snap.StatusCode,
					"responseHeaders": []map[string]string{
						{"name": "Content-Type", "value": snap.MimeType},
					},
					"body": base64.StdEncoding.EncodeToString(snap.Body),
				}, nil)
				return
			}
			_ = client.Call(runCtx, "", "Fetch.continueRequest", map[string]any{"requestId": p.RequestID}, nil)
		})
	}

	for _, m := range []string{"Page.enable", "Runtime.enable", "DOM.enable"} {
		_ = client.Call(runCtx, "", m, nil, nil)
	}
	_ = client.Call(runCtx, "", "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": width, "height": height, "deviceScaleFactor": 1, "mobile": mobile,
	}, nil)
	if len(cssOverrides) > 0 || len(har) > 0 {
		_ = client.Call(runCtx, "", "Fetch.enable", map[string]any{
			"patterns": []map[string]any{{"urlPattern": "*"}},
		}, nil)
	}
	_ = client.Call(runCtx, "", "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": observerScript}, nil)
	_ = client.Call(runCtx, "", "Page.navigate", map[string]any{"url": targetURL}, nil)

	select {
	case <-loadDone:
	case <-time.After(12 * time.Second):
	}
	time.Sleep(450 * time.Millisecond)
	_ = runJourneySteps(runCtx, client, steps)
	time.Sleep(250 * time.Millisecond)

	var evalRes struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := client.Call(runCtx, "", "Runtime.evaluate", map[string]any{
		"expression":    "window.__loaftapLayoutSnapshot ? window.__loaftapLayoutSnapshot() : {}",
		"returnByValue": true,
	}, &evalRes); err != nil {
		return nil, errCnt, err
	}
	var boxes map[string]layoutBox
	if err := json.Unmarshal(evalRes.Result.Value, &boxes); err != nil {
		return nil, errCnt, err
	}
	mu.Lock()
	defer mu.Unlock()
	return boxes, errCnt, nil
}

func runJourneySteps(ctx context.Context, client *cdp.Client, steps []types.JourneyStep) error {
	for _, st := range steps {
		switch strings.ToLower(st.Action) {
		case "wait":
			d := time.Duration(st.WaitMs) * time.Millisecond
			if d <= 0 {
				d = 250 * time.Millisecond
			}
			time.Sleep(d)
		case "scroll":
			y := st.ScrollY
			if y == 0 {
				y = 600
			}
			_, err := evalValue(ctx, client, fmt.Sprintf("window.scrollTo({top:%d, behavior:'instant'})", y))
			if err != nil {
				return err
			}
			time.Sleep(150 * time.Millisecond)
		case "viewport":
			if st.Width > 0 && st.Height > 0 {
				_ = client.Call(ctx, "", "Emulation.setDeviceMetricsOverride", map[string]any{
					"width": st.Width, "height": st.Height, "deviceScaleFactor": 1, "mobile": st.Width < 500,
				}, nil)
			}
		case "click", "hover":
			if st.Selector == "" {
				continue
			}
			expr := fmt.Sprintf(`(() => {
				const el = document.querySelector(%q);
				if (!el) return null;
				el.scrollIntoView({block:'center'});
				const r = el.getBoundingClientRect();
				return {x: r.left + r.width/2, y: r.top + r.height/2};
			})()`, st.Selector)
			raw, err := evalValue(ctx, client, expr)
			if err != nil {
				return err
			}
			var pt struct {
				X float64 `json:"x"`
				Y float64 `json:"y"`
			}
			if json.Unmarshal(raw, &pt) == nil && (pt.X > 0 || pt.Y > 0) {
				_ = client.Call(ctx, "", "Input.dispatchMouseEvent", map[string]any{
					"type": "mouseMoved", "x": pt.X, "y": pt.Y,
				}, nil)
				if strings.EqualFold(st.Action, "click") {
					_ = client.Call(ctx, "", "Input.dispatchMouseEvent", map[string]any{
						"type": "mousePressed", "x": pt.X, "y": pt.Y, "button": "left", "clickCount": 1,
					}, nil)
					_ = client.Call(ctx, "", "Input.dispatchMouseEvent", map[string]any{
						"type": "mouseReleased", "x": pt.X, "y": pt.Y, "button": "left", "clickCount": 1,
					}, nil)
				}
			}
			time.Sleep(250 * time.Millisecond)
		case "type":
			if st.Selector != "" {
				_, _ = evalValue(ctx, client, fmt.Sprintf(`(() => { const el=document.querySelector(%q); if(el){ el.focus(); el.value=%q; el.dispatchEvent(new Event('input',{bubbles:true})); }})()`, st.Selector, st.Value))
			}
		}
	}
	return nil
}

func evalValue(ctx context.Context, client *cdp.Client, expr string) (json.RawMessage, error) {
	var out struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails any `json:"exceptionDetails"`
	}
	if err := client.Call(ctx, "", "Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
	}, &out); err != nil {
		return nil, err
	}
	return out.Result.Value, nil
}

func collectObserverData(ctx context.Context, client *cdp.Client) (*rawObserverData, error) {
	raw, err := evalValue(ctx, client, "window.__loaftapCollect ? window.__loaftapCollect() : {}")
	if err != nil {
		return nil, err
	}
	var out rawObserverData
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	return &out, nil
}

func metricsToSample(iter int, mode string, tr *types.AuditTrace) types.IterationMetrics {
	return types.IterationMetrics{
		Iteration:           iter,
		Mode:                mode,
		TTFBMs:              tr.Metrics.TTFBMs,
		FCPMs:               tr.Metrics.FCPMs,
		LCPMs:               tr.Metrics.LCPMs,
		CLS:                 tr.Metrics.CLS,
		INPMs:               tr.Metrics.INPMs,
		LoAFCount:           tr.Metrics.LoAFCount,
		TotalLoAFDurationMs: tr.Metrics.TotalLoAFDurationMs,
		TotalBlockingMs:     tr.Metrics.TotalBlockingMs,
		TransferBytes:       tr.Metrics.TransferBytes,
		UnusedJSBytes:       tr.Metrics.UnusedJSBytes,
		UnusedCSSBytes:      tr.Metrics.UnusedCSSBytes,
	}
}

func mergeSpans(spans []types.ByteSpan) []types.ByteSpan {
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].StartOffset < spans[j].StartOffset })
	merged := []types.ByteSpan{spans[0]}
	for _, s := range spans[1:] {
		last := &merged[len(merged)-1]
		if s.StartOffset <= last.EndOffset {
			if s.EndOffset > last.EndOffset {
				last.EndOffset = s.EndOffset
			}
		} else {
			merged = append(merged, s)
		}
	}
	return merged
}

func extractOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func extractHost(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Host)
}

func hostOnly(hostPort string) string {
	if h, _, ok := strings.Cut(strings.ToLower(hostPort), ":"); ok {
		return h
	}
	return strings.ToLower(hostPort)
}

func sameSiteOrLoopbackHost(pageHost, candHost string) bool {
	if strings.EqualFold(pageHost, candHost) {
		return true
	}
	// On loopback ports (e.g. 127.0.0.1:41001 vs 127.0.0.1:41002), treat distinct ports as distinct origins!
	pName, pPort, pHas := strings.Cut(strings.ToLower(pageHost), ":")
	cName, cPort, cHas := strings.Cut(strings.ToLower(candHost), ":")
	if pName == "127.0.0.1" || pName == "localhost" {
		return pName == cName && (!pHas || !cHas || pPort == cPort)
	}
	// Subdomain match on public domains
	_ = strconv.Itoa(0)
	return strings.HasSuffix(cName, "."+pName) || strings.HasSuffix(pName, "."+cName)
}

func buildAllowSet(hosts []string) map[string]bool {
	out := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		h = strings.TrimSpace(strings.ToLower(h))
		if h != "" {
			out[h] = true
		}
	}
	return out
}

func hostAllowed(host string, allow map[string]bool) bool {
	if len(allow) == 0 {
		return false
	}
	h := strings.ToLower(host)
	if allow[h] || allow[hostOnly(h)] {
		return true
	}
	name := hostOnly(h)
	for pat := range allow {
		if strings.HasPrefix(pat, "*.") {
			suffix := pat[1:]
			if strings.HasSuffix(name, suffix) || name == pat[2:] {
				return true
			}
		}
	}
	return false
}

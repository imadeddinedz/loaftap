// Package mcp implements a Model Context Protocol (MCP) JSON-RPC 2.0 server over stdio
// exposing loaftap audit, diff, stats, and origin-explanation tools to AI coding agents.
package mcp

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/imadeddinedz/loaftap/internal/report"
	"github.com/imadeddinedz/loaftap/internal/types"
)

const protocolVersion = "2024-11-05"

// Service wires domain runners into the MCP stdio server.
type Service struct {
	Audit     types.AuditRunner
	Diff      types.DiffRunner
	LoadStats func() ([]types.StatsEntry, error)
}

// Server processes MCP JSON-RPC 2.0 messages from an io.Reader and writes responses to an io.Writer.
type Server struct {
	in  *bufio.Reader
	out io.Writer
	svc Service
	mu  sync.Mutex
}

// NewServer constructs an MCP stdio server backed by the provided Service callbacks.
func NewServer(in io.Reader, out io.Writer, svc Service) *Server {
	return &Server{
		in:  bufio.NewReader(in),
		out: out,
		svc: svc,
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolDefinition struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type callToolParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callToolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

// Serve reads and dispatches JSON-RPC 2.0 requests until EOF or context cancellation.
func (s *Server) Serve(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		payload, framed, err := s.readMessage()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			// Syntax/framing error on stream
			_ = s.writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: fmt.Sprintf("parse error: %v", err)},
			}, framed)
			return err
		}
		if len(bytes.TrimSpace(payload)) == 0 {
			continue
		}

		var req rpcRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			if werr := s.writeResponse(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: fmt.Sprintf("invalid JSON: %v", err)},
			}, framed); werr != nil {
				return werr
			}
			continue
		}

		isNotification := len(bytes.TrimSpace(req.ID)) == 0
		resp := s.handleRequest(ctx, req)
		if isNotification || resp == nil {
			continue
		}
		if err := s.writeResponse(*resp, framed); err != nil {
			return err
		}
	}
}

func (s *Server) readMessage() (payload []byte, contentLengthFramed bool, err error) {
	for {
		line, rerr := s.in.ReadString('\n')
		if rerr != nil && len(line) == 0 {
			return nil, false, rerr
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if rerr != nil {
				return nil, false, rerr
			}
			continue
		}

		if strings.HasPrefix(strings.ToLower(trimmed), "content-length:") {
			lengthStr := strings.TrimSpace(trimmed[len("content-length:"):])
			n, convErr := strconv.Atoi(lengthStr)
			if convErr != nil || n < 0 {
				return nil, true, fmt.Errorf("invalid Content-Length %q", lengthStr)
			}
			// Consume remaining header lines until blank line
			for {
				hdr, herr := s.in.ReadString('\n')
				if herr != nil {
					return nil, true, herr
				}
				if strings.TrimSpace(hdr) == "" {
					break
				}
			}
			buf := make([]byte, n)
			if _, rfullErr := io.ReadFull(s.in, buf); rfullErr != nil {
				return nil, true, rfullErr
			}
			return buf, true, nil
		}

		return []byte(trimmed), false, nil
	}
}

func (s *Server) writeResponse(resp rpcResponse, contentLengthFramed bool) error {
	raw, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if contentLengthFramed {
		header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(raw))
		if _, err := io.WriteString(s.out, header); err != nil {
			return err
		}
		_, err = s.out.Write(raw)
		return err
	}
	_, err = s.out.Write(append(raw, '\n'))
	return err
}

func (s *Server) handleRequest(ctx context.Context, req rpcRequest) *rpcResponse {
	if req.JSONRPC != "2.0" || req.Method == "" {
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32600, Message: "invalid JSON-RPC 2.0 request"},
		}
	}

	switch req.Method {
	case "initialize":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{"listChanged": false},
				},
				"serverInfo": map[string]any{
					"name":    "loaftap",
					"version": "0.1.0",
				},
				"instructions": "Audit web performance using W3C LoAF attribution, 3P quarantine, dead-code pruning, and Mann-Whitney U PR diff gates.",
			},
		}

	case "notifications/initialized", "notifications/cancelled":
		return nil

	case "ping":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
		}

	case "tools/list":
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": toolDefinitions(),
			},
		}

	case "tools/call":
		var params callToolParams
		if len(req.Params) == 0 || json.Unmarshal(req.Params, &params) != nil || params.Name == "" {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   &rpcError{Code: -32602, Message: "invalid tools/call params: missing tool name"},
			}
		}
		res, rpcErr := s.dispatchTool(ctx, params.Name, params.Arguments)
		if rpcErr != nil {
			return &rpcResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error:   rpcErr,
			}
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  res,
		}

	default:
		if strings.HasPrefix(req.Method, "notifications/") && len(bytes.TrimSpace(req.ID)) == 0 {
			return nil
		}
		return &rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)},
		}
	}
}

func (s *Server) dispatchTool(ctx context.Context, name string, rawArgs json.RawMessage) (*callToolResult, *rpcError) {
	switch name {
	case "loaftap_audit":
		return s.callAudit(ctx, rawArgs), nil
	case "loaftap_diff":
		return s.callDiff(ctx, rawArgs), nil
	case "loaftap_stats":
		return s.callStats(rawArgs), nil
	case "loaftap_explain_origin":
		return s.callExplainOrigin(ctx, rawArgs), nil
	default:
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool: %s", name)}
	}
}

func (s *Server) callAudit(ctx context.Context, rawArgs json.RawMessage) *callToolResult {
	var args struct {
		URL               string   `json:"url"`
		CDP               bool     `json:"cdp"`
		Iterations        int      `json:"iterations"`
		Mobile            bool     `json:"mobile"`
		Quarantine        bool     `json:"quarantine"`
		Prune             bool     `json:"prune"`
		ResolveSourceMaps bool     `json:"resolveSourceMaps"`
		Allowed3PHosts    []string `json:"allowed3pHosts"`
		TimeoutMs         int      `json:"timeoutMs"`
		Format            string   `json:"format"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return errToolResult(fmt.Sprintf("invalid arguments: %v", err))
		}
	}
	if strings.TrimSpace(args.URL) == "" {
		return errToolResult("url is required")
	}
	if s.svc.Audit == nil {
		return errToolResult("audit runner is not configured")
	}
	if args.Iterations <= 0 {
		args.Iterations = 1
	}

	cfg := types.AuditConfig{
		TargetURL:         args.URL,
		CDP:               args.CDP,
		Iterations:        args.Iterations,
		Mobile:            args.Mobile,
		Quarantine:        args.Quarantine,
		Prune:             args.Prune,
		ResolveSourceMaps: args.ResolveSourceMaps,
		Allowed3PHosts:    args.Allowed3PHosts,
		TimeoutMs:         args.TimeoutMs,
	}
	if cfg.Quarantine {
		cfg.CDP = true
	}

	trace, err := s.svc.Audit(ctx, cfg)
	if err != nil {
		return errToolResult(fmt.Sprintf("audit failed: %v", err))
	}

	if strings.EqualFold(args.Format, "json") {
		raw, merr := json.MarshalIndent(trace, "", "  ")
		if merr != nil {
			return errToolResult(fmt.Sprintf("marshal trace: %v", merr))
		}
		return okToolResult(string(raw))
	}
	return okToolResult(report.RenderAuditMarkdown(trace))
}

func (s *Server) callDiff(ctx context.Context, rawArgs json.RawMessage) *callToolResult {
	var args struct {
		BaseURL            string   `json:"baseUrl"`
		PRURL              string   `json:"prUrl"`
		CDP                bool     `json:"cdp"`
		Iterations         int      `json:"iterations"`
		Mobile             bool     `json:"mobile"`
		Alpha              float64  `json:"alpha"`
		MinCliffsDelta     float64  `json:"minCliffsDelta"`
		MaxBlockingDeltaMs float64  `json:"maxBlockingDeltaMs"`
		MaxLCPDeltaMs      float64  `json:"maxLcpDeltaMs"`
		MaxCLSDelta        float64  `json:"maxClsDelta"`
		FailOn3PDrift      bool     `json:"failOn3pDrift"`
		Allowed3PHosts     []string `json:"allowed3pHosts"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return errToolResult(fmt.Sprintf("invalid arguments: %v", err))
		}
	}
	if strings.TrimSpace(args.BaseURL) == "" || strings.TrimSpace(args.PRURL) == "" {
		return errToolResult("baseUrl and prUrl are required")
	}
	if s.svc.Audit == nil || s.svc.Diff == nil {
		return errToolResult("audit and diff runners must be configured")
	}
	if args.Iterations <= 0 {
		args.Iterations = 5
	}
	if args.Alpha <= 0 {
		args.Alpha = 0.05
	}
	if args.MinCliffsDelta <= 0 {
		args.MinCliffsDelta = 0.33
	}

	baseCfg := types.AuditConfig{
		TargetURL:  args.BaseURL,
		CDP:        args.CDP,
		Iterations: args.Iterations,
		Mobile:     args.Mobile,
	}
	prCfg := types.AuditConfig{
		TargetURL:      args.PRURL,
		CDP:            args.CDP,
		Iterations:     args.Iterations,
		Mobile:         args.Mobile,
		Allowed3PHosts: args.Allowed3PHosts,
	}

	baseTrace, err := s.svc.Audit(ctx, baseCfg)
	if err != nil {
		return errToolResult(fmt.Sprintf("base audit failed: %v", err))
	}
	prTrace, err := s.svc.Audit(ctx, prCfg)
	if err != nil {
		return errToolResult(fmt.Sprintf("pr audit failed: %v", err))
	}

	thresh := types.DiffThresholds{
		Alpha:              args.Alpha,
		MinCliffsDelta:     args.MinCliffsDelta,
		MaxBlockingDeltaMs: args.MaxBlockingDeltaMs,
		MaxLCPDeltaMs:      args.MaxLCPDeltaMs,
		MaxCLSDelta:        args.MaxCLSDelta,
		FailOn3PDrift:      args.FailOn3PDrift,
		Allowed3PHosts:     args.Allowed3PHosts,
	}
	diff := s.svc.Diff(baseTrace, prTrace, thresh)
	return okToolResult(report.RenderDiffMarkdown(diff))
}

func (s *Server) callStats(rawArgs json.RawMessage) *callToolResult {
	var args struct {
		Limit int `json:"limit"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return errToolResult(fmt.Sprintf("invalid arguments: %v", err))
		}
	}
	if args.Limit <= 0 {
		args.Limit = 20
	}
	if s.svc.LoadStats == nil {
		return errToolResult("stats loader is not configured")
	}

	entries, err := s.svc.LoadStats()
	if err != nil {
		return errToolResult(fmt.Sprintf("load stats failed: %v", err))
	}

	var totalBlocking float64
	var totalDead, totalSaved int64
	var totalUnauth int
	var totalDur int64
	for _, e := range entries {
		totalBlocking += e.LoAFBlockingMs
		totalDead += e.DeadBytesFound
		totalSaved += e.PruneBytesSaved
		totalUnauth += e.UnauthorizedHosts
		totalDur += e.DurationMs
	}

	var b strings.Builder
	b.WriteString("## loaftap Cumulative Stats\n\n")
	b.WriteString(fmt.Sprintf("- **Total Runs:** %d\n", len(entries)))
	b.WriteString(fmt.Sprintf("- **Total LoAF Blocking Observed:** %.1fms\n", totalBlocking))
	b.WriteString(fmt.Sprintf("- **Total Dead Bytes Found:** %d\n", totalDead))
	b.WriteString(fmt.Sprintf("- **Total Prune Bytes Saved:** %d\n", totalSaved))
	b.WriteString(fmt.Sprintf("- **Unauthorized 3P Hosts Caught:** %d\n", totalUnauth))
	b.WriteString(fmt.Sprintf("- **Cumulative Audit Runtime:** %dms\n\n", totalDur))

	if len(entries) > 0 {
		start := len(entries) - args.Limit
		if start < 0 {
			start = 0
		}
		b.WriteString("| Timestamp | Command | Target | Mode | Blocking (ms) | Dead Bytes | Saved Bytes |\n")
		b.WriteString("| --- | --- | --- | --- | ---: | ---: | ---: |\n")
		for i := len(entries) - 1; i >= start; i-- {
			e := entries[i]
			b.WriteString(fmt.Sprintf("| %s | `%s` | `%s` | `%s` | %.1f | %d | %d |\n",
				e.Timestamp.UTC().Format("2006-01-02 15:04:05Z"),
				e.Command, e.TargetURL, e.Mode, e.LoAFBlockingMs, e.DeadBytesFound, e.PruneBytesSaved))
		}
	}
	return okToolResult(b.String())
}

func (s *Server) callExplainOrigin(ctx context.Context, rawArgs json.RawMessage) *callToolResult {
	var args struct {
		URL               string `json:"url"`
		Origin            string `json:"origin"`
		CDP               bool   `json:"cdp"`
		Iterations        int    `json:"iterations"`
		ResolveSourceMaps bool   `json:"resolveSourceMaps"`
	}
	if len(rawArgs) > 0 {
		if err := json.Unmarshal(rawArgs, &args); err != nil {
			return errToolResult(fmt.Sprintf("invalid arguments: %v", err))
		}
	}
	if strings.TrimSpace(args.URL) == "" {
		return errToolResult("url is required")
	}
	if s.svc.Audit == nil {
		return errToolResult("audit runner is not configured")
	}
	if args.Iterations <= 0 {
		args.Iterations = 1
	}

	trace, err := s.svc.Audit(ctx, types.AuditConfig{
		TargetURL:         args.URL,
		CDP:               args.CDP,
		Iterations:        args.Iterations,
		ResolveSourceMaps: args.ResolveSourceMaps,
	})
	if err != nil {
		return errToolResult(fmt.Sprintf("audit failed: %v", err))
	}

	return okToolResult(explainOriginFromTrace(trace, args.Origin))
}

func explainOriginFromTrace(trace *types.AuditTrace, targetOrigin string) string {
	if trace == nil {
		return "No audit trace available."
	}
	filter := normalizeOriginFilter(targetOrigin)

	var matched []types.OriginSummary
	for _, o := range trace.OriginLedger {
		if filter == "" || originMatches(o.Origin, o.Host, o.VendorName, filter) {
			matched = append(matched, o)
		}
	}
	sort.SliceStable(matched, func(i, j int) bool {
		if matched[i].LoAFBlockingMs != matched[j].LoAFBlockingMs {
			return matched[i].LoAFBlockingMs > matched[j].LoAFBlockingMs
		}
		return matched[i].TransferBytes > matched[j].TransferBytes
	})

	var b strings.Builder
	if targetOrigin != "" {
		b.WriteString(fmt.Sprintf("## Origin Explanation: `%s` on `%s`\n\n", targetOrigin, trace.TargetURL))
	} else {
		b.WriteString(fmt.Sprintf("## Origin Attribution Breakdown for `%s`\n\n", trace.TargetURL))
	}

	if len(matched) == 0 {
		b.WriteString("No matching origin found in OriginLedger.\n")
		if len(trace.OriginLedger) > 0 {
			b.WriteString("Observed origins:\n")
			for _, o := range trace.OriginLedger {
				b.WriteString(fmt.Sprintf("- `%s` (%s)\n", o.Origin, o.Category))
			}
		}
		return b.String()
	}

	for _, o := range matched {
		vendor := o.VendorName
		if vendor == "" {
			vendor = "unidentified"
		}
		b.WriteString(fmt.Sprintf("### `%s` (%s — %s)\n\n", o.Origin, strings.ToUpper(o.Category), vendor))
		b.WriteString(fmt.Sprintf("- **Requests:** %d | **Transfer:** %d B | **Unused JS:** %d B | **Unused CSS:** %d B\n",
			o.ResourceCount, o.TransferBytes, o.UnusedJSBytes, o.UnusedCSSBytes))
		b.WriteString(fmt.Sprintf("- **LoAF Impact:** %d frames, %.1fms duration, **%.1fms blocking** (%.1f%% of total blocking), %d reflows\n",
			o.LoAFCount, o.LoAFDurationMs, o.LoAFBlockingMs, o.ShareOfBlockingPct, o.ReflowCount))
		if len(o.InitiatedHosts) > 0 {
			b.WriteString(fmt.Sprintf("- **Initiated Child Hosts:** `%s`\n", strings.Join(o.InitiatedHosts, "`, `")))
		}

		// Find initiator parents
		var parents []string
		for _, edge := range trace.InitiatorGraph {
			if originMatches(edge.ChildOrigin, edge.ChildOrigin, "", normalizeOriginFilter(o.Origin)) {
				parents = append(parents, fmt.Sprintf("%s -> %s (%s)", edge.ParentOrigin, edge.ChildURL, edge.ResourceType))
			}
		}
		if len(parents) > 0 {
			b.WriteString("- **Initiator Lineage:**\n")
			for _, p := range parents {
				b.WriteString("  - `" + p + "`\n")
			}
		}

		// Find LoAF scripts attributed to this origin
		var scripts []types.LoAFScript
		for _, entry := range trace.LoAFEntries {
			for _, sc := range entry.Scripts {
				if originMatches(sc.Origin, sc.SourceURL, "", normalizeOriginFilter(o.Origin)) {
					scripts = append(scripts, sc)
				}
			}
		}
		if len(scripts) > 0 {
			b.WriteString("- **Main-Thread Scripts:**\n")
			for _, sc := range scripts {
				loc := sc.SourceURL
				if sc.OriginalFile != "" {
					loc = fmt.Sprintf("%s:%d:%d", sc.OriginalFile, sc.OriginalLine, sc.OriginalCol)
					if sc.OriginalSymbol != "" {
						loc += " (" + sc.OriginalSymbol + ")"
					}
				}
				b.WriteString(fmt.Sprintf("  - `%s` [%s] — %.1fms (`%s`)\n", sc.Invoker, sc.InvokerType, sc.DurationMs, loc))
			}
		}

		// Actionable recommendation
		if o.LoAFBlockingMs >= 50 {
			b.WriteString("- **Recommendation:** Defer, yield via `scheduler.yield()`, or gate this origin behind user interaction / consent.\n\n")
		} else if o.UnusedJSBytes > 32*1024 {
			b.WriteString("- **Recommendation:** Code-split or lazy-load unused JavaScript from this origin.\n\n")
		} else {
			b.WriteString("- **Recommendation:** Low blocking impact; keep under 3P allowlist monitoring.\n\n")
		}
	}

	return b.String()
}

func normalizeOriginFilter(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return ""
	}
	if u, err := url.Parse(s); err == nil && u.Host != "" {
		return u.Host
	}
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimSuffix(s, "/")
	return s
}

func originMatches(origin, hostOrURL, vendor, filter string) bool {
	if filter == "" {
		return true
	}
	for _, cand := range []string{origin, hostOrURL, vendor} {
		lc := strings.ToLower(cand)
		if lc != "" && strings.Contains(lc, filter) {
			return true
		}
	}
	return false
}

func okToolResult(text string) *callToolResult {
	return &callToolResult{
		Content: []toolContent{{Type: "text", Text: text}},
	}
}

func errToolResult(msg string) *callToolResult {
	return &callToolResult{
		Content: []toolContent{{Type: "text", Text: msg}},
		IsError: true,
	}
}

func toolDefinitions() []toolDefinition {
	return []toolDefinition{
		{
			Name:        "loaftap_audit",
			Description: "Audit a target URL using static HTML5 checks or headless Chromium CDP (LoAF, reflows, coverage, source maps, 3P quarantine, dead-code pruner).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"url"},
				"properties": map[string]any{
					"url":               map[string]any{"type": "string", "description": "Target HTTP/HTTPS URL to audit."},
					"cdp":               map[string]any{"type": "boolean", "description": "Enable live Chromium CDP capture."},
					"iterations":        map[string]any{"type": "integer", "description": "Number of capture iterations (default 1)."},
					"mobile":            map[string]any{"type": "boolean", "description": "Emulate mobile viewport (390x844)."},
					"quarantine":        map[string]any{"type": "boolean", "description": "Run HAR-pinned 2-pass 1P-Only vs 1P+3P quarantine."},
					"prune":             map[string]any{"type": "boolean", "description": "Run layout-verified dead CSS pruner."},
					"resolveSourceMaps": map[string]any{"type": "boolean", "description": "Resolve minified LoAF offsets via Source Map v3."},
					"allowed3pHosts":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Allowlisted 3P hostnames."},
					"timeoutMs":         map[string]any{"type": "integer", "description": "Per-iteration timeout in milliseconds."},
					"format":            map[string]any{"type": "string", "enum": []string{"markdown", "json"}, "description": "Output format (default markdown)."},
				},
			},
		},
		{
			Name:        "loaftap_diff",
			Description: "Run multi-iteration audits on Base and PR URLs and perform Mann-Whitney U + Cliff's Delta statistical regression and 3P host drift checks.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"baseUrl", "prUrl"},
				"properties": map[string]any{
					"baseUrl":            map[string]any{"type": "string", "description": "Baseline URL."},
					"prUrl":              map[string]any{"type": "string", "description": "Pull Request / candidate URL."},
					"cdp":                map[string]any{"type": "boolean", "description": "Use live Chromium CDP capture."},
					"iterations":         map[string]any{"type": "integer", "description": "Iterations per arm (default 5)."},
					"mobile":             map[string]any{"type": "boolean", "description": "Emulate mobile viewport."},
					"alpha":              map[string]any{"type": "number", "description": "Mann-Whitney U significance threshold (default 0.05)."},
					"minCliffsDelta":     map[string]any{"type": "number", "description": "Minimum Cliff's delta effect size (default 0.33)."},
					"maxBlockingDeltaMs": map[string]any{"type": "number", "description": "Max allowed LoAF blocking delta in ms."},
					"maxLcpDeltaMs":      map[string]any{"type": "number", "description": "Max allowed LCP delta in ms."},
					"maxClsDelta":        map[string]any{"type": "number", "description": "Max allowed CLS delta."},
					"failOn3pDrift":      map[string]any{"type": "boolean", "description": "Fail when unauthorized 3P hosts are introduced."},
					"allowed3pHosts":     map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Allowlisted 3P hostnames."},
				},
			},
		},
		{
			Name:        "loaftap_stats",
			Description: "Inspect cumulative local loaftap audit/diff/quarantine run history and savings statistics.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{"type": "integer", "description": "Maximum number of recent runs to include (default 20)."},
				},
			},
		},
		{
			Name:        "loaftap_explain_origin",
			Description: "Explain why a first-party or third-party origin blocks the main thread, including initiator lineage, source-mapped LoAF scripts, and remediation advice.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"url"},
				"properties": map[string]any{
					"url":               map[string]any{"type": "string", "description": "Target URL to inspect."},
					"origin":            map[string]any{"type": "string", "description": "Origin URL, hostname, or vendor name to focus on (optional)."},
					"cdp":               map[string]any{"type": "boolean", "description": "Enable live Chromium CDP capture."},
					"iterations":        map[string]any{"type": "integer", "description": "Number of capture iterations (default 1)."},
					"resolveSourceMaps": map[string]any{"type": "boolean", "description": "Resolve minified LoAF offsets via Source Map v3."},
				},
			},
		},
	}
}

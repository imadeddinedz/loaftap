// Command loaftap is the CLI, MCP server, and diagnostic dashboard runner for W3C LoAF
// attribution, 3P quarantine, layout-verified CSS pruning, and Mann-Whitney U PR diffs.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/imadeddinedz/loaftap/internal/analysis"
	"github.com/imadeddinedz/loaftap/internal/capture"
	"github.com/imadeddinedz/loaftap/internal/mcp"
	"github.com/imadeddinedz/loaftap/internal/platform"
	"github.com/imadeddinedz/loaftap/internal/report"
	"github.com/imadeddinedz/loaftap/internal/server"
	"github.com/imadeddinedz/loaftap/internal/sourcemap"
	"github.com/imadeddinedz/loaftap/internal/static"
	"github.com/imadeddinedz/loaftap/internal/types"
)

var (
	version = "0.1.0"
	commit  = "dev"
	date    = "unknown"
)

const (
	exitPass = 0
	exitFail = 1
	exitErr  = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, in io.Reader, out, errOut io.Writer) int {
	if len(args) == 0 {
		printUsage(errOut)
		return exitErr
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := args[0]
	rest := args[1:]

	switch cmd {
	case "audit":
		return runAuditCmd(ctx, rest, out, errOut, false)
	case "quarantine":
		return runAuditCmd(ctx, rest, out, errOut, true)
	case "diff":
		return runDiffCmd(ctx, rest, out, errOut)
	case "serve":
		return runServeCmd(ctx, rest, out, errOut)
	case "mcp":
		return runMCPCmd(ctx, rest, in, out, errOut)
	case "stats":
		return runStatsCmd(rest, out, errOut)
	case "doctor":
		return runDoctorCmd(ctx, rest, out, errOut)
	case "skill":
		return runSkillCmd(out)
	case "version", "--version", "-v":
		fmt.Fprintf(out, "loaftap %s (commit=%s date=%s %s/%s)\n", version, commit, date, runtime.GOOS, runtime.GOARCH)
		return exitPass
	case "help", "-h", "--help":
		printUsage(out)
		return exitPass
	default:
		fmt.Fprintf(errOut, "unknown subcommand %q\n\n", cmd)
		printUsage(errOut)
		return exitErr
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `loaftap — W3C LoAF attribution, 3P quarantine, dead-code pruning & statistical PR gates

Usage:
  loaftap <command> [flags]

Commands:
  audit       Audit a URL (Tier-1 static or Tier-2 CDP capture)
  quarantine  Run 2-pass HAR-pinned 1P-Only vs 1P+3P quarantine isolation
  diff        Statistically compare Base vs PR traces (Mann-Whitney U + Cliff's d)
  serve       Launch loopback diagnostic web dashboard & JSON API
  mcp         Start JSON-RPC 2.0 MCP server over stdio
  stats       Inspect cumulative local audit/savings ledger
  doctor      Verify browser, HTTP/DNS, and environment readiness
  skill       Print MCP/skill integration snippet for AI coding agents
  version     Print loaftap build metadata
`)
}

func runAuditCmd(ctx context.Context, args []string, out, errOut io.Writer, forceQuarantine bool) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var (
		targetURL        string
		cdp              bool
		bestEffort       bool
		browserPath      string
		iterations       int
		mobile           bool
		width, height    int
		timeoutMs        int
		settleMs         int
		quarantine       bool
		prune            bool
		resolveMaps      bool
		maxMapBytes      int
		allowed3P        string
		failOn3PDrift    bool
		maxBlockingMs    float64
		journeyFile      string
		format           string
		outPath          string
		jsonOut          string
		mdOut            string
		sarifOut         string
		flameOut         string
		dagOut           string
		patchOut         string
		noColor          bool
	)

	fs.StringVar(&targetURL, "url", "", "Target URL to audit")
	fs.BoolVar(&cdp, "cdp", forceQuarantine, "Enable live Chromium CDP capture")
	fs.BoolVar(&bestEffort, "best-effort", false, "Fall back to static audit if Chromium is unavailable")
	fs.StringVar(&browserPath, "browser", "", "Explicit Chrome/Chromium binary path")
	defaultIters := 1
	if forceQuarantine {
		defaultIters = 3
	}
	fs.IntVar(&iterations, "iterations", defaultIters, "Number of capture iterations")
	fs.BoolVar(&mobile, "mobile", false, "Emulate mobile viewport (390x844)")
	fs.IntVar(&width, "width", 0, "Viewport width override")
	fs.IntVar(&height, "height", 0, "Viewport height override")
	fs.IntVar(&timeoutMs, "timeout-ms", 30000, "Per-iteration timeout in milliseconds")
	fs.IntVar(&settleMs, "settle-ms", 600, "Post-load settle delay in milliseconds")
	fs.BoolVar(&quarantine, "quarantine", forceQuarantine, "Run 2-pass HAR-pinned 1P-Only vs 1P+3P quarantine")
	fs.BoolVar(&prune, "prune", false, "Run layout-verified dead CSS pruner")
	fs.BoolVar(&resolveMaps, "source-maps", true, "Resolve LoAF character offsets via Source Map v3")
	fs.IntVar(&maxMapBytes, "max-source-map-bytes", 10*1024*1024, "Maximum source map size in bytes")
	fs.StringVar(&allowed3P, "allowed-3p", "", "Comma-separated allowlisted 3P hostnames")
	fs.BoolVar(&failOn3PDrift, "fail-on-3p-drift", false, "Exit 1 when unauthorized 3P hosts are observed")
	fs.Float64Var(&maxBlockingMs, "max-blocking-ms", 0, "Exit 1 if TotalBlockingMs exceeds this threshold (>0)")
	fs.StringVar(&journeyFile, "journey", "", "Path to JSON file containing []JourneyStep")
	fs.StringVar(&format, "format", "terminal", "Primary output format: terminal|json|markdown|sarif|svg-flame|svg-dag")
	fs.StringVar(&outPath, "out", "", "Write primary formatted output to file")
	fs.StringVar(&jsonOut, "json-out", "", "Also write JSON AuditTrace to path")
	fs.StringVar(&mdOut, "markdown-out", "", "Also write Markdown report to path")
	fs.StringVar(&sarifOut, "sarif-out", "", "Also write SARIF 2.1.0 JSON to path")
	fs.StringVar(&flameOut, "flamegraph-out", "", "Also write LoAF flamegraph SVG to path")
	fs.StringVar(&dagOut, "dag-out", "", "Also write Origin DAG SVG to path")
	fs.StringVar(&patchOut, "patch-out", "", "Also write pruned unified diff patch to path")
	fs.BoolVar(&noColor, "no-color", os.Getenv("NO_COLOR") != "", "Disable ANSI color codes")

	if err := parseFlagsPermissive(fs, args); err != nil {
		return exitErr
	}
	if targetURL == "" && fs.NArg() > 0 {
		targetURL = fs.Arg(0)
	}
	if strings.TrimSpace(targetURL) == "" {
		fmt.Fprintln(errOut, "error: --url (or positional URL) is required")
		return exitErr
	}

	var journey []types.JourneyStep
	if journeyFile != "" {
		raw, err := os.ReadFile(journeyFile)
		if err != nil {
			fmt.Fprintf(errOut, "error reading journey file: %v\n", err)
			return exitErr
		}
		if err := json.Unmarshal(raw, &journey); err != nil {
			fmt.Fprintf(errOut, "error parsing journey JSON: %v\n", err)
			return exitErr
		}
	}

	if quarantine || prune {
		cdp = true
	}

	cfg := types.AuditConfig{
		TargetURL:         targetURL,
		CDP:               cdp,
		BestEffort:        bestEffort,
		BrowserPath:       browserPath,
		Iterations:        iterations,
		Width:             width,
		Height:            height,
		Mobile:            mobile,
		TimeoutMs:         timeoutMs,
		SettleMs:          settleMs,
		Journey:           journey,
		Allowed3PHosts:    splitCSV(allowed3P),
		Quarantine:        quarantine,
		Prune:             prune,
		ResolveSourceMaps: resolveMaps,
		MaxSourceMapBytes: maxMapBytes,
	}

	trace, err := executeFullAudit(ctx, cfg)
	if err != nil {
		fmt.Fprintf(errOut, "audit error: %v\n", err)
		return exitErr
	}

	cmdName := "audit"
	if quarantine {
		cmdName = "quarantine"
	}
	_ = appendStatsEntry(traceToStats(cmdName, trace))

	// Write optional side-car outputs
	if jsonOut != "" {
		if err := writeJSONFile(jsonOut, trace); err != nil {
			fmt.Fprintf(errOut, "write json-out: %v\n", err)
			return exitErr
		}
	}
	if mdOut != "" {
		if err := os.WriteFile(mdOut, []byte(report.RenderAuditMarkdown(trace)), 0o644); err != nil {
			fmt.Fprintf(errOut, "write markdown-out: %v\n", err)
			return exitErr
		}
	}
	if sarifOut != "" {
		rawSarif, err := report.RenderSARIF(trace, nil)
		if err != nil {
			fmt.Fprintf(errOut, "render sarif: %v\n", err)
			return exitErr
		}
		if err := os.WriteFile(sarifOut, rawSarif, 0o644); err != nil {
			fmt.Fprintf(errOut, "write sarif-out: %v\n", err)
			return exitErr
		}
	}
	if flameOut != "" {
		if err := os.WriteFile(flameOut, []byte(report.RenderFlamegraphSVG(trace)), 0o644); err != nil {
			fmt.Fprintf(errOut, "write flamegraph-out: %v\n", err)
			return exitErr
		}
	}
	if dagOut != "" {
		if err := os.WriteFile(dagOut, []byte(report.RenderOriginDAGSVG(trace)), 0o644); err != nil {
			fmt.Fprintf(errOut, "write dag-out: %v\n", err)
			return exitErr
		}
	}
	if patchOut != "" && trace.Prune != nil && trace.Prune.UnifiedDiff != "" {
		if err := os.WriteFile(patchOut, []byte(trace.Prune.UnifiedDiff), 0o644); err != nil {
			fmt.Fprintf(errOut, "write patch-out: %v\n", err)
			return exitErr
		}
	}

	var rendered string
	switch strings.ToLower(format) {
	case "terminal", "text":
		rendered = report.RenderTerminal(trace, noColor || outPath != "")
	case "json":
		b, err := json.MarshalIndent(trace, "", "  ")
		if err != nil {
			fmt.Fprintf(errOut, "marshal json: %v\n", err)
			return exitErr
		}
		rendered = string(b) + "\n"
	case "markdown", "md":
		rendered = report.RenderAuditMarkdown(trace)
	case "sarif":
		b, err := report.RenderSARIF(trace, nil)
		if err != nil {
			fmt.Fprintf(errOut, "render sarif: %v\n", err)
			return exitErr
		}
		rendered = string(b) + "\n"
	case "svg-flame", "flamegraph":
		rendered = report.RenderFlamegraphSVG(trace)
	case "svg-dag", "dag":
		rendered = report.RenderOriginDAGSVG(trace)
	default:
		fmt.Fprintf(errOut, "unsupported --format %q\n", format)
		return exitErr
	}

	if err := writePrimaryOutput(out, outPath, rendered); err != nil {
		fmt.Fprintf(errOut, "write output: %v\n", err)
		return exitErr
	}

	// Gate checks for CI exit code 1
	if failOn3PDrift && trace.Quarantine != nil && len(trace.Quarantine.UnauthorizedHosts) > 0 {
		fmt.Fprintf(errOut, "gate failed: unauthorized 3P hosts detected: %s\n", strings.Join(trace.Quarantine.UnauthorizedHosts, ", "))
		return exitFail
	}
	if maxBlockingMs > 0 && trace.Metrics.TotalBlockingMs > maxBlockingMs {
		fmt.Fprintf(errOut, "gate failed: TotalBlockingMs %.1fms exceeds --max-blocking-ms %.1fms\n", trace.Metrics.TotalBlockingMs, maxBlockingMs)
		return exitFail
	}
	return exitPass
}

func runDiffCmd(ctx context.Context, args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var (
		baseTarget         string
		prTarget           string
		cdp                bool
		staticOnly         bool
		iterations         int
		mobile             bool
		browserPath        string
		alpha              float64
		minCliffsDelta     float64
		maxBlockingDeltaMs float64
		maxLCPDeltaMs      float64
		maxCLSDelta        float64
		failOn3PDrift      bool
		allowed3P          string
		format             string
		outPath            string
		jsonOut            string
		mdOut              string
		sarifOut           string
		noColor            bool
	)

	fs.StringVar(&baseTarget, "base", "", "Baseline URL or saved AuditTrace JSON file")
	fs.StringVar(&prTarget, "pr", "", "PR URL or saved AuditTrace JSON file")
	fs.BoolVar(&cdp, "cdp", true, "Use live Chromium CDP capture when inputs are URLs")
	fs.BoolVar(&staticOnly, "static", false, "Force Tier-1 static audit instead of CDP")
	fs.IntVar(&iterations, "iterations", 5, "Capture iterations per arm")
	fs.BoolVar(&mobile, "mobile", false, "Emulate mobile viewport")
	fs.StringVar(&browserPath, "browser", "", "Explicit Chrome/Chromium binary path")
	fs.Float64Var(&alpha, "alpha", 0.05, "Mann-Whitney U alpha threshold")
	fs.Float64Var(&minCliffsDelta, "min-cliffs-delta", 0.33, "Minimum Cliff's delta effect size")
	fs.Float64Var(&maxBlockingDeltaMs, "max-blocking-delta-ms", 0, "Maximum allowed blocking delta in ms")
	fs.Float64Var(&maxLCPDeltaMs, "max-lcp-delta-ms", 0, "Maximum allowed LCP delta in ms")
	fs.Float64Var(&maxCLSDelta, "max-cls-delta", 0, "Maximum allowed CLS delta")
	fs.BoolVar(&failOn3PDrift, "fail-on-3p-drift", false, "Fail CI gate on unauthorized 3P hosts")
	fs.StringVar(&allowed3P, "allowed-3p", "", "Comma-separated allowlisted 3P hostnames")
	fs.StringVar(&format, "format", "terminal", "Primary output format: terminal|json|markdown|sarif")
	fs.StringVar(&outPath, "out", "", "Write primary output to file")
	fs.StringVar(&jsonOut, "json-out", "", "Also write JSON DiffReport to path")
	fs.StringVar(&mdOut, "markdown-out", "", "Also write Markdown diff to path")
	fs.StringVar(&sarifOut, "sarif-out", "", "Also write SARIF 2.1.0 JSON to path")
	fs.BoolVar(&noColor, "no-color", os.Getenv("NO_COLOR") != "", "Disable ANSI color codes")

	if err := parseFlagsPermissive(fs, args); err != nil {
		return exitErr
	}
	if baseTarget == "" && prTarget == "" && fs.NArg() >= 2 {
		baseTarget = fs.Arg(0)
		prTarget = fs.Arg(1)
	}
	if baseTarget == "" || prTarget == "" {
		fmt.Fprintln(errOut, "error: --base and --pr are required")
		return exitErr
	}
	if staticOnly {
		cdp = false
	}

	allowList := splitCSV(allowed3P)
	loadOrCapture := func(target string, allow []string) (*types.AuditTrace, error) {
		if info, err := os.Stat(target); err == nil && !info.IsDir() {
			return readTraceFile(target)
		}
		return executeFullAudit(ctx, types.AuditConfig{
			TargetURL:         target,
			CDP:               cdp,
			BrowserPath:       browserPath,
			Iterations:        iterations,
			Mobile:            mobile,
			Allowed3PHosts:    allow,
			ResolveSourceMaps: true,
		})
	}

	baseTrace, err := loadOrCapture(baseTarget, allowList)
	if err != nil {
		fmt.Fprintf(errOut, "base trace error: %v\n", err)
		return exitErr
	}
	prTrace, err := loadOrCapture(prTarget, allowList)
	if err != nil {
		fmt.Fprintf(errOut, "pr trace error: %v\n", err)
		return exitErr
	}

	thresh := types.DiffThresholds{
		Alpha:              alpha,
		MinCliffsDelta:     minCliffsDelta,
		MaxBlockingDeltaMs: maxBlockingDeltaMs,
		MaxLCPDeltaMs:      maxLCPDeltaMs,
		MaxCLSDelta:        maxCLSDelta,
		FailOn3PDrift:      failOn3PDrift,
		Allowed3PHosts:     allowList,
	}

	diff := analysis.CompareTraces(baseTrace, prTrace, thresh)
	_ = appendStatsEntry(types.StatsEntry{
		Timestamp:         time.Now().UTC(),
		Command:           "diff",
		TargetURL:         prTrace.TargetURL,
		Mode:              prTrace.Mode,
		DurationMs:        baseTrace.Timing.TotalMs + prTrace.Timing.TotalMs,
		LoAFBlockingMs:    prTrace.Metrics.TotalBlockingMs,
		DeadBytesFound:    prTrace.Metrics.UnusedJSBytes + prTrace.Metrics.UnusedCSSBytes,
		UnauthorizedHosts: len(diff.UnauthorizedHosts),
	})

	if jsonOut != "" {
		if err := writeJSONFile(jsonOut, diff); err != nil {
			fmt.Fprintf(errOut, "write json-out: %v\n", err)
			return exitErr
		}
	}
	if mdOut != "" {
		if err := os.WriteFile(mdOut, []byte(report.RenderDiffMarkdown(diff)), 0o644); err != nil {
			fmt.Fprintf(errOut, "write markdown-out: %v\n", err)
			return exitErr
		}
	}
	if sarifOut != "" {
		rawSarif, err := report.RenderSARIF(nil, diff)
		if err != nil {
			fmt.Fprintf(errOut, "render sarif: %v\n", err)
			return exitErr
		}
		if err := os.WriteFile(sarifOut, rawSarif, 0o644); err != nil {
			fmt.Fprintf(errOut, "write sarif-out: %v\n", err)
			return exitErr
		}
	}

	var rendered string
	switch strings.ToLower(format) {
	case "terminal", "text":
		rendered = report.RenderDiffTerminal(diff, noColor || outPath != "")
	case "json":
		b, err := json.MarshalIndent(diff, "", "  ")
		if err != nil {
			fmt.Fprintf(errOut, "marshal json: %v\n", err)
			return exitErr
		}
		rendered = string(b) + "\n"
	case "markdown", "md":
		rendered = report.RenderDiffMarkdown(diff)
	case "sarif":
		b, err := report.RenderSARIF(nil, diff)
		if err != nil {
			fmt.Fprintf(errOut, "render sarif: %v\n", err)
			return exitErr
		}
		rendered = string(b) + "\n"
	default:
		fmt.Fprintf(errOut, "unsupported --format %q\n", format)
		return exitErr
	}

	if err := writePrimaryOutput(out, outPath, rendered); err != nil {
		fmt.Fprintf(errOut, "write output: %v\n", err)
		return exitErr
	}

	if !diff.Passed {
		return exitFail
	}
	return exitPass
}

func runServeCmd(ctx context.Context, args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var (
		addr       string
		tracePaths string
	)
	fs.StringVar(&addr, "addr", "127.0.0.1:8090", "Loopback bind address (host:port)")
	fs.StringVar(&tracePaths, "trace", "", "Comma-separated paths to AuditTrace JSON files to preload")

	if err := parseFlagsPermissive(fs, args); err != nil {
		return exitErr
	}

	var traces []*types.AuditTrace
	for _, p := range splitCSV(tracePaths) {
		tr, err := readTraceFile(p)
		if err != nil {
			fmt.Fprintf(errOut, "load trace %s: %v\n", p, err)
			return exitErr
		}
		traces = append(traces, tr)
	}
	for _, p := range fs.Args() {
		tr, err := readTraceFile(p)
		if err != nil {
			fmt.Fprintf(errOut, "load trace %s: %v\n", p, err)
			return exitErr
		}
		traces = append(traces, tr)
	}

	srv, err := server.New(server.Config{
		Addr:     addr,
		Traces:   traces,
		RunAudit: executeFullAudit,
		RunDiff:  analysis.CompareTraces,
	})
	if err != nil {
		fmt.Fprintf(errOut, "server init error: %v\n", err)
		return exitErr
	}

	fmt.Fprintf(out, "loaftap dashboard listening on http://%s\n", srv.Addr())

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
		return exitPass
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(errOut, "server error: %v\n", err)
			return exitErr
		}
		return exitPass
	}
}

func runMCPCmd(ctx context.Context, args []string, in io.Reader, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(errOut)
	if err := fs.Parse(args); err != nil {
		return exitErr
	}

	srv := mcp.NewServer(in, out, mcp.Service{
		Audit:     executeFullAudit,
		Diff:      analysis.CompareTraces,
		LoadStats: loadStatsEntries,
	})
	if err := srv.Serve(ctx); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(errOut, "mcp server error: %v\n", err)
		return exitErr
	}
	return exitPass
}

func runStatsCmd(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("stats", flag.ContinueOnError)
	fs.SetOutput(errOut)

	var (
		asJSON bool
		limit  int
		clear  bool
	)
	fs.BoolVar(&asJSON, "json", false, "Emit stats as JSON")
	fs.IntVar(&limit, "limit", 20, "Number of recent runs to display")
	fs.BoolVar(&clear, "clear", false, "Clear cumulative stats ledger")

	if err := fs.Parse(args); err != nil {
		return exitErr
	}

	if clear {
		p, err := statsFilePath()
		if err != nil {
			fmt.Fprintf(errOut, "stats path error: %v\n", err)
			return exitErr
		}
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(errOut, "clear stats error: %v\n", err)
			return exitErr
		}
		fmt.Fprintln(out, "loaftap stats cleared.")
		return exitPass
	}

	entries, err := loadStatsEntries()
	if err != nil {
		fmt.Fprintf(errOut, "load stats error: %v\n", err)
		return exitErr
	}

	if asJSON {
		b, err := json.MarshalIndent(entries, "", "  ")
		if err != nil {
			fmt.Fprintf(errOut, "marshal stats: %v\n", err)
			return exitErr
		}
		fmt.Fprintln(out, string(b))
		return exitPass
	}

	var totalBlocking float64
	var totalDead, totalSaved int64
	var totalUnauth int
	for _, e := range entries {
		totalBlocking += e.LoAFBlockingMs
		totalDead += e.DeadBytesFound
		totalSaved += e.PruneBytesSaved
		totalUnauth += e.UnauthorizedHosts
	}

	fmt.Fprintf(out, "loaftap stats (%d runs)\n", len(entries))
	fmt.Fprintf(out, "  Total LoAF Blocking:     %.1fms\n", totalBlocking)
	fmt.Fprintf(out, "  Total Dead Bytes Found:  %d bytes\n", totalDead)
	fmt.Fprintf(out, "  Total Prune Bytes Saved: %d bytes\n", totalSaved)
	fmt.Fprintf(out, "  Unauthorized 3P Caught:  %d\n", totalUnauth)

	if len(entries) > 0 {
		fmt.Fprintln(out, "\nRecent runs:")
		start := len(entries) - limit
		if start < 0 {
			start = 0
		}
		for i := len(entries) - 1; i >= start; i-- {
			e := entries[i]
			fmt.Fprintf(out, "  %s  %-10s  %-10s  %7.1fms blk  %s\n",
				e.Timestamp.UTC().Format("2006-01-02 15:04"),
				e.Command, e.Mode, e.LoAFBlockingMs, e.TargetURL)
		}
	}
	return exitPass
}

func runDoctorCmd(ctx context.Context, args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(errOut)
	var asJSON bool
	var browserPath string
	fs.BoolVar(&asJSON, "json", false, "Emit doctor diagnostics as JSON")
	fs.StringVar(&browserPath, "browser", "", "Explicit browser binary path to test")
	if err := fs.Parse(args); err != nil {
		return exitErr
	}

	type doctorReport struct {
		Version     string `json:"version"`
		OSArch      string `json:"osArch"`
		BrowserPath string `json:"browserPath,omitempty"`
		BrowserErr  string `json:"browserError,omitempty"`
		StatsPath   string `json:"statsPath,omitempty"`
		StaticReady bool   `json:"staticReady"`
		CDPReady    bool   `json:"cdpReady"`
	}

	rep := doctorReport{
		Version:     version,
		OSArch:      runtime.GOOS + "/" + runtime.GOARCH,
		StaticReady: true,
	}

	if bp, err := platform.FindBrowser(browserPath); err == nil {
		rep.BrowserPath = bp
		rep.CDPReady = true
	} else {
		rep.BrowserErr = err.Error()
	}
	if sp, err := statsFilePath(); err == nil {
		rep.StatsPath = sp
	}

	// Quick loopback static self-check
	if _, _, err := static.Audit(ctx, "https://example.local", []byte("<!doctype html><html><head><title>ok</title></head><body>ok</body></html>")); err != nil {
		rep.StaticReady = false
	}

	if asJSON {
		b, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Fprintln(out, string(b))
	} else {
		fmt.Fprintf(out, "loaftap doctor (v%s %s)\n", strings.TrimPrefix(rep.Version, "v"), rep.OSArch)
		fmt.Fprintf(out, "  Tier-1 Static Engine: ready=%t\n", rep.StaticReady)
		if rep.CDPReady {
			fmt.Fprintf(out, "  Tier-2 Chromium CDP:  ready (binary=%s)\n", rep.BrowserPath)
		} else {
			fmt.Fprintf(out, "  Tier-2 Chromium CDP:  not found (%s)\n", rep.BrowserErr)
		}
		fmt.Fprintf(out, "  Stats Ledger Path:    %s\n", rep.StatsPath)
	}

	if !rep.StaticReady {
		return exitErr
	}
	return exitPass
}

func runSkillCmd(out io.Writer) int {
	fmt.Fprint(out, `# loaftap MCP & Agent Integration

Add to your MCP client configuration (Antigravity / Claude Desktop / Cursor):

{
  "mcpServers": {
    "loaftap": {
      "command": "loaftap",
      "args": ["mcp"]
    }
  }
}

Available MCP Tools:
- loaftap_audit          Audit a URL (static HTML5 or live Chromium CDP + LoAF + Quarantine + Prune)
- loaftap_diff           Run Mann-Whitney U + Cliff's Delta regression and 3P drift checks (Base vs PR)
- loaftap_stats          Inspect cumulative local audit & savings history
- loaftap_explain_origin Explain 1P/3P origin initiator lineage, source-mapped LoAF scripts, and fixes
`)
	return exitPass
}

// executeFullAudit runs capture -> source-map resolution -> analysis enrichment -> optional 2-pass quarantine -> optional layout-verified CSS prune.
func executeFullAudit(ctx context.Context, cfg types.AuditConfig) (*types.AuditTrace, error) {
	if cfg.Quarantine {
		cfg.CDP = true
	}
	if cfg.Iterations <= 0 {
		cfg.Iterations = 1
	}

	trace, harCache, err := capture.RunMultiIteration(ctx, cfg)
	if err != nil {
		return nil, err
	}

	pageHost := ""
	if u, perr := url.Parse(cfg.TargetURL); perr == nil {
		pageHost = u.Host
	}

	var lookupFn analysis.SourceResolverFunc
	if cfg.ResolveSourceMaps && trace.Mode != "static" {
		resolver := sourcemap.NewResolver(platform.HTTPClient(), cfg.MaxSourceMapBytes)
		resolveTraceSourceMaps(ctx, resolver, trace, harCache)
		lookupFn = resolver.LookupCharPos
	}

	analysis.EnrichTrace(trace, pageHost, lookupFn)

	if cfg.Quarantine && cfg.CDP && trace.Mode != "static" {
		qStart := time.Now()
		iters := cfg.Iterations
		if iters < 1 {
			iters = 1
		}
		onePSamples := make([]types.IterationMetrics, 0, iters)
		var last1PTrace *types.AuditTrace
		for i := 1; i <= iters; i++ {
			tr1p, _, qerr := capture.RunSingleCDP(ctx, cfg, true, harCache)
			if qerr != nil {
				return nil, fmt.Errorf("quarantine 1p-only iteration %d: %w", i, qerr)
			}
			analysis.EnrichTrace(tr1p, pageHost, lookupFn)
			onePSamples = append(onePSamples, types.IterationMetrics{
				Iteration:           i,
				Mode:                "1p_only",
				TTFBMs:              tr1p.Metrics.TTFBMs,
				FCPMs:               tr1p.Metrics.FCPMs,
				LCPMs:               tr1p.Metrics.LCPMs,
				CLS:                 tr1p.Metrics.CLS,
				INPMs:               tr1p.Metrics.INPMs,
				LoAFCount:           tr1p.Metrics.LoAFCount,
				TotalLoAFDurationMs: tr1p.Metrics.TotalLoAFDurationMs,
				TotalBlockingMs:     tr1p.Metrics.TotalBlockingMs,
				TransferBytes:       tr1p.Metrics.TransferBytes,
				UnusedJSBytes:       tr1p.Metrics.UnusedJSBytes,
				UnusedCSSBytes:      tr1p.Metrics.UnusedCSSBytes,
			})
			last1PTrace = tr1p
		}
		var onePOrigins []types.OriginSummary
		if last1PTrace != nil {
			onePOrigins = last1PTrace.OriginLedger
		}
		trace.Quarantine = analysis.BuildQuarantine(
			cfg.Allowed3PHosts,
			onePSamples,
			trace.IterationSamples,
			onePOrigins,
			trace.OriginLedger,
			len(harCache),
		)
		trace.Mode = "quarantine"
		trace.Timing.AnalysisMs += time.Since(qStart).Milliseconds()
		trace.Timing.TotalMs += time.Since(qStart).Milliseconds()
	}

	if cfg.Prune && cfg.CDP && len(trace.CSSCoverage) > 0 {
		pStart := time.Now()
		initial := analysis.PruneUnusedCSS(trace.CSSCoverage, types.LayoutInvariantReport{Verified: true})
		if len(initial.PrunedOverrides) > 0 {
			layoutRep, perr := capture.RunShadowVerify(ctx, cfg.TargetURL, initial.PrunedOverrides, harCache, cfg.Journey)
			if perr != nil {
				layoutRep = types.LayoutInvariantReport{
					Verified: false,
					Failures: []string{perr.Error()},
				}
			}
			trace.Prune = analysis.PruneUnusedCSS(trace.CSSCoverage, layoutRep)
		} else {
			trace.Prune = initial
		}
		trace.Timing.AnalysisMs += time.Since(pStart).Milliseconds()
		trace.Timing.TotalMs += time.Since(pStart).Milliseconds()
	}

	return trace, nil
}

func resolveTraceSourceMaps(ctx context.Context, resolver *sourcemap.Resolver, trace *types.AuditTrace, harCache map[string]types.HARSnapshot) {
	if resolver == nil || trace == nil {
		return
	}
	seen := make(map[string]bool)
	client := platform.HTTPClient()
	for _, entry := range trace.LoAFEntries {
		for _, sc := range entry.Scripts {
			if sc.SourceURL == "" || seen[sc.SourceURL] {
				continue
			}
			seen[sc.SourceURL] = true
			var srcText string
			var hdrMap string
			if snap, ok := harCache[sc.SourceURL]; ok && len(snap.Body) > 0 {
				srcText = string(snap.Body)
				for k, v := range snap.Headers {
					if strings.EqualFold(k, "sourcemap") || strings.EqualFold(k, "x-sourcemap") {
						hdrMap = v
						break
					}
				}
			} else if strings.HasPrefix(sc.SourceURL, "http://") || strings.HasPrefix(sc.SourceURL, "https://") {
				reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				req, rerr := http.NewRequestWithContext(reqCtx, http.MethodGet, sc.SourceURL, nil)
				if rerr == nil {
					if resp, derr := client.Do(req); derr == nil {
						if resp.StatusCode >= 200 && resp.StatusCode < 300 {
							if body, ierr := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024)); ierr == nil {
								srcText = string(body)
							}
						}
						hdrMap = resp.Header.Get("SourceMap")
						if hdrMap == "" {
							hdrMap = resp.Header.Get("X-SourceMap")
						}
						resp.Body.Close()
					}
				}
				cancel()
			}
			if srcText != "" || hdrMap != "" {
				resolver.FetchAndLoad(ctx, sc.SourceURL, hdrMap, srcText)
			}
		}
	}
}

func readTraceFile(path string) (*types.AuditTrace, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var tr types.AuditTrace
	if err := json.Unmarshal(raw, &tr); err != nil {
		return nil, err
	}
	return &tr, nil
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func writePrimaryOutput(out io.Writer, outPath, content string) error {
	if outPath == "" {
		_, err := io.WriteString(out, content)
		return err
	}
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(outPath, []byte(content), 0o644)
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		p := strings.TrimSpace(part)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func statsFilePath() (string, error) {
	if override := strings.TrimSpace(os.Getenv("LOAFTAP_STATS_PATH")); override != "" {
		return override, nil
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", herr
		}
		cfgDir = filepath.Join(home, ".config")
	}
	return filepath.Join(cfgDir, "loaftap", "stats.jsonl"), nil
}

func appendStatsEntry(entry types.StatsEntry) error {
	p, err := statsFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	line, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return err
}

func loadStatsEntries() ([]types.StatsEntry, error) {
	p, err := statsFilePath()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()

	var out []types.StatsEntry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var e types.StatsEntry
		if json.Unmarshal([]byte(line), &e) == nil {
			out = append(out, e)
		}
	}
	return out, sc.Err()
}

func traceToStats(cmd string, trace *types.AuditTrace) types.StatsEntry {
	e := types.StatsEntry{
		Timestamp: time.Now().UTC(),
		Command:   cmd,
	}
	if trace == nil {
		return e
	}
	e.TargetURL = trace.TargetURL
	e.Mode = trace.Mode
	e.DurationMs = trace.Timing.TotalMs
	e.LoAFBlockingMs = trace.Metrics.TotalBlockingMs
	e.DeadBytesFound = trace.Metrics.UnusedJSBytes + trace.Metrics.UnusedCSSBytes
	if trace.Prune != nil {
		e.PruneBytesSaved = int64(trace.Prune.TotalSavedBytes)
	}
	if trace.Quarantine != nil {
		e.UnauthorizedHosts = len(trace.Quarantine.UnauthorizedHosts)
	}
	return e
}

type boolFlag interface {
	IsBoolFlag() bool
}

// parseFlagsPermissive reorders flags ahead of positional arguments so both
// `loaftap audit https://site --cdp` and `loaftap audit --url https://site --cdp` work.
func parseFlagsPermissive(fs *flag.FlagSet, args []string) error {
	isBool := make(map[string]bool)
	fs.VisitAll(func(f *flag.Flag) {
		if bf, ok := f.Value.(boolFlag); ok && bf.IsBoolFlag() {
			isBool[f.Name] = true
		}
	})
	var flagArgs, posArgs []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			posArgs = append(posArgs, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			name := strings.TrimLeft(a, "-")
			hasEq := strings.Contains(name, "=")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				name = name[:eq]
			}
			flagArgs = append(flagArgs, a)
			if !hasEq && !isBool[name] && i+1 < len(args) {
				i++
				flagArgs = append(flagArgs, args[i])
			}
		} else {
			posArgs = append(posArgs, a)
		}
	}
	return fs.Parse(append(flagArgs, posArgs...))
}

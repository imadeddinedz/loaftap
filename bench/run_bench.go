// Command run_bench measures LoafTap Tier-1 static latency, Tier-2 Chromium CDP
// capture latency, process RSS memory, and noisy-CPU Mann-Whitney U + Cliff's
// delta false-positive resistance against deterministic loopback fixtures.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/imadeddinedz/loaftap/internal/analysis"
	"github.com/imadeddinedz/loaftap/internal/capture"
	"github.com/imadeddinedz/loaftap/internal/platform"
	"github.com/imadeddinedz/loaftap/internal/report"
	"github.com/imadeddinedz/loaftap/internal/sourcemap"
	"github.com/imadeddinedz/loaftap/internal/static"
	"github.com/imadeddinedz/loaftap/internal/types"
	"github.com/imadeddinedz/loaftap/testdata/fixtures"
)

type tier1Summary struct {
	Iterations int     `json:"iterations"`
	MedianMs   float64 `json:"medianMs"`
	MADMs      float64 `json:"madMs"`
	P95Ms      float64 `json:"p95Ms"`
	MinMs      float64 `json:"minMs"`
	MaxMs      float64 `json:"maxMs"`
	RSSBytes   uint64  `json:"rssBytes"`
}

type tier2Summary struct {
	Available       bool    `json:"available"`
	BrowserPath     string  `json:"browserPath,omitempty"`
	BrowserVersion  string  `json:"browserVersion,omitempty"`
	Iterations      int     `json:"iterations"`
	MedianStaticMs  float64 `json:"medianStaticMs"`
	MedianCaptureMs float64 `json:"medianCaptureMs"`
	MedianTotalMs   float64 `json:"medianTotalMs"`
	LoAFCount       int     `json:"loafCount"`
	TotalBlockingMs float64 `json:"totalBlockingMs"`
	UnusedCSSBytes  int64   `json:"unusedCssBytes"`
	RSSBytes        uint64  `json:"rssBytes"`
	SkipReason      string  `json:"skipReason,omitempty"`
}

type noiseResistanceSummary struct {
	Trials              int     `json:"trials"`
	SamplesPerArm       int     `json:"samplesPerArm"`
	Seed                int64   `json:"seed"`
	NaiveMeanFPRPct     float64 `json:"naiveMeanFprPct"`
	LoafTapAA_FPRPct    float64 `json:"loaftapAaFprPct"`
	LoafTapAB_TPRPct    float64 `json:"loaftapAbTprPct"`
	MeanPValueAA        float64 `json:"meanPValueAa"`
	MedianAbsCliffsAA   float64 `json:"medianAbsCliffsAa"`
	MedianAbsCliffsAB   float64 `json:"medianAbsCliffsAb"`
	RegressionInjectedMs float64 `json:"regressionInjectedMs"`
}

type benchReport struct {
	Timestamp       time.Time              `json:"timestamp"`
	GOOS            string                 `json:"goos"`
	GOARCH          string                 `json:"goarch"`
	NumCPU          int                    `json:"numCpu"`
	Tier1           tier1Summary           `json:"tier1"`
	Tier2           tier2Summary           `json:"tier2"`
	NoiseResistance noiseResistanceSummary `json:"noiseResistance"`
}

func main() {
	tier1Iters := flag.Int("tier1-iters", 25, "number of Tier-1 static audit iterations")
	tier2Iters := flag.Int("tier2-iters", 3, "number of Tier-2 Chromium CDP capture iterations")
	noiseTrials := flag.Int("noise-trials", 100, "number of noisy-CPU Monte Carlo trials")
	samplesPerArm := flag.Int("noise-samples", 7, "samples per arm in noisy-CPU Mann-Whitney U benchmark")
	skipCDP := flag.Bool("skip-cdp", false, "skip Tier-2 Chromium CDP benchmark")
	asJSON := flag.Bool("json", false, "emit JSON report to stdout")
	outPath := flag.String("out", "", "optional path to write JSON benchmark artifact")
	emitAssetsDir := flag.String("emit-assets", "", "optional directory to emit verified SVG/diff/terminal sample artifacts")
	flag.Parse()

	suite, err := fixtures.NewSuite()
	if err != nil {
		fmt.Fprintf(os.Stderr, "start fixture suite: %v\n", err)
		os.Exit(1)
	}
	defer suite.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	t1, err := runTier1Bench(ctx, suite.BloatedURL(), *tier1Iters)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tier-1 benchmark failed: %v\n", err)
		os.Exit(1)
	}

	t2 := runTier2Bench(ctx, suite, *tier2Iters, *skipCDP, *emitAssetsDir)
	noise := runNoiseResistanceBench(*noiseTrials, *samplesPerArm, 20261204)

	rep := benchReport{
		Timestamp:       time.Now().UTC(),
		GOOS:            runtime.GOOS,
		GOARCH:          runtime.GOARCH,
		NumCPU:          runtime.NumCPU(),
		Tier1:           t1,
		Tier2:           t2,
		NoiseResistance: noise,
	}

	if *outPath != "" {
		raw, _ := json.MarshalIndent(rep, "", "  ")
		if err := os.WriteFile(*outPath, raw, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", *outPath, err)
			os.Exit(1)
		}
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
		return
	}

	printHumanReport(rep)
}

func runTier1Bench(ctx context.Context, targetURL string, iters int) (tier1Summary, error) {
	if iters < 1 {
		iters = 1
	}
	// Warm up HTTP connection pool once before timing.
	if _, _, err := static.Audit(ctx, targetURL, nil); err != nil {
		return tier1Summary{}, err
	}

	durs := make([]float64, 0, iters)
	minMs := math.MaxFloat64
	var maxMs float64
	for i := 0; i < iters; i++ {
		t0 := time.Now()
		if _, _, err := static.Audit(ctx, targetURL, nil); err != nil {
			return tier1Summary{}, err
		}
		ms := float64(time.Since(t0).Microseconds()) / 1000.0
		durs = append(durs, ms)
		if ms < minMs {
			minMs = ms
		}
		if ms > maxMs {
			maxMs = ms
		}
	}

	med, mad := analysis.MedianMAD(durs)
	sorted := append([]float64(nil), durs...)
	sort.Float64s(sorted)
	p95Idx := int(math.Ceil(0.95*float64(len(sorted)))) - 1
	if p95Idx < 0 {
		p95Idx = 0
	}
	if p95Idx >= len(sorted) {
		p95Idx = len(sorted) - 1
	}

	return tier1Summary{
		Iterations: iters,
		MedianMs:   round2(med),
		MADMs:      round2(mad),
		P95Ms:      round2(sorted[p95Idx]),
		MinMs:      round2(minMs),
		MaxMs:      round2(maxMs),
		RSSBytes:   readSelfRSSBytes(),
	}, nil
}

func runTier2Bench(ctx context.Context, suite *fixtures.Suite, iters int, skip bool, assetsDir string) tier2Summary {
	targetURL := suite.BloatedURL()
	if skip {
		return tier2Summary{Available: false, SkipReason: "disabled via --skip-cdp"}
	}
	bin, err := platform.FindBrowser("")
	if err != nil {
		return tier2Summary{Available: false, SkipReason: err.Error()}
	}
	if iters < 1 {
		iters = 1
	}

	cfg := types.AuditConfig{
		TargetURL:         targetURL,
		CDP:               true,
		BrowserPath:       bin,
		Iterations:        1,
		Width:             1280,
		Height:            800,
		TimeoutMs:         35000,
		SettleMs:          450,
		Quarantine:        assetsDir != "",
		Prune:             assetsDir != "",
		ResolveSourceMaps: true,
		Allowed3PHosts:    []string{suite.Vendor3PHost()},
		Journey: []types.JourneyStep{
			{Action: "click", Selector: "#checkout-btn", WaitMs: 220},
		},
	}

	var staticMs, capMs, totalMs []float64
	var lastTrace *types.AuditTrace
	var lastHAR map[string]types.HARSnapshot
	for i := 0; i < iters; i++ {
		tr, har, err := capture.RunMultiIteration(ctx, cfg)
		if err != nil {
			return tier2Summary{
				Available:   false,
				BrowserPath: filepath.Base(bin),
				SkipReason:  fmt.Sprintf("cdp run failed: %v", err),
			}
		}
		lastTrace = tr
		if har != nil {
			lastHAR = har
		}
		staticMs = append(staticMs, float64(tr.Timing.StaticMs))
		capMs = append(capMs, float64(tr.Timing.CaptureMs))
		totalMs = append(totalMs, float64(tr.Timing.TotalMs))
	}

	if assetsDir != "" && lastTrace != nil {
		resolver := sourcemap.NewResolver(platform.HTTPClient(), 10*1024*1024)
		for _, entry := range lastTrace.LoAFEntries {
			for _, sc := range entry.Scripts {
				if snap, ok := lastHAR[sc.SourceURL]; ok && len(snap.Body) > 0 {
					resolver.FetchAndLoad(ctx, sc.SourceURL, "", string(snap.Body))
				} else if sc.SourceURL != "" {
					resolver.FetchAndLoad(ctx, sc.SourceURL, "", "")
				}
			}
		}
		analysis.EnrichTrace(lastTrace, suite.BaseOrigin(), resolver.LookupCharPos)
		if tr1p, _, qerr := capture.RunSingleCDP(ctx, cfg, true, lastHAR); qerr == nil {
			analysis.EnrichTrace(tr1p, suite.BaseOrigin(), resolver.LookupCharPos)
			onePS := []types.IterationMetrics{{
				Iteration: 1, Mode: "1p_only", LCPMs: tr1p.Metrics.LCPMs,
				TotalBlockingMs: tr1p.Metrics.TotalBlockingMs, LoAFCount: tr1p.Metrics.LoAFCount, TransferBytes: tr1p.Metrics.TransferBytes,
			}}
			lastTrace.Quarantine = analysis.BuildQuarantine(cfg.Allowed3PHosts, onePS, lastTrace.IterationSamples, tr1p.OriginLedger, lastTrace.OriginLedger, len(lastHAR))
		}
		initPrune := analysis.PruneUnusedCSS(lastTrace.CSSCoverage, types.LayoutInvariantReport{Verified: true})
		if len(initPrune.PrunedOverrides) > 0 {
			if layoutRep, perr := capture.RunShadowVerify(ctx, targetURL, initPrune.PrunedOverrides, lastHAR, cfg.Journey); perr == nil {
				lastTrace.Prune = analysis.PruneUnusedCSS(lastTrace.CSSCoverage, layoutRep)
			}
		}
		_ = os.MkdirAll(assetsDir, 0o755)
		_ = os.WriteFile(filepath.Join(assetsDir, "flamegraph-sample.svg"), []byte(report.RenderFlamegraphSVG(lastTrace)), 0o644)
		_ = os.WriteFile(filepath.Join(assetsDir, "origin-dag-sample.svg"), []byte(report.RenderOriginDAGSVG(lastTrace)), 0o644)
		_ = os.WriteFile(filepath.Join(assetsDir, "demo-terminal.txt"), []byte(report.RenderTerminal(lastTrace, true)), 0o644)
		_ = os.WriteFile(filepath.Join(assetsDir, "demo-markdown.md"), []byte(report.RenderAuditMarkdown(lastTrace)), 0o644)
		if lastTrace.Prune != nil {
			_ = os.WriteFile(filepath.Join(assetsDir, "prune-sample.diff"), []byte(lastTrace.Prune.UnifiedDiff), 0o644)
		}
	}

	out := tier2Summary{
		Available:       true,
		BrowserPath:     filepath.Base(bin),
		Iterations:      iters,
		MedianStaticMs:  round2(analysis.Median(staticMs)),
		MedianCaptureMs: round2(analysis.Median(capMs)),
		MedianTotalMs:   round2(analysis.Median(totalMs)),
		RSSBytes:        readSelfRSSBytes(),
	}
	if lastTrace != nil {
		out.BrowserVersion = lastTrace.ChromiumVersion
		out.LoAFCount = lastTrace.Metrics.LoAFCount
		out.TotalBlockingMs = round2(lastTrace.Metrics.TotalBlockingMs)
		out.UnusedCSSBytes = lastTrace.Metrics.UnusedCSSBytes
		if lastTrace.Timing.RSSBytes > out.RSSBytes {
			out.RSSBytes = lastTrace.Timing.RSSBytes
		}
	}
	return out
}

// runNoiseResistanceBench compares naive mean-drift gating against LoafTap's
// Mann-Whitney U + Cliff's delta gate under skewed noisy-CPU CI runner jitter.
func runNoiseResistanceBench(trials, samplesPerArm int, seed int64) noiseResistanceSummary {
	if trials < 1 {
		trials = 1
	}
	if samplesPerArm < 4 {
		samplesPerArm = 4
	}
	rng := rand.New(rand.NewSource(seed))
	thresh := types.DiffThresholds{
		Alpha:              0.05,
		MinCliffsDelta:     0.33,
		MaxBlockingDeltaMs: 15,
	}

	const injectedShiftMs = 60.0
	var naiveFP, loaftapFP, loaftapTP int
	var pValuesAA, cliffsAA, cliffsAB []float64

	sampleNoisyBlocking := func(shift float64) float64 {
		// Base log-normal CPU jitter (~42ms median) + 15% scheduler spike (+40..130ms)
		base := 42.0 * math.Exp(0.22*rng.NormFloat64())
		if rng.Float64() < 0.15 {
			base += 40.0 + rng.Float64()*90.0
		}
		return base + shift
	}

	makeTrace := func(url string, vals []float64) *types.AuditTrace {
		samples := make([]types.IterationMetrics, len(vals))
		for i, v := range vals {
			samples[i] = types.IterationMetrics{
				Iteration:       i + 1,
				Mode:            "default",
				TotalBlockingMs: v,
				LCPMs:           900 + v,
			}
		}
		return &types.AuditTrace{
			TargetURL:        url,
			Iterations:       len(vals),
			IterationSamples: samples,
			Metrics: types.SummaryMetrics{
				TotalBlockingMs: analysis.Median(vals),
				LCPMs:           900 + analysis.Median(vals),
			},
		}
	}

	for t := 0; t < trials; t++ {
		baseVals := make([]float64, samplesPerArm)
		prNullVals := make([]float64, samplesPerArm)
		prRegVals := make([]float64, samplesPerArm)
		for i := 0; i < samplesPerArm; i++ {
			baseVals[i] = sampleNoisyBlocking(0)
			prNullVals[i] = sampleNoisyBlocking(0)
			prRegVals[i] = sampleNoisyBlocking(injectedShiftMs)
		}

		// Naive mean gate: fail if PR mean exceeds base mean by > 15ms.
		if mean(prNullVals)-mean(baseVals) > 15.0 {
			naiveFP++
		}

		baseTrace := makeTrace("http://127.0.0.1/base", baseVals)
		nullTrace := makeTrace("http://127.0.0.1/pr-null", prNullVals)
		regTrace := makeTrace("http://127.0.0.1/pr-reg", prRegVals)

		aaRep := analysis.CompareTraces(baseTrace, nullTrace, thresh)
		if !aaRep.Passed {
			loaftapFP++
		}
		for _, c := range aaRep.Comparisons {
			if c.Name == "total_blocking_ms" {
				pValuesAA = append(pValuesAA, c.PValue)
				cliffsAA = append(cliffsAA, math.Abs(c.CliffsDelta))
			}
		}

		abRep := analysis.CompareTraces(baseTrace, regTrace, thresh)
		if !abRep.Passed {
			loaftapTP++
		}
		for _, c := range abRep.Comparisons {
			if c.Name == "total_blocking_ms" {
				cliffsAB = append(cliffsAB, math.Abs(c.CliffsDelta))
			}
		}
	}

	return noiseResistanceSummary{
		Trials:               trials,
		SamplesPerArm:        samplesPerArm,
		Seed:                 seed,
		NaiveMeanFPRPct:      round2(float64(naiveFP) / float64(trials) * 100.0),
		LoafTapAA_FPRPct:     round2(float64(loaftapFP) / float64(trials) * 100.0),
		LoafTapAB_TPRPct:     round2(float64(loaftapTP) / float64(trials) * 100.0),
		MeanPValueAA:         round2(mean(pValuesAA)),
		MedianAbsCliffsAA:    round2(analysis.Median(cliffsAA)),
		MedianAbsCliffsAB:    round2(analysis.Median(cliffsAB)),
		RegressionInjectedMs: injectedShiftMs,
	}
}

func readSelfRSSBytes() uint64 {
	raw, err := os.ReadFile("/proc/self/status")
	if err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "VmRSS:") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					if kb, perr := strconv.ParseUint(fields[1], 10, 64); perr == nil {
						return kb * 1024
					}
				}
			}
		}
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return ms.Sys
}

func mean(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	return sum / float64(len(vals))
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func printHumanReport(rep benchReport) {
	fmt.Printf("LoafTap Benchmark Report (%s/%s, %d CPUs)\n", rep.GOOS, rep.GOARCH, rep.NumCPU)
	fmt.Printf("------------------------------------------------------------\n")
	fmt.Printf("Tier-1 Static Audit (%d iters): median=%.2fms mad=%.2fms p95=%.2fms rss=%.2fMiB\n",
		rep.Tier1.Iterations, rep.Tier1.MedianMs, rep.Tier1.MADMs, rep.Tier1.P95Ms,
		float64(rep.Tier1.RSSBytes)/(1024*1024))
	if rep.Tier2.Available {
		fmt.Printf("Tier-2 Chromium CDP (%d iters, %s): median=%.2fms (capture=%.2fms static=%.2fms) loaves=%d blocking=%.2fms unusedCSS=%dB rss=%.2fMiB\n",
			rep.Tier2.Iterations, rep.Tier2.BrowserVersion, rep.Tier2.MedianTotalMs,
			rep.Tier2.MedianCaptureMs, rep.Tier2.MedianStaticMs,
			rep.Tier2.LoAFCount, rep.Tier2.TotalBlockingMs, rep.Tier2.UnusedCSSBytes,
			float64(rep.Tier2.RSSBytes)/(1024*1024))
	} else {
		fmt.Printf("Tier-2 Chromium CDP: skipped (%s)\n", rep.Tier2.SkipReason)
	}
	fmt.Printf("Noisy-CPU Mann-Whitney U (%d trials, n=%d/arm, +%.0fms AB shift):\n",
		rep.NoiseResistance.Trials, rep.NoiseResistance.SamplesPerArm, rep.NoiseResistance.RegressionInjectedMs)
	fmt.Printf("  Naive >15ms mean drift A/A false-positive rate : %.2f%%\n", rep.NoiseResistance.NaiveMeanFPRPct)
	fmt.Printf("  LoafTap MWU+Cliff (p<0.05 & |d|>=0.33) A/A FPR  : %.2f%% (median |d|=%.2f)\n",
		rep.NoiseResistance.LoafTapAA_FPRPct, rep.NoiseResistance.MedianAbsCliffsAA)
	fmt.Printf("  LoafTap MWU+Cliff (+%.0fms shift) A/B TPR       : %.2f%% (median |d|=%.2f)\n",
		rep.NoiseResistance.RegressionInjectedMs, rep.NoiseResistance.LoafTapAB_TPRPct, rep.NoiseResistance.MedianAbsCliffsAB)
}

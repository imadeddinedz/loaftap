package analysis

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

type metricExtractor struct {
	name          string
	unit          string
	higherIsWorse bool
	fromSample    func(types.IterationMetrics) float64
	fromSummary   func(types.SummaryMetrics) float64
}

var diffMetricExtractors = []metricExtractor{
	{
		name: "ttfb_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.TTFBMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.TTFBMs },
	},
	{
		name: "fcp_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.FCPMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.FCPMs },
	},
	{
		name: "lcp_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.LCPMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.LCPMs },
	},
	{
		name: "cls", unit: "", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.CLS },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.CLS },
	},
	{
		name: "inp_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.INPMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.INPMs },
	},
	{
		name: "loaf_count", unit: "count", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return float64(s.LoAFCount) },
		fromSummary: func(m types.SummaryMetrics) float64 { return float64(m.LoAFCount) },
	},
	{
		name: "total_loaf_duration_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.TotalLoAFDurationMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.TotalLoAFDurationMs },
	},
	{
		name: "total_blocking_ms", unit: "ms", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return s.TotalBlockingMs },
		fromSummary: func(m types.SummaryMetrics) float64 { return m.TotalBlockingMs },
	},
	{
		name: "transfer_bytes", unit: "bytes", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return float64(s.TransferBytes) },
		fromSummary: func(m types.SummaryMetrics) float64 { return float64(m.TransferBytes) },
	},
	{
		name: "unused_js_bytes", unit: "bytes", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return float64(s.UnusedJSBytes) },
		fromSummary: func(m types.SummaryMetrics) float64 { return float64(m.UnusedJSBytes) },
	},
	{
		name: "unused_css_bytes", unit: "bytes", higherIsWorse: true,
		fromSample:  func(s types.IterationMetrics) float64 { return float64(s.UnusedCSSBytes) },
		fromSummary: func(m types.SummaryMetrics) float64 { return float64(m.UnusedCSSBytes) },
	},
}

func extractMetricSeries(trace *types.AuditTrace, ext metricExtractor) []float64 {
	if trace == nil {
		return nil
	}
	if len(trace.IterationSamples) > 0 {
		out := make([]float64, len(trace.IterationSamples))
		for i, s := range trace.IterationSamples {
			out[i] = ext.fromSample(s)
		}
		return out
	}
	return []float64{ext.fromSummary(trace.Metrics)}
}

func collectTrace3PHosts(trace *types.AuditTrace) []string {
	if trace == nil {
		return nil
	}
	onePHosts := make(map[string]struct{})
	if ph := normalizeHost(trace.TargetURL); ph != "" {
		onePHosts[ph] = struct{}{}
	}
	for _, o := range trace.OriginLedger {
		if o.Category == "1p" {
			if h := normalizeHost(o.Host); h != "" {
				onePHosts[h] = struct{}{}
			}
		}
	}

	hostSet := make(map[string]struct{})
	addIf3P := func(rawHost, cat string) {
		h := normalizeHost(rawHost)
		if h == "" {
			return
		}
		if cat == "1p" {
			return
		}
		if cat == "3p" {
			hostSet[h] = struct{}{}
			return
		}
		if _, is1P := onePHosts[h]; !is1P {
			hostSet[h] = struct{}{}
		}
	}

	for _, o := range trace.OriginLedger {
		addIf3P(o.Host, o.Category)
		for _, ih := range o.InitiatedHosts {
			addIf3P(ih, "")
		}
	}
	for _, t := range trace.Transfers {
		if t.Category == "3p" {
			h := normalizeHost(t.Host)
			if h == "" {
				h = normalizeHost(t.URL)
			}
			addIf3P(h, t.Category)
		}
	}
	for _, entry := range trace.LoAFEntries {
		for _, sc := range entry.Scripts {
			if sc.Category == "3p" {
				addIf3P(normalizeHost(sc.SourceURL), sc.Category)
			}
		}
	}

	out := make([]string, 0, len(hostSet))
	for h := range hostSet {
		out = append(out, h)
	}
	sort.Strings(out)
	return out
}

func computeOriginDeltas(base, pr *types.AuditTrace) []types.OriginDelta {
	baseMap := make(map[string]types.OriginSummary)
	if base != nil {
		for _, o := range base.OriginLedger {
			baseMap[o.Origin] = o
		}
	}
	prMap := make(map[string]types.OriginSummary)
	if pr != nil {
		for _, o := range pr.OriginLedger {
			prMap[o.Origin] = o
		}
	}

	originSet := make(map[string]struct{}, len(baseMap)+len(prMap))
	for k := range baseMap {
		originSet[k] = struct{}{}
	}
	for k := range prMap {
		originSet[k] = struct{}{}
	}

	deltas := make([]types.OriginDelta, 0, len(originSet))
	for origin := range originSet {
		b, hasB := baseMap[origin]
		p, hasP := prMap[origin]

		cat := p.Category
		if cat == "" {
			cat = b.Category
		}

		blkDelta := p.LoAFBlockingMs - b.LoAFBlockingMs
		bytesDelta := p.TransferBytes - b.TransferBytes

		var status string
		switch {
		case !hasB && hasP:
			status = "added"
		case hasB && !hasP:
			status = "removed"
		case blkDelta > 10 || bytesDelta > 10*1024:
			status = "regressed"
		case blkDelta < -10 || bytesDelta < -10*1024:
			status = "improved"
		default:
			status = "unchanged"
		}

		deltas = append(deltas, types.OriginDelta{
			Origin:          origin,
			Category:        cat,
			BaseBlockingMs:  b.LoAFBlockingMs,
			PRBlockingMs:    p.LoAFBlockingMs,
			BlockingDeltaMs: blkDelta,
			BaseBytes:       b.TransferBytes,
			PRBytes:         p.TransferBytes,
			BytesDelta:      bytesDelta,
			Status:          status,
		})
	}

	sort.Slice(deltas, func(i, j int) bool {
		ai := math.Abs(deltas[i].BlockingDeltaMs)
		aj := math.Abs(deltas[j].BlockingDeltaMs)
		if ai != aj {
			return ai > aj
		}
		bi := deltas[i].BytesDelta
		if bi < 0 {
			bi = -bi
		}
		bj := deltas[j].BytesDelta
		if bj < 0 {
			bj = -bj
		}
		if bi != bj {
			return bi > bj
		}
		return deltas[i].Origin < deltas[j].Origin
	})
	return deltas
}

// CompareTraces performs non-parametric Mann-Whitney U + Cliff's delta comparison
// across base and PR traces, tracks origin deltas and third-party transitive host drift,
// and evaluates CI pass/fail gates against thresh.
func CompareTraces(base, pr *types.AuditTrace, thresh types.DiffThresholds) *types.DiffReport {
	if thresh.Alpha <= 0 {
		thresh.Alpha = defaultAlpha
	}
	if thresh.MinCliffsDelta <= 0 {
		thresh.MinCliffsDelta = defaultMinCliffsDelta
	}

	report := &types.DiffReport{
		Thresholds: thresh,
	}
	if base != nil {
		report.BaseURL = base.TargetURL
		report.BaseIterations = len(base.IterationSamples)
		if report.BaseIterations == 0 {
			report.BaseIterations = base.Iterations
		}
	}
	if pr != nil {
		report.PRURL = pr.TargetURL
		report.PRIterations = len(pr.IterationSamples)
		if report.PRIterations == 0 {
			report.PRIterations = pr.Iterations
		}
	}

	lowSampleMode := (base == nil || len(base.IterationSamples) < 4) || (pr == nil || len(pr.IterationSamples) < 4)

	comparisons := make([]types.MetricComparison, 0, len(diffMetricExtractors))
	for _, ext := range diffMetricExtractors {
		bVals := extractMetricSeries(base, ext)
		pVals := extractMetricSeries(pr, ext)
		comp := compareMetricSamples(
			ext.name,
			ext.unit,
			ext.higherIsWorse,
			bVals,
			pVals,
			thresh.Alpha,
			thresh.MinCliffsDelta,
		)
		comparisons = append(comparisons, comp)

		var capLimit float64
		hasCap := false
		switch ext.name {
		case "total_blocking_ms":
			if thresh.MaxBlockingDeltaMs > 0 {
				capLimit = thresh.MaxBlockingDeltaMs
				hasCap = true
			}
		case "lcp_ms":
			if thresh.MaxLCPDeltaMs > 0 {
				capLimit = thresh.MaxLCPDeltaMs
				hasCap = true
			}
		case "cls":
			if thresh.MaxCLSDelta > 0 {
				capLimit = thresh.MaxCLSDelta
				hasCap = true
			}
		}

		if hasCap {
			if comp.Delta > capLimit && (comp.Significant || lowSampleMode) {
				report.FailureReasons = append(report.FailureReasons, fmt.Sprintf(
					"%s regressed by +%.2f%s (cap %.2f%s, p=%.4f, cliff=%.2f)",
					comp.Name, comp.Delta, comp.Unit, capLimit, comp.Unit, comp.PValue, comp.CliffsDelta,
				))
			}
		} else if comp.Regressed {
			report.FailureReasons = append(report.FailureReasons, fmt.Sprintf(
				"%s statistically regressed by +%.2f%s (p=%.4f, cliff=%.2f [%s])",
				comp.Name, comp.Delta, comp.Unit, comp.PValue, comp.CliffsDelta, comp.Magnitude,
			))
		}
	}
	report.Comparisons = comparisons
	report.OriginDeltas = computeOriginDeltas(base, pr)

	base3P := collectTrace3PHosts(base)
	pr3P := collectTrace3PHosts(pr)
	added, removed, unauthorized := DiffTransitiveHosts(base3P, pr3P, thresh.Allowed3PHosts)
	report.TransitiveHostsAdded = added
	report.TransitiveHostsRemoved = removed

	if len(thresh.Allowed3PHosts) > 0 {
		report.UnauthorizedHosts = unauthorized
		if thresh.FailOn3PDrift && len(unauthorized) > 0 {
			report.FailureReasons = append(report.FailureReasons, fmt.Sprintf(
				"unauthorized third-party host(s) detected: %s",
				strings.Join(unauthorized, ", "),
			))
		}
	} else if thresh.FailOn3PDrift && len(added) > 0 {
		report.UnauthorizedHosts = added
		report.FailureReasons = append(report.FailureReasons, fmt.Sprintf(
			"new third-party host drift detected: %s",
			strings.Join(added, ", "),
		))
	}

	report.Passed = len(report.FailureReasons) == 0
	return report
}

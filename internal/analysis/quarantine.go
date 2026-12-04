package analysis

import (
	"math"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

const (
	defaultAlpha          = 0.05
	defaultMinCliffsDelta = 0.33
)

// compareMetricSamples computes median/MAD, Mann-Whitney U, Cliff's delta,
// significance, regression, and improvement flags for one metric between base and pr.
func compareMetricSamples(
	name, unit string,
	higherIsWorse bool,
	baseVals, prVals []float64,
	alpha, minCliffsDelta float64,
) types.MetricComparison {
	if alpha <= 0 {
		alpha = defaultAlpha
	}
	if minCliffsDelta <= 0 {
		minCliffsDelta = defaultMinCliffsDelta
	}

	baseMed, baseMAD := MedianMAD(baseVals)
	prMed, prMAD := MedianMAD(prVals)
	delta := prMed - baseMed

	var deltaPct float64
	if baseMed != 0 {
		deltaPct = (delta / baseMed) * 100.0
	} else if prMed != 0 {
		deltaPct = 100.0
	}

	// Pass (prVals, baseVals) so positive CliffsDelta aligns with positive Delta (PR > Base).
	u, pVal, cliffs := MannWhitneyU(prVals, baseVals)
	mag := CliffMagnitude(cliffs)
	sig := len(baseVals) > 0 && len(prVals) > 0 && pVal < alpha && math.Abs(cliffs) >= minCliffsDelta

	var regressed, improved bool
	if sig {
		if higherIsWorse {
			regressed = delta > 0
			improved = delta < 0
		} else {
			regressed = delta < 0
			improved = delta > 0
		}
	}

	return types.MetricComparison{
		Name:          name,
		Unit:          unit,
		HigherIsWorse: higherIsWorse,
		BaseMedian:    baseMed,
		PRMedian:      prMed,
		BaseMAD:       baseMAD,
		PRMAD:         prMAD,
		Delta:         delta,
		DeltaPct:      deltaPct,
		UStatistic:    u,
		PValue:        pVal,
		CliffsDelta:   cliffs,
		Magnitude:     mag,
		Significant:   sig,
		Regressed:     regressed,
		Improved:      improved,
	}
}

func supplementSummaryFromOrigins(m *types.SummaryMetrics, origins []types.OriginSummary) {
	if len(origins) == 0 {
		return
	}
	var totalJS, unusedJS, totalCSS, unusedCSS, transfer int64
	var reflows, loafCount int
	var loafDur, loafBlk float64
	for _, o := range origins {
		transfer += o.TransferBytes
		totalJS += o.TotalJSBytes
		unusedJS += o.UnusedJSBytes
		totalCSS += o.TotalCSSBytes
		unusedCSS += o.UnusedCSSBytes
		reflows += o.ReflowCount
		loafCount += o.LoAFCount
		loafDur += o.LoAFDurationMs
		loafBlk += o.LoAFBlockingMs
	}
	if m.TotalJSBytes == 0 {
		m.TotalJSBytes = totalJS
	}
	if m.UnusedJSBytes == 0 {
		m.UnusedJSBytes = unusedJS
	}
	if m.TotalCSSBytes == 0 {
		m.TotalCSSBytes = totalCSS
	}
	if m.UnusedCSSBytes == 0 {
		m.UnusedCSSBytes = unusedCSS
	}
	if m.ForcedReflowCount == 0 {
		m.ForcedReflowCount = reflows
	}
	if m.TransferBytes == 0 {
		m.TransferBytes = transfer
	}
	if m.LoAFCount == 0 {
		m.LoAFCount = loafCount
	}
	if m.TotalLoAFDurationMs == 0 {
		m.TotalLoAFDurationMs = loafDur
	}
	if m.TotalBlockingMs == 0 {
		m.TotalBlockingMs = loafBlk
	}
}

// BuildQuarantine constructs the 2-pass HAR-pinned A/B isolation scorecard
// comparing 1P-only runs against 1P+3P runs.
func BuildQuarantine(
	allowed3PHosts []string,
	onePSamples, threePSamples []types.IterationMetrics,
	onePOrigins, threePOrigins []types.OriginSummary,
	pinnedCount int,
) *types.QuarantineResult {
	normAllowed := make([]string, 0, len(allowed3PHosts))
	for _, h := range allowed3PHosts {
		p := strings.TrimSpace(strings.ToLower(h))
		if p != "" {
			normAllowed = append(normAllowed, p)
		}
	}

	onePHostSet := make(map[string]struct{})
	for _, o := range onePOrigins {
		if h := hostForAttribution(o.Host); h != "" && (o.Category == "" || o.Category == "1p") {
			onePHostSet[h] = struct{}{}
		}
	}
	for _, o := range threePOrigins {
		if o.Category == "1p" {
			if h := hostForAttribution(o.Host); h != "" {
				onePHostSet[h] = struct{}{}
			}
		}
	}

	observedSet := make(map[string]struct{})
	for _, o := range threePOrigins {
		if o.Category == "3p" {
			if h := hostForAttribution(o.Host); h != "" {
				observedSet[h] = struct{}{}
			}
		}
		for _, ih := range o.InitiatedHosts {
			h := hostForAttribution(ih)
			if h == "" {
				continue
			}
			if _, is1P := onePHostSet[h]; !is1P {
				observedSet[h] = struct{}{}
			}
		}
	}

	observed := make([]string, 0, len(observedSet))
	for h := range observedSet {
		observed = append(observed, h)
	}
	sort.Strings(observed)

	_, _, unauthorized := DiffTransitiveHosts(nil, observed, normAllowed)

	onePMetrics := summarizeIterations(onePSamples)
	supplementSummaryFromOrigins(&onePMetrics, onePOrigins)

	threePMetrics := summarizeIterations(threePSamples)
	supplementSummaryFromOrigins(&threePMetrics, threePOrigins)

	iters := len(onePSamples)
	if len(threePSamples) > 0 && (iters == 0 || len(threePSamples) < iters) {
		iters = len(threePSamples)
	}

	res := &types.QuarantineResult{
		Enabled:            true,
		IterationsPerArm:   iters,
		PinnedAssetCount:   pinnedCount,
		Allowed3PHosts:     normAllowed,
		Observed3PHosts:    observed,
		UnauthorizedHosts:  unauthorized,
		OnePOnly:           onePMetrics,
		With3P:             threePMetrics,
		LCPDeltaMs:         threePMetrics.LCPMs - onePMetrics.LCPMs,
		BlockingDeltaMs:    threePMetrics.TotalBlockingMs - onePMetrics.TotalBlockingMs,
		LoAFCountDelta:     threePMetrics.LoAFCount - onePMetrics.LoAFCount,
		TransferDeltaBytes: threePMetrics.TransferBytes - onePMetrics.TransferBytes,
	}

	if len(onePSamples) > 0 && len(threePSamples) > 0 {
		onePBlk := make([]float64, len(onePSamples))
		onePLCP := make([]float64, len(onePSamples))
		for i, s := range onePSamples {
			onePBlk[i] = s.TotalBlockingMs
			onePLCP[i] = s.LCPMs
		}
		threePBlk := make([]float64, len(threePSamples))
		threePLCP := make([]float64, len(threePSamples))
		for i, s := range threePSamples {
			threePBlk[i] = s.TotalBlockingMs
			threePLCP[i] = s.LCPMs
		}
		blkStat := compareMetricSamples("total_blocking_ms", "ms", true, onePBlk, threePBlk, defaultAlpha, defaultMinCliffsDelta)
		lcpStat := compareMetricSamples("lcp_ms", "ms", true, onePLCP, threePLCP, defaultAlpha, defaultMinCliffsDelta)
		res.BlockingStat = &blkStat
		res.LCPStat = &lcpStat
	}

	return res
}

// DiffTransitiveHosts computes sorted added, removed, and non-allowlisted
// (unauthorized) third-party hosts between baseHosts and prHosts.
func DiffTransitiveHosts(baseHosts, prHosts, allowlist []string) (added, removed, unauthorized []string) {
	baseSet := make(map[string]struct{}, len(baseHosts))
	for _, raw := range baseHosts {
		if h := hostForAttribution(raw); h != "" {
			baseSet[h] = struct{}{}
		}
	}

	prSet := make(map[string]struct{}, len(prHosts))
	for _, raw := range prHosts {
		if h := hostForAttribution(raw); h != "" {
			prSet[h] = struct{}{}
		}
	}

	for h := range prSet {
		if _, ok := baseSet[h]; !ok {
			added = append(added, h)
		}
		if !HostMatchesAllowlist(h, allowlist) {
			unauthorized = append(unauthorized, h)
		}
	}
	for h := range baseSet {
		if _, ok := prSet[h]; !ok {
			removed = append(removed, h)
		}
	}

	sort.Strings(added)
	sort.Strings(removed)
	sort.Strings(unauthorized)
	return added, removed, unauthorized
}

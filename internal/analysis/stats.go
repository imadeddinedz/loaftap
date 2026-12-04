// Package analysis provides non-parametric statistics, LoAF/reflow/network
// attribution, 1P vs 3P quarantine scoring, layout-verified CSS pruning,
// and trace-to-trace regression diffing.
package analysis

import (
	"math"
	"sort"
)

// finiteValues returns a copy of vals excluding NaN values.
func finiteValues(vals []float64) []float64 {
	out := make([]float64, 0, len(vals))
	for _, v := range vals {
		if !math.IsNaN(v) {
			out = append(out, v)
		}
	}
	return out
}

// Median returns the sample median of vals without mutating the input slice.
// Returns 0 for an empty slice.
func Median(vals []float64) float64 {
	clean := finiteValues(vals)
	n := len(clean)
	if n == 0 {
		return 0
	}
	sort.Float64s(clean)
	mid := n / 2
	if n%2 == 1 {
		return clean[mid]
	}
	return (clean[mid-1] + clean[mid]) / 2.0
}

// MedianMAD returns the sample median and raw median absolute deviation
// (median(|x_i - median(x)|)) without mutating the input slice.
// Returns (0, 0) for an empty slice.
func MedianMAD(vals []float64) (median, mad float64) {
	clean := finiteValues(vals)
	n := len(clean)
	if n == 0 {
		return 0, 0
	}
	median = Median(clean)
	devs := make([]float64, n)
	for i, v := range clean {
		devs[i] = math.Abs(v - median)
	}
	mad = Median(devs)
	return median, mad
}

type rankedObs struct {
	val   float64
	group int // 0 = a, 1 = b
}

// MannWhitneyU computes the two-sample Mann-Whitney U statistic, two-sided
// tie-corrected normal-approximation p-value (with continuity correction and
// exact edge handling), and Cliff's delta effect size (#(a > b) - #(a < b)) / (na * nb).
func MannWhitneyU(a, b []float64) (u, pValue, cliffsDelta float64) {
	ca := finiteValues(a)
	cb := finiteValues(b)
	n1 := len(ca)
	n2 := len(cb)
	if n1 == 0 || n2 == 0 {
		return 0, 1.0, 0
	}

	combined := make([]rankedObs, 0, n1+n2)
	for _, v := range ca {
		combined = append(combined, rankedObs{val: v, group: 0})
	}
	for _, v := range cb {
		combined = append(combined, rankedObs{val: v, group: 1})
	}

	sort.Slice(combined, func(i, j int) bool {
		return combined[i].val < combined[j].val
	})

	// Assign average 1-based ranks across tied runs and accumulate tie correction.
	var rankSumA float64
	var tieSum float64
	totalN := len(combined)
	for i := 0; i < totalN; {
		j := i + 1
		for j < totalN && combined[j].val == combined[i].val {
			j++
		}
		t := float64(j - i)
		if t > 1 {
			tieSum += t * (t*t - 1.0)
		}
		avgRank := (float64(i+1) + float64(j)) / 2.0
		for k := i; k < j; k++ {
			if combined[k].group == 0 {
				rankSumA += avgRank
			}
		}
		i = j
	}

	nf1 := float64(n1)
	nf2 := float64(n2)
	nProd := nf1 * nf2

	u1 := rankSumA - nf1*(nf1+1.0)/2.0
	// Clamp floating-point drift at boundaries.
	if u1 < 0 {
		u1 = 0
	} else if u1 > nProd {
		u1 = nProd
	}
	u2 := nProd - u1
	u = math.Min(u1, u2)

	cliffsDelta = (u1 - u2) / nProd
	if cliffsDelta > 1.0 {
		cliffsDelta = 1.0
	} else if cliffsDelta < -1.0 {
		cliffsDelta = -1.0
	}

	N := float64(totalN)
	if N <= 1 {
		return u, 1.0, cliffsDelta
	}

	// Tie-corrected variance of U under the null hypothesis.
	variance := (nProd / 12.0) * ((N + 1.0) - tieSum/(N*(N-1.0)))
	if variance <= 0 {
		// All observations are identical (or zero variance); no evidence against null.
		return u, 1.0, cliffsDelta
	}

	mu := nProd / 2.0
	diff := math.Abs(u - mu)
	if diff <= 0.5 {
		return u, 1.0, cliffsDelta
	}

	z := (diff - 0.5) / math.Sqrt(variance)
	pValue = math.Erfc(z / math.Sqrt2)
	if pValue < 0 {
		pValue = 0
	} else if pValue > 1 {
		pValue = 1
	}
	return u, pValue, cliffsDelta
}

// CliffMagnitude maps |cliffsDelta| to standard Romano et al. effect-size labels:
// negligible (<0.147), small (<0.33), medium (<0.474), large (>=0.474).
func CliffMagnitude(d float64) string {
	abs := math.Abs(d)
	switch {
	case abs < 0.147:
		return "negligible"
	case abs < 0.33:
		return "small"
	case abs < 0.474:
		return "medium"
	default:
		return "large"
	}
}

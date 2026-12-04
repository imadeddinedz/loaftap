// Package report renders loaftap audit traces and statistical diff reports
// into terminal tables, GitHub-flavored Markdown, SARIF 2.1.0 JSON, and dark-mode SVGs.
package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

const (
	ansiReset  = "\033[0m"
	ansiBold   = "\033[1m"
	ansiDim    = "\033[2m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiBlue   = "\033[34m"
	ansiCyan   = "\033[36m"
)

type styler struct {
	noColor bool
}

func (s styler) wrap(code, text string) string {
	if s.noColor || text == "" {
		return text
	}
	return code + text + ansiReset
}

func (s styler) bold(text string) string   { return s.wrap(ansiBold, text) }
func (s styler) dim(text string) string    { return s.wrap(ansiDim, text) }
func (s styler) red(text string) string    { return s.wrap(ansiRed, text) }
func (s styler) green(text string) string  { return s.wrap(ansiGreen, text) }
func (s styler) yellow(text string) string { return s.wrap(ansiYellow, text) }
func (s styler) cyan(text string) string   { return s.wrap(ansiCyan, text) }
func (s styler) blue(text string) string   { return s.wrap(ansiBlue, text) }

// RenderTerminal formats a human-readable terminal summary of an AuditTrace.
func RenderTerminal(trace *types.AuditTrace, noColor bool) string {
	if trace == nil {
		return "loaftap: no audit trace available\n"
	}
	st := styler{noColor: noColor}
	var b strings.Builder

	mode := trace.Mode
	if mode == "" {
		mode = "unknown"
	}
	ver := trace.Version
	if ver == "" {
		ver = "dev"
	}

	b.WriteString(st.bold(st.cyan("loaftap")))
	b.WriteString(fmt.Sprintf(" %s  %s\n", st.dim("v"+ver), st.bold(trace.TargetURL)))
	b.WriteString(fmt.Sprintf("Mode: %s | Iterations: %d | Viewport: %dx%d (mobile=%t) | Total: %s",
		st.bold(mode),
		maxInt(trace.Iterations, 1),
		trace.Viewport.Width,
		trace.Viewport.Height,
		trace.Viewport.Mobile,
		formatMs(float64(trace.Timing.TotalMs)),
	))
	if trace.ChromiumVersion != "" {
		b.WriteString(" | Browser: " + trace.ChromiumVersion)
	}
	b.WriteString("\n\n")

	// Core Metrics
	m := trace.Metrics
	b.WriteString(st.bold("Summary Metrics") + "\n")
	b.WriteString(strings.Repeat("-", 72) + "\n")
	writeKVRow(&b, "TTFB / FCP / LCP", fmt.Sprintf("%s / %s / %s", formatMs(m.TTFBMs), formatMs(m.FCPMs), formatMs(m.LCPMs)))
	if m.LCPElement != "" {
		writeKVRow(&b, "LCP Element", truncateStr(m.LCPElement, 52))
	}
	writeKVRow(&b, "CLS / INP", fmt.Sprintf("%.3f / %s", m.CLS, formatMs(m.INPMs)))
	loafLine := fmt.Sprintf("%d frames | total %s | blocking %s | p95 %s",
		m.LoAFCount, formatMs(m.TotalLoAFDurationMs), formatMs(m.TotalBlockingMs), formatMs(m.P95LoAFBlockingMs))
	if m.TotalBlockingMs >= 200 {
		loafLine = st.red(loafLine)
	} else if m.TotalBlockingMs > 50 {
		loafLine = st.yellow(loafLine)
	}
	writeKVRow(&b, "LoAF Stalls", loafLine)
	writeKVRow(&b, "Forced Reflows", fmt.Sprintf("%d", m.ForcedReflowCount))
	writeKVRow(&b, "DOM / JS Heap", fmt.Sprintf("%d nodes / %s", m.DOMNodes, formatBytes(m.JSHeapUsedBytes)))
	writeKVRow(&b, "Transfer", formatBytes(m.TransferBytes))
	writeKVRow(&b, "JS (Used/Unused)", fmt.Sprintf("%s total / %s unused", formatBytes(m.TotalJSBytes), formatBytes(m.UnusedJSBytes)))
	writeKVRow(&b, "CSS (Used/Unused)", fmt.Sprintf("%s total / %s unused", formatBytes(m.TotalCSSBytes), formatBytes(m.UnusedCSSBytes)))
	writeKVRow(&b, "Console Errors", fmt.Sprintf("%d", m.ConsoleErrors))
	b.WriteString("\n")

	// Static Audit
	if trace.StaticAudit != nil {
		sa := trace.StaticAudit
		b.WriteString(st.bold("Static HTML5 Audit") + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		writeKVRow(&b, "HTTP / HTML Size", fmt.Sprintf("%d / %s", sa.HTTPStatus, formatBytes(int64(sa.HTMLBytes))))
		writeKVRow(&b, "Blocking Head JS", fmt.Sprintf("%d (%d async/defer)", len(sa.BlockingHeadScripts), len(sa.AsyncDeferScripts)))
		writeKVRow(&b, "Blocking CSS", fmt.Sprintf("%d (%d preload hints)", len(sa.BlockingStylesheets), len(sa.PreloadHints)))
		writeKVRow(&b, "Missing img dims", fmt.Sprintf("%d", len(sa.MissingImgDimensions)))
		writeKVRow(&b, "Inline JS / CSS", fmt.Sprintf("%s / %s (JSON-LD: %d)", formatBytes(int64(sa.InlineScriptBytes)), formatBytes(int64(sa.InlineStyleBytes)), sa.JSONLDCount))
		if len(sa.VendorSignatures) > 0 {
			writeKVRow(&b, "Detected Vendors", strings.Join(sa.VendorSignatures, ", "))
		}
		if len(sa.ExternalOrigins) > 0 {
			writeKVRow(&b, "External Origins", fmt.Sprintf("%d (%s)", len(sa.ExternalOrigins), truncateStr(strings.Join(sa.ExternalOrigins, ", "), 46)))
		}
		b.WriteString("\n")
	}

	// Origin Ledger
	if len(trace.OriginLedger) > 0 {
		origins := sortedOrigins(trace.OriginLedger)
		b.WriteString(st.bold("Origin Attribution Ledger") + "\n")
		b.WriteString(fmt.Sprintf("%-28s %-4s %-16s %7s %9s %9s %6s\n",
			"ORIGIN", "CAT", "VENDOR", "XFER", "UNUSED_JS", "BLOCK_MS", "SHARE"))
		b.WriteString(strings.Repeat("-", 85) + "\n")
		for _, o := range origins {
			vendor := o.VendorName
			if vendor == "" {
				vendor = "-"
			}
			host := o.Host
			if host == "" {
				host = o.Origin
			}
			line := fmt.Sprintf("%-28s %-4s %-16s %7s %9s %9.1f %5.1f%%",
				truncateStr(host, 28),
				strings.ToUpper(o.Category),
				truncateStr(vendor, 16),
				formatBytes(o.TransferBytes),
				formatBytes(o.UnusedJSBytes),
				o.LoAFBlockingMs,
				o.ShareOfBlockingPct,
			)
			if o.Category == "3p" && o.LoAFBlockingMs > 50 {
				b.WriteString(st.yellow(line) + "\n")
			} else {
				b.WriteString(line + "\n")
			}
		}
		b.WriteString("\n")
	}

	// Top LoAF entries
	if len(trace.LoAFEntries) > 0 {
		entries := sortedLoAFEntries(trace.LoAFEntries)
		limit := minInt(len(entries), 8)
		b.WriteString(st.bold(fmt.Sprintf("Top Long Animation Frames (%d/%d)", limit, len(entries))) + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		for i := 0; i < limit; i++ {
			e := entries[i]
			trig := e.InteractionTrigger
			if trig == "" {
				trig = "frame"
			}
			b.WriteString(fmt.Sprintf("  #%d %s  dur=%s  blocking=%s  style+layout=%s  trigger=%s\n",
				i+1,
				st.dim("@"+formatMs(e.StartTimeMs)),
				formatMs(e.DurationMs),
				colorBlocking(st, e.BlockingDurationMs),
				formatMs(e.StyleAndLayoutMs),
				trig,
			))
			for j, sc := range e.Scripts {
				if j >= 3 {
					b.WriteString(st.dim(fmt.Sprintf("      ... +%d more scripts\n", len(e.Scripts)-3)))
					break
				}
				loc := formatScriptLocation(sc)
				b.WriteString(fmt.Sprintf("      - [%s] %s (%s) dur=%s",
					sc.Category, truncateStr(sc.Invoker, 36), loc, formatMs(sc.DurationMs)))
				if sc.ForcedStyleAndLayoutMs > 0 {
					b.WriteString(fmt.Sprintf(" reflow=%s", formatMs(sc.ForcedStyleAndLayoutMs)))
				}
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	// Quarantine Scorecard
	if trace.Quarantine != nil && trace.Quarantine.Enabled {
		q := trace.Quarantine
		b.WriteString(st.bold("3P Quarantine Scorecard (1P-Only vs 1P+3P)") + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		writeKVRow(&b, "Arms / Pinned", fmt.Sprintf("%d iterations/arm | %d pinned assets", q.IterationsPerArm, q.PinnedAssetCount))
		writeKVRow(&b, "1P-Only LCP / Block", fmt.Sprintf("%s / %s", formatMs(q.OnePOnly.LCPMs), formatMs(q.OnePOnly.TotalBlockingMs)))
		writeKVRow(&b, "1P+3P   LCP / Block", fmt.Sprintf("%s / %s", formatMs(q.With3P.LCPMs), formatMs(q.With3P.TotalBlockingMs)))
		writeKVRow(&b, "3P Tax Delta", fmt.Sprintf("LCP %+.1fms | Blocking %+.1fms | LoAF %+d | Transfer %+s",
			q.LCPDeltaMs, q.BlockingDeltaMs, q.LoAFCountDelta, formatSignedBytes(q.TransferDeltaBytes)))
		if q.BlockingStat != nil {
			writeKVRow(&b, "Blocking Stats", fmt.Sprintf("p=%.4f | Cliff's d=%.2f (%s) | sig=%t",
				q.BlockingStat.PValue, q.BlockingStat.CliffsDelta, q.BlockingStat.Magnitude, q.BlockingStat.Significant))
		}
		if len(q.UnauthorizedHosts) > 0 {
			writeKVRow(&b, "Unauthorized 3P", st.red(strings.Join(q.UnauthorizedHosts, ", ")))
		}
		b.WriteString("\n")
	}

	// Prune Summary
	if trace.Prune != nil && trace.Prune.Generated {
		p := trace.Prune
		b.WriteString(st.bold("Dead-Code Pruner") + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		inv := st.green("VERIFIED")
		if !p.LayoutInvariant.Verified {
			inv = st.red("FAILED")
		}
		writeKVRow(&b, "Layout Invariant", fmt.Sprintf("%s (elements=%d, maxBoxDelta=%.2fpx, styleMismatches=%d, consoleErrs=%d)",
			inv, p.LayoutInvariant.ElementsChecked, p.LayoutInvariant.MaxBoxDeltaPx, p.LayoutInvariant.StyleMismatches, p.LayoutInvariant.NewConsoleErrors))
		writeKVRow(&b, "Savings", fmt.Sprintf("%s across %d file(s), %d rules removed",
			formatBytes(int64(p.TotalSavedBytes)), p.FilesModified, p.RulesRemoved))
		for _, h := range p.Hunks {
			b.WriteString(fmt.Sprintf("  - %s (%s): %s -> %s (saved %s, removed %d rules)\n",
				h.FilePath, h.Kind, formatBytes(int64(h.OriginalBytes)), formatBytes(int64(h.PrunedBytes)), formatBytes(int64(h.SavedBytes)), h.RemovedRules))
		}
		b.WriteString("\n")
	}

	// Findings
	if len(trace.Findings) > 0 {
		findings := sortedFindings(trace.Findings)
		b.WriteString(st.bold(fmt.Sprintf("Findings (%d)", len(findings))) + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		for _, f := range findings {
			badge := severityBadge(st, f.Severity)
			b.WriteString(fmt.Sprintf("  %s [%s] %s\n", badge, f.RuleID, st.bold(f.Title)))
			b.WriteString(fmt.Sprintf("      %s\n", f.Detail))
			if f.SourceFile != "" || f.Origin != "" || f.ImpactMs > 0 || f.ImpactBytes > 0 {
				var meta []string
				if f.Origin != "" {
					meta = append(meta, "origin="+f.Origin)
				}
				if f.SourceFile != "" {
					loc := f.SourceFile
					if f.Line > 0 {
						loc = fmt.Sprintf("%s:%d", loc, f.Line)
						if f.Column > 0 {
							loc = fmt.Sprintf("%s:%d", loc, f.Column)
						}
					}
					meta = append(meta, "source="+loc)
				}
				if f.ImpactMs > 0 {
					meta = append(meta, "impact="+formatMs(f.ImpactMs))
				}
				if f.ImpactBytes > 0 {
					meta = append(meta, "waste="+formatBytes(f.ImpactBytes))
				}
				b.WriteString("      " + st.dim(strings.Join(meta, " | ")) + "\n")
			}
		}
	}

	return b.String()
}

// RenderDiffTerminal formats a statistical Base-vs-PR DiffReport for terminal output.
func RenderDiffTerminal(diff *types.DiffReport, noColor bool) string {
	if diff == nil {
		return "loaftap diff: no diff report available\n"
	}
	st := styler{noColor: noColor}
	var b strings.Builder

	status := st.green("PASS")
	if !diff.Passed {
		status = st.red("FAIL")
	}
	b.WriteString(fmt.Sprintf("%s  %s (%s n=%d vs %s n=%d)\n\n",
		st.bold("loaftap diff"),
		status,
		diff.BaseURL, diff.BaseIterations,
		diff.PRURL, diff.PRIterations,
	))

	if len(diff.FailureReasons) > 0 {
		b.WriteString(st.red(st.bold("Failure Reasons:")) + "\n")
		for _, r := range diff.FailureReasons {
			b.WriteString("  - " + st.red(r) + "\n")
		}
		b.WriteString("\n")
	}

	if len(diff.Comparisons) > 0 {
		b.WriteString(st.bold("Statistical Metric Comparisons") + "\n")
		b.WriteString(fmt.Sprintf("%-20s %12s %12s %11s %8s %13s %-10s\n",
			"METRIC", "BASE_MED", "PR_MED", "DELTA", "P_VAL", "CLIFFS_D", "STATUS"))
		b.WriteString(strings.Repeat("-", 92) + "\n")
		for _, c := range diff.Comparisons {
			statLabel := "unchanged"
			colorFn := func(s string) string { return s }
			if c.Regressed {
				statLabel = "REGRESSED"
				colorFn = st.red
			} else if c.Improved {
				statLabel = "IMPROVED"
				colorFn = st.green
			}
			line := fmt.Sprintf("%-20s %12s %12s %11s %8.4f %6.2f(%-4s) %-10s",
				truncateStr(c.Name, 20),
				formatMetricVal(c.BaseMedian, c.Unit),
				formatMetricVal(c.PRMedian, c.Unit),
				formatSignedMetricVal(c.Delta, c.Unit),
				c.PValue,
				c.CliffsDelta,
				truncateStr(c.Magnitude, 4),
				statLabel,
			)
			b.WriteString(colorFn(line) + "\n")
		}
		b.WriteString("\n")
	}

	if len(diff.OriginDeltas) > 0 {
		b.WriteString(st.bold("Origin Deltas") + "\n")
		b.WriteString(fmt.Sprintf("%-28s %-4s %10s %10s %10s %-10s\n",
			"ORIGIN", "CAT", "BASE_BLK", "PR_BLK", "BYTES_D", "STATUS"))
		b.WriteString(strings.Repeat("-", 78) + "\n")
		for _, od := range diff.OriginDeltas {
			b.WriteString(fmt.Sprintf("%-28s %-4s %9.1f %9.1f %10s %-10s\n",
				truncateStr(od.Origin, 28),
				strings.ToUpper(od.Category),
				od.BaseBlockingMs,
				od.PRBlockingMs,
				formatSignedBytes(od.BytesDelta),
				od.Status,
			))
		}
		b.WriteString("\n")
	}

	if len(diff.TransitiveHostsAdded) > 0 || len(diff.TransitiveHostsRemoved) > 0 || len(diff.UnauthorizedHosts) > 0 {
		b.WriteString(st.bold("Third-Party Host Drift") + "\n")
		b.WriteString(strings.Repeat("-", 72) + "\n")
		if len(diff.TransitiveHostsAdded) > 0 {
			writeKVRow(&b, "Added Hosts", st.yellow(strings.Join(diff.TransitiveHostsAdded, ", ")))
		}
		if len(diff.TransitiveHostsRemoved) > 0 {
			writeKVRow(&b, "Removed Hosts", st.green(strings.Join(diff.TransitiveHostsRemoved, ", ")))
		}
		if len(diff.UnauthorizedHosts) > 0 {
			writeKVRow(&b, "Unauthorized", st.red(strings.Join(diff.UnauthorizedHosts, ", ")))
		}
	}

	return b.String()
}

func writeKVRow(b *strings.Builder, key, val string) {
	b.WriteString(fmt.Sprintf("  %-20s %s\n", key+":", val))
}

func colorBlocking(st styler, ms float64) string {
	s := formatMs(ms)
	if ms >= 100 {
		return st.red(s)
	}
	if ms >= 50 {
		return st.yellow(s)
	}
	return st.green(s)
}

func severityBadge(st styler, sev string) string {
	up := strings.ToUpper(strings.TrimSpace(sev))
	if up == "" {
		up = "INFO"
	}
	pad := fmt.Sprintf("[%-8s]", up)
	switch strings.ToLower(sev) {
	case "critical":
		return st.red(st.bold(pad))
	case "high":
		return st.red(pad)
	case "medium":
		return st.yellow(pad)
	default:
		return st.blue(pad)
	}
}

func formatScriptLocation(sc types.LoAFScript) string {
	if sc.OriginalFile != "" {
		loc := sc.OriginalFile
		if sc.OriginalLine > 0 {
			loc = fmt.Sprintf("%s:%d", loc, sc.OriginalLine)
			if sc.OriginalCol > 0 {
				loc = fmt.Sprintf("%s:%d", loc, sc.OriginalCol)
			}
		}
		if sc.OriginalSymbol != "" {
			loc += " " + sc.OriginalSymbol
		}
		return loc
	}
	loc := sc.SourceURL
	if loc == "" {
		loc = sc.Origin
	}
	if sc.SourceFunctionName != "" {
		loc += " " + sc.SourceFunctionName
	}
	return truncateStr(loc, 48)
}

func formatBytes(n int64) string {
	if n < 0 {
		return "-" + formatBytes(-n)
	}
	switch {
	case n >= 1024*1024:
		return fmt.Sprintf("%.2fMB", float64(n)/(1024*1024))
	case n >= 1024:
		return fmt.Sprintf("%.1fKB", float64(n)/1024)
	default:
		return fmt.Sprintf("%dB", n)
	}
}

func formatSignedBytes(n int64) string {
	if n > 0 {
		return "+" + formatBytes(n)
	}
	if n < 0 {
		return "-" + formatBytes(-n)
	}
	return "0B"
}

func formatMs(ms float64) string {
	return fmt.Sprintf("%.1fms", ms)
}

func formatMetricVal(val float64, unit string) string {
	switch unit {
	case "bytes":
		return formatBytes(int64(val))
	case "ms":
		return fmt.Sprintf("%.1fms", val)
	case "":
		return fmt.Sprintf("%.3f", val)
	default:
		return fmt.Sprintf("%.2f%s", val, unit)
	}
}

func formatSignedMetricVal(val float64, unit string) string {
	if unit == "bytes" {
		return formatSignedBytes(int64(val))
	}
	if unit == "ms" {
		return fmt.Sprintf("%+.1fms", val)
	}
	if unit == "" {
		return fmt.Sprintf("%+.3f", val)
	}
	return fmt.Sprintf("%+.2f%s", val, unit)
}

func truncateStr(s string, max int) string {
	if max <= 3 || len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func sortedOrigins(in []types.OriginSummary) []types.OriginSummary {
	out := make([]types.OriginSummary, len(in))
	copy(out, in)
	sort.SliceStable(out, func(i, j int) bool {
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

func sortedLoAFEntries(in []types.LoAFEntry) []types.LoAFEntry {
	out := make([]types.LoAFEntry, len(in))
	copy(out, in)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].BlockingDurationMs != out[j].BlockingDurationMs {
			return out[i].BlockingDurationMs > out[j].BlockingDurationMs
		}
		return out[i].DurationMs > out[j].DurationMs
	})
	return out
}

func sortedFindings(in []types.Finding) []types.Finding {
	out := make([]types.Finding, len(in))
	copy(out, in)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := severityRank(out[i].Severity), severityRank(out[j].Severity)
		if ri != rj {
			return ri < rj
		}
		return out[i].ImpactMs > out[j].ImpactMs
	})
	return out
}

func severityRank(sev string) int {
	switch strings.ToLower(sev) {
	case "critical":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	case "info":
		return 3
	default:
		return 4
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

package report

import (
	"fmt"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

// RenderAuditMarkdown renders an AuditTrace as GitHub-flavored Markdown for PR comments and CI summaries.
func RenderAuditMarkdown(trace *types.AuditTrace) string {
	if trace == nil {
		return "## loaftap Audit\n\n_No audit trace available._\n"
	}

	var b strings.Builder
	mode := trace.Mode
	if mode == "" {
		mode = "unknown"
	}
	b.WriteString(fmt.Sprintf("## loaftap Audit: `%s`\n\n", mdEscape(trace.TargetURL)))
	b.WriteString(fmt.Sprintf("- **Mode:** `%s` | **Iterations:** `%d` | **Viewport:** `%dx%d` (mobile=%t) | **Duration:** `%s`\n",
		mdEscape(mode), maxInt(trace.Iterations, 1), trace.Viewport.Width, trace.Viewport.Height, trace.Viewport.Mobile, formatMs(float64(trace.Timing.TotalMs))))
	if trace.ChromiumVersion != "" {
		b.WriteString(fmt.Sprintf("- **Browser:** `%s`\n", mdEscape(trace.ChromiumVersion)))
	}
	b.WriteString("\n")

	m := trace.Metrics
	b.WriteString("### Summary Metrics\n\n")
	b.WriteString("| Metric | Value |\n| --- | --- |\n")
	b.WriteString(fmt.Sprintf("| TTFB / FCP / LCP | %s / %s / %s |\n", formatMs(m.TTFBMs), formatMs(m.FCPMs), formatMs(m.LCPMs)))
	if m.LCPElement != "" {
		b.WriteString(fmt.Sprintf("| LCP Element | `%s` |\n", mdEscape(truncateStr(m.LCPElement, 80))))
	}
	b.WriteString(fmt.Sprintf("| CLS / INP | %.3f / %s |\n", m.CLS, formatMs(m.INPMs)))
	b.WriteString(fmt.Sprintf("| LoAF Stalls | %d frames (%s total, **%s blocking**, p95 %s) |\n",
		m.LoAFCount, formatMs(m.TotalLoAFDurationMs), formatMs(m.TotalBlockingMs), formatMs(m.P95LoAFBlockingMs)))
	b.WriteString(fmt.Sprintf("| Forced Reflows | %d |\n", m.ForcedReflowCount))
	b.WriteString(fmt.Sprintf("| DOM Nodes / JS Heap | %d / %s |\n", m.DOMNodes, formatBytes(m.JSHeapUsedBytes)))
	b.WriteString(fmt.Sprintf("| Total Transfer | %s |\n", formatBytes(m.TransferBytes)))
	b.WriteString(fmt.Sprintf("| JS (Total / Unused) | %s / %s |\n", formatBytes(m.TotalJSBytes), formatBytes(m.UnusedJSBytes)))
	b.WriteString(fmt.Sprintf("| CSS (Total / Unused) | %s / %s |\n", formatBytes(m.TotalCSSBytes), formatBytes(m.UnusedCSSBytes)))
	b.WriteString(fmt.Sprintf("| Console Errors | %d |\n\n", m.ConsoleErrors))

	if trace.StaticAudit != nil {
		sa := trace.StaticAudit
		b.WriteString("### Static HTML5 Checks\n\n")
		b.WriteString(fmt.Sprintf("- **HTTP Status:** `%d` | **HTML Size:** %s | **Viewport Meta:** `%t`\n",
			sa.HTTPStatus, formatBytes(int64(sa.HTMLBytes)), sa.HasViewportMeta))
		b.WriteString(fmt.Sprintf("- **Head Blocking Scripts:** %d (%d async/defer) | **Blocking CSS:** %d (%d preloads)\n",
			len(sa.BlockingHeadScripts), len(sa.AsyncDeferScripts), len(sa.BlockingStylesheets), len(sa.PreloadHints)))
		b.WriteString(fmt.Sprintf("- **Missing Image Dimensions:** %d | **JSON-LD Blocks:** %d\n",
			len(sa.MissingImgDimensions), sa.JSONLDCount))
		if len(sa.VendorSignatures) > 0 {
			b.WriteString(fmt.Sprintf("- **Detected Vendors:** %s\n", mdEscape(strings.Join(sa.VendorSignatures, ", "))))
		}
		b.WriteString("\n")
	}

	if len(trace.OriginLedger) > 0 {
		origins := sortedOrigins(trace.OriginLedger)
		b.WriteString("### Origin Attribution Ledger\n\n")
		b.WriteString("| Origin | Category | Vendor | Requests | Transfer | Unused JS | LoAF Blocking | Share |\n")
		b.WriteString("| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |\n")
		for _, o := range origins {
			host := o.Host
			if host == "" {
				host = o.Origin
			}
			vendor := o.VendorName
			if vendor == "" {
				vendor = "-"
			}
			b.WriteString(fmt.Sprintf("| `%s` | `%s` | %s | %d | %s | %s | %s | %.1f%% |\n",
				mdEscape(host),
				strings.ToUpper(o.Category),
				mdEscape(vendor),
				o.ResourceCount,
				formatBytes(o.TransferBytes),
				formatBytes(o.UnusedJSBytes),
				formatMs(o.LoAFBlockingMs),
				o.ShareOfBlockingPct,
			))
		}
		b.WriteString("\n")
	}

	if len(trace.LoAFEntries) > 0 {
		entries := sortedLoAFEntries(trace.LoAFEntries)
		limit := minInt(len(entries), 6)
		b.WriteString("### Top Long Animation Frames\n\n")
		for i := 0; i < limit; i++ {
			e := entries[i]
			trig := e.InteractionTrigger
			if trig == "" {
				trig = "frame"
			}
			b.WriteString(fmt.Sprintf("- **#%d** `@%s` — duration `%s`, blocking `%s`, style+layout `%s`, trigger `%s`\n",
				i+1, formatMs(e.StartTimeMs), formatMs(e.DurationMs), formatMs(e.BlockingDurationMs), formatMs(e.StyleAndLayoutMs), mdEscape(trig)))
			for j, sc := range e.Scripts {
				if j >= 3 {
					break
				}
				b.WriteString(fmt.Sprintf("  - `[%s]` `%s` (`%s`) — `%s`\n",
					sc.Category, mdEscape(sc.Invoker), mdEscape(formatScriptLocation(sc)), formatMs(sc.DurationMs)))
			}
		}
		b.WriteString("\n")
	}

	if trace.Quarantine != nil && trace.Quarantine.Enabled {
		q := trace.Quarantine
		b.WriteString("### 3P Quarantine Scorecard (1P-Only vs 1P+3P)\n\n")
		b.WriteString("| Metric | 1P-Only | 1P+3P | 3P Tax Delta |\n")
		b.WriteString("| --- | ---: | ---: | ---: |\n")
		b.WriteString(fmt.Sprintf("| LCP | %s | %s | %+.1fms |\n", formatMs(q.OnePOnly.LCPMs), formatMs(q.With3P.LCPMs), q.LCPDeltaMs))
		b.WriteString(fmt.Sprintf("| LoAF Blocking | %s | %s | %+.1fms |\n", formatMs(q.OnePOnly.TotalBlockingMs), formatMs(q.With3P.TotalBlockingMs), q.BlockingDeltaMs))
		b.WriteString(fmt.Sprintf("| LoAF Count | %d | %d | %+d |\n", q.OnePOnly.LoAFCount, q.With3P.LoAFCount, q.LoAFCountDelta))
		b.WriteString(fmt.Sprintf("| Transfer | %s | %s | %s |\n", formatBytes(q.OnePOnly.TransferBytes), formatBytes(q.With3P.TransferBytes), formatSignedBytes(q.TransferDeltaBytes)))
		if len(q.UnauthorizedHosts) > 0 {
			b.WriteString(fmt.Sprintf("\n> **Unauthorized 3P Hosts:** `%s`\n", mdEscape(strings.Join(q.UnauthorizedHosts, "`, `"))))
		}
		b.WriteString("\n")
	}

	if trace.Prune != nil && trace.Prune.Generated {
		p := trace.Prune
		status := "VERIFIED"
		if !p.LayoutInvariant.Verified {
			status = "FAILED"
		}
		b.WriteString("### Layout-Verified Dead-Code Prune\n\n")
		b.WriteString(fmt.Sprintf("- **Layout Invariant:** `%s` (elements=%d, maxBoxDelta=%.2fpx, styleMismatches=%d, newConsoleErrors=%d)\n",
			status, p.LayoutInvariant.ElementsChecked, p.LayoutInvariant.MaxBoxDeltaPx, p.LayoutInvariant.StyleMismatches, p.LayoutInvariant.NewConsoleErrors))
		b.WriteString(fmt.Sprintf("- **Savings:** %s across %d file(s), %d rules removed\n\n",
			formatBytes(int64(p.TotalSavedBytes)), p.FilesModified, p.RulesRemoved))
	}

	if len(trace.Findings) > 0 {
		findings := sortedFindings(trace.Findings)
		b.WriteString(fmt.Sprintf("### Findings (%d)\n\n", len(findings)))
		for _, f := range findings {
			b.WriteString(fmt.Sprintf("- **%s** `[%s]` **%s** — %s",
				strings.ToUpper(f.Severity), mdEscape(f.RuleID), mdEscape(f.Title), mdEscape(f.Detail)))
			if f.SourceFile != "" {
				b.WriteString(fmt.Sprintf(" (`%s:%d`)", mdEscape(f.SourceFile), f.Line))
			}
			b.WriteString("\n")
		}
	}

	return b.String()
}

// RenderDiffMarkdown renders a statistical Base-vs-PR DiffReport as GitHub-flavored Markdown.
func RenderDiffMarkdown(diff *types.DiffReport) string {
	if diff == nil {
		return "## loaftap Regression Diff\n\n_No diff report available._\n"
	}

	var b strings.Builder
	badge := "PASS"
	if !diff.Passed {
		badge = "FAIL"
	}
	b.WriteString(fmt.Sprintf("## loaftap Regression Diff: **%s**\n\n", badge))
	b.WriteString(fmt.Sprintf("- **Base:** `%s` (n=%d)\n", mdEscape(diff.BaseURL), diff.BaseIterations))
	b.WriteString(fmt.Sprintf("- **PR:** `%s` (n=%d)\n\n", mdEscape(diff.PRURL), diff.PRIterations))

	if len(diff.FailureReasons) > 0 {
		b.WriteString("### Gate Failures\n\n")
		for _, r := range diff.FailureReasons {
			b.WriteString("- " + mdEscape(r) + "\n")
		}
		b.WriteString("\n")
	}

	if len(diff.Comparisons) > 0 {
		b.WriteString("### Statistical Metric Comparisons\n\n")
		b.WriteString("| Metric | Base Median | PR Median | Delta | p-value | Cliff's d | Status |\n")
		b.WriteString("| --- | ---: | ---: | ---: | ---: | ---: | --- |\n")
		for _, c := range diff.Comparisons {
			stat := "unchanged"
			if c.Regressed {
				stat = "**REGRESSED**"
			} else if c.Improved {
				stat = "IMPROVED"
			}
			b.WriteString(fmt.Sprintf("| %s | %s | %s | %s (%.1f%%) | %.4f | %.2f (%s) | %s |\n",
				mdEscape(c.Name),
				formatMetricVal(c.BaseMedian, c.Unit),
				formatMetricVal(c.PRMedian, c.Unit),
				formatSignedMetricVal(c.Delta, c.Unit),
				c.DeltaPct,
				c.PValue,
				c.CliffsDelta,
				mdEscape(c.Magnitude),
				stat,
			))
		}
		b.WriteString("\n")
	}

	if len(diff.OriginDeltas) > 0 {
		b.WriteString("### Origin Attribution Deltas\n\n")
		b.WriteString("| Origin | Category | Base Blocking | PR Blocking | Bytes Delta | Status |\n")
		b.WriteString("| --- | --- | ---: | ---: | ---: | --- |\n")
		for _, od := range diff.OriginDeltas {
			b.WriteString(fmt.Sprintf("| `%s` | `%s` | %.1fms | %.1fms | %s | `%s` |\n",
				mdEscape(od.Origin), strings.ToUpper(od.Category), od.BaseBlockingMs, od.PRBlockingMs, formatSignedBytes(od.BytesDelta), mdEscape(od.Status)))
		}
		b.WriteString("\n")
	}

	if len(diff.TransitiveHostsAdded) > 0 || len(diff.TransitiveHostsRemoved) > 0 || len(diff.UnauthorizedHosts) > 0 {
		b.WriteString("### Third-Party Host Drift\n\n")
		if len(diff.TransitiveHostsAdded) > 0 {
			b.WriteString(fmt.Sprintf("- **Added Hosts:** `%s`\n", mdEscape(strings.Join(diff.TransitiveHostsAdded, "`, `"))))
		}
		if len(diff.TransitiveHostsRemoved) > 0 {
			b.WriteString(fmt.Sprintf("- **Removed Hosts:** `%s`\n", mdEscape(strings.Join(diff.TransitiveHostsRemoved, "`, `"))))
		}
		if len(diff.UnauthorizedHosts) > 0 {
			b.WriteString(fmt.Sprintf("- **Unauthorized Hosts:** `%s`\n", mdEscape(strings.Join(diff.UnauthorizedHosts, "`, `"))))
		}
	}

	return b.String()
}

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", "")
	return s
}

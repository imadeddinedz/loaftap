package analysis

import (
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

var preservedAtRules = []string{
	"@font-face",
	"@keyframes",
	"@-webkit-keyframes",
	"@-moz-keyframes",
	"@property",
	"@import",
	"@charset",
	"@layer",
}

var dynamicSelectorTokens = []string{
	":hover",
	":focus",
	":active",
	":checked",
	"[aria-",
	".is-open",
	".active",
	".open",
	".show",
}

func isPreservedAtRule(selector, ruleText string) bool {
	s := strings.ToLower(strings.TrimSpace(selector))
	r := strings.ToLower(strings.TrimSpace(ruleText))
	for _, prefix := range preservedAtRules {
		if strings.HasPrefix(s, prefix) || strings.HasPrefix(r, prefix) {
			return true
		}
		if strings.Contains(s, prefix) {
			return true
		}
	}
	return false
}

func isDynamicRule(selector, ruleText string) bool {
	target := strings.ToLower(strings.TrimSpace(selector))
	if target == "" {
		// Extract header before '{' if Selector was omitted.
		if idx := strings.IndexByte(ruleText, '{'); idx >= 0 {
			target = strings.ToLower(strings.TrimSpace(ruleText[:idx]))
		} else {
			target = strings.ToLower(strings.TrimSpace(ruleText))
		}
	}
	for _, tok := range dynamicSelectorTokens {
		if strings.Contains(target, tok) {
			return true
		}
	}
	return false
}

func stylesheetFilePath(ss types.StylesheetCoverage) string {
	raw := strings.TrimSpace(ss.SourceURL)
	if raw != "" {
		if u, err := url.Parse(raw); err == nil && u.Path != "" {
			cleaned := strings.TrimPrefix(path.Clean("/"+u.Path), "/")
			if cleaned != "" && cleaned != "." {
				return cleaned
			}
		}
		cleaned := strings.TrimPrefix(path.Clean("/"+raw), "/")
		if cleaned != "" && cleaned != "." {
			return cleaned
		}
	}
	if ss.StyleSheetID != "" {
		return ss.StyleSheetID + ".css"
	}
	return "stylesheet.css"
}

type byteInterval struct {
	start int
	end   int
}

// PruneUnusedCSS removes strictly unused CSS rule spans while preserving
// @font-face/@keyframes/@property/@import/@charset/@layer rules and skipping
// dynamic interaction selectors (:hover, :focus, :active, :checked, [aria-*,
// .is-open, .active, .open, .show), tracking skipped counts in SkippedDynamic.
// It reconstructs PrunedOverrides[SourceURL] and produces a valid unified diff.
func PruneUnusedCSS(stylesheets []types.StylesheetCoverage, layoutReport types.LayoutInvariantReport) *types.PruneReport {
	report := &types.PruneReport{
		PrunedOverrides: make(map[string]string),
		LayoutInvariant: layoutReport,
	}

	var diffParts []string

	for _, ss := range stylesheets {
		if ss.SourceText == "" || len(ss.Rules) == 0 {
			continue
		}
		src := ss.SourceText
		srcLen := len(src)

		var removable []byteInterval
		var sampleSelectors []string
		removedRules := 0
		skippedDynamic := 0

		for _, rule := range ss.Rules {
			if rule.Used {
				continue
			}
			start := rule.StartOffset
			end := rule.EndOffset
			if start < 0 {
				start = 0
			}
			if end > srcLen {
				end = srcLen
			}
			if start >= end {
				continue
			}

			ruleText := src[start:end]
			if isPreservedAtRule(rule.Selector, ruleText) {
				continue
			}
			if isDynamicRule(rule.Selector, ruleText) {
				skippedDynamic++
				continue
			}

			// Consume a single trailing newline if the removed span begins on a line boundary
			// to avoid leaving blank line artifacts in the pruned stylesheet.
			adjEnd := end
			if start == 0 || src[start-1] == '\n' {
				if adjEnd < srcLen && src[adjEnd] == '\r' {
					adjEnd++
				}
				if adjEnd < srcLen && src[adjEnd] == '\n' {
					adjEnd++
				}
			}

			removable = append(removable, byteInterval{start: start, end: adjEnd})
			removedRules++
			sel := strings.TrimSpace(rule.Selector)
			if sel == "" {
				if idx := strings.IndexByte(ruleText, '{'); idx > 0 {
					sel = strings.TrimSpace(ruleText[:idx])
				}
			}
			if sel != "" && len(sampleSelectors) < 5 {
				sampleSelectors = append(sampleSelectors, sel)
			}
		}

		if removedRules == 0 && skippedDynamic == 0 {
			continue
		}

		var pruned string
		if len(removable) > 0 {
			sort.Slice(removable, func(i, j int) bool {
				if removable[i].start != removable[j].start {
					return removable[i].start < removable[j].start
				}
				return removable[i].end > removable[j].end
			})

			merged := make([]byteInterval, 0, len(removable))
			for _, iv := range removable {
				if len(merged) == 0 || iv.start > merged[len(merged)-1].end {
					merged = append(merged, iv)
				} else if iv.end > merged[len(merged)-1].end {
					merged[len(merged)-1].end = iv.end
				}
			}

			var b strings.Builder
			b.Grow(srcLen)
			cursor := 0
			for _, iv := range merged {
				if iv.start > cursor {
					b.WriteString(src[cursor:iv.start])
				}
				cursor = iv.end
			}
			if cursor < srcLen {
				b.WriteString(src[cursor:])
			}
			pruned = b.String()
		} else {
			pruned = src
		}

		savedBytes := len(src) - len(pruned)
		if savedBytes < 0 {
			savedBytes = 0
		}

		overrideKey := ss.SourceURL
		if overrideKey == "" {
			overrideKey = ss.StyleSheetID
		}
		filePath := stylesheetFilePath(ss)

		if pruned != src {
			report.PrunedOverrides[overrideKey] = pruned
			report.FilesModified++
			report.TotalSavedBytes += savedBytes
			report.RulesRemoved += removedRules
			if patch := buildUnifiedDiff(filePath, src, pruned); patch != "" {
				diffParts = append(diffParts, patch)
			}
		}

		report.Hunks = append(report.Hunks, types.PatchHunk{
			TargetURL:       overrideKey,
			FilePath:        filePath,
			Kind:            "css",
			OriginalBytes:   len(src),
			PrunedBytes:     len(pruned),
			SavedBytes:      savedBytes,
			RemovedRules:    removedRules,
			SkippedDynamic:  skippedDynamic,
			SampleSelectors: sampleSelectors,
		})
	}

	report.Generated = report.FilesModified > 0
	if len(diffParts) > 0 {
		report.UnifiedDiff = strings.Join(diffParts, "")
	}
	return report
}

type diffOpKind uint8

const (
	opEqual diffOpKind = iota
	opDelete
	opInsert
)

type diffOp struct {
	kind    diffOpKind
	oldIdx  int // 0-based index in oldLines (valid for opEqual, opDelete)
	newIdx  int // 0-based index in newLines (valid for opEqual, opInsert)
	text    string
}

func splitDiffLines(s string) (lines []string, endsNL bool) {
	if s == "" {
		return nil, false
	}
	norm := strings.ReplaceAll(s, "\r\n", "\n")
	endsNL = strings.HasSuffix(norm, "\n")
	if endsNL {
		norm = strings.TrimSuffix(norm, "\n")
	}
	if norm == "" && endsNL {
		return []string{""}, true
	}
	return strings.Split(norm, "\n"), endsNL
}

func computeLineDiffOps(oldLines, newLines []string) []diffOp {
	n := len(oldLines)
	m := len(newLines)

	prefix := 0
	for prefix < n && prefix < m && oldLines[prefix] == newLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < (n-prefix) && suffix < (m-prefix) && oldLines[n-1-suffix] == newLines[m-1-suffix] {
		suffix++
	}

	ops := make([]diffOp, 0, n+m)
	for i := 0; i < prefix; i++ {
		ops = append(ops, diffOp{kind: opEqual, oldIdx: i, newIdx: i, text: oldLines[i]})
	}

	midOld := oldLines[prefix : n-suffix]
	midNew := newLines[prefix : m-suffix]
	mn, mm := len(midOld), len(midNew)

	if mn == 0 && mm == 0 {
		// Nothing in the middle.
	} else if mn*mm > 2_000_000 {
		// Fallback for huge minified stylesheets to stay linear-time.
		for i := 0; i < mn; i++ {
			ops = append(ops, diffOp{kind: opDelete, oldIdx: prefix + i, text: midOld[i]})
		}
		for j := 0; j < mm; j++ {
			ops = append(ops, diffOp{kind: opInsert, newIdx: prefix + j, text: midNew[j]})
		}
	} else {
		// Standard LCS dynamic programming table on the trimmed middle slice.
		dp := make([][]int, mn+1)
		for i := range dp {
			dp[i] = make([]int, mm+1)
		}
		for i := mn - 1; i >= 0; i-- {
			for j := mm - 1; j >= 0; j-- {
				if midOld[i] == midNew[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else if dp[i+1][j] >= dp[i][j+1] {
					dp[i][j] = dp[i+1][j]
				} else {
					dp[i][j] = dp[i][j+1]
				}
			}
		}

		i, j := 0, 0
		for i < mn || j < mm {
			if i < mn && j < mm && midOld[i] == midNew[j] {
				ops = append(ops, diffOp{kind: opEqual, oldIdx: prefix + i, newIdx: prefix + j, text: midOld[i]})
				i++
				j++
			} else if i < mn && (j == mm || dp[i+1][j] >= dp[i][j+1]) {
				ops = append(ops, diffOp{kind: opDelete, oldIdx: prefix + i, text: midOld[i]})
				i++
			} else {
				ops = append(ops, diffOp{kind: opInsert, newIdx: prefix + j, text: midNew[j]})
				j++
			}
		}
	}

	for s := 0; s < suffix; s++ {
		oi := n - suffix + s
		ni := m - suffix + s
		ops = append(ops, diffOp{kind: opEqual, oldIdx: oi, newIdx: ni, text: oldLines[oi]})
	}
	return ops
}

func buildUnifiedDiff(filePath, origText, prunedText string) string {
	if origText == prunedText {
		return ""
	}
	oldLines, oldEndsNL := splitDiffLines(origText)
	newLines, newEndsNL := splitDiffLines(prunedText)
	ops := computeLineDiffOps(oldLines, newLines)

	const ctxLines = 3
	type hunkRange struct {
		startOp int
		endOp   int // exclusive
	}

	var ranges []hunkRange
	for idx, op := range ops {
		if op.kind == opEqual {
			continue
		}
		lo := idx - ctxLines
		if lo < 0 {
			lo = 0
		}
		hi := idx + ctxLines + 1
		if hi > len(ops) {
			hi = len(ops)
		}
		if len(ranges) == 0 || lo > ranges[len(ranges)-1].endOp {
			ranges = append(ranges, hunkRange{startOp: lo, endOp: hi})
		} else {
			ranges[len(ranges)-1].endOp = hi
		}
	}

	if len(ranges) == 0 {
		return ""
	}

	var b strings.Builder
	fmt.Fprintf(&b, "--- a/%s\n", filePath)
	fmt.Fprintf(&b, "+++ b/%s\n", filePath)

	for _, r := range ranges {
		var oldCount, newCount int
		oldStart := -1
		newStart := -1

		// Track position before hunk for zero-count hunks.
		prevOld := 0
		prevNew := 0
		for k := 0; k < r.startOp; k++ {
			if ops[k].kind != opInsert {
				prevOld++
			}
			if ops[k].kind != opDelete {
				prevNew++
			}
		}

		for k := r.startOp; k < r.endOp; k++ {
			op := ops[k]
			if op.kind != opInsert {
				if oldStart < 0 {
					oldStart = op.oldIdx + 1
				}
				oldCount++
			}
			if op.kind != opDelete {
				if newStart < 0 {
					newStart = op.newIdx + 1
				}
				newCount++
			}
		}

		if oldCount == 0 {
			oldStart = prevOld
		}
		if newCount == 0 {
			newStart = prevNew
		}

		fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount)
		for k := r.startOp; k < r.endOp; k++ {
			op := ops[k]
			switch op.kind {
			case opEqual:
				b.WriteByte(' ')
				b.WriteString(op.text)
				b.WriteByte('\n')
			case opDelete:
				b.WriteByte('-')
				b.WriteString(op.text)
				b.WriteByte('\n')
				if !oldEndsNL && op.oldIdx == len(oldLines)-1 {
					b.WriteString("\\ No newline at end of file\n")
				}
			case opInsert:
				b.WriteByte('+')
				b.WriteString(op.text)
				b.WriteByte('\n')
				if !newEndsNL && op.newIdx == len(newLines)-1 {
					b.WriteString("\\ No newline at end of file\n")
				}
			}
		}
	}

	return b.String()
}

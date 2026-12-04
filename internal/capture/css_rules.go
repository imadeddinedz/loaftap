package capture

import (
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

// extractCSSRuleSpans parses a stylesheet into individual rule byte spans and reconciles
// them with Blink CDP CSS.stopRuleUsageTracking offsets (note: Blink reports only Used:true rules).
func extractCSSRuleSpans(cssText string, cdpSpans []types.CSSRuleSpan) []types.CSSRuleSpan {
	if cssText == "" {
		return nil
	}
	parsed := parseRuleBlocks(cssText, 0, len(cssText))
	if len(parsed) == 0 {
		return cdpSpans
	}

	var usedRanges []types.CSSRuleSpan
	for _, sp := range cdpSpans {
		if sp.Used && sp.EndOffset > sp.StartOffset {
			usedRanges = append(usedRanges, sp)
		}
	}

	for i := range parsed {
		r := &parsed[i]
		for _, u := range usedRanges {
			if u.StartOffset < r.EndOffset && u.EndOffset > r.StartOffset {
				r.Used = true
				break
			}
		}
	}
	return parsed
}

func parseRuleBlocks(src string, start, end int) []types.CSSRuleSpan {
	var out []types.CSSRuleSpan
	stmtStart := start
	n := end

	for i := start; i < n; {
		ch := src[i]
		// Skip whitespace cleanly when advancing stmtStart
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			if stmtStart == i {
				stmtStart++
			}
			i++
			continue
		}
		// Skip CSS comments /* ... */
		if ch == '/' && i+1 < n && src[i+1] == '*' {
			closeIdx := strings.Index(src[i+2:n], "*/")
			if closeIdx < 0 {
				break
			}
			next := i + 2 + closeIdx + 2
			if stmtStart == i {
				stmtStart = next
			}
			i = next
			continue
		}
		// Skip quoted strings
		if ch == '"' || ch == '\'' {
			i = skipQuotedString(src, i, n)
			continue
		}
		// Top-level statement ending at ';' (e.g., @import, @charset, @namespace)
		if ch == ';' {
			stmtStart = i + 1
			i++
			continue
		}
		// Block rule header { ... }
		if ch == '{' {
			closeIdx := findMatchingBrace(src, i, n)
			if closeIdx < 0 {
				break
			}
			ruleStart := trimLeadingWSAndComments(src, stmtStart, i)
			header := strings.TrimSpace(stripComments(src[ruleStart:i]))
			lowerHdr := strings.ToLower(header)

			if isContainerAtRule(lowerHdr) {
				inner := parseRuleBlocks(src, i+1, closeIdx)
				out = append(out, inner...)
			} else if header != "" && ruleStart < closeIdx+1 {
				out = append(out, types.CSSRuleSpan{
					StartOffset: ruleStart,
					EndOffset:   closeIdx + 1,
					Selector:    header,
					Used:        false,
				})
			}
			stmtStart = closeIdx + 1
			i = closeIdx + 1
			continue
		}
		i++
	}
	return out
}

func isContainerAtRule(lowerHeader string) bool {
	for _, prefix := range []string{"@media", "@supports", "@container", "@scope", "@document"} {
		if strings.HasPrefix(lowerHeader, prefix) {
			return true
		}
	}
	return strings.HasPrefix(lowerHeader, "@layer")
}

func skipQuotedString(src string, i, n int) int {
	quote := src[i]
	i++
	for i < n {
		if src[i] == '\\' && i+1 < n {
			i += 2
			continue
		}
		if src[i] == quote {
			return i + 1
		}
		i++
	}
	return n
}

func findMatchingBrace(src string, openIdx, n int) int {
	depth := 0
	for i := openIdx; i < n; {
		ch := src[i]
		if ch == '/' && i+1 < n && src[i+1] == '*' {
			c := strings.Index(src[i+2:n], "*/")
			if c < 0 {
				return -1
			}
			i += 2 + c + 2
			continue
		}
		if ch == '"' || ch == '\'' {
			i = skipQuotedString(src, i, n)
			continue
		}
		if ch == '{' {
			depth++
		} else if ch == '}' {
			depth--
			if depth == 0 {
				return i
			}
		}
		i++
	}
	return -1
}

func trimLeadingWSAndComments(src string, start, end int) int {
	i := start
	for i < end {
		ch := src[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			i++
			continue
		}
		if ch == '/' && i+1 < end && src[i+1] == '*' {
			c := strings.Index(src[i+2:end], "*/")
			if c < 0 {
				return end
			}
			i += 2 + c + 2
			continue
		}
		break
	}
	return i
}

func stripComments(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '/' && i+1 < len(s) && s[i+1] == '*' {
			c := strings.Index(s[i+2:], "*/")
			if c < 0 {
				break
			}
			i += 2 + c + 2
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

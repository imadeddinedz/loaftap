package report

import (
	"fmt"
	"math"
	"net/url"
	"sort"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

// RenderFlamegraphSVG generates a dark-mode SVG timeline flamegraph of Long Animation Frames and attributed scripts.
func RenderFlamegraphSVG(trace *types.AuditTrace) string {
	const (
		width       = 1040.0
		leftPad     = 24.0
		rightPad    = 24.0
		headerH     = 76.0
		axisH       = 28.0
		rowGap      = 10.0
		frameBarH   = 22.0
		scriptBarH  = 18.0
		scriptGap   = 3.0
		footerH     = 28.0
	)
	plotW := width - leftPad - rightPad

	if trace == nil || len(trace.LoAFEntries) == 0 {
		return emptySVG(width, 200, "loaftap LoAF Flamegraph", "No Long Animation Frames (LoAF >= 50ms) recorded in this trace.")
	}

	entries := make([]types.LoAFEntry, len(trace.LoAFEntries))
	copy(entries, trace.LoAFEntries)
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].StartTimeMs != entries[j].StartTimeMs {
			return entries[i].StartTimeMs < entries[j].StartTimeMs
		}
		return entries[i].DurationMs > entries[j].DurationMs
	})
	if len(entries) > 20 {
		entries = entries[:20]
	}

	minStart := entries[0].StartTimeMs
	maxEnd := entries[0].StartTimeMs + math.Max(entries[0].DurationMs, 1)
	for _, e := range entries {
		if e.StartTimeMs < minStart {
			minStart = e.StartTimeMs
		}
		end := e.StartTimeMs + math.Max(e.DurationMs, 1)
		if end > maxEnd {
			maxEnd = end
		}
	}
	span := maxEnd - minStart
	if span <= 0 {
		span = 100
	}

	// Precompute vertical layout
	type frameLayout struct {
		entry   types.LoAFEntry
		scripts []types.LoAFScript
		y       float64
		h       float64
	}
	layouts := make([]frameLayout, 0, len(entries))
	curY := headerH + axisH + 12.0
	for _, e := range entries {
		scripts := e.Scripts
		if len(scripts) > 5 {
			scripts = scripts[:5]
		}
		h := frameBarH
		if len(scripts) > 0 {
			h += float64(len(scripts))*(scriptBarH+scriptGap) + 4.0
		}
		layouts = append(layouts, frameLayout{
			entry:   e,
			scripts: scripts,
			y:       curY,
			h:       h,
		})
		curY += h + rowGap
	}
	totalH := curY + footerH

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-label="loaftap LoAF Flamegraph">`+"\n",
		width, totalH, width, totalH))
	b.WriteString(svgDefsAndStyles())
	b.WriteString(fmt.Sprintf(`<rect width="%.0f" height="%.0f" fill="#0d1117" rx="8"/>`+"\n", width, totalH))

	// Header
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="30" class="title">loaftap LoAF Flamegraph — %s</text>`+"\n",
		leftPad, xmlEscape(truncateStr(trace.TargetURL, 72))))
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="52" class="subtitle">Frames: %d | Total LoAF: %.1fms | Blocking: %.1fms | P95: %.1fms</text>`+"\n",
		leftPad, trace.Metrics.LoAFCount, trace.Metrics.TotalLoAFDurationMs, trace.Metrics.TotalBlockingMs, trace.Metrics.P95LoAFBlockingMs))

	// Legend
	legendItems := []struct {
		x     float64
		color string
		label string
	}{
		{width - 420, "#58a6ff", "1P Script"},
		{width - 325, "#d29922", "3P Script"},
		{width - 230, "#f85149", "Blocking (>50ms)"},
		{width - 105, "#a371f7", "Style/Layout"},
	}
	for _, lg := range legendItems {
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="40" width="10" height="10" rx="2" fill="%s"/>`, lg.x, lg.color))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="49" class="legend">%s</text>`+"\n", lg.x+14, xmlEscape(lg.label)))
	}

	// Time Axis
	axisY := headerH + axisH
	b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#30363d" stroke-width="1"/>`+"\n",
		leftPad, axisY, width-rightPad, axisY))
	const ticks = 6
	for i := 0; i <= ticks; i++ {
		frac := float64(i) / float64(ticks)
		tx := leftPad + frac*plotW
		tVal := minStart + frac*span
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#21262d" stroke-width="1"/>`,
			tx, axisY, tx, curY-4))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="axis">%.0fms</text>`+"\n", tx+2, axisY-6, tVal))
	}

	// Frame & Script Bars
	for idx, fl := range layouts {
		e := fl.entry
		x := leftPad + ((e.StartTimeMs-minStart)/span)*plotW
		w := math.Max((e.DurationMs/span)*plotW, 6.0)
		if x+w > width-rightPad {
			w = math.Max(width-rightPad-x, 4.0)
		}

		// Frame background bar
		frameFill := "#1f6feb"
		if e.BlockingDurationMs > 0 {
			frameFill = "#b62324"
		}
		trig := e.InteractionTrigger
		if trig == "" {
			trig = "frame"
		}
		b.WriteString(`<g>`)
		b.WriteString(fmt.Sprintf(`<title>%s</title>`, xmlEscape(fmt.Sprintf(
			"LoAF #%d (%s): start=%.1fms dur=%.1fms blocking=%.1fms style+layout=%.1fms",
			idx+1, trig, e.StartTimeMs, e.DurationMs, e.BlockingDurationMs, e.StyleAndLayoutMs))))
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="3" fill="%s" fill-opacity="0.88" stroke="#30363d" stroke-width="0.75"/>`,
			x, fl.y, w, frameBarH, frameFill))

		// Style+Layout overlay at tail if recorded within frame
		if e.StyleAndLayoutMs > 0 && e.DurationMs > 0 {
			slStart := e.StyleAndLayoutMs
			if slStart >= e.StartTimeMs && slStart <= e.StartTimeMs+e.DurationMs {
				slX := leftPad + ((slStart-minStart)/span)*plotW
				slW := math.Max((x+w)-slX, 3.0)
				if slX < x+w {
					b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="#a371f7" fill-opacity="0.85"/>`,
						slX, fl.y+2, slW, frameBarH-4))
				}
			}
		}

		if w >= 55 {
			label := fmt.Sprintf("#%d %.0fms (blk %.0fms)", idx+1, e.DurationMs, e.BlockingDurationMs)
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="barlabel">%s</text>`,
				x+6, fl.y+15, xmlEscape(truncateStr(label, int(w/7)))))
		}
		b.WriteString("</g>\n")

		// Child scripts
		sy := fl.y + frameBarH + 4.0
		for _, sc := range fl.scripts {
			sx := x
			if sc.ExecutionStartMs >= minStart && sc.ExecutionStartMs <= maxEnd {
				sx = leftPad + ((sc.ExecutionStartMs-minStart)/span)*plotW
			}
			sw := math.Max((sc.DurationMs/span)*plotW, 4.0)
			if sx+sw > width-rightPad {
				sw = math.Max(width-rightPad-sx, 4.0)
			}
			scColor := "#58a6ff"
			if strings.EqualFold(sc.Category, "3p") {
				scColor = "#d29922"
			}
			if sc.DurationMs >= 50 {
				scColor = "#f85149"
			}

			loc := formatScriptLocation(sc)
			b.WriteString(`<g>`)
			b.WriteString(fmt.Sprintf(`<title>%s</title>`, xmlEscape(fmt.Sprintf(
				"[%s] %s | %s | dur=%.1fms reflow=%.1fms",
				sc.Category, sc.Invoker, loc, sc.DurationMs, sc.ForcedStyleAndLayoutMs))))
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s" fill-opacity="0.9"/>`,
				sx, sy, sw, scriptBarH, scColor))
			if sw >= 70 {
				b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="scriptlabel">%s</text>`,
					sx+5, sy+12.5, xmlEscape(truncateStr(loc, int(sw/6.5)))))
			}
			b.WriteString("</g>\n")
			sy += scriptBarH + scriptGap
		}
	}

	b.WriteString("</svg>\n")
	return b.String()
}

// RenderOriginDAGSVG generates a dark-mode SVG directed acyclic graph of script/origin initiator chains.
func RenderOriginDAGSVG(trace *types.AuditTrace) string {
	const (
		padX     = 28.0
		headerH  = 72.0
		nodeW    = 210.0
		nodeH    = 58.0
		colGap   = 76.0
		rowGap   = 22.0
		footerH  = 28.0
	)

	if trace == nil || (len(trace.InitiatorGraph) == 0 && len(trace.OriginLedger) == 0) {
		return emptySVG(960, 200, "loaftap Origin Initiator DAG", "No initiator graph or origin ledger entries recorded.")
	}

	type dagNode struct {
		origin     string
		category   string
		vendor     string
		depth      int
		blockingMs float64
		xferBytes  int64
		x, y       float64
	}

	nodeMap := make(map[string]*dagNode)
	ensureNode := func(origin string, depth int) *dagNode {
		if origin == "" {
			origin = "unknown"
		}
		n, ok := nodeMap[origin]
		if !ok {
			n = &dagNode{
				origin:   origin,
				category: "3p",
				depth:    depth,
			}
			nodeMap[origin] = n
		} else if depth < n.depth {
			n.depth = depth
		}
		return n
	}

	// Seed metadata from OriginLedger
	for _, o := range trace.OriginLedger {
		key := o.Origin
		if key == "" {
			key = o.Host
		}
		n := ensureNode(key, 1)
		n.category = o.Category
		if strings.EqualFold(o.Category, "1p") {
			n.depth = 0
		}
		n.vendor = o.VendorName
		n.blockingMs = o.LoAFBlockingMs
		n.xferBytes = o.TransferBytes
	}

	// Ensure target root origin exists
	if u, err := url.Parse(trace.TargetURL); err == nil && u.Scheme != "" && u.Host != "" {
		rootOrigin := u.Scheme + "://" + u.Host
		n := ensureNode(rootOrigin, 0)
		n.category = "1p"
		n.depth = 0
	}

	type dagEdge struct {
		from    string
		to      string
		resType string
		blocked bool
	}
	edgeSeen := make(map[string]bool)
	edges := make([]dagEdge, 0, len(trace.InitiatorGraph))
	for _, e := range trace.InitiatorGraph {
		p := e.ParentOrigin
		c := e.ChildOrigin
		if p == "" || c == "" {
			continue
		}
		pDepth := maxInt(e.Depth-1, 0)
		cDepth := maxInt(e.Depth, pDepth+1)
		pn := ensureNode(p, pDepth)
		cn := ensureNode(c, cDepth)
		if cn.depth <= pn.depth && p != c {
			cn.depth = pn.depth + 1
		}
		k := p + "->" + c + ":" + e.ResourceType
		if !edgeSeen[k] {
			edgeSeen[k] = true
			edges = append(edges, dagEdge{
				from:    p,
				to:      c,
				resType: e.ResourceType,
				blocked: e.Blocked,
			})
		}
	}

	// Group nodes by depth column
	maxDepth := 0
	cols := make(map[int][]*dagNode)
	for _, n := range nodeMap {
		if n.depth > maxDepth {
			maxDepth = n.depth
		}
		cols[n.depth] = append(cols[n.depth], n)
	}

	maxRows := 1
	for d := 0; d <= maxDepth; d++ {
		list := cols[d]
		sort.SliceStable(list, func(i, j int) bool {
			if list[i].blockingMs != list[j].blockingMs {
				return list[i].blockingMs > list[j].blockingMs
			}
			return list[i].origin < list[j].origin
		})
		if len(list) > maxRows {
			maxRows = len(list)
		}
	}

	numCols := maxDepth + 1
	width := math.Max(820, padX*2+float64(numCols)*nodeW+float64(maxInt(numCols-1, 0))*colGap)
	height := math.Max(240, headerH+float64(maxRows)*nodeH+float64(maxInt(maxRows-1, 0))*rowGap+footerH)

	for d := 0; d <= maxDepth; d++ {
		list := cols[d]
		x := padX + float64(d)*(nodeW+colGap)
		for idx, n := range list {
			n.x = x
			n.y = headerH + float64(idx)*(nodeH+rowGap)
		}
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-label="loaftap Origin Initiator DAG">`+"\n",
		width, height, width, height))
	b.WriteString(svgDefsAndStyles())
	b.WriteString(fmt.Sprintf(`<rect width="%.0f" height="%.0f" fill="#0d1117" rx="8"/>`+"\n", width, height))

	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="30" class="title">loaftap Origin Initiator DAG — %s</text>`+"\n",
		padX, xmlEscape(truncateStr(trace.TargetURL, 68))))
	b.WriteString(fmt.Sprintf(`<text x="%.1f" y="50" class="subtitle">Origins: %d | Initiator Edges: %d | Max Chain Depth: %d</text>`+"\n",
		padX, len(nodeMap), len(edges), maxDepth))

	// Draw edges first so nodes sit cleanly on top
	for _, ed := range edges {
		from := nodeMap[ed.from]
		to := nodeMap[ed.to]
		if from == nil || to == nil {
			continue
		}
		x1 := from.x + nodeW
		y1 := from.y + nodeH/2
		x2 := to.x
		y2 := to.y + nodeH/2
		if from == to || x2 <= x1 {
			x1 = from.x + nodeW/2
			y1 = from.y + nodeH
			x2 = to.x + nodeW/2
			y2 = to.y
		}
		cx1 := x1 + (x2-x1)*0.5
		cx2 := x2 - (x2-x1)*0.5

		stroke := "#484f58"
		dash := ""
		marker := "url(#arrow)"
		if ed.blocked {
			stroke = "#f85149"
			dash = ` stroke-dasharray="5,4"`
			marker = "url(#arrow-red)"
		} else if strings.EqualFold(to.category, "3p") {
			stroke = "#d29922"
		}
		b.WriteString(fmt.Sprintf(`<g><title>%s</title><path d="M %.1f %.1f C %.1f %.1f, %.1f %.1f, %.1f %.1f" fill="none" stroke="%s" stroke-width="1.6"%s marker-end="%s"/></g>`+"\n",
			xmlEscape(fmt.Sprintf("%s -> %s (%s, blocked=%t)", ed.from, ed.to, ed.resType, ed.blocked)),
			x1, y1, cx1, y1, cx2, y2, x2, y2, stroke, dash, marker))
	}

	// Draw nodes
	for d := 0; d <= maxDepth; d++ {
		for _, n := range cols[d] {
			border := "#30363d"
			badgeColor := "#d29922"
			if strings.EqualFold(n.category, "1p") {
				border = "#58a6ff"
				badgeColor = "#58a6ff"
			} else if n.blockingMs >= 50 {
				border = "#f85149"
				badgeColor = "#f85149"
			}

			label := strings.TrimPrefix(strings.TrimPrefix(n.origin, "https://"), "http://")
			sub := fmt.Sprintf("%s | %s | %.1fms blk", strings.ToUpper(n.category), formatBytes(n.xferBytes), n.blockingMs)
			if n.vendor != "" {
				sub = n.vendor + " | " + formatBytes(n.xferBytes)
			}

			b.WriteString(`<g>`)
			b.WriteString(fmt.Sprintf(`<title>%s</title>`, xmlEscape(fmt.Sprintf("%s (%s) transfer=%s blocking=%.1fms",
				n.origin, n.category, formatBytes(n.xferBytes), n.blockingMs))))
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" fill="#161b22" stroke="%s" stroke-width="1.4"/>`,
				n.x, n.y, nodeW, nodeH, border))
			b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="4" height="%.1f" rx="2" fill="%s"/>`,
				n.x+1, n.y+6, nodeH-12, badgeColor))
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="nodetitle">%s</text>`,
				n.x+12, n.y+23, xmlEscape(truncateStr(label, 25))))
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.1f" class="nodesub">%s</text>`,
				n.x+12, n.y+42, xmlEscape(truncateStr(sub, 28))))
			b.WriteString("</g>\n")
		}
	}

	b.WriteString("</svg>\n")
	return b.String()
}

func emptySVG(width, height float64, title, message string) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-label="%s">`+"\n",
		width, height, width, height, xmlEscape(title)))
	b.WriteString(svgDefsAndStyles())
	b.WriteString(fmt.Sprintf(`<rect width="%.0f" height="%.0f" fill="#0d1117" rx="8"/>`+"\n", width, height))
	b.WriteString(fmt.Sprintf(`<text x="24" y="36" class="title">%s</text>`+"\n", xmlEscape(title)))
	b.WriteString(fmt.Sprintf(`<rect x="24" y="58" width="%.0f" height="96" rx="6" fill="#161b22" stroke="#30363d"/>`+"\n", width-48))
	b.WriteString(fmt.Sprintf(`<text x="44" y="112" class="subtitle">%s</text>`+"\n", xmlEscape(message)))
	b.WriteString("</svg>\n")
	return b.String()
}

func svgDefsAndStyles() string {
	return `<defs>
  <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
    <path d="M 0 1 L 10 5 L 0 9 z" fill="#8b949e"/>
  </marker>
  <marker id="arrow-red" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto-start-reverse">
    <path d="M 0 1 L 10 5 L 0 9 z" fill="#f85149"/>
  </marker>
  <style>
    .title { font: 600 15px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace; fill: #e6edf3; }
    .subtitle { font: 400 12px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace; fill: #8b949e; }
    .legend { font: 500 11px -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, monospace; fill: #c9d1d9; }
    .axis { font: 400 10px ui-monospace, SFMono-Regular, Menlo, monospace; fill: #8b949e; }
    .barlabel { font: 600 11px ui-monospace, SFMono-Regular, Menlo, monospace; fill: #ffffff; }
    .scriptlabel { font: 500 10px ui-monospace, SFMono-Regular, Menlo, monospace; fill: #0d1117; }
    .nodetitle { font: 600 12px ui-monospace, SFMono-Regular, Menlo, monospace; fill: #e6edf3; }
    .nodesub { font: 400 10px ui-monospace, SFMono-Regular, Menlo, monospace; fill: #8b949e; }
  </style>
</defs>
`
}

func xmlEscape(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}

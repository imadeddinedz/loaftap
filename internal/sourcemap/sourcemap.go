// Package sourcemap implements a pure-Go Source Map v3 parser and Base64 VLQ decoder
// for mapping minified V8 execution coordinates and LoAF sourceCharPosition back to original source files.
package sourcemap

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const vlqBase = 32
const vlqMask = 31
const vlqCont = 32

var base64VLQTable = func() [128]int8 {
	var t [128]int8
	for i := range t {
		t[i] = -1
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	for i := 0; i < len(alphabet); i++ {
		t[alphabet[i]] = int8(i)
	}
	return t
}()

var sourceMappingURLRe = regexp.MustCompile(`(?m)^(?://[#@]\s*sourceMappingURL=|/\*[#@]\s*sourceMappingURL=)\s*([^\s*]+?)(?:\s*\*/)?\s*$`)

// rawMap mirrors ECMA-426 / Source Map v3 JSON payload.
type rawMap struct {
	Version        int      `json:"version"`
	File           string   `json:"file"`
	SourceRoot     string   `json:"sourceRoot"`
	Sources        []string `json:"sources"`
	SourcesContent []string `json:"sourcesContent"`
	Names          []string `json:"names"`
	Mappings       string   `json:"mappings"`
	IgnoreList     []int    `json:"ignoreList"`
}

// segment stores one decoded VLQ mapping entry on a generated line.
type segment struct {
	genCol    int
	hasSource bool
	sourceIdx int
	origLine  int // 0-based
	origCol   int // 0-based
	hasName   bool
	nameIdx   int
}

// SourceMap stores parsed VLQ mappings and optional embedded original source contents.
type SourceMap struct {
	File           string
	SourceRoot     string
	Sources        []string
	SourcesContent []string
	Names          []string
	IgnoreList     map[int]bool
	lines          [][]segment
}

// Parse decodes a Source Map v3 JSON document and eagerly parses all Base64 VLQ lines.
func Parse(raw []byte) (*SourceMap, error) {
	// Guard against XSSI prefix )]}' common in JS toolchains
	trimmed := strings.TrimSpace(string(raw))
	if strings.HasPrefix(trimmed, ")]}'") {
		if idx := strings.IndexByte(trimmed, '\n'); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[idx+1:])
		}
	}

	var rm rawMap
	if err := json.Unmarshal([]byte(trimmed), &rm); err != nil {
		return nil, fmt.Errorf("unmarshal source map: %w", err)
	}
	if rm.Version != 3 {
		return nil, fmt.Errorf("unsupported source map version %d", rm.Version)
	}

	ignore := make(map[int]bool, len(rm.IgnoreList))
	for _, idx := range rm.IgnoreList {
		ignore[idx] = true
	}

	sm := &SourceMap{
		File:           rm.File,
		SourceRoot:     rm.SourceRoot,
		Sources:        rm.Sources,
		SourcesContent: rm.SourcesContent,
		Names:          rm.Names,
		IgnoreList:     ignore,
	}
	if err := sm.decodeMappings(rm.Mappings); err != nil {
		return nil, err
	}
	return sm, nil
}

func (m *SourceMap) decodeMappings(mappings string) error {
	rawLines := strings.Split(mappings, ";")
	m.lines = make([][]segment, len(rawLines))

	var prevSrc, prevOrigLine, prevOrigCol, prevName int

	for lineIdx, rawLine := range rawLines {
		if rawLine == "" {
			continue
		}
		parts := strings.Split(rawLine, ",")
		segs := make([]segment, 0, len(parts))
		prevGenCol := 0

		for _, part := range parts {
			if part == "" {
				continue
			}
			vals, err := decodeVLQGroup(part)
			if err != nil {
				return fmt.Errorf("line %d segment %q: %w", lineIdx, part, err)
			}
			if len(vals) == 0 {
				continue
			}
			prevGenCol += vals[0]
			seg := segment{genCol: prevGenCol}
			if len(vals) >= 4 {
				prevSrc += vals[1]
				prevOrigLine += vals[2]
				prevOrigCol += vals[3]
				seg.hasSource = true
				seg.sourceIdx = prevSrc
				seg.origLine = prevOrigLine
				seg.origCol = prevOrigCol
				if len(vals) >= 5 {
					prevName += vals[4]
					seg.hasName = true
					seg.nameIdx = prevName
				}
			}
			segs = append(segs, seg)
		}
		sort.Slice(segs, func(i, j int) bool { return segs[i].genCol < segs[j].genCol })
		m.lines[lineIdx] = segs
	}
	return nil
}

func decodeVLQGroup(s string) ([]int, error) {
	var out []int
	i := 0
	for i < len(s) {
		var result, shift int
		cont := true
		for cont {
			if i >= len(s) {
				return nil, errors.New("truncated VLQ sequence")
			}
			ch := s[i]
			i++
			if ch >= 128 || base64VLQTable[ch] < 0 {
				return nil, fmt.Errorf("invalid base64 VLQ char %q", ch)
			}
			digit := int(base64VLQTable[ch])
			cont = (digit & vlqCont) != 0
			result += (digit & vlqMask) << shift
			shift += 5
		}
		if (result & 1) == 1 {
			out = append(out, -(result >> 1))
		} else {
			out = append(out, result>>1)
		}
	}
	return out, nil
}

// Lookup resolves a 0-based generated (line, column) back to its original file, 1-based line,
// 0-based col, optional identifier symbol, and source snippet when sourcesContent is embedded.
func (m *SourceMap) Lookup(zeroLine, zeroCol int) (file string, origLineOneBased, origColZeroBased int, symbol, snippet string, ok bool) {
	if m == nil || zeroLine < 0 || zeroLine >= len(m.lines) {
		return "", 0, 0, "", "", false
	}
	segs := m.lines[zeroLine]
	if len(segs) == 0 {
		return "", 0, 0, "", "", false
	}
	idx := sort.Search(len(segs), func(i int) bool { return segs[i].genCol > zeroCol }) - 1
	if idx < 0 {
		return "", 0, 0, "", "", false
	}
	seg := segs[idx]
	if !seg.hasSource || seg.sourceIdx < 0 || seg.sourceIdx >= len(m.Sources) {
		return "", 0, 0, "", "", false
	}
	file = m.Sources[seg.sourceIdx]
	if m.SourceRoot != "" && !strings.HasPrefix(file, m.SourceRoot) {
		file = strings.TrimRight(m.SourceRoot, "/") + "/" + strings.TrimLeft(file, "/")
	}
	if seg.hasName && seg.nameIdx >= 0 && seg.nameIdx < len(m.Names) {
		symbol = m.Names[seg.nameIdx]
	}
	if seg.sourceIdx < len(m.SourcesContent) {
		snippet = extractSnippet(m.SourcesContent[seg.sourceIdx], seg.origLine)
	}
	return file, seg.origLine + 1, seg.origCol, symbol, snippet, true
}

func extractSnippet(src string, zeroLine int) string {
	if src == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	if zeroLine < 0 || zeroLine >= len(lines) {
		return ""
	}
	start := zeroLine - 1
	if start < 0 {
		start = 0
	}
	end := zeroLine + 2
	if end > len(lines) {
		end = len(lines)
	}
	var b strings.Builder
	for i := start; i < end; i++ {
		marker := "  "
		if i == zeroLine {
			marker = "> "
		}
		fmt.Fprintf(&b, "%s%d | %s\n", marker, i+1, lines[i])
	}
	return strings.TrimRight(b.String(), "\n")
}

// ExtractSourceMappingURL returns the last sourceMappingURL directive in scriptSource, if present.
func ExtractSourceMappingURL(scriptSource string) string {
	matches := sourceMappingURLRe.FindAllStringSubmatch(scriptSource, -1)
	if len(matches) == 0 {
		return ""
	}
	return strings.TrimSpace(matches[len(matches)-1][1])
}

// ResolveURL resolves mapURL relative to scriptURL (returning inline data: URIs untouched).
func ResolveURL(scriptURL, mapURL string) string {
	if mapURL == "" || strings.HasPrefix(mapURL, "data:") {
		return mapURL
	}
	base, err := url.Parse(scriptURL)
	if err != nil {
		return mapURL
	}
	ref, err := url.Parse(mapURL)
	if err != nil {
		return mapURL
	}
	return base.ResolveReference(ref).String()
}

// CharPosToLineCol converts a 0-based UTF-16/rune character offset into 0-based line and column.
func CharPosToLineCol(sourceText string, charPos int) (zeroLine, zeroCol int) {
	if charPos <= 0 || sourceText == "" {
		return 0, 0
	}
	pos := 0
	for _, r := range sourceText {
		if pos >= charPos {
			break
		}
		if r == '\n' {
			zeroLine++
			zeroCol = 0
		} else {
			zeroCol++
		}
		// JS string indices are UTF-16 code units; surrogate pairs advance 2
		if r > 0xFFFF {
			pos += 2
		} else {
			pos++
		}
	}
	return zeroLine, zeroCol
}

// Resolver caches generated script sources and parsed SourceMaps per script URL.
type Resolver struct {
	client   *http.Client
	maxBytes int
	mu       sync.RWMutex
	sources  map[string]string
	maps     map[string]*SourceMap
}

// NewResolver constructs a thread-safe source-map cache and HTTP fetcher.
func NewResolver(client *http.Client, maxBytes int) *Resolver {
	if maxBytes <= 0 {
		maxBytes = 10 * 1024 * 1024
	}
	return &Resolver{
		client:   client,
		maxBytes: maxBytes,
		sources:  make(map[string]string),
		maps:     make(map[string]*SourceMap),
	}
}

// AddScriptSource stores a generated JS bundle's source text and eagerly parses inline data: sourcemaps.
func (r *Resolver) AddScriptSource(scriptURL, sourceText string) {
	if scriptURL == "" || sourceText == "" {
		return
	}
	r.mu.Lock()
	r.sources[scriptURL] = sourceText
	r.mu.Unlock()

	if rawURL := ExtractSourceMappingURL(sourceText); strings.HasPrefix(rawURL, "data:") {
		if sm, err := decodeDataMapURI(rawURL); err == nil {
			r.mu.Lock()
			r.maps[scriptURL] = sm
			r.mu.Unlock()
		}
	}
}

// FetchAndLoad fetches external .map references (or decodes data: URIs) for a captured script.
func (r *Resolver) FetchAndLoad(ctx context.Context, scriptURL, headerMapURL, scriptSource string) {
	if scriptSource != "" {
		r.AddScriptSource(scriptURL, scriptSource)
	}
	r.mu.RLock()
	_, already := r.maps[scriptURL]
	r.mu.RUnlock()
	if already {
		return
	}

	rawRef := strings.TrimSpace(headerMapURL)
	if rawRef == "" && scriptSource != "" {
		rawRef = ExtractSourceMappingURL(scriptSource)
	}
	if rawRef == "" {
		return
	}

	if strings.HasPrefix(rawRef, "data:") {
		if sm, err := decodeDataMapURI(rawRef); err == nil {
			r.mu.Lock()
			r.maps[scriptURL] = sm
			r.mu.Unlock()
		}
		return
	}

	if r.client == nil {
		return
	}
	resolved := ResolveURL(scriptURL, rawRef)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, resolved, nil)
	if err != nil {
		return
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(r.maxBytes)))
	if err != nil {
		return
	}
	if sm, err := Parse(body); err == nil {
		r.mu.Lock()
		r.maps[scriptURL] = sm
		r.mu.Unlock()
	}
}

// LookupCharPos translates a scriptURL + 0-based character offset (from W3C LoAF sourceCharPosition)
// into original source coordinates using cached generated source text + parsed SourceMap.
func (r *Resolver) LookupCharPos(scriptURL string, charPos int) (file string, origLine, origCol int, sym, snip string, ok bool) {
	if r == nil || scriptURL == "" {
		return "", 0, 0, "", "", false
	}
	r.mu.RLock()
	src := r.sources[scriptURL]
	sm := r.maps[scriptURL]
	r.mu.RUnlock()

	if sm == nil {
		return "", 0, 0, "", "", false
	}
	var line, col int
	if src != "" && charPos > 0 {
		line, col = CharPosToLineCol(src, charPos)
	}
	return sm.Lookup(line, col)
}

func decodeDataMapURI(uri string) (*SourceMap, error) {
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, errors.New("malformed data URI")
	}
	meta := uri[:comma]
	payload := uri[comma+1:]
	var raw []byte
	var err error
	if strings.Contains(strings.ToLower(meta), ";base64") {
		raw, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			raw, err = base64.RawStdEncoding.DecodeString(payload)
		}
	} else {
		decoded, uerr := url.QueryUnescape(payload)
		raw = []byte(decoded)
		err = uerr
	}
	if err != nil {
		return nil, err
	}
	return Parse(raw)
}

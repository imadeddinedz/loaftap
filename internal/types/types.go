// Package types defines the canonical domain structures shared across capture,
// source-map attribution, quarantine, pruning, diff statistics, reporting, MCP, and UI layers.
package types

import "time"

// AuditConfig specifies options for running a static or CDP browser capture.
type AuditConfig struct {
	TargetURL         string        `json:"targetUrl"`
	CDP               bool          `json:"cdp"`
	BestEffort        bool          `json:"bestEffort"`
	BrowserPath       string        `json:"browserPath,omitempty"`
	Iterations        int           `json:"iterations"`
	Width             int           `json:"width"`
	Height            int           `json:"height"`
	Mobile            bool          `json:"mobile"`
	DeviceScaleFactor float64       `json:"deviceScaleFactor,omitempty"`
	TimeoutMs         int           `json:"timeoutMs"`
	SettleMs          int           `json:"settleMs"`
	Journey           []JourneyStep `json:"journey,omitempty"`
	Allowed3PHosts    []string      `json:"allowed3pHosts,omitempty"`
	Quarantine        bool          `json:"quarantine"`
	Prune             bool          `json:"prune"`
	ResolveSourceMaps bool          `json:"resolveSourceMaps"`
	MaxSourceMapBytes int           `json:"maxSourceMapBytes,omitempty"`
}

// JourneyStep describes one deterministic browser interaction during capture.
type JourneyStep struct {
	Action   string `json:"action"`             // "wait", "click", "scroll", "hover", "type", "viewport"
	Selector string `json:"selector,omitempty"` // CSS selector for click/hover/type
	Value    string `json:"value,omitempty"`    // text to type
	WaitMs   int    `json:"waitMs,omitempty"`
	ScrollY  int    `json:"scrollY,omitempty"`
	Width    int    `json:"width,omitempty"`
	Height   int    `json:"height,omitempty"`
}

// AuditTrace is the self-contained diagnostic artifact emitted by loaftap audit.
type AuditTrace struct {
	Version          string               `json:"version"`
	TargetURL        string               `json:"targetUrl"`
	CapturedAt       time.Time            `json:"capturedAt"`
	Mode             string               `json:"mode"` // "static", "cdp", "quarantine"
	Viewport         ViewportInfo         `json:"viewport"`
	Iterations       int                  `json:"iterations"`
	ChromiumVersion  string               `json:"chromiumVersion,omitempty"`
	StaticAudit      *StaticAuditResult   `json:"staticAudit,omitempty"`
	Metrics          SummaryMetrics       `json:"metrics"`
	IterationSamples []IterationMetrics   `json:"iterationSamples,omitempty"`
	LoAFEntries      []LoAFEntry          `json:"loafEntries,omitempty"`
	ReflowEvents     []ReflowEvent        `json:"reflowEvents,omitempty"`
	Transfers        []ResourceTransfer   `json:"transfers,omitempty"`
	InitiatorGraph   []InitiatorEdge      `json:"initiatorGraph,omitempty"`
	OriginLedger     []OriginSummary      `json:"originLedger,omitempty"`
	JSCoverage       []ScriptCoverage     `json:"jsCoverage,omitempty"`
	CSSCoverage      []StylesheetCoverage `json:"cssCoverage,omitempty"`
	Quarantine       *QuarantineResult    `json:"quarantine,omitempty"`
	Prune            *PruneReport         `json:"prune,omitempty"`
	Findings         []Finding            `json:"findings,omitempty"`
	Timing           CaptureTiming        `json:"timing"`
}

// ViewportInfo records the logical viewport dimensions used for the run.
type ViewportInfo struct {
	Width  int  `json:"width"`
	Height int  `json:"height"`
	Mobile bool `json:"mobile"`
}

// CaptureTiming records self-audit overhead metrics for CLI stats/benchmarks.
type CaptureTiming struct {
	StaticMs   int64  `json:"staticMs"`
	CaptureMs  int64  `json:"captureMs"`
	AnalysisMs int64  `json:"analysisMs"`
	TotalMs    int64  `json:"totalMs"`
	RSSBytes   uint64 `json:"rssBytes,omitempty"`
}

// StaticAuditResult holds Tier-1 zero-browser HTML/head/bloat findings.
type StaticAuditResult struct {
	HTTPStatus           int      `json:"httpStatus"`
	HTMLBytes            int      `json:"htmlBytes"`
	BlockingHeadScripts  []string `json:"blockingHeadScripts,omitempty"`
	AsyncDeferScripts    []string `json:"asyncDeferScripts,omitempty"`
	BlockingStylesheets  []string `json:"blockingStylesheets,omitempty"`
	PreloadHints         []string `json:"preloadHints,omitempty"`
	MissingImgDimensions []string `json:"missingImgDimensions,omitempty"`
	JSONLDCount          int      `json:"jsonLdCount"`
	InlineScriptBytes    int      `json:"inlineScriptBytes"`
	InlineStyleBytes     int      `json:"inlineStyleBytes"`
	VendorSignatures     []string `json:"vendorSignatures,omitempty"`
	ExternalOrigins      []string `json:"externalOrigins,omitempty"`
	HasViewportMeta      bool     `json:"hasViewportMeta"`
	Title                string   `json:"title,omitempty"`
}

// SummaryMetrics holds aggregated run medians/totals across iterations.
type SummaryMetrics struct {
	TTFBMs              float64 `json:"ttfbMs"`
	FCPMs               float64 `json:"fcpMs"`
	LCPMs               float64 `json:"lcpMs"`
	LCPElement          string  `json:"lcpElement,omitempty"`
	CLS                 float64 `json:"cls"`
	INPMs               float64 `json:"inpMs"`
	LoAFCount           int     `json:"loafCount"`
	TotalLoAFDurationMs float64 `json:"totalLoafDurationMs"`
	TotalBlockingMs     float64 `json:"totalBlockingMs"`
	P95LoAFBlockingMs   float64 `json:"p95LoafBlockingMs"`
	ForcedReflowCount   int     `json:"forcedReflowCount"`
	DOMNodes            int     `json:"domNodes"`
	JSHeapUsedBytes     int64   `json:"jsHeapUsedBytes"`
	TransferBytes       int64   `json:"transferBytes"`
	TotalJSBytes        int64   `json:"totalJsBytes"`
	UnusedJSBytes       int64   `json:"unusedJsBytes"`
	TotalCSSBytes       int64   `json:"totalCssBytes"`
	UnusedCSSBytes      int64   `json:"unusedCssBytes"`
	ConsoleErrors       int     `json:"consoleErrors"`
}

// IterationMetrics represents one individual iteration pass used for statistical tests.
type IterationMetrics struct {
	Iteration           int     `json:"iteration"`
	Mode                string  `json:"mode,omitempty"` // "default", "1p_only", "1p_plus_3p"
	TTFBMs              float64 `json:"ttfbMs"`
	FCPMs               float64 `json:"fcpMs"`
	LCPMs               float64 `json:"lcpMs"`
	CLS                 float64 `json:"cls"`
	INPMs               float64 `json:"inpMs"`
	LoAFCount           int     `json:"loafCount"`
	TotalLoAFDurationMs float64 `json:"totalLoafDurationMs"`
	TotalBlockingMs     float64 `json:"totalBlockingMs"`
	TransferBytes       int64   `json:"transferBytes"`
	UnusedJSBytes       int64   `json:"unusedJsBytes"`
	UnusedCSSBytes      int64   `json:"unusedCssBytes"`
}

// LoAFEntry captures a W3C PerformanceLongAnimationFrameTiming record.
type LoAFEntry struct {
	ID                  string       `json:"id"`
	StartTimeMs         float64      `json:"startTimeMs"`
	DurationMs          float64      `json:"durationMs"`
	BlockingDurationMs  float64      `json:"blockingDurationMs"`
	RenderStartMs       float64      `json:"renderStartMs"`
	StyleAndLayoutMs    float64      `json:"styleAndLayoutStartMs"`
	FirstUIEventMs      float64      `json:"firstUiEventTimestampMs,omitempty"`
	InteractionTrigger  string       `json:"interactionTrigger,omitempty"`
	Scripts             []LoAFScript `json:"scripts,omitempty"`
}

// LoAFScript attributes work inside a Long Animation Frame to a specific script and source location.
type LoAFScript struct {
	Invoker             string  `json:"invoker"`
	InvokerType         string  `json:"invokerType"` // "classic-script", "module-script", "event-listener", "user-callback", "resolve-promise", "reject-promise"
	SourceURL           string  `json:"sourceUrl"`
	SourceFunctionName  string  `json:"sourceFunctionName,omitempty"`
	SourceCharPosition  int     `json:"sourceCharPosition,omitempty"`
	ExecutionStartMs    float64 `json:"executionStartMs"`
	DurationMs          float64 `json:"durationMs"`
	ForcedStyleAndLayoutMs float64 `json:"forcedStyleAndLayoutDurationMs,omitempty"`
	PauseDurationMs     float64 `json:"pauseDurationMs,omitempty"`
	Origin              string  `json:"origin,omitempty"`
	Category            string  `json:"category,omitempty"` // "1p" or "3p"
	OriginalFile        string  `json:"originalFile,omitempty"`
	OriginalLine        int     `json:"originalLine,omitempty"`
	OriginalCol         int     `json:"originalCol,omitempty"`
	OriginalSymbol      string  `json:"originalSymbol,omitempty"`
	SourceSnippet       string  `json:"sourceSnippet,omitempty"`
}

// ReflowEvent captures a forced synchronous style/layout event attributed to a call frame.
type ReflowEvent struct {
	TimestampMs  float64 `json:"timestampMs"`
	DurationMs   float64 `json:"durationMs"`
	ScriptURL    string  `json:"scriptUrl"`
	FunctionName string  `json:"functionName,omitempty"`
	LineNumber   int     `json:"lineNumber,omitempty"`
	ColumnNumber int     `json:"columnNumber,omitempty"`
	OriginalFile string  `json:"originalFile,omitempty"`
	OriginalLine int     `json:"originalLine,omitempty"`
}

// ResourceTransfer logs one network request/response including initiator lineage.
type ResourceTransfer struct {
	RequestID     string   `json:"requestId"`
	URL           string   `json:"url"`
	Origin        string   `json:"origin"`
	Host          string   `json:"host"`
	Category      string   `json:"category"` // "1p" or "3p"
	ResourceType  string   `json:"resourceType"`
	StatusCode    int      `json:"statusCode"`
	MimeType      string   `json:"mimeType,omitempty"`
	EncodedBytes  int64    `json:"encodedBytes"`
	DecodedBytes  int64    `json:"decodedBytes"`
	DurationMs    float64  `json:"durationMs"`
	Blocking      bool     `json:"blocking,omitempty"`
	BlockedByGate bool     `json:"blockedByGate,omitempty"`
	InitiatorType string   `json:"initiatorType,omitempty"`
	InitiatorURL  string   `json:"initiatorUrl,omitempty"`
	InitiatorHost string   `json:"initiatorHost,omitempty"`
	InitiatorChain []string `json:"initiatorChain,omitempty"`
}

// InitiatorEdge represents a directed dependency Parent -> Child across origins/scripts.
type InitiatorEdge struct {
	ParentOrigin string `json:"parentOrigin"`
	ChildOrigin  string `json:"childOrigin"`
	ParentURL    string `json:"parentUrl"`
	ChildURL     string `json:"childUrl"`
	ResourceType string `json:"resourceType"`
	Depth        int    `json:"depth"`
	Blocked      bool   `json:"blocked,omitempty"`
}

// ByteSpan defines a contiguous byte interval [StartOffset, EndOffset).
type ByteSpan struct {
	StartOffset int `json:"startOffset"`
	EndOffset   int `json:"endOffset"`
}

// ScriptCoverage stores V8 precise coverage and unused ranges for one JS resource.
type ScriptCoverage struct {
	ScriptID     string     `json:"scriptId"`
	URL          string     `json:"url"`
	Origin       string     `json:"origin"`
	Category     string     `json:"category"` // "1p" or "3p"
	TotalBytes   int64      `json:"totalBytes"`
	UsedBytes    int64      `json:"usedBytes"`
	UnusedBytes  int64      `json:"unusedBytes"`
	UnusedPct    float64    `json:"unusedPct"`
	UnusedRanges []ByteSpan `json:"unusedRanges,omitempty"`
	HasSourceMap bool       `json:"hasSourceMap"`
	SourceFiles  []string   `json:"sourceFiles,omitempty"`
}

// CSSRuleSpan records a stylesheet rule byte range and whether it matched any DOM element.
type CSSRuleSpan struct {
	StartOffset int    `json:"startOffset"`
	EndOffset   int    `json:"endOffset"`
	Selector    string `json:"selector,omitempty"`
	Used        bool   `json:"used"`
}

// StylesheetCoverage stores Blink CSS rule usage and raw CSS text for layout-verified pruning.
type StylesheetCoverage struct {
	StyleSheetID string        `json:"styleSheetId"`
	SourceURL    string        `json:"sourceUrl"`
	Origin       string        `json:"origin"`
	Category     string        `json:"category"` // "1p" or "3p"
	SourceText   string        `json:"sourceText,omitempty"`
	TotalBytes   int64         `json:"totalBytes"`
	UsedBytes    int64         `json:"usedBytes"`
	UnusedBytes  int64         `json:"unusedBytes"`
	UnusedPct    float64       `json:"unusedPct"`
	Rules        []CSSRuleSpan `json:"rules,omitempty"`
}

// OriginSummary aggregates byte waste, LoAF stalls, and child hosts per origin/vendor.
type OriginSummary struct {
	Origin             string   `json:"origin"`
	Host               string   `json:"host"`
	Category           string   `json:"category"` // "1p" or "3p"
	VendorName         string   `json:"vendorName,omitempty"`
	ResourceCount      int      `json:"resourceCount"`
	TransferBytes      int64    `json:"transferBytes"`
	TotalJSBytes       int64    `json:"totalJsBytes"`
	UnusedJSBytes      int64    `json:"unusedJsBytes"`
	TotalCSSBytes      int64    `json:"totalCssBytes"`
	UnusedCSSBytes     int64    `json:"unusedCssBytes"`
	LoAFCount          int      `json:"loafCount"`
	LoAFDurationMs     float64  `json:"loafDurationMs"`
	LoAFBlockingMs     float64  `json:"loafBlockingMs"`
	ReflowCount        int      `json:"reflowCount"`
	InitiatedHosts     []string `json:"initiatedHosts,omitempty"`
	ShareOfBlockingPct float64  `json:"shareOfBlockingPct"`
}

// HARSnapshot stores a pinned HTTP asset response for deterministic 2-pass quarantine replay.
type HARSnapshot struct {
	URL         string            `json:"url"`
	Method      string            `json:"method"`
	StatusCode  int               `json:"statusCode"`
	Headers     map[string]string `json:"headers,omitempty"`
	Body        []byte            `json:"body,omitempty"`
	MimeType    string            `json:"mimeType,omitempty"`
	Is3P        bool              `json:"is3p"`
}

// QuarantineResult holds the 2-pass HAR-pinned A/B isolation scorecard (1P-Only vs 1P+3P).
type QuarantineResult struct {
	Enabled            bool              `json:"enabled"`
	IterationsPerArm   int               `json:"iterationsPerArm"`
	PinnedAssetCount   int               `json:"pinnedAssetCount"`
	Allowed3PHosts     []string          `json:"allowed3pHosts,omitempty"`
	Observed3PHosts    []string          `json:"observed3pHosts,omitempty"`
	UnauthorizedHosts  []string          `json:"unauthorizedHosts,omitempty"`
	OnePOnly           SummaryMetrics    `json:"onePOnly"`
	With3P             SummaryMetrics    `json:"with3P"`
	LCPDeltaMs         float64           `json:"lcpDeltaMs"`
	BlockingDeltaMs    float64           `json:"blockingDeltaMs"`
	LoAFCountDelta     int               `json:"loafCountDelta"`
	TransferDeltaBytes int64             `json:"transferDeltaBytes"`
	BlockingStat       *MetricComparison `json:"blockingStat,omitempty"`
	LCPStat            *MetricComparison `json:"lcpStat,omitempty"`
}

// LayoutInvariantReport proves pruned assets caused zero structural/visual layout breakage.
type LayoutInvariantReport struct {
	Verified         bool     `json:"verified"`
	ViewportsChecked []string `json:"viewportsChecked,omitempty"`
	ElementsChecked  int      `json:"elementsChecked"`
	MaxBoxDeltaPx    float64  `json:"maxBoxDeltaPx"`
	StyleMismatches  int      `json:"styleMismatches"`
	NewConsoleErrors int      `json:"newConsoleErrors"`
	Failures         []string `json:"failures,omitempty"`
}

// PatchHunk summarizes a single source file reduction produced by the dead-code pruner.
type PatchHunk struct {
	TargetURL       string   `json:"targetUrl"`
	FilePath        string   `json:"filePath"`
	Kind            string   `json:"kind"` // "css" | "js"
	OriginalBytes   int      `json:"originalBytes"`
	PrunedBytes     int      `json:"prunedBytes"`
	SavedBytes      int      `json:"savedBytes"`
	RemovedRules    int      `json:"removedRules"`
	SkippedDynamic  int      `json:"skippedDynamic"`
	SampleSelectors []string `json:"sampleSelectors,omitempty"`
}

// PruneReport holds the layout-verified dead CSS/JS removal patch and metrics.
type PruneReport struct {
	Generated       bool                  `json:"generated"`
	TotalSavedBytes int                   `json:"totalSavedBytes"`
	RulesRemoved    int                   `json:"rulesRemoved"`
	FilesModified   int                   `json:"filesModified"`
	Hunks           []PatchHunk           `json:"hunks,omitempty"`
	UnifiedDiff     string                `json:"unifiedDiff,omitempty"`
	PrunedOverrides map[string]string     `json:"-"` // URL -> pruned source content for shadow verification
	LayoutInvariant LayoutInvariantReport `json:"layoutInvariant"`
}

// Finding represents an actionable diagnostic finding exportable to CLI, Markdown, or SARIF 2.1.0.
type Finding struct {
	RuleID       string  `json:"ruleId"`
	Severity     string  `json:"severity"` // "critical", "high", "medium", "info"
	Title        string  `json:"title"`
	Detail       string  `json:"detail"`
	Origin       string  `json:"origin,omitempty"`
	SourceFile   string  `json:"sourceFile,omitempty"`
	Line         int     `json:"line,omitempty"`
	Column       int     `json:"column,omitempty"`
	ImpactMs     float64 `json:"impactMs,omitempty"`
	ImpactBytes  int64   `json:"impactBytes,omitempty"`
}

// MetricComparison holds non-parametric Mann-Whitney U & Cliff's Delta test outputs.
type MetricComparison struct {
	Name          string  `json:"name"`
	Unit          string  `json:"unit"`
	HigherIsWorse bool    `json:"higherIsWorse"`
	BaseMedian    float64 `json:"baseMedian"`
	PRMedian      float64 `json:"prMedian"`
	BaseMAD       float64 `json:"baseMad"`
	PRMAD         float64 `json:"prMad"`
	Delta         float64 `json:"delta"`
	DeltaPct      float64 `json:"deltaPct"`
	UStatistic    float64 `json:"uStatistic"`
	PValue        float64 `json:"pValue"`
	CliffsDelta   float64 `json:"cliffsDelta"`
	Magnitude     string  `json:"magnitude"` // "negligible", "small", "medium", "large"
	Significant   bool    `json:"significant"`
	Regressed     bool    `json:"regressed"`
	Improved      bool    `json:"improved"`
}

// OriginDelta tracks byte/blocking shifts for one script/resource origin between base and PR.
type OriginDelta struct {
	Origin          string  `json:"origin"`
	Category        string  `json:"category"`
	BaseBlockingMs  float64 `json:"baseBlockingMs"`
	PRBlockingMs    float64 `json:"prBlockingMs"`
	BlockingDeltaMs float64 `json:"blockingDeltaMs"`
	BaseBytes       int64   `json:"baseBytes"`
	PRBytes         int64   `json:"prBytes"`
	BytesDelta      int64   `json:"bytesDelta"`
	Status          string  `json:"status"` // "added", "removed", "regressed", "improved", "unchanged"
}

// DiffThresholds configures statistical regression and domain-drift CI fail gates.
type DiffThresholds struct {
	Alpha          float64 `json:"alpha"`          // default 0.05
	MinCliffsDelta float64 `json:"minCliffsDelta"` // default 0.33 (medium effect)
	MaxBlockingDeltaMs float64 `json:"maxBlockingDeltaMs"`
	MaxLCPDeltaMs  float64 `json:"maxLcpDeltaMs"`
	MaxCLSDelta    float64 `json:"maxClsDelta"`
	FailOn3PDrift  bool    `json:"failOn3pDrift"`
	Allowed3PHosts []string `json:"allowed3pHosts,omitempty"`
}

// DiffReport is the statistical comparison between Base and PR trace captures.
type DiffReport struct {
	BaseURL                string             `json:"baseUrl"`
	PRURL                  string             `json:"prUrl"`
	BaseIterations         int                `json:"baseIterations"`
	PRIterations           int                `json:"prIterations"`
	Thresholds             DiffThresholds     `json:"thresholds"`
	Comparisons            []MetricComparison `json:"comparisons"`
	OriginDeltas           []OriginDelta      `json:"originDeltas,omitempty"`
	TransitiveHostsAdded   []string           `json:"transitiveHostsAdded,omitempty"`
	TransitiveHostsRemoved []string           `json:"transitiveHostsRemoved,omitempty"`
	UnauthorizedHosts      []string           `json:"unauthorizedHosts,omitempty"`
	Passed                 bool               `json:"passed"`
	FailureReasons         []string           `json:"failureReasons,omitempty"`
}

// StatsEntry stores one local CLI run in the cumulative stats ledger (~/.config/loaftap/stats.jsonl).
type StatsEntry struct {
	Timestamp          time.Time `json:"timestamp"`
	Command            string    `json:"command"`
	TargetURL          string    `json:"targetUrl"`
	Mode               string    `json:"mode"`
	DurationMs         int64     `json:"durationMs"`
	LoAFBlockingMs     float64   `json:"loafBlockingMs"`
	DeadBytesFound     int64     `json:"deadBytesFound"`
	PruneBytesSaved    int64     `json:"pruneBytesSaved"`
	UnauthorizedHosts  int       `json:"unauthorizedHosts"`
}

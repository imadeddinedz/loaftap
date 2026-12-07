// loaftap embedded SPA — zero external dependencies, pure ES module.

const SVG_NS = "http://www.w3.org/2000/svg";

const DEMO_TRACE = {
  version: "1.0.0",
  targetUrl: "https://shop.example-demo.local/products/running-shoe",
  capturedAt: "2026-12-04T18:30:00Z",
  mode: "quarantine",
  viewport: { width: 1280, height: 800, mobile: false },
  iterations: 5,
  chromiumVersion: "HeadlessChrome/131.0.6778.85",
  staticAudit: {
    httpStatus: 200,
    htmlBytes: 84210,
    blockingHeadScripts: [
      "https://cdn.example-demo.local/js/vendor-legacy.js",
      "https://tag-manager.thirdparty.local/gtm.js?id=GTM-DEMO99"
    ],
    asyncDeferScripts: [
      "https://shop.example-demo.local/assets/app.8f21a.js"
    ],
    blockingStylesheets: [
      "https://shop.example-demo.local/assets/theme.css",
      "https://shop.example-demo.local/assets/unused-modals.css"
    ],
    preloadHints: ["https://shop.example-demo.local/assets/hero.avif"],
    missingImgDimensions: ["https://cdn.example-demo.local/img/promo-banner.png"],
    jsonLdCount: 2,
    inlineScriptBytes: 6120,
    inlineStyleBytes: 2480,
    vendorSignatures: ["Google Tag Manager", "ChatWidget Pro", "SessionReplay SDK"],
    externalOrigins: [
      "https://tag-manager.thirdparty.local",
      "https://analytics.thirdparty.local",
      "https://chatwidget.thirdparty.local",
      "https://replay-cdn.thirdparty.local"
    ],
    hasViewportMeta: true,
    title: "AeroStride Pro | Example Demo Store"
  },
  metrics: {
    ttfbMs: 142.0,
    fcpMs: 790.0,
    lcpMs: 2480.0,
    lcpElement: "img.hero-product-photo",
    cls: 0.042,
    inpMs: 264.0,
    loafCount: 4,
    totalLoafDurationMs: 682.0,
    totalBlockingMs: 482.0,
    p95LoafBlockingMs: 178.0,
    forcedReflowCount: 7,
    domNodes: 1640,
    jsHeapUsedBytes: 28410240,
    transferBytes: 1482000,
    totalJsBytes: 912400,
    unusedJsBytes: 514800,
    totalCssBytes: 184200,
    unusedCssBytes: 132600,
    consoleErrors: 1
  },
  loafEntries: [
    {
      id: "loaf-1",
      startTimeMs: 310,
      durationMs: 148,
      blockingDurationMs: 98,
      renderStartMs: 432,
      styleAndLayoutStartMs: 441,
      scripts: [
        {
          invoker: "SCRIPT[src='/assets/app.8f21a.js']",
          invokerType: "module-script",
          sourceUrl: "https://shop.example-demo.local/assets/app.8f21a.js",
          sourceFunctionName: "hydrateProductGallery",
          executionStartMs: 314,
          durationMs: 66,
          forcedStyleAndLayoutDurationMs: 12,
          origin: "https://shop.example-demo.local",
          category: "1p",
          originalFile: "src/components/ProductGallery.tsx",
          originalLine: 114,
          originalCol: 17,
          originalSymbol: "hydrateProductGallery",
          sourceSnippet: "const rect = trackEl.getBoundingClientRect(); // forced layout during hydration"
        },
        {
          invoker: "https://tag-manager.thirdparty.local/gtm.js",
          invokerType: "classic-script",
          sourceUrl: "https://tag-manager.thirdparty.local/gtm.js?id=GTM-DEMO99",
          sourceFunctionName: "evalInjectedTags",
          executionStartMs: 384,
          durationMs: 48,
          forcedStyleAndLayoutDurationMs: 0,
          origin: "https://tag-manager.thirdparty.local",
          category: "3p"
        }
      ]
    },
    {
      id: "loaf-2",
      startTimeMs: 560,
      durationMs: 228,
      blockingDurationMs: 178,
      renderStartMs: 758,
      styleAndLayoutStartMs: 769,
      firstUiEventTimestampMs: 564,
      interactionTrigger: "pointerdown button#add-to-cart",
      scripts: [
        {
          invoker: "button#add-to-cart.onclick",
          invokerType: "event-listener",
          sourceUrl: "https://shop.example-demo.local/assets/app.8f21a.js",
          sourceFunctionName: "handleAddToCart",
          executionStartMs: 566,
          durationMs: 44,
          forcedStyleAndLayoutDurationMs: 4,
          origin: "https://shop.example-demo.local",
          category: "1p",
          originalFile: "src/cart/useCartActions.ts",
          originalLine: 52,
          originalCol: 9,
          originalSymbol: "handleAddToCart",
          sourceSnippet: "dispatchCartSync(sku, qty);"
        },
        {
          invoker: "window.ReplayRecorder.captureDom",
          invokerType: "user-callback",
          sourceUrl: "https://replay-cdn.thirdparty.local/v4/recorder.min.js",
          sourceFunctionName: "snapshotTree",
          executionStartMs: 614,
          durationMs: 142,
          forcedStyleAndLayoutDurationMs: 38,
          origin: "https://replay-cdn.thirdparty.local",
          category: "3p",
          sourceSnippet: "nodes.forEach(n => styles.push(getComputedStyle(n).cssText));"
        }
      ]
    },
    {
      id: "loaf-3",
      startTimeMs: 890,
      durationMs: 174,
      blockingDurationMs: 124,
      renderStartMs: 1038,
      styleAndLayoutStartMs: 1048,
      scripts: [
        {
          invoker: "ChatWidget.boot",
          invokerType: "resolve-promise",
          sourceUrl: "https://chatwidget.thirdparty.local/embed.js",
          sourceFunctionName: "mountFloatingLauncher",
          executionStartMs: 896,
          durationMs: 136,
          forcedStyleAndLayoutDurationMs: 26,
          origin: "https://chatwidget.thirdparty.local",
          category: "3p"
        }
      ]
    },
    {
      id: "loaf-4",
      startTimeMs: 1180,
      durationMs: 132,
      blockingDurationMs: 82,
      renderStartMs: 1296,
      styleAndLayoutStartMs: 1303,
      scripts: [
        {
          invoker: "AnalyticsBeacon.flush",
          invokerType: "user-callback",
          sourceUrl: "https://analytics.thirdparty.local/collect.js",
          sourceFunctionName: "serializeSession",
          executionStartMs: 1185,
          durationMs: 104,
          forcedStyleAndLayoutDurationMs: 18,
          origin: "https://analytics.thirdparty.local",
          category: "3p"
        }
      ]
    }
  ],
  reflowEvents: [
    {
      timestampMs: 344,
      durationMs: 12.4,
      scriptUrl: "https://shop.example-demo.local/assets/app.8f21a.js",
      functionName: "hydrateProductGallery",
      lineNumber: 1,
      columnNumber: 48210,
      originalFile: "src/components/ProductGallery.tsx",
      originalLine: 114
    },
    {
      timestampMs: 652,
      durationMs: 38.2,
      scriptUrl: "https://replay-cdn.thirdparty.local/v4/recorder.min.js",
      functionName: "snapshotTree",
      lineNumber: 1,
      columnNumber: 91204
    }
  ],
  initiatorGraph: [
    {
      parentOrigin: "https://shop.example-demo.local",
      childOrigin: "https://tag-manager.thirdparty.local",
      parentUrl: "https://shop.example-demo.local/products/running-shoe",
      childUrl: "https://tag-manager.thirdparty.local/gtm.js?id=GTM-DEMO99",
      resourceType: "Script",
      depth: 1,
      blocked: false
    },
    {
      parentOrigin: "https://shop.example-demo.local",
      childOrigin: "https://shop.example-demo.local",
      parentUrl: "https://shop.example-demo.local/products/running-shoe",
      childUrl: "https://shop.example-demo.local/assets/app.8f21a.js",
      resourceType: "Script",
      depth: 0,
      blocked: false
    },
    {
      parentOrigin: "https://tag-manager.thirdparty.local",
      childOrigin: "https://analytics.thirdparty.local",
      parentUrl: "https://tag-manager.thirdparty.local/gtm.js?id=GTM-DEMO99",
      childUrl: "https://analytics.thirdparty.local/collect.js",
      resourceType: "Script",
      depth: 2,
      blocked: false
    },
    {
      parentOrigin: "https://tag-manager.thirdparty.local",
      childOrigin: "https://chatwidget.thirdparty.local",
      parentUrl: "https://tag-manager.thirdparty.local/gtm.js?id=GTM-DEMO99",
      childUrl: "https://chatwidget.thirdparty.local/embed.js",
      resourceType: "Script",
      depth: 2,
      blocked: false
    },
    {
      parentOrigin: "https://analytics.thirdparty.local",
      childOrigin: "https://replay-cdn.thirdparty.local",
      parentUrl: "https://analytics.thirdparty.local/collect.js",
      childUrl: "https://replay-cdn.thirdparty.local/v4/recorder.min.js",
      resourceType: "Script",
      depth: 3,
      blocked: true
    }
  ],
  originLedger: [
    {
      origin: "https://shop.example-demo.local",
      host: "shop.example-demo.local",
      category: "1p",
      vendorName: "First-Party App",
      resourceCount: 14,
      transferBytes: 412000,
      totalJsBytes: 248000,
      unusedJsBytes: 82400,
      totalCssBytes: 184200,
      unusedCssBytes: 132600,
      loafCount: 2,
      loafDurationMs: 110,
      loafBlockingMs: 84,
      reflowCount: 2,
      initiatedHosts: ["tag-manager.thirdparty.local"],
      shareOfBlockingPct: 17.4
    },
    {
      origin: "https://tag-manager.thirdparty.local",
      host: "tag-manager.thirdparty.local",
      category: "3p",
      vendorName: "Google Tag Manager",
      resourceCount: 3,
      transferBytes: 164000,
      totalJsBytes: 164000,
      unusedJsBytes: 98200,
      totalCssBytes: 0,
      unusedCssBytes: 0,
      loafCount: 1,
      loafDurationMs: 48,
      loafBlockingMs: 36,
      reflowCount: 0,
      initiatedHosts: ["analytics.thirdparty.local", "chatwidget.thirdparty.local"],
      shareOfBlockingPct: 7.5
    },
    {
      origin: "https://analytics.thirdparty.local",
      host: "analytics.thirdparty.local",
      category: "3p",
      vendorName: "Analytics Collect",
      resourceCount: 5,
      transferBytes: 192000,
      totalJsBytes: 148000,
      unusedJsBytes: 91000,
      totalCssBytes: 0,
      unusedCssBytes: 0,
      loafCount: 1,
      loafDurationMs: 104,
      loafBlockingMs: 82,
      reflowCount: 1,
      initiatedHosts: ["replay-cdn.thirdparty.local"],
      shareOfBlockingPct: 17.0
    },
    {
      origin: "https://chatwidget.thirdparty.local",
      host: "chatwidget.thirdparty.local",
      category: "3p",
      vendorName: "ChatWidget Pro",
      resourceCount: 6,
      transferBytes: 318000,
      totalJsBytes: 186400,
      unusedJsBytes: 134200,
      totalCssBytes: 0,
      unusedCssBytes: 0,
      loafCount: 1,
      loafDurationMs: 136,
      loafBlockingMs: 124,
      reflowCount: 2,
      shareOfBlockingPct: 25.7
    },
    {
      origin: "https://replay-cdn.thirdparty.local",
      host: "replay-cdn.thirdparty.local",
      category: "3p",
      vendorName: "SessionReplay SDK",
      resourceCount: 4,
      transferBytes: 396000,
      totalJsBytes: 166000,
      unusedJsBytes: 109000,
      totalCssBytes: 0,
      unusedCssBytes: 0,
      loafCount: 1,
      loafDurationMs: 142,
      loafBlockingMs: 156,
      reflowCount: 2,
      shareOfBlockingPct: 32.4
    }
  ],
  jsCoverage: [
    {
      scriptId: "s1",
      url: "https://shop.example-demo.local/assets/app.8f21a.js",
      origin: "https://shop.example-demo.local",
      category: "1p",
      totalBytes: 248000,
      usedBytes: 165600,
      unusedBytes: 82400,
      unusedPct: 33.2,
      hasSourceMap: true,
      sourceFiles: ["src/components/ProductGallery.tsx", "src/cart/useCartActions.ts"]
    },
    {
      scriptId: "s2",
      url: "https://chatwidget.thirdparty.local/embed.js",
      origin: "https://chatwidget.thirdparty.local",
      category: "3p",
      totalBytes: 186400,
      usedBytes: 52200,
      unusedBytes: 134200,
      unusedPct: 72.0,
      hasSourceMap: false
    },
    {
      scriptId: "s3",
      url: "https://replay-cdn.thirdparty.local/v4/recorder.min.js",
      origin: "https://replay-cdn.thirdparty.local",
      category: "3p",
      totalBytes: 166000,
      usedBytes: 57000,
      unusedBytes: 109000,
      unusedPct: 65.7,
      hasSourceMap: false
    }
  ],
  cssCoverage: [
    {
      styleSheetId: "css1",
      sourceUrl: "https://shop.example-demo.local/assets/theme.css",
      origin: "https://shop.example-demo.local",
      category: "1p",
      totalBytes: 118400,
      usedBytes: 42100,
      unusedBytes: 76300,
      unusedPct: 64.4
    },
    {
      styleSheetId: "css2",
      sourceUrl: "https://shop.example-demo.local/assets/unused-modals.css",
      origin: "https://shop.example-demo.local",
      category: "1p",
      totalBytes: 65800,
      usedBytes: 9500,
      unusedBytes: 56300,
      unusedPct: 85.6
    }
  ],
  quarantine: {
    enabled: true,
    iterationsPerArm: 5,
    pinnedAssetCount: 32,
    allowed3pHosts: ["tag-manager.thirdparty.local", "analytics.thirdparty.local"],
    observed3pHosts: [
      "tag-manager.thirdparty.local",
      "analytics.thirdparty.local",
      "chatwidget.thirdparty.local",
      "replay-cdn.thirdparty.local"
    ],
    unauthorizedHosts: ["chatwidget.thirdparty.local", "replay-cdn.thirdparty.local"],
    onePOnly: {
      ttfbMs: 138,
      fcpMs: 640,
      lcpMs: 1490,
      cls: 0.014,
      inpMs: 68,
      loafCount: 1,
      totalLoafDurationMs: 110,
      totalBlockingMs: 84,
      transferBytes: 412000
    },
    with3P: {
      ttfbMs: 142,
      fcpMs: 790,
      lcpMs: 2480,
      cls: 0.042,
      inpMs: 264,
      loafCount: 4,
      totalLoafDurationMs: 682,
      totalBlockingMs: 482,
      transferBytes: 1482000
    },
    lcpDeltaMs: 990,
    blockingDeltaMs: 398,
    loafCountDelta: 3,
    transferDeltaBytes: 1070000,
    blockingStat: {
      name: "Total LoAF Blocking",
      unit: "ms",
      higherIsWorse: true,
      baseMedian: 84,
      prMedian: 482,
      baseMad: 9.5,
      prMad: 34.0,
      delta: 398,
      deltaPct: 473.8,
      uStatistic: 0,
      pValue: 0.0079,
      cliffsDelta: 1.0,
      magnitude: "large",
      significant: true,
      regressed: true,
      improved: false
    },
    lcpStat: {
      name: "Largest Contentful Paint",
      unit: "ms",
      higherIsWorse: true,
      baseMedian: 1490,
      prMedian: 2480,
      baseMad: 45,
      prMad: 110,
      delta: 990,
      deltaPct: 66.4,
      uStatistic: 0,
      pValue: 0.0079,
      cliffsDelta: 1.0,
      magnitude: "large",
      significant: true,
      regressed: true,
      improved: false
    }
  },
  prune: {
    generated: true,
    totalSavedBytes: 124900,
    rulesRemoved: 342,
    filesModified: 2,
    hunks: [
      {
        targetUrl: "https://shop.example-demo.local/assets/theme.css",
        filePath: "assets/theme.css",
        kind: "css",
        originalBytes: 118400,
        prunedBytes: 47200,
        savedBytes: 71200,
        removedRules: 198,
        skippedDynamic: 14,
        sampleSelectors: [".legacy-carousel-v1", ".holiday-banner-2023", ".mega-menu-fallback"]
      },
      {
        targetUrl: "https://shop.example-demo.local/assets/unused-modals.css",
        filePath: "assets/unused-modals.css",
        kind: "css",
        originalBytes: 65800,
        prunedBytes: 12100,
        savedBytes: 53700,
        removedRules: 144,
        skippedDynamic: 6,
        sampleSelectors: [".newsletter-popup-xl", ".sweepstakes-drawer", ".legacy-size-guide"]
      }
    ],
    unifiedDiff: [
      "--- a/assets/theme.css",
      "+++ b/assets/theme.css",
      "@@ -142,14 +142,3 @@",
      " .hero-product-photo { display: block; width: 100%; aspect-ratio: 16 / 10; }",
      "-.legacy-carousel-v1 { display: grid; grid-template-columns: repeat(4, 1fr); gap: 24px; }",
      "-.legacy-carousel-v1__slide { min-height: 420px; box-shadow: 0 12px 32px rgba(0,0,0,.18); }",
      "-.holiday-banner-2023 { background: linear-gradient(90deg, #991b1b, #b45309); padding: 18px; }",
      "-.mega-menu-fallback { position: fixed; inset: 0; z-index: 9999; }",
      " .btn-add-to-cart { background: #0284c7; color: #fff; border-radius: 8px; }",
      "--- a/assets/unused-modals.css",
      "+++ b/assets/unused-modals.css",
      "@@ -18,9 +18,2 @@",
      "-.newsletter-popup-xl { width: 680px; padding: 36px; border-radius: 16px; }",
      "-.sweepstakes-drawer { transform: translateX(100%); transition: transform .25s ease; }",
      "-.legacy-size-guide { table-layout: fixed; border-collapse: collapse; }",
      " .cart-drawer[data-open='true'] { display: flex; }"
    ].join("\n"),
    layoutInvariant: {
      verified: true,
      viewportsChecked: ["1280x800", "390x844"],
      elementsChecked: 412,
      maxBoxDeltaPx: 0.0,
      styleMismatches: 0,
      newConsoleErrors: 0
    }
  },
  findings: [
    {
      ruleId: "LOAF-3P-REPLAY",
      severity: "critical",
      title: "SessionReplay SDK triggers 142 ms LoAF & forced getComputedStyle reflow",
      detail: "snapshotTree() walked DOM nodes synchronously inside pointerdown interaction, adding 156 ms blocking time.",
      origin: "https://replay-cdn.thirdparty.local",
      sourceFile: "https://replay-cdn.thirdparty.local/v4/recorder.min.js",
      impactMs: 156,
      impactBytes: 109000
    },
    {
      ruleId: "3P-UNAUTHORIZED-HOST",
      severity: "high",
      title: "Two unauthorized third-party hosts loaded transitively via GTM",
      detail: "chatwidget.thirdparty.local and replay-cdn.thirdparty.local are absent from allowed3pHosts.",
      origin: "https://tag-manager.thirdparty.local",
      impactMs: 280,
      impactBytes: 714000
    },
    {
      ruleId: "CSS-DEAD-RULES",
      severity: "medium",
      title: "124.9 KB of unused CSS safely prunable with zero layout shift",
      detail: "342 unmatched rules across theme.css and unused-modals.css passed desktop & mobile layout-invariant verification.",
      origin: "https://shop.example-demo.local",
      sourceFile: "assets/theme.css",
      impactBytes: 124900
    },
    {
      ruleId: "LOAF-1P-HYDRATION",
      severity: "medium",
      title: "Forced layout read in ProductGallery hydration",
      detail: "getBoundingClientRect() interleaved with DOM mutations during module hydration.",
      origin: "https://shop.example-demo.local",
      sourceFile: "src/components/ProductGallery.tsx",
      line: 114,
      column: 17,
      impactMs: 66
    }
  ],
  timing: { staticMs: 42, captureMs: 6840, analysisMs: 410, totalMs: 7292, rssBytes: 44040192 }
};

const DEMO_DIFF_REPORT = {
  baseUrl: "https://shop.example-demo.local/products/running-shoe (main)",
  prUrl: "https://pr-412.shop.example-demo.local/products/running-shoe",
  baseIterations: 7,
  prIterations: 7,
  thresholds: {
    alpha: 0.05,
    minCliffsDelta: 0.33,
    maxBlockingDeltaMs: 40,
    maxLcpDeltaMs: 150,
    maxClsDelta: 0.02,
    failOn3pDrift: true,
    allowed3pHosts: ["tag-manager.thirdparty.local", "analytics.thirdparty.local"]
  },
  comparisons: [
    {
      name: "Total LoAF Blocking",
      unit: "ms",
      higherIsWorse: true,
      baseMedian: 218,
      prMedian: 482,
      baseMad: 18,
      prMad: 34,
      delta: 264,
      deltaPct: 121.1,
      uStatistic: 1.0,
      pValue: 0.0021,
      cliffsDelta: 0.96,
      magnitude: "large",
      significant: true,
      regressed: true,
      improved: false
    },
    {
      name: "LCP",
      unit: "ms",
      higherIsWorse: true,
      baseMedian: 1760,
      prMedian: 2480,
      baseMad: 60,
      prMad: 110,
      delta: 720,
      deltaPct: 40.9,
      uStatistic: 2.0,
      pValue: 0.0041,
      cliffsDelta: 0.92,
      magnitude: "large",
      significant: true,
      regressed: true,
      improved: false
    },
    {
      name: "INP",
      unit: "ms",
      higherIsWorse: true,
      baseMedian: 112,
      prMedian: 264,
      baseMad: 14,
      prMad: 28,
      delta: 152,
      deltaPct: 135.7,
      uStatistic: 0.0,
      pValue: 0.0012,
      cliffsDelta: 1.0,
      magnitude: "large",
      significant: true,
      regressed: true,
      improved: false
    },
    {
      name: "Unused CSS",
      unit: "KB",
      higherIsWorse: true,
      baseMedian: 162,
      prMedian: 129.5,
      baseMad: 2,
      prMad: 1.5,
      delta: -32.5,
      deltaPct: -20.1,
      uStatistic: 0.0,
      pValue: 0.0018,
      cliffsDelta: -1.0,
      magnitude: "large",
      significant: true,
      regressed: false,
      improved: true
    }
  ],
  originDeltas: [
    {
      origin: "https://replay-cdn.thirdparty.local",
      category: "3p",
      baseBlockingMs: 0,
      prBlockingMs: 156,
      blockingDeltaMs: 156,
      baseBytes: 0,
      prBytes: 396000,
      bytesDelta: 396000,
      status: "added"
    },
    {
      origin: "https://chatwidget.thirdparty.local",
      category: "3p",
      baseBlockingMs: 18,
      prBlockingMs: 124,
      blockingDeltaMs: 106,
      baseBytes: 140000,
      prBytes: 318000,
      bytesDelta: 178000,
      status: "regressed"
    },
    {
      origin: "https://shop.example-demo.local",
      category: "1p",
      baseBlockingMs: 92,
      prBlockingMs: 84,
      blockingDeltaMs: -8,
      baseBytes: 448000,
      prBytes: 412000,
      bytesDelta: -36000,
      status: "improved"
    }
  ],
  transitiveHostsAdded: ["replay-cdn.thirdparty.local"],
  transitiveHostsRemoved: [],
  unauthorizedHosts: ["chatwidget.thirdparty.local", "replay-cdn.thirdparty.local"],
  passed: false,
  failureReasons: [
    "Total LoAF Blocking regressed by +264.0 ms (p=0.0021, Cliff's d=0.96, threshold <= 40.0 ms)",
    "LCP regressed by +720.0 ms (p=0.0041, threshold <= 150.0 ms)",
    "Unauthorized 3P hosts detected: chatwidget.thirdparty.local, replay-cdn.thirdparty.local"
  ]
};

const state = {
  health: null,
  summaries: [],
  activeTrace: null,
  activeIndex: -1,
  isDemo: false,
  diffReport: null,
  selectedLoafId: null,
  selectedOrigin: null
};

const $ = (id) => document.getElementById(id);

function esc(val) {
  return String(val ?? "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function fmtMs(v) {
  if (v == null || Number.isNaN(Number(v))) return "—";
  return `${Number(v).toFixed(1)} ms`;
}

function fmtBytes(b) {
  const n = Number(b || 0);
  if (Math.abs(n) < 1024) return `${n} B`;
  if (Math.abs(n) < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  return `${(n / (1024 * 1024)).toFixed(2)} MB`;
}

function fmtSigned(v, suffix = "") {
  const n = Number(v || 0);
  const sign = n > 0 ? "+" : "";
  return `${sign}${n.toFixed(1)}${suffix}`;
}

function toast(msg) {
  const region = $("toast-region");
  const el = document.createElement("div");
  el.className = "toast";
  el.textContent = msg;
  region.appendChild(el);
  setTimeout(() => el.remove(), 3600);
}

function svgEl(tag, attrs = {}, text = null) {
  const el = document.createElementNS(SVG_NS, tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v !== undefined && v !== null) el.setAttribute(k, String(v));
  }
  if (text !== null) el.textContent = text;
  return el;
}

// --- Theme Management ---
function initTheme() {
  const saved = localStorage.getItem("loaftap-theme");
  const prefersLight = window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches;
  const theme = saved || (prefersLight ? "light" : "dark");
  applyTheme(theme);

  $("btn-theme").addEventListener("click", () => {
    const current = document.documentElement.getAttribute("data-theme") || "dark";
    const next = current === "dark" ? "light" : "dark";
    localStorage.setItem("loaftap-theme", next);
    applyTheme(next);
  });
}

function applyTheme(theme) {
  document.documentElement.setAttribute("data-theme", theme);
  const btn = $("btn-theme");
  const isDark = theme === "dark";
  btn.setAttribute("aria-pressed", String(isDark));
  btn.setAttribute("aria-label", isDark ? "Switch to light theme" : "Switch to dark theme");
  $("theme-icon").textContent = isDark ? "☀" : "☾";
  $("theme-label").textContent = isDark ? "Light" : "Dark";
}

// --- Accessible ARIA Tabs ---
function initTabs() {
  const tablist = document.querySelector('[role="tablist"]');
  const tabs = Array.from(tablist.querySelectorAll('[role="tab"]'));

  function activateTab(tab, focusIt = false) {
    for (const t of tabs) {
      const selected = t === tab;
      t.setAttribute("aria-selected", String(selected));
      t.setAttribute("tabindex", selected ? "0" : "-1");
      const panel = $(t.getAttribute("aria-controls"));
      if (panel) panel.hidden = !selected;
    }
    if (focusIt) tab.focus();
  }

  tabs.forEach((tab, idx) => {
    tab.addEventListener("click", () => activateTab(tab));
    tab.addEventListener("keydown", (e) => {
      let nextIdx = null;
      if (e.key === "ArrowRight") nextIdx = (idx + 1) % tabs.length;
      else if (e.key === "ArrowLeft") nextIdx = (idx - 1 + tabs.length) % tabs.length;
      else if (e.key === "Home") nextIdx = 0;
      else if (e.key === "End") nextIdx = tabs.length - 1;
      if (nextIdx !== null) {
        e.preventDefault();
        activateTab(tabs[nextIdx], true);
      }
    });
  });
}

// --- API & Trace Loading ---
async function apiFetch(url, options = {}) {
  const resp = await fetch(url, options);
  const text = await resp.text();
  let data = null;
  try { data = text ? JSON.parse(text) : null; } catch { data = text; }
  if (!resp.ok) {
    const errMsg = (data && data.error) ? data.error : `HTTP ${resp.status}`;
    throw new Error(errMsg);
  }
  return data;
}

async function bootstrap() {
  try {
    state.health = await apiFetch("/api/health");
    const canAudit = Boolean(state.health?.capabilities?.audit);
    const toggleBtn = $("btn-toggle-audit");
    if (!canAudit) {
      toggleBtn.title = "Audit runner not attached to this static server";
    }

    await refreshTraceList();
    if (state.summaries.length > 0) {
      await loadTraceByIndex(0);
    } else {
      renderEmptyState("No server traces captured yet. Run loaftap audit <url> or open New Audit to measure real browser metrics.");
    }
  } catch {
    renderEmptyState("Static UI mode: no backend server attached. Run loaftap ui or click Load Demo explicitly.");
  }
}

async function refreshTraceList() {
  const data = await apiFetch("/api/traces");
  state.summaries = Array.isArray(data?.traces) ? data.traces : [];
  renderTraceSelectors();
}

function renderTraceSelectors() {
  const select = $("trace-select");
  const baseSel = $("diff-base-select");
  const prSel = $("diff-pr-select");
  [select, baseSel, prSel].forEach((el) => { el.innerHTML = ""; });

  if (state.summaries.length === 0) {
    const emptyOpt = document.createElement("option");
    emptyOpt.value = "";
    emptyOpt.textContent = "No traces (Ready)";
    select.appendChild(emptyOpt);
    const opt = document.createElement("option");
    opt.value = "demo";
    opt.textContent = "Synthetic Fixture (Opt-in)";
    select.appendChild(opt);
    [baseSel, prSel].forEach((el) => {
      const o = document.createElement("option");
      o.value = "";
      o.textContent = "No server traces";
      el.appendChild(o);
    });
    return;
  }

  state.summaries.forEach((s) => {
    const label = `#${s.index} · ${s.mode} · ${s.targetUrl}`;
    [select, baseSel, prSel].forEach((el) => {
      const opt = document.createElement("option");
      opt.value = String(s.index);
      opt.textContent = label;
      el.appendChild(opt);
    });
  });

  if (state.summaries.length > 1) {
    baseSel.value = "0";
    prSel.value = "1";
  }
}

async function loadTraceByIndex(idx) {
  const trace = await apiFetch(`/api/traces/${idx}`);
  state.activeTrace = trace;
  state.activeIndex = idx;
  state.isDemo = false;
  $("trace-select").value = String(idx);
  updateSourceBadge();
  renderAll();
}

function loadDemoTrace() {
  state.activeTrace = structuredClone(DEMO_TRACE);
  state.activeIndex = -1;
  state.isDemo = true;
  state.diffReport = structuredClone(DEMO_DIFF_REPORT);
  updateSourceBadge();
  renderAll();
}

function updateSourceBadge() {
  const badge = $("source-badge");
  if (!state.activeTrace) {
    badge.className = "badge badge-info";
    badge.textContent = "Ready (0 Traces)";
  } else if (state.isDemo) {
    badge.className = "badge badge-warn";
    badge.textContent = "Synthetic Fixture";
  } else {
    badge.className = "badge badge-ok";
    badge.textContent = `Live Trace #${state.activeIndex}`;
  }
}

function renderEmptyState(message) {
  state.activeTrace = null;
  state.activeIndex = -1;
  state.isDemo = false;
  state.diffReport = null;
  state.selectedLoafId = null;
  state.selectedOrigin = null;
  updateSourceBadge();

  $("trace-meta").innerHTML = `
    <div class="meta-item"><span class="meta-label">Target URL</span><span class="meta-value mono">None</span></div>
    <div class="meta-item"><span class="meta-label">Mode</span><span class="meta-value">Ready (idle)</span></div>
    <div class="meta-item"><span class="meta-label">Viewport</span><span class="meta-value">-</span></div>
    <div class="meta-item"><span class="meta-label">Captured</span><span class="meta-value mono">-</span></div>
    <div class="meta-item"><span class="meta-label">Engine</span><span class="meta-value mono">tier-1 static / CDP</span></div>
    <div class="meta-item"><span class="meta-label">Status</span><span class="meta-value">Waiting for input</span></div>
  `;

  const emptyCards = [
    { label: "LCP", value: "-", sub: "Waiting for capture" },
    { label: "INP", value: "-", sub: "0 forced reflows" },
    { label: "CLS", value: "-", sub: "No trace loaded" },
    { label: "LoAF Blocking", value: "-", sub: "0 LoAFs" },
    { label: "Dead JS + CSS", value: "-", sub: "Coverage pending" },
    { label: "3P Blocking Share", value: "-", sub: "Origin ledger empty" }
  ];
  $("kpi-cards").innerHTML = emptyCards.map((c) => `
    <div class="kpi-card">
      <div class="kpi-label">${esc(c.label)}</div>
      <div class="kpi-value">${esc(c.value)}</div>
      <div class="kpi-sub">${esc(c.sub)}</div>
    </div>
  `).join("");

  const fSvg = $("flamegraph-svg");
  fSvg.innerHTML = "";
  fSvg.setAttribute("viewBox", "0 0 600 120");
  fSvg.style.minWidth = "";
  fSvg.appendChild(svgEl("text", { x: 20, y: 60, fill: "var(--text-muted)", "font-size": 14 }, "No trace loaded. Capture an audit above or open Demo."));
  $("loaf-inspector").innerHTML = `<h3>Frame / Script Inspector</h3><p class="muted">${esc(message || "Select or run an audit to inspect frame timings.")}</p>`;

  const dSvg = $("dag-svg");
  dSvg.innerHTML = "";
  dSvg.setAttribute("viewBox", "0 0 600 120");
  dSvg.appendChild(svgEl("text", { x: 20, y: 60, fill: "var(--text-muted)", "font-size": 14 }, "No trace loaded. Initiator DAG populates after audit."));
  $("dag-details").innerHTML = '<p class="muted">No initiator data loaded.</p>';

  $("invariant-badge-slot").innerHTML = '<span class="badge badge-info">Ready</span>';
  $("prune-summary").innerHTML = "";
  $("prune-invariant-detail").innerHTML = '<p class="muted">Run an audit with prune enabled to inspect dead CSS/JS hunks.</p>';
  $("prune-hunks").innerHTML = "";
  $("coverage-breakdown").innerHTML = '<p class="muted">No coverage breakdown available yet.</p>';
  $("unified-diff-view").textContent = "No unified diff generated.";
  $("quarantine-root").innerHTML = '<div class="card"><p class="muted">Quarantine A/B isolation comparison populates after capturing 1P-only vs 1P+3P runs.</p></div>';
  $("diff-root").innerHTML = '<div class="card"><p class="muted">Select two server traces or click <strong>Demo Diff</strong> to inspect a statistical regression scorecard.</p></div>';
  $("findings-root").innerHTML = '<div class="card"><p class="muted">Diagnostic findings populate after a static or CDP trace completes.</p></div>';
}

// --- Top Metadata & KPIs ---
function renderAll() {
  const trace = state.activeTrace;
  if (!trace) return;
  state.selectedLoafId = null;
  state.selectedOrigin = null;

  renderMeta(trace);
  renderKPIs(trace);
  renderFlamegraph(trace);
  renderDAG(trace);
  renderPrune(trace);
  renderQuarantine(trace);
  renderDiff(state.diffReport);
  renderFindings(trace);
}

function renderMeta(trace) {
  const vp = trace.viewport || {};
  const timing = trace.timing || {};
  $("trace-meta").innerHTML = `
    <div class="meta-item"><span class="meta-label">Target URL</span><span class="meta-value mono">${esc(trace.targetUrl)}</span></div>
    <div class="meta-item"><span class="meta-label">Mode</span><span class="meta-value">${esc(trace.mode || "static")} (${trace.iterations || 1} iter)</span></div>
    <div class="meta-item"><span class="meta-label">Viewport</span><span class="meta-value">${vp.width || 0}×${vp.height || 0} ${vp.mobile ? "Mobile" : "Desktop"}</span></div>
    <div class="meta-item"><span class="meta-label">Captured</span><span class="meta-value mono">${esc(trace.capturedAt || "—")}</span></div>
    <div class="meta-item"><span class="meta-label">Engine</span><span class="meta-value mono">${esc(trace.chromiumVersion || "tier-1 static")}</span></div>
    <div class="meta-item"><span class="meta-label">Audit Cost</span><span class="meta-value mono">${timing.totalMs ? `${timing.totalMs} ms` : "—"}</span></div>
  `;
}

function renderKPIs(trace) {
  const m = trace.metrics || {};
  const totalDead = (m.unusedJsBytes || 0) + (m.unusedCssBytes || 0);
  const totalAssets = (m.totalJsBytes || 0) + (m.totalCssBytes || 0);
  const deadPct = totalAssets > 0 ? ((totalDead / totalAssets) * 100).toFixed(1) : "0.0";
  const thirdPartyShare = (trace.originLedger || [])
    .filter((o) => o.category === "3p")
    .reduce((acc, o) => acc + (o.shareOfBlockingPct || 0), 0);

  const cards = [
    { label: "LCP", value: fmtMs(m.lcpMs), sub: m.lcpElement || "Largest paint" },
    { label: "INP", value: fmtMs(m.inpMs), sub: `${m.forcedReflowCount || 0} forced reflows` },
    { label: "CLS", value: Number(m.cls || 0).toFixed(3), sub: `${m.domNodes || 0} DOM nodes` },
    { label: "LoAF Blocking", value: fmtMs(m.totalBlockingMs), sub: `${m.loafCount || 0} LoAFs · P95 ${fmtMs(m.p95LoafBlockingMs)}` },
    { label: "Dead JS + CSS", value: fmtBytes(totalDead), sub: `${deadPct}% of ${fmtBytes(totalAssets)}` },
    { label: "3P Blocking Share", value: `${thirdPartyShare.toFixed(1)}%`, sub: `${fmtBytes(m.transferBytes)} transferred` }
  ];

  $("kpi-cards").innerHTML = cards.map((c) => `
    <div class="kpi-card">
      <div class="kpi-label">${esc(c.label)}</div>
      <div class="kpi-value">${esc(c.value)}</div>
      <div class="kpi-sub">${esc(c.sub)}</div>
    </div>
  `).join("");
}

// --- Tab 1: Interactive SVG LoAF Flamegraph ---
function renderFlamegraph(trace) {
  const svg = $("flamegraph-svg");
  svg.innerHTML = "";
  const entries = trace.loafEntries || [];
  if (entries.length === 0) {
    svg.setAttribute("viewBox", "0 0 600 120");
    svg.appendChild(svgEl("text", { x: 20, y: 60, fill: "var(--text-muted)", "font-size": 14 }, "No Long Animation Frames captured in this trace."));
    return;
  }

  const filter = $("loaf-filter").value;
  const zoom = Number($("loaf-zoom").value || 1);
  $("loaf-zoom-val").textContent = `${zoom}×`;

  const filtered = entries.filter((e) => {
    if (filter === "blocking") return (e.blockingDurationMs || 0) > 0 || (e.durationMs || 0) > 50;
    if (filter === "3p") return (e.scripts || []).some((s) => s.category === "3p");
    if (filter === "1p") return (e.scripts || []).some((s) => s.category === "1p");
    return true;
  });

  if (filtered.length === 0) {
    svg.setAttribute("viewBox", "0 0 600 120");
    svg.appendChild(svgEl("text", { x: 20, y: 60, fill: "var(--text-muted)", "font-size": 14 }, "No LoAF frames match the selected filter."));
    return;
  }

  const minT = Math.min(...filtered.map((e) => e.startTimeMs));
  const maxT = Math.max(...filtered.map((e) => e.startTimeMs + e.durationMs));
  const span = Math.max(100, maxT - minT);

  const width = Math.round(920 * zoom);
  const padLeft = 110;
  const padRight = 24;
  const plotW = width - padLeft - padRight;
  const rowH = 66;
  const topY = 34;
  const height = topY + filtered.length * rowH + 24;

  svg.setAttribute("viewBox", `0 0 ${width} ${height}`);
  svg.style.minWidth = `${width}px`;

  const xScale = (ms) => padLeft + ((ms - minT) / span) * plotW;
  const wScale = (dur) => Math.max(4, (dur / span) * plotW);

  // Time axis grid
  const ticks = 6;
  for (let i = 0; i <= ticks; i++) {
    const tVal = minT + (span * i) / ticks;
    const x = xScale(tVal);
    svg.appendChild(svgEl("line", { x1: x, y1: 22, x2: x, y2: height - 12, stroke: "var(--border)", "stroke-dasharray": "3 3" }));
    svg.appendChild(svgEl("text", { x, y: 16, fill: "var(--text-muted)", "font-size": 11, "text-anchor": "middle" }, `${Math.round(tVal)} ms`));
  }

  filtered.forEach((entry, idx) => {
    const y = topY + idx * rowH;
    svg.appendChild(svgEl("text", { x: 10, y: y + 18, fill: "var(--text)", "font-size": 12, "font-weight": 700 }, entry.id || `LoAF #${idx + 1}`));
    svg.appendChild(svgEl("text", { x: 10, y: y + 34, fill: "var(--text-muted)", "font-size": 11 }, `${entry.durationMs.toFixed(0)}ms (${entry.blockingDurationMs.toFixed(0)}ms blk)`));

    const fx = xScale(entry.startTimeMs);
    const fw = wScale(entry.durationMs);
    const nonBlockMs = Math.min(50, entry.durationMs);
    const nonBlockW = wScale(nonBlockMs);

    // Frame container bar
    const frameGroup = svgEl("g", {
      class: "svg-bar",
      tabindex: "0",
      role: "button",
      "aria-label": `${entry.id}, duration ${entry.durationMs}ms, blocking ${entry.blockingDurationMs}ms`
    });
    frameGroup.appendChild(svgEl("rect", {
      x: fx, y: y + 4, width: fw, height: 22, rx: 4,
      fill: "var(--bg-surface)", stroke: "var(--border-strong)"
    }));
    if (fw > nonBlockW) {
      frameGroup.appendChild(svgEl("rect", {
        x: fx + nonBlockW, y: y + 4, width: fw - nonBlockW, height: 22, rx: 3,
        fill: "var(--color-blocking)", opacity: "0.35"
      }));
    }
    // 50ms threshold line inside frame
    if (entry.durationMs > 50) {
      const tx = fx + nonBlockW;
      frameGroup.appendChild(svgEl("line", {
        x1: tx, y1: y + 2, x2: tx, y2: y + 28,
        stroke: "var(--bad)", "stroke-width": 1.5, "stroke-dasharray": "3 2"
      }));
    }
    frameGroup.appendChild(svgEl("text", {
      x: fx + 6, y: y + 19, fill: "var(--text)", "font-size": 11, "font-weight": 600
    }, entry.interactionTrigger ? `⚡ ${entry.interactionTrigger}` : `Frame ${entry.durationMs.toFixed(0)} ms`));

    const selectFrame = () => showLoafInspector(entry, null, trace.reflowEvents || []);
    frameGroup.addEventListener("click", selectFrame);
    frameGroup.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") { e.preventDefault(); selectFrame(); }
    });
    svg.appendChild(frameGroup);

    // Nested scripts lane
    const scripts = (entry.scripts || []).filter((s) => filter === "all" || filter === "blocking" || s.category === filter);
    scripts.forEach((sc) => {
      const sx = xScale(sc.executionStartMs || entry.startTimeMs);
      const sw = wScale(sc.durationMs || 10);
      const fill = sc.forcedStyleAndLayoutDurationMs > 15
        ? "var(--color-reflow)"
        : (sc.category === "3p" ? "var(--color-3p)" : "var(--color-1p)");

      const sg = svgEl("g", {
        class: "svg-bar",
        tabindex: "0",
        role: "button",
        "aria-label": `${sc.sourceFunctionName || sc.invoker}, ${sc.category || "unknown"}, ${sc.durationMs}ms`
      });
      sg.appendChild(svgEl("rect", {
        x: sx, y: y + 30, width: sw, height: 22, rx: 4,
        fill, opacity: "0.9"
      }));
      if (sw > 48) {
        const label = sc.originalSymbol || sc.sourceFunctionName || sc.invokerType || "script";
        sg.appendChild(svgEl("text", {
          x: sx + 5, y: y + 45, fill: "#ffffff", "font-size": 11, "font-weight": 600
        }, label.slice(0, Math.max(4, Math.floor(sw / 7)))));
      }
      const selectScript = () => showLoafInspector(entry, sc, trace.reflowEvents || []);
      sg.addEventListener("click", selectScript);
      sg.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") { e.preventDefault(); selectScript(); }
      });
      svg.appendChild(sg);
    });
  });
}

function showLoafInspector(entry, script, reflows) {
  const box = $("loaf-inspector");
  const relatedReflows = reflows.filter((r) => r.timestampMs >= entry.startTimeMs && r.timestampMs <= entry.startTimeMs + entry.durationMs);

  let html = `<h3>${esc(entry.id || "LoAF Frame")}</h3>`;
  html += `<dl class="kv-list">
    <dt>Window</dt><dd class="mono">${fmtMs(entry.startTimeMs)} → ${fmtMs(entry.startTimeMs + entry.durationMs)}</dd>
    <dt>Duration</dt><dd>${fmtMs(entry.durationMs)} (Blocking: <strong>${fmtMs(entry.blockingDurationMs)}</strong>)</dd>
    <dt>Trigger</dt><dd class="mono">${esc(entry.interactionTrigger || "Passive / Script task")}</dd>
    <dt>Render / Style</dt><dd class="mono">${fmtMs(entry.renderStartMs)} / ${fmtMs(entry.styleAndLayoutStartMs)}</dd>
  </dl>`;

  if (script) {
    const loc = script.originalFile
      ? `${script.originalFile}:${script.originalLine || 1}:${script.originalCol || 1}`
      : script.sourceUrl;
    html += `<hr style="border-color:var(--border)">
      <h4>Script Attribution</h4>
      <dl class="kv-list">
        <dt>Category</dt><dd><span class="badge ${script.category === "3p" ? "badge-warn" : "badge-info"}">${esc((script.category || "?").toUpperCase())}</span></dd>
        <dt>Invoker</dt><dd class="mono">${esc(script.invoker)} (${esc(script.invokerType)})</dd>
        <dt>Symbol</dt><dd class="mono">${esc(script.originalSymbol || script.sourceFunctionName || "anonymous")}</dd>
        <dt>Source Map</dt><dd class="mono">${esc(loc)}</dd>
        <dt>Duration</dt><dd>${fmtMs(script.durationMs)} (Forced Layout: ${fmtMs(script.forcedStyleAndLayoutDurationMs || 0)})</dd>
        <dt>Origin</dt><dd class="mono">${esc(script.origin || "—")}</dd>
      </dl>`;
    if (script.sourceSnippet) {
      html += `<pre class="snippet-box">${esc(script.sourceSnippet)}</pre>`;
    }
  }

  if (relatedReflows.length > 0) {
    html += `<h4 style="margin-top:12px">Correlated Forced Reflows (${relatedReflows.length})</h4>`;
    html += relatedReflows.map((rf) => `<div class="snippet-box">${esc(rf.functionName || "reflow")} · ${fmtMs(rf.durationMs)} at ${esc(rf.originalFile ? `${rf.originalFile}:${rf.originalLine}` : rf.scriptUrl)}</div>`).join("");
  }

  box.innerHTML = html;
}

// --- Tab 2: SVG 3P Initiator DAG ---
function renderDAG(trace) {
  const svg = $("dag-svg");
  svg.innerHTML = "";
  const edges = trace.initiatorGraph || [];
  const ledger = trace.originLedger || [];

  const originsMap = new Map();
  ledger.forEach((o) => originsMap.set(o.origin, { ...o, depth: o.category === "1p" ? 0 : 1 }));
  edges.forEach((e) => {
    if (!originsMap.has(e.parentOrigin)) {
      originsMap.set(e.parentOrigin, { origin: e.parentOrigin, host: e.parentOrigin, category: "1p", depth: Math.max(0, (e.depth || 1) - 1) });
    }
    const existing = originsMap.get(e.childOrigin) || { origin: e.childOrigin, host: e.childOrigin, category: "3p" };
    existing.depth = Math.max(existing.depth || 0, e.depth || 1);
    if (e.blocked) existing.hasBlocked = true;
    originsMap.set(e.childOrigin, existing);
  });

  const nodes = Array.from(originsMap.values());
  if (nodes.length === 0) {
    svg.setAttribute("viewBox", "0 0 600 120");
    svg.appendChild(svgEl("text", { x: 20, y: 60, fill: "var(--text-muted)", "font-size": 14 }, "No initiator edges recorded in this trace."));
    renderDagDetails(trace, null);
    return;
  }

  // Group nodes by depth column
  const columns = new Map();
  nodes.forEach((n) => {
    const d = n.depth || 0;
    if (!columns.has(d)) columns.set(d, []);
    columns.get(d).push(n);
  });

  const depths = Array.from(columns.keys()).sort((a, b) => a - b);
  const maxRows = Math.max(...depths.map((d) => columns.get(d).length));
  const nodeW = 220;
  const nodeH = 66;
  const colGap = 75;
  const rowGap = 24;
  const padX = 24;
  const padY = 28;
  const width = Math.max(760, padX * 2 + depths.length * nodeW + Math.max(0, depths.length - 1) * colGap);
  const height = Math.max(240, padY * 2 + maxRows * nodeH + Math.max(0, maxRows - 1) * rowGap);

  svg.setAttribute("viewBox", `0 0 ${width} ${height}`);
  svg.style.minWidth = `${width}px`;

  const defs = svgEl("defs");
  const marker = svgEl("marker", { id: "dag-arrow", viewBox: "0 0 10 10", refX: 9, refY: 5, markerWidth: 7, markerHeight: 7, orient: "auto-start-reverse" });
  marker.appendChild(svgEl("path", { d: "M 0 1 L 10 5 L 0 9 z", fill: "var(--border-strong)" }));
  defs.appendChild(marker);
  svg.appendChild(defs);

  const pos = new Map();
  depths.forEach((d, cIdx) => {
    const colNodes = columns.get(d);
    const totalColH = colNodes.length * nodeH + (colNodes.length - 1) * rowGap;
    const startY = (height - totalColH) / 2;
    colNodes.forEach((n, rIdx) => {
      pos.set(n.origin, {
        x: padX + cIdx * (nodeW + colGap),
        y: startY + rIdx * (nodeH + rowGap)
      });
    });
  });

  // Draw edges
  edges.forEach((e) => {
    if (e.parentOrigin === e.childOrigin) return;
    const p1 = pos.get(e.parentOrigin);
    const p2 = pos.get(e.childOrigin);
    if (!p1 || !p2) return;

    const x1 = p1.x + nodeW;
    const y1 = p1.y + nodeH / 2;
    const x2 = p2.x;
    const y2 = p2.y + nodeH / 2;
    const cx = (x1 + x2) / 2;

    const active = !state.selectedOrigin || state.selectedOrigin === e.parentOrigin || state.selectedOrigin === e.childOrigin;
    const stroke = e.blocked ? "var(--bad)" : (active ? "var(--accent)" : "var(--border-strong)");

    svg.appendChild(svgEl("path", {
      d: `M ${x1} ${y1} C ${cx} ${y1}, ${cx} ${y2}, ${x2} ${y2}`,
      fill: "none",
      stroke,
      "stroke-width": active ? 2.2 : 1.3,
      "stroke-dasharray": e.blocked ? "5 4" : undefined,
      opacity: active ? 1 : 0.3,
      "marker-end": "url(#dag-arrow)"
    }));
  });

  // Draw nodes
  nodes.forEach((n) => {
    const p = pos.get(n.origin);
    const isSel = state.selectedOrigin === n.origin;
    const g = svgEl("g", {
      class: "svg-node",
      tabindex: "0",
      role: "button",
      "aria-label": `${n.vendorName || n.host}, ${n.category}, blocking ${n.loafBlockingMs || 0}ms`
    });
    const borderCol = isSel ? "var(--accent)" : (n.hasBlocked ? "var(--bad)" : (n.category === "1p" ? "var(--color-1p)" : "var(--color-3p)"));
    g.appendChild(svgEl("rect", {
      x: p.x, y: p.y, width: nodeW, height: nodeH, rx: 8,
      fill: "var(--bg-surface)", stroke: borderCol, "stroke-width": isSel ? 2.5 : 1.6
    }));
    g.appendChild(svgEl("rect", {
      x: p.x, y: p.y, width: 6, height: nodeH, rx: 3,
      fill: n.category === "1p" ? "var(--color-1p)" : "var(--color-3p)"
    }));
    const hostLabel = (n.host || n.origin).replace(/^https?:\/\//, "");
    g.appendChild(svgEl("text", { x: p.x + 14, y: p.y + 21, fill: "var(--text)", "font-size": 12, "font-weight": 700 }, hostLabel.slice(0, 27)));
    g.appendChild(svgEl("text", { x: p.x + 14, y: p.y + 38, fill: "var(--text-muted)", "font-size": 11 }, `${n.vendorName || n.category.toUpperCase()} · ${fmtBytes(n.transferBytes || 0)}`));
    g.appendChild(svgEl("text", { x: p.x + 14, y: p.y + 54, fill: n.loafBlockingMs > 50 ? "var(--bad)" : "var(--text-muted)", "font-size": 11, "font-weight": 600 }, `LoAF Blk: ${fmtMs(n.loafBlockingMs || 0)} (${(n.shareOfBlockingPct || 0).toFixed(1)}%)`));

    const onSelect = () => {
      state.selectedOrigin = state.selectedOrigin === n.origin ? null : n.origin;
      renderDAG(trace);
    };
    g.addEventListener("click", onSelect);
    g.addEventListener("keydown", (e) => {
      if (e.key === "Enter" || e.key === " ") { e.preventDefault(); onSelect(); }
    });
    svg.appendChild(g);
  });

  renderDagDetails(trace, state.selectedOrigin);
}

function renderDagDetails(trace, selectedOrigin) {
  const ledger = (trace.originLedger || []).filter((o) => !selectedOrigin || o.origin === selectedOrigin);
  const edges = (trace.initiatorGraph || []).filter((e) => !selectedOrigin || e.parentOrigin === selectedOrigin || e.childOrigin === selectedOrigin);

  $("dag-details").innerHTML = `
    <h3>${selectedOrigin ? `Origin Details: ${esc(selectedOrigin)}` : "Origin Ledger & Initiator Edges"}</h3>
    <div class="table-scroll">
      <table class="data-table">
        <thead>
          <tr><th>Origin / Vendor</th><th>Type</th><th>Resources</th><th>Transfer</th><th>Unused JS+CSS</th><th>LoAF Blk</th><th>Share</th></tr>
        </thead>
        <tbody>
          ${ledger.map((o) => `
            <tr>
              <td><strong class="mono">${esc(o.host || o.origin)}</strong><br><span class="muted">${esc(o.vendorName || "—")}</span></td>
              <td><span class="badge ${o.category === "1p" ? "badge-info" : "badge-warn"}">${esc(o.category.toUpperCase())}</span></td>
              <td>${o.resourceCount}</td>
              <td class="mono">${fmtBytes(o.transferBytes)}</td>
              <td class="mono">${fmtBytes((o.unusedJsBytes || 0) + (o.unusedCssBytes || 0))}</td>
              <td class="mono">${fmtMs(o.loafBlockingMs)}</td>
              <td class="mono">${Number(o.shareOfBlockingPct || 0).toFixed(1)}%</td>
            </tr>
          `).join("")}
        </tbody>
      </table>
    </div>
    <h4 class="mt-md">Initiator Edges (${edges.length})</h4>
    <div class="table-scroll">
      <table class="data-table">
        <thead><tr><th>Depth</th><th>Parent Origin</th><th>Child URL</th><th>Type</th><th>Gate</th></tr></thead>
        <tbody>
          ${edges.map((e) => `
            <tr>
              <td class="mono">${e.depth}</td>
              <td class="mono">${esc(e.parentOrigin)}</td>
              <td class="mono">${esc(e.childUrl)}</td>
              <td>${esc(e.resourceType)}</td>
              <td>${e.blocked ? '<span class="badge badge-bad">Blocked</span>' : '<span class="badge badge-ok">Allowed</span>'}</td>
            </tr>
          `).join("")}
        </tbody>
      </table>
    </div>
  `;
}

// --- Tab 3: Dead CSS / JS Patch Viewer ---
function renderPrune(trace) {
  const prune = trace.prune;
  const badgeSlot = $("invariant-badge-slot");
  const summary = $("prune-summary");
  const invDetail = $("prune-invariant-detail");
  const hunksEl = $("prune-hunks");
  const covEl = $("coverage-breakdown");
  const diffEl = $("unified-diff-view");

  if (!prune || !prune.generated) {
    badgeSlot.innerHTML = '<span class="badge badge-warn">Prune Not Generated</span>';
    summary.innerHTML = "";
    invDetail.innerHTML = '<p class="muted">Run with <code>--prune</code> (or enable Layout-Verified Prune) to generate dead-code removal patches.</p>';
    hunksEl.innerHTML = "";
    diffEl.textContent = "No unified diff available.";
    renderCoverageBreakdown(trace, covEl);
    return;
  }

  const inv = prune.layoutInvariant || {};
  badgeSlot.innerHTML = inv.verified
    ? '<span class="badge badge-ok">✓ Layout-Invariant Verified</span>'
    : '<span class="badge badge-bad">✕ Layout Invariant Failed</span>';

  summary.innerHTML = `
    <div class="kpi-card"><div class="kpi-label">Total Saved</div><div class="kpi-value">${fmtBytes(prune.totalSavedBytes)}</div><div class="kpi-sub">${prune.filesModified} files modified</div></div>
    <div class="kpi-card"><div class="kpi-label">Rules Removed</div><div class="kpi-value">${prune.rulesRemoved}</div><div class="kpi-sub">Coverage-verified unused</div></div>
    <div class="kpi-card"><div class="kpi-label">Max Box Delta</div><div class="kpi-value">${Number(inv.maxBoxDeltaPx || 0).toFixed(2)} px</div><div class="kpi-sub">${inv.elementsChecked || 0} DOM elements checked</div></div>
    <div class="kpi-card"><div class="kpi-label">Style Mismatches</div><div class="kpi-value">${inv.styleMismatches || 0}</div><div class="kpi-sub">${inv.newConsoleErrors || 0} new console errors</div></div>
  `;

  invDetail.innerHTML = `
    <div class="meta-grid">
      <div class="meta-item"><span class="meta-label">Invariant Status</span><span class="meta-value">${inv.verified ? "Passed across all checked viewports" : "Verification failures detected"}</span></div>
      <div class="meta-item"><span class="meta-label">Viewports Checked</span><span class="meta-value mono">${esc((inv.viewportsChecked || []).join(", ") || "—")}</span></div>
      ${(inv.failures && inv.failures.length) ? `<div class="meta-item"><span class="meta-label">Failures</span><span class="meta-value delta-pos">${esc(inv.failures.join("; "))}</span></div>` : ""}
    </div>
  `;

  hunksEl.innerHTML = (prune.hunks || []).map((h) => `
    <div class="card mb-md" style="background:var(--bg-surface)">
      <div class="meta-grid" style="justify-content:space-between">
        <strong class="mono">${esc(h.filePath || h.targetUrl)}</strong>
        <span class="badge badge-ok">-${fmtBytes(h.savedBytes)} (${esc((h.kind || "css").toUpperCase())})</span>
      </div>
      <p class="muted" style="margin:6px 0">${fmtBytes(h.originalBytes)} → ${fmtBytes(h.prunedBytes)} · ${h.removedRules} rules removed · ${h.skippedDynamic} dynamic skipped</p>
      <div class="pill-list">${(h.sampleSelectors || []).map((s) => `<span class="pill">${esc(s)}</span>`).join("")}</div>
    </div>
  `).join("") || '<p class="muted">No patch hunks recorded.</p>';

  renderCoverageBreakdown(trace, covEl);
  renderDiffSyntax(diffEl, prune.unifiedDiff || "");
}

function renderCoverageBreakdown(trace, container) {
  const items = [
    ...(trace.jsCoverage || []).map((j) => ({ kind: "JS", url: j.url, total: j.totalBytes, unused: j.unusedBytes, pct: j.unusedPct })),
    ...(trace.cssCoverage || []).map((c) => ({ kind: "CSS", url: c.sourceUrl, total: c.totalBytes, unused: c.unusedBytes, pct: c.unusedPct }))
  ];
  if (items.length === 0) {
    container.innerHTML = '<p class="muted">No V8/Blink coverage entries recorded.</p>';
    return;
  }
  container.innerHTML = items.map((it) => `
    <div style="margin-bottom:10px">
      <div style="display:flex;justify-content:space-between;gap:8px;font-size:0.82rem">
        <span class="mono" style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${esc(it.url)}">[${it.kind}] ${esc(it.url)}</span>
        <span class="mono">${fmtBytes(it.unused)} / ${fmtBytes(it.total)} (${Number(it.pct || 0).toFixed(1)}%)</span>
      </div>
      <div class="bar-meter"><div class="bar-meter-fill" style="width:${Math.min(100, Math.max(0, Number(it.pct || 0)))}%"></div></div>
    </div>
  `).join("");
}

function renderDiffSyntax(pre, diffText) {
  pre.innerHTML = "";
  if (!diffText) {
    pre.textContent = "No unified diff emitted.";
    return;
  }
  diffText.split("\n").forEach((line) => {
    const span = document.createElement("span");
    let cls = "diff-line";
    if (line.startsWith("+++") || line.startsWith("---")) cls += " diff-file";
    else if (line.startsWith("@@")) cls += " diff-hunk";
    else if (line.startsWith("+")) cls += " diff-add";
    else if (line.startsWith("-")) cls += " diff-del";
    span.className = cls;
    span.textContent = line;
    pre.appendChild(span);
  });
}

// --- Tab 4: Quarantine A/B Comparison ---
function renderQuarantine(trace) {
  const root = $("quarantine-root");
  const q = trace.quarantine;
  if (!q || !q.enabled) {
    root.innerHTML = '<div class="card"><p class="muted">Quarantine A/B isolation was not enabled for this trace.</p></div>';
    return;
  }

  const rows = [
    { label: "LCP", a: q.onePOnly.lcpMs, b: q.with3P.lcpMs, fmt: fmtMs },
    { label: "INP", a: q.onePOnly.inpMs, b: q.with3P.inpMs, fmt: fmtMs },
    { label: "Total LoAF Blocking", a: q.onePOnly.totalBlockingMs, b: q.with3P.totalBlockingMs, fmt: fmtMs },
    { label: "LoAF Count", a: q.onePOnly.loafCount, b: q.with3P.loafCount, fmt: (v) => String(v) },
    { label: "CLS", a: q.onePOnly.cls, b: q.with3P.cls, fmt: (v) => Number(v).toFixed(3) },
    { label: "Transfer Bytes", a: q.onePOnly.transferBytes, b: q.with3P.transferBytes, fmt: fmtBytes }
  ];

  root.innerHTML = `
    <div class="ab-grid mb-md">
      <div class="card">
        <span class="badge badge-info">Arm A · 1P-Only (3P Blocked)</span>
        <div class="kpi-value" style="margin-top:8px">${fmtMs(q.onePOnly.totalBlockingMs)}</div>
        <div class="kpi-sub">LCP ${fmtMs(q.onePOnly.lcpMs)} · ${fmtBytes(q.onePOnly.transferBytes)} · ${q.iterationsPerArm} runs</div>
      </div>
      <div class="card">
        <span class="badge badge-warn">Arm B · 1P + 3P (Full)</span>
        <div class="kpi-value" style="margin-top:8px">${fmtMs(q.with3P.totalBlockingMs)}</div>
        <div class="kpi-sub">LCP ${fmtMs(q.with3P.lcpMs)} · ${fmtBytes(q.with3P.transferBytes)} · ${q.pinnedAssetCount} HAR pinned</div>
      </div>
      <div class="card">
        <span class="badge badge-bad">3P Cost Delta</span>
        <div class="kpi-value" style="margin-top:8px">${fmtSigned(q.blockingDeltaMs, " ms")}</div>
        <div class="kpi-sub">LCP ${fmtSigned(q.lcpDeltaMs, " ms")} · +${fmtBytes(q.transferDeltaBytes)} · +${q.loafCountDelta} LoAFs</div>
      </div>
    </div>

    <div class="card mb-md">
      <h3>1P-Only vs 1P+3P Metric Breakdown</h3>
      <div class="table-scroll">
        <table class="data-table">
          <thead><tr><th>Metric</th><th>1P-Only</th><th>1P + 3P</th><th>Delta</th></tr></thead>
          <tbody>
            ${rows.map((r) => {
              const delta = Number(r.b) - Number(r.a);
              return `<tr>
                <td><strong>${esc(r.label)}</strong></td>
                <td class="mono">${esc(r.fmt(r.a))}</td>
                <td class="mono">${esc(r.fmt(r.b))}</td>
                <td class="mono ${delta > 0 ? "delta-pos" : "delta-neg"}">${delta > 0 ? "+" : ""}${esc(r.fmt(delta))}</td>
              </tr>`;
            }).join("")}
          </tbody>
        </table>
      </div>
    </div>

    <div class="split-layout split-equal">
      <div class="card">
        <h3>Non-Parametric Significance</h3>
        ${[q.blockingStat, q.lcpStat].filter(Boolean).map((st) => `
          <div style="margin-bottom:10px">
            <strong>${esc(st.name)}</strong>
            <span class="badge ${st.regressed ? "badge-bad" : "badge-ok"}">${st.significant ? `p=${st.pValue.toFixed(4)} · ${esc(st.magnitude)}` : "Not significant"}</span>
            <div class="muted mono">Mann-Whitney U=${st.uStatistic} · Cliff's δ=${st.cliffsDelta.toFixed(2)} · MAD ${st.baseMad} vs ${st.prMad}</div>
          </div>
        `).join("") || '<p class="muted">No statistical comparison attached.</p>'}
      </div>
      <div class="card">
        <h3>3P Host Gate Audit</h3>
        <p><strong>Unauthorized Hosts (${(q.unauthorizedHosts || []).length}):</strong></p>
        <div class="pill-list mb-md">${(q.unauthorizedHosts || []).map((h) => `<span class="pill badge-bad">${esc(h)}</span>`).join("") || '<span class="badge badge-ok">None</span>'}</div>
        <p><strong>Allowed Hosts (${(q.allowed3pHosts || []).length}):</strong></p>
        <div class="pill-list">${(q.allowed3pHosts || []).map((h) => `<span class="pill">${esc(h)}</span>`).join("") || '<span class="muted">None configured</span>'}</div>
      </div>
    </div>
  `;
}

// --- Tab 5: Diff Scorecard ---
function renderDiff(report) {
  const root = $("diff-root");
  if (!report) {
    root.innerHTML = '<div class="card"><p class="muted">Select two server traces or click <strong>Demo Diff</strong> to inspect a statistical regression scorecard.</p></div>';
    return;
  }

  root.innerHTML = `
    <div class="card mb-md" style="border-left:4px solid ${report.passed ? "var(--ok)" : "var(--bad)"}">
      <div class="meta-grid" style="justify-content:space-between">
        <div>
          <span class="badge ${report.passed ? "badge-ok" : "badge-bad"}">${report.passed ? "✓ CI Gate Passed" : "✕ CI Gate Failed"}</span>
          <div class="mono mt-md" style="font-size:0.82rem">Base (${report.baseIterations}x): ${esc(report.baseUrl)}<br>PR (${report.prIterations}x): ${esc(report.prUrl)}</div>
        </div>
      </div>
      ${(report.failureReasons && report.failureReasons.length) ? `<ul style="margin:10px 0 0;padding-left:18px;color:var(--bad)">${report.failureReasons.map((f) => `<li>${esc(f)}</li>`).join("")}</ul>` : ""}
    </div>

    <div class="card mb-md">
      <h3>Statistical Metric Comparisons (Mann-Whitney U &amp; Cliff's δ)</h3>
      <div class="table-scroll">
        <table class="data-table">
          <thead><tr><th>Metric</th><th>Base Median ± MAD</th><th>PR Median ± MAD</th><th>Delta</th><th>p-value</th><th>Cliff's δ</th><th>Verdict</th></tr></thead>
          <tbody>
            ${(report.comparisons || []).map((c) => `
              <tr>
                <td><strong>${esc(c.name)}</strong></td>
                <td class="mono">${c.baseMedian.toFixed(1)} ± ${c.baseMad.toFixed(1)} ${esc(c.unit)}</td>
                <td class="mono">${c.prMedian.toFixed(1)} ± ${c.prMad.toFixed(1)} ${esc(c.unit)}</td>
                <td class="mono ${c.regressed ? "delta-pos" : (c.improved ? "delta-neg" : "")}">${fmtSigned(c.delta, ` ${c.unit}`)} (${fmtSigned(c.deltaPct, "%")})</td>
                <td class="mono">${c.pValue.toFixed(4)}</td>
                <td class="mono">${c.cliffsDelta.toFixed(2)} (${esc(c.magnitude)})</td>
                <td>${c.regressed ? '<span class="badge badge-bad">Regressed</span>' : (c.improved ? '<span class="badge badge-ok">Improved</span>' : '<span class="badge badge-info">Neutral</span>')}</td>
              </tr>
            `).join("")}
          </tbody>
        </table>
      </div>
    </div>

    <div class="card">
      <h3>Origin Deltas &amp; Transitive Drift</h3>
      <div class="table-scroll">
        <table class="data-table">
          <thead><tr><th>Origin</th><th>Cat</th><th>Base Blk</th><th>PR Blk</th><th>Blk Delta</th><th>Bytes Delta</th><th>Status</th></tr></thead>
          <tbody>
            ${(report.originDeltas || []).map((o) => `
              <tr>
                <td class="mono">${esc(o.origin)}</td>
                <td>${esc(o.category.toUpperCase())}</td>
                <td class="mono">${fmtMs(o.baseBlockingMs)}</td>
                <td class="mono">${fmtMs(o.prBlockingMs)}</td>
                <td class="mono ${o.blockingDeltaMs > 0 ? "delta-pos" : "delta-neg"}">${fmtSigned(o.blockingDeltaMs, " ms")}</td>
                <td class="mono">${o.bytesDelta > 0 ? "+" : ""}${fmtBytes(o.bytesDelta)}</td>
                <td><span class="badge ${o.status === "added" || o.status === "regressed" ? "badge-bad" : (o.status === "improved" ? "badge-ok" : "badge-info")}">${esc(o.status)}</span></td>
              </tr>
            `).join("")}
          </tbody>
        </table>
      </div>
    </div>
  `;
}

// --- Tab 6: Findings & Static Audit ---
function renderFindings(trace) {
  const root = $("findings-root");
  const findings = trace.findings || [];
  const sa = trace.staticAudit;

  const sevClass = (s) => s === "critical" || s === "high" ? "badge-bad" : (s === "medium" ? "badge-warn" : "badge-info");

  let html = `<div class="card mb-md">
    <h3>Diagnostic Findings (${findings.length})</h3>
    <div class="table-scroll">
      <table class="data-table">
        <thead><tr><th>Severity</th><th>Rule</th><th>Finding</th><th>Origin / Source</th><th>Impact</th></tr></thead>
        <tbody>
          ${findings.map((f) => `
            <tr>
              <td><span class="badge ${sevClass(f.severity)}">${esc(f.severity.toUpperCase())}</span></td>
              <td class="mono">${esc(f.ruleId)}</td>
              <td><strong>${esc(f.title)}</strong><br><span class="muted">${esc(f.detail)}</span></td>
              <td class="mono">${esc(f.origin || "—")}${f.sourceFile ? `<br>${esc(f.sourceFile)}${f.line ? `:${f.line}` : ""}` : ""}</td>
              <td class="mono">${f.impactMs ? fmtMs(f.impactMs) : ""}${f.impactMs && f.impactBytes ? " · " : ""}${f.impactBytes ? fmtBytes(f.impactBytes) : ""}</td>
            </tr>
          `).join("") || '<tr><td colspan="5" class="muted">No findings emitted.</td></tr>'}
        </tbody>
      </table>
    </div>
  </div>`;

  if (sa) {
    html += `<div class="card">
      <h3>Tier-1 Static HTML Audit</h3>
      <dl class="kv-list">
        <dt>HTTP / HTML</dt><dd class="mono">${sa.httpStatus} · ${fmtBytes(sa.htmlBytes)} · Title: ${esc(sa.title || "—")}</dd>
        <dt>Blocking Head Scripts</dt><dd class="mono">${(sa.blockingHeadScripts || []).length}: ${esc((sa.blockingHeadScripts || []).join(", ") || "None")}</dd>
        <dt>Blocking Stylesheets</dt><dd class="mono">${(sa.blockingStylesheets || []).length}: ${esc((sa.blockingStylesheets || []).join(", ") || "None")}</dd>
        <dt>Vendor Signatures</dt><dd>${(sa.vendorSignatures || []).map((v) => `<span class="pill">${esc(v)}</span>`).join(" ") || "None"}</dd>
        <dt>Missing img dims</dt><dd class="mono">${(sa.missingImgDimensions || []).length} images</dd>
      </dl>
    </div>`;
  }

  root.innerHTML = html;
}

// --- Event Wiring ---
function initControls() {
  $("trace-select").addEventListener("change", async (e) => {
    if (!e.target.value) {
      renderEmptyState("Ready for capture. Select a trace or run a live audit.");
      return;
    }
    if (e.target.value === "demo") {
      loadDemoTrace();
      return;
    }
    try {
      await loadTraceByIndex(Number(e.target.value));
    } catch (err) {
      toast(`Failed to load trace: ${err.message}`);
    }
  });

  $("btn-load-demo").addEventListener("click", () => {
    loadDemoTrace();
    toast("Loaded built-in demo trace.");
  });

  $("loaf-filter").addEventListener("change", () => {
    if (state.activeTrace) renderFlamegraph(state.activeTrace);
  });
  $("loaf-zoom").addEventListener("input", () => {
    if (state.activeTrace) renderFlamegraph(state.activeTrace);
  });
  $("btn-dag-reset").addEventListener("click", () => {
    state.selectedOrigin = null;
    if (state.activeTrace) renderDAG(state.activeTrace);
  });

  $("btn-copy-diff").addEventListener("click", async () => {
    const diff = state.activeTrace?.prune?.unifiedDiff;
    if (!diff) {
      toast("No unified diff to copy.");
      return;
    }
    try {
      await navigator.clipboard.writeText(diff);
      toast("Unified diff copied to clipboard.");
    } catch {
      toast("Clipboard unavailable; select text inside the diff viewer.");
    }
  });

  $("btn-demo-diff").addEventListener("click", () => {
    state.diffReport = structuredClone(DEMO_DIFF_REPORT);
    renderDiff(state.diffReport);
    toast("Loaded demo Diff scorecard.");
  });

  $("btn-run-diff").addEventListener("click", async () => {
    const baseIdx = $("diff-base-select").value;
    const prIdx = $("diff-pr-select").value;
    if (baseIdx === "" || prIdx === "") {
      toast("Need at least two server traces to run live diff.");
      return;
    }
    try {
      const report = await apiFetch("/api/diff", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ baseIndex: Number(baseIdx), prIndex: Number(prIdx) })
      });
      state.diffReport = report;
      renderDiff(report);
      toast("Diff scorecard updated.");
    } catch (err) {
      toast(`Diff error: ${err.message}`);
    }
  });

  const drawer = $("audit-drawer");
  const toggleBtn = $("btn-toggle-audit");
  const setDrawer = (open) => {
    drawer.hidden = !open;
    toggleBtn.setAttribute("aria-expanded", String(open));
  };
  toggleBtn.addEventListener("click", () => setDrawer(drawer.hidden));
  $("btn-cancel-audit").addEventListener("click", () => setDrawer(false));

  $("audit-form").addEventListener("submit", async (e) => {
    e.preventDefault();
    const form = e.target;
    const status = $("audit-status");
    const submitBtn = $("btn-run-audit");
    const isMobile = form.viewport.value === "mobile";

    const payload = {
      targetUrl: form.targetUrl.value.trim(),
      iterations: Number(form.iterations.value || 3),
      cdp: form.cdp.checked,
      quarantine: form.quarantine.checked,
      prune: form.prune.checked,
      resolveSourceMaps: form.resolveSourceMaps.checked,
      width: isMobile ? 390 : 1280,
      height: isMobile ? 844 : 800,
      mobile: isMobile
    };

    submitBtn.disabled = true;
    status.textContent = "Running audit…";
    try {
      const trace = await apiFetch("/api/audit", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload)
      });
      await refreshTraceList();
      const idx = Math.max(0, state.summaries.length - 1);
      state.activeTrace = trace;
      state.activeIndex = idx;
      state.isDemo = false;
      $("trace-select").value = String(idx);
      updateSourceBadge();
      renderAll();
      setDrawer(false);
      status.textContent = "";
      toast(`Audit finished for ${trace.targetUrl}`);
    } catch (err) {
      status.textContent = `Error: ${err.message}`;
    } finally {
      submitBtn.disabled = false;
    }
  });
}

initTheme();
initTabs();
initControls();
bootstrap();

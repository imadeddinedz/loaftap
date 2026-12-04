// Package capture orchestrates Chromium CDP sessions to record W3C Long Animation Frames,
// V8 JS coverage, Blink CSS rule usage, network initiator trees, HAR snapshots, and layout verification.
package capture

// observerScript is injected via Page.addScriptToEvaluateOnNewDocument before any page JS runs.
// It buffers W3C Long Animation Frame entries, LCP, CLS, paint timings, and Event Timing (INP).
const observerScript = `(() => {
  if (window.__loaftapInit) return;
  window.__loaftapInit = true;
  const state = {
    loafs: [],
    lcp: 0,
    lcpElement: "",
    cls: 0,
    inp: 0,
    fcp: 0,
    events: []
  };
  window.__loaftap = state;

  const describeEl = (el) => {
    if (!el || !el.tagName) return "";
    let s = el.tagName.toLowerCase();
    if (el.id) s += "#" + el.id;
    if (typeof el.className === "string" && el.className.trim()) {
      s += "." + el.className.trim().split(/\s+/).slice(0, 2).join(".");
    }
    return s;
  };

  try {
    if (PerformanceObserver.supportedEntryTypes && PerformanceObserver.supportedEntryTypes.includes("long-animation-frame")) {
      new PerformanceObserver((list) => {
        for (const e of list.getEntries()) {
          state.loafs.push({
            startTime: e.startTime || 0,
            duration: e.duration || 0,
            blockingDuration: e.blockingDuration || 0,
            renderStart: e.renderStart || 0,
            styleAndLayoutStart: e.styleAndLayoutStart || 0,
            firstUIEventTimestamp: e.firstUIEventTimestamp || 0,
            scripts: (e.scripts || []).map((sc) => ({
              invoker: sc.invoker || "",
              invokerType: sc.invokerType || "",
              sourceURL: sc.sourceURL || "",
              sourceFunctionName: sc.sourceFunctionName || "",
              sourceCharPosition: typeof sc.sourceCharPosition === "number" ? sc.sourceCharPosition : 0,
              executionStart: sc.executionStart || 0,
              duration: sc.duration || 0,
              forcedStyleAndLayoutDuration: sc.forcedStyleAndLayoutDuration || 0,
              pauseDuration: sc.pauseDuration || 0
            }))
          });
        }
      }).observe({ type: "long-animation-frame", buffered: true });
    }
  } catch (_) {}

  try {
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) {
        if (e.name === "first-contentful-paint" && state.fcp === 0) {
          state.fcp = e.startTime || 0;
        }
      }
    }).observe({ type: "paint", buffered: true });
  } catch (_) {}

  try {
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) {
        state.lcp = e.startTime || state.lcp;
        if (e.element) state.lcpElement = describeEl(e.element);
      }
    }).observe({ type: "largest-contentful-paint", buffered: true });
  } catch (_) {}

  try {
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) {
        if (!e.hadRecentInput) {
          state.cls += (e.value || 0);
        }
      }
    }).observe({ type: "layout-shift", buffered: true });
  } catch (_) {}

  try {
    new PerformanceObserver((list) => {
      for (const e of list.getEntries()) {
        if (e.interactionId && e.duration > state.inp) {
          state.inp = e.duration;
        }
      }
    }).observe({ type: "event", durationThreshold: 16, buffered: true });
  } catch (_) {}

  window.__loaftapCollect = () => {
    const nav = performance.getEntriesByType("navigation")[0];
    const ttfb = nav ? Math.max(0, (nav.responseStart || 0) - (nav.requestStart || 0)) : 0;
    const domNodes = document.querySelectorAll("*").length;
    return {
      ttfbMs: ttfb,
      fcpMs: state.fcp,
      lcpMs: state.lcp,
      lcpElement: state.lcpElement,
      cls: state.cls,
      inpMs: state.inp,
      domNodes: domNodes,
      loafs: state.loafs
    };
  };

  window.__loaftapLayoutSnapshot = () => {
    const sel = "header,nav,main,footer,h1,h2,form,button,a,[data-loaftap-check]";
    const els = Array.from(document.querySelectorAll(sel)).slice(0, 60);
    const out = {};
    els.forEach((el, idx) => {
      const r = el.getBoundingClientRect();
      const cs = getComputedStyle(el);
      const key = idx + ":" + describeEl(el);
      out[key] = {
        x: Math.round(r.x * 10) / 10,
        y: Math.round(r.y * 10) / 10,
        w: Math.round(r.width * 10) / 10,
        h: Math.round(r.height * 10) / 10,
        display: cs.display,
        visibility: cs.visibility,
        fontSize: cs.fontSize,
        color: cs.color,
        backgroundColor: cs.backgroundColor,
        position: cs.position
      };
    });
    return out;
  };
})();`

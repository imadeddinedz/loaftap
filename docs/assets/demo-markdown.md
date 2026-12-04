## loaftap Audit: `http://127.0.0.1:39507/bloated`

- **Mode:** `quarantine` | **Iterations:** `1` | **Viewport:** `1280x800` (mobile=false) | **Duration:** `1974.0ms`
- **Browser:** `Chrome/158.0.8127.107`

### Summary Metrics

| Metric | Value |
| --- | --- |
| TTFB / FCP / LCP | 1.4ms / 240.0ms / 240.0ms |
| LCP Element | `p` |
| CLS / INP | 0.000 / 112.0ms |
| LoAF Stalls | 2 frames (238.8ms total, **88.0ms blocking**, p95 46.2ms) |
| Forced Reflows | 1 |
| DOM Nodes / JS Heap | 29 / 1019.5KB |
| Total Transfer | 11.0KB |
| JS (Total / Unused) | 3.2KB / 0B |
| CSS (Total / Unused) | 5.2KB / 3.8KB |
| Console Errors | 0 |

### Static HTML5 Checks

- **HTTP Status:** `200` | **HTML Size:** 1.3KB | **Viewport Meta:** `true`
- **Head Blocking Scripts:** 2 (1 async/defer) | **Blocking CSS:** 1 (0 preloads)
- **Missing Image Dimensions:** 1 | **JSON-LD Blocks:** 0

### Origin Attribution Ledger

| Origin | Category | Vendor | Requests | Transfer | Unused JS | LoAF Blocking | Share |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| `127.0.0.1:39507` | `1P` | 127.0.0.1 | 6 | 10.2KB | 0B | 53.0ms | 60.2% |
| `127.0.0.1:44797` | `3P` | 127.0.0.1 | 1 | 536B | 0B | 35.0ms | 39.8% |
| `127.0.0.1:35715` | `3P` | 127.0.0.1 | 1 | 359B | 0B | 0.0ms | 0.0% |

### Top Long Animation Frames

- **#1** `@686.0ms` — duration `99.2ms`, blocking `46.2ms`, style+layout `785.1ms`, trigger `frame`
  - `[1p]` `BUTTON#checkout-btn.onclick` (`src/components/CartDrawer.ts:42:2 openCartDrawer`) — `94.9ms`
- **#2** `@76.0ms` — duration `139.6ms`, blocking `41.8ms`, style+layout `188.7ms`, trigger `frame`
  - `[1p]` `http://127.0.0.1:39507/assets/head-boot.js` (`http://127.0.0.1:39507/assets/head-boot.js`) — `12.5ms`
  - `[3p]` `http://127.0.0.1:44797/tag-manager.js` (`http://127.0.0.1:44797/tag-manager.js`) — `64.3ms`

### 3P Quarantine Scorecard (1P-Only vs 1P+3P)

| Metric | 1P-Only | 1P+3P | 3P Tax Delta |
| --- | ---: | ---: | ---: |
| LCP | 216.0ms | 240.0ms | +24.0ms |
| LoAF Blocking | 61.0ms | 88.0ms | +27.0ms |
| LoAF Count | 2 | 2 | +0 |
| Transfer | 10.3KB | 11.0KB | +764B |

> **Unauthorized 3P Hosts:** `127.0.0.1:35715`

### Layout-Verified Dead-Code Prune

- **Layout Invariant:** `VERIFIED` (elements=16, maxBoxDelta=0.00px, styleMismatches=0, newConsoleErrors=0)
- **Savings:** 3.8KB across 1 file(s), 30 rules removed

### Findings (1)

- **HIGH** `[BLOCKING_HEAD_SCRIPT]` **Render-blocking head scripts (2)** — Found 2 synchronous <script> tag(s) in <head> without async/defer. (`/assets/head-boot.js:0`)

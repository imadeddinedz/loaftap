# LoafTap Benchmark Methodology

`bench/run_bench.go` measures LoafTap's runtime overhead, memory footprint, and statistical false-positive resistance without external internet access.

## 1. Zero-Internet Loopback Harness

All HTTP captures run against `testdata/fixtures.NewSuite()`, which binds three isolated `127.0.0.1` servers on ephemeral loopback ports:

1. **First-party storefront (`BaseOrigin`)**: serves `/bloated` with render-blocking `<head>` scripts, missing `<img>` dimensions, `/assets/theme.css` (~70%+ unused rules plus interactive `.is-open` / `:hover` rules), and `/assets/cart-drawer.js` with an inline Base64 VLQ Source Map pointing to `src/components/CartDrawer.ts:42`.
2. **Direct third-party vendor (`Vendor3PHost`)**: serves `/tag-manager.js` (~60 ms synchronous work + dynamic `<script>` injection).
3. **Transitive rogue third-party (`Rogue3PHost`)**: serves `/pixel.js` injected dynamically by the vendor script.

Using loopback removes WAN variance, CDN caching drift, and DNS latency from benchmark measurements.

## 2. Metrics Measured

### Tier-1 Static Audit Latency
- Executes `static.Audit` against `BloatedURL()` for `--tier1-iters` iterations (default `25`) after one connection-pool warmup call.
- Reports median, MAD (Median Absolute Deviation), P95, min, max latency in milliseconds, and resident set size (`VmRSS` from `/proc/self/status`, falling back to `runtime.MemStats.Sys`).

### Tier-2 Chromium CDP Capture Latency & RSS
- Automatically locates Chromium/Chrome via `platform.FindBrowser("")` (or skips gracefully if absent or `--skip-cdp` is passed).
- Executes `capture.RunMultiIteration` with `ResolveSourceMaps: true` and a `#checkout-btn` click journey step for `--tier2-iters` iterations (default `3`).
- Reports median static, CDP capture, and total wall-clock latency, peak RSS, captured LoAF count, total blocking ms, and unused CSS bytes.

### Noisy-CPU Mann-Whitney U False-Positive Resistance
- Runs `--noise-trials` (default `100`) deterministic seeded (`20261204`) Monte Carlo trials with `--noise-samples` (default `7`) samples per arm.
- Each sample models shared CI runner CPU jitter: a log-normal baseline (`42 * exp(0.22 * Z)` ms) plus a `15%` probability of a `+40..130 ms` scheduler/GC spike.
- **A/A Null Calibration**: compares two independent draws from the identical noisy distribution using:
  1. Naive mean drift gate (`mean(PR) - mean(Base) > 15 ms`), and
  2. LoafTap's `analysis.CompareTraces` non-parametric gate (`p < 0.05` via two-sided tie-corrected Mann-Whitney U AND `|Cliff's delta| >= 0.33` AND `PR median - Base median > 15 ms`).
- **A/B Sensitivity Check**: injects a genuine `+60 ms` blocking regression into the PR arm under the same noise model and records True Positive Rate (TPR).

## 3. Reproducing Locally

```bash
# Human-readable summary (Tier-1 + Tier-2 if Chromium installed + Noise Calibration)
go run ./bench/run_bench.go

# Machine-readable JSON output
go run ./bench/run_bench.go --json --out bench/latest.json

# Tier-1 + statistical noise calibration only (no browser required)
go run ./bench/run_bench.go --skip-cdp
```

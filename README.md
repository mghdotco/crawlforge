# CrawlForge

**High-performance, zero-dependency Go engine for Technical SEO, Core Web Vitals performance budgets, Security headers, and AI-Search (GEO/AEO) site audits.**

[![CI](https://github.com/mghdotco/crawlforge/actions/workflows/ci.yml/badge.svg)](https://github.com/mghdotco/crawlforge/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go 1.24+](https://img.shields.io/badge/Go-1.24%2B-00ADD8.svg)](https://go.dev)
[![Zero Dependencies](https://img.shields.io/badge/dependencies-0-22c55e.svg)](#architecture)

Built and maintained by **[MGH.CO](https://mghdotco.ir)** — Custom web development, technical SEO, Core Web Vitals, and AI-search (GEO/AEO) optimization.

---

## Why CrawlForge?

Modern websites must perform well for **three** audiences simultaneously: human users (Core Web Vitals & security), search engines (technical SEO & link graph health), and AI answer engines (GEO/AEO, `llms.txt`, Schema.org JSON-LD, and AI crawler policies).

CrawlForge compiles to a **single static binary with zero third-party Go dependencies**, runs fast concurrent crawls with built-in SSRF protection, ships an **embedded interactive web dashboard**, and integrates directly into CI/CD pipelines with **score gates, baseline diffs, and SARIF v2.1.0 output**.

## Architecture

```mermaid
flowchart LR
  CLI["CLI (audit / diff / serve / demo)"] --> ENG["Concurrent BFS Crawler"]
  API["REST API + Embedded Dashboard"] --> ENG
  ENG --> GUARD["SSRF & Rate-Limit Guard"]
  ENG --> DISC["robots.txt / Sitemap / llms.txt"]
  ENG --> HTML["Zero-Dep HTML & JSON-LD Parser"]
  HTML --> ANA["Analyzers (SEO / GEO / Perf / Security)"]
  DISC --> ANA
  ANA --> SCORE["Weighted Scorer & Remediation Planner"]
  SCORE --> REP["Reports (Text / JSON / MD / HTML / SARIF)"]
  SCORE --> STORE["Thread-Safe JSON History Store"]
  STORE --> DIFF["CI Regression Diff Engine"]
```

## Key Features

- **Technical SEO & Link Graph Auditor:** titles, meta descriptions, canonicals, heading hierarchy, thin content, duplicate titles/descriptions, hreflang, Open Graph/Twitter cards, broken links, redirect chains/loops, click depth, and orphan pages.
- **AI-Search (GEO/AEO) Engine:** `/llms.txt` & `/llms-full.txt` structural validation, AI crawler policy matrix (`GPTBot`, `OAI-SearchBot`, `ClaudeBot`, `PerplexityBot`, `Google-Extended`, `Applebot-Extended`, `CCBot`), Schema.org JSON-LD syntax & `@context` validation, semantic HTML5 landmarks, E-E-A-T authorship/freshness signals, and answer-extractability checks.
- **Core Web Vitals & Static Performance Budgets:** TTFB budget, HTML byte budget, render-blocking `<head>` scripts, stylesheet count, DOM node budget, inline CSS size, missing image `width`/`height` (CLS risk), compression headers, and caching directives.
- **Security & Trust Audit:** HTTPS enforcement, HSTS, CSP, `X-Content-Type-Options`, clickjacking protection, `Referrer-Policy`, `Permissions-Policy`, mixed content, and unsafe `target="_blank"` detection.
- **Built-in SSRF Protection:** DNS-rebinding-safe dialer blocks loopback, private, link-local, and cloud metadata IP ranges by default in API server mode.
- **5 Export Formats:** `text`, `json`, `markdown`, standalone zero-CDN `html` (with SVG score gauges), and **`sarif` v2.1.0** for GitHub Code Scanning.
- **Embedded Interactive Web Dashboard:** dark-slate single-page UI bundled via `//go:embed` with live audit launching, history browsing, pillar gauges, searchable issue explorer, and one-click exports.
- **Offline Demo Mode (`crawlforge demo`):** audit a realistic built-in multi-page site instantly without internet access.

## Quick Start

### Build from Source

```bash
git clone https://github.com/mghdotco/crawlforge.git
cd crawlforge
make build
```

Or install directly with Go:

```bash
go install github.com/mghdotco/crawlforge/cmd/crawlforge@v1.0.0
```

### Try It Offline in 1 Second

```bash
./bin/crawlforge demo --format text
./bin/crawlforge demo --format html --out demo-report.html
```

### Audit a Website

```bash
# Terminal summary
./bin/crawlforge audit --url https://example.com --max-pages 30

# Standalone HTML report with SVG gauges
./bin/crawlforge audit --url https://example.com --format html --out report.html

# CI/CD gate with GitHub Code Scanning SARIF export
./bin/crawlforge audit \
  --url https://staging.example.com \
  --format sarif \
  --out crawlforge.sarif \
  --fail-below 80

# Load custom budgets from JSON config
./bin/crawlforge audit --config examples/crawlforge.example.json --url https://example.com
```

### Diff Two Reports in CI

```bash
./bin/crawlforge diff --baseline base.json --current current.json --max-drop 5
```

Exits with code `1` if the overall score dropped by more than `--max-drop` points.

### Launch the REST API & Web Dashboard

```bash
./bin/crawlforge serve --addr 127.0.0.1:8080 --data ./crawlforge-data --seed-demo
```

Open the printed URL in your browser to explore the dashboard, launch audits, filter issues by pillar/severity, and download HTML, Markdown, SARIF, or JSON reports.

### Run with Docker

```bash
docker compose up --build
```

## Scoring Methodology

| Pillar | Weight | Primary Focus |
| --- | :---: | --- |
| **Technical SEO** | 35% | Indexability, link graph, metadata, canonicals, sitemaps, orphans |
| **Performance Budget** | 25% | TTFB, HTML size, blocking JS/CSS, DOM size, CLS image dimensions |
| **GEO / AEO** | 25% | `llms.txt`, AI bot policies, Schema.org JSON-LD, E-E-A-T, semantic HTML |
| **Security & Trust** | 15% | HTTPS, HSTS, CSP, nosniff, mixed content, `target="_blank"` hygiene |

See [docs/scoring.md](./docs/scoring.md) for full details and diminishing-return normalization.

## Documentation

- [Architecture Guide](./docs/architecture.md)
- [Scoring Methodology](./docs/scoring.md)
- [REST API & CI Integration](./docs/api.md)
- [Security Policy](./SECURITY.md)
- [Contributing Guide](./CONTRIBUTING.md)
- [Changelog](./CHANGELOG.md)

## Development

```bash
make fmt-check   # Verify formatting
make vet         # Static analysis
make race        # Full test suite with race detector
make cover       # Coverage summary
make build       # Build static binary to ./bin/crawlforge
```

## License

[MIT](./LICENSE) © 2026 [MGH.CO](https://mghdotco.ir) — Need a custom technical SEO, Core Web Vitals, or AI-search (GEO/AEO) audit? Visit [mghdotco.ir/audit](https://mghdotco.ir/audit/).

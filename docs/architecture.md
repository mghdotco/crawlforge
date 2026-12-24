# Architecture Guide

CrawlForge uses a modular, zero-dependency Go 1.24 architecture designed for deterministic builds, minimal attack surface, and straightforward extensibility.

## Package Layout

- `cmd/crawlforge`: Thin CLI layer handling `audit`, `diff`, `serve`, `demo`, and `version`.
- `internal/model`: Serializable domain schemas for configuration, DOM signals, issues, graph metrics, scores, reports, and diffs.
- `internal/netguard`: URL validation and DNS-rebinding-safe `DialContext` enforcing SSRF protection against private, loopback, link-local, multicast, and cloud metadata IP ranges.
- `internal/htmlparse`: Streaming HTML tokenizer extracting head metadata, Open Graph/Twitter cards, canonical/hreflang links, headings, images, scripts, stylesheets, JSON-LD blocks, semantic landmarks, and security hygiene indicators without external HTML dependencies.
- `internal/robots`: RFC 9309 `robots.txt` parser with longest-match precedence and an AI crawler policy matrix covering `GPTBot`, `OAI-SearchBot`, `ClaudeBot`, `PerplexityBot`, `Google-Extended`, `Applebot-Extended`, and `CCBot`.
- `internal/sitemap`: XML parser supporting both `<urlset>` and `<sitemapindex>` documents.
- `internal/llmstxt`: Structural validator aligned with the `llmstxt.org` specification.
- `internal/crawler`: Bounded concurrent BFS crawler with per-host rate limiting, manual redirect hop tracking (detecting chains and loops), and internal link-graph computation (`inLinks`, `outLinks`, click depth, orphan pages).
- `internal/analyzer`: Independent pillar analyzers (`seo.go`, `geo.go`, `perf.go`, `security.go`) orchestrated via `analyzer.go`.
- `internal/scorer`: Weighted 0–100 scoring engine with diminishing-return rule penalties and prioritized remediation grouping.
- `internal/diff`: Baseline-vs-current regression engine comparing score deltas and newly introduced/resolved issues.
- `internal/report`: Multi-format renderer (`text`, `json`, `markdown`, standalone `html`, and `sarif` v2.1.0).
- `internal/store`: Thread-safe in-memory store backed by optional per-report JSON files on disk.
- `internal/server`: REST API using Go 1.22+ enhanced `ServeMux` routing plus an embedded single-page dashboard (`//go:embed static/index.html`).
- `internal/demo`: Self-contained `httptest.Server` fixture powering `crawlforge demo` and end-to-end tests.

## Concurrency & Politeness Model

1. Discovery resources (`robots.txt`, sitemaps, `/llms.txt`, `/llms-full.txt`) are fetched before spawning crawl workers.
2. Workers pull URLs from a mutex-guarded BFS queue coordinated via `sync.Cond`.
3. A shared ticker enforces `RateLimitPerHost` requests/second across workers.
4. Response bodies are bounded with `io.LimitReader(resp.Body, cfg.MaxBodyBytes)` (5 MB default).
5. Redirects are followed manually (`http.ErrUseLastResponse`) up to 10 hops so every intermediate status code and cycle is recorded accurately.

## Design Trade-offs

- **Zero external dependencies:** eliminates supply-chain maintenance and keeps CI/Docker builds under a few seconds.
- **Static performance budgeting vs headless browser:** CrawlForge measures TTFB, payload budgets, render-blocking scripts, stylesheet count, DOM node count, and CLS image dimensions deterministically without Chromium overhead. Pair it with field CrUX/Lighthouse data for runtime JS execution traces.

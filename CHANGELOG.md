# Changelog

## v1.0.0 — 2026-12-24

Initial flagship release of **CrawlForge**.

- Zero-dependency Go 1.24 concurrent site crawler with politeness limiting, manual redirect chain/loop tracking, and DNS-rebinding-safe SSRF guard.
- Four audit pillars: Technical SEO, AI-Search (GEO/AEO), Core Web Vitals & Static Performance Budgets, and Security headers.
- Built-in RFC 9309 `robots.txt` AI-bot matrix, XML sitemap/sitemapindex parser, and `llms.txt` validator.
- Weighted 0–100 scoring engine with diminishing-return rule penalties and prioritized remediation planner.
- Five report formats: `text`, `json`, `markdown`, standalone `html` with SVG gauges, and `sarif` v2.1.0.
- Baseline report diff engine (`crawlforge diff`) for CI regression gating.
- REST API server with persistent JSON history store and zero-CDN embedded interactive web dashboard.
- Built-in offline multi-page demo site (`crawlforge demo`).
- Hardened multi-stage Dockerfile and `docker-compose.yml`.

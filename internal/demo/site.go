package demo

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// NewDemoServer launches an in-memory multi-page site containing both best practices and
// deliberate SEO/GEO/Performance/Security issues for offline demos and integration tests.
func NewDemoServer() *httptest.Server {
	mux := http.NewServeMux()
	var srv *httptest.Server

	baseURL := func() string {
		return srv.URL
	}

	mux.HandleFunc("/robots.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "User-agent: *\nAllow: /\n\nUser-agent: GPTBot\nAllow: /\n\nUser-agent: Bytespider\nDisallow: /\n\nSitemap: %s/sitemap.xml\n", baseURL())
	})

	mux.HandleFunc("/sitemap.xml", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>%s/</loc></url>
  <url><loc>%s/guides/core-web-vitals</loc></url>
  <url><loc>%s/guides/geo-checklist</loc></url>
  <url><loc>%s/orphan-landing</loc></url>
</urlset>`, baseURL(), baseURL(), baseURL(), baseURL())
	})

	mux.HandleFunc("/llms.txt", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, `# Acme Web Studio

> Acme Web Studio builds fast websites focused on Core Web Vitals, technical SEO, and AI-search (GEO/AEO) visibility.

## Guides

- [Core Web Vitals Guide](%s/guides/core-web-vitals): Practical LCP, CLS, and INP optimizations.
- [GEO Checklist](%s/guides/geo-checklist): Structured data and llms.txt setup.
`, baseURL(), baseURL())
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Cache-Control", "public, max-age=600")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Acme Web Studio — Speed, Technical SEO &amp; AI Search</title>
  <meta name="description" content="Acme Web Studio helps engineering teams ship fast websites optimized for Google Search, Core Web Vitals, and AI answer engines.">
  <link rel="canonical" href="%s/">
  <meta property="og:title" content="Acme Web Studio">
  <meta property="og:description" content="Speed, Technical SEO, and GEO engineering.">
  <meta name="twitter:card" content="summary_large_image">
  <script type="application/ld+json">{"@context":"https://schema.org","@type":"Organization","name":"Acme Web Studio","url":"%s"}</script>
  <script src="/assets/blocking.js"></script>
</head>
<body>
  <header><nav><a href="/guides/core-web-vitals">Core Web Vitals</a> | <a href="/guides/geo-checklist">GEO Checklist</a> | <a href="/old-page">Legacy Guide</a> | <a href="/missing-page">Broken Ref</a></nav></header>
  <main>
    <h1>Faster Websites for Search and AI Answers</h1>
    <p>Engineering performance and structured clarity improve crawl efficiency, rankings, and user satisfaction. %s</p>
    <ul>
      <li>Technical SEO audits with automated regression gates in CI</li>
      <li>Core Web Vitals performance budgets covering LCP, CLS, and INP</li>
      <li>AI-search optimization including llms.txt and Schema.org validation</li>
    </ul>
    <img src="/hero.png" alt="Dashboard overview" width="1200" height="630">
    <a href="https://mghdotco.ir" target="_blank" rel="noopener noreferrer">MGH.CO Reference</a>
  </main>
  <footer><time datetime="2026-12-24">Updated Dec 2026</time></footer>
</body>
</html>`, baseURL(), baseURL(), fillerParagraph(220))
	})

	mux.HandleFunc("/guides/core-web-vitals", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Core Web Vitals Performance Guide — Acme Web Studio</title>
  <meta name="description" content="Learn how to improve LCP, CLS, and INP using explicit image dimensions, script deferral, and edge caching strategies.">
  <meta name="author" content="Engineering Team">
  <link rel="canonical" href="%s/guides/core-web-vitals">
  <script type="application/ld+json">{"@context":"https://schema.org","@type":"Article","headline":"Core Web Vitals Guide"}</script>
</head>
<body>
  <header><a href="/">Home</a></header>
  <main>
    <h1>Core Web Vitals Optimization Guide</h1>
    <h2>How do you prevent layout shifts (CLS)?</h2>
    <p>Set explicit width and height attributes on every image element. %s</p>
    <img src="/chart.png">
  </main>
  <footer>Acme Engineering</footer>
</body>
</html>`, baseURL(), fillerParagraph(230))
	})

	mux.HandleFunc("/guides/geo-checklist", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
  <title>Short</title>
  <script type="application/ld+json">{invalid json</script>
</head>
<body>
  <div>
    <h1>GEO Checklist</h1>
    <h1>Extra H1</h1>
    <p>Short thin page without viewport or description.</p>
    <a href="https://example.org" target="_blank">External unsafe link</a>
  </div>
</body>
</html>`)
	})

	mux.HandleFunc("/orphan-landing", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Acme Web Studio — Speed, Technical SEO &amp; AI Search</title></head>
<body><main><h1>Orphan Campaign Page</h1><p>This page exists in sitemap.xml with zero internal in-links and duplicates the homepage title. %s</p></main></body></html>`, fillerParagraph(210))
	})

	mux.HandleFunc("/old-page", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/intermediate-page", http.StatusMovedPermanently)
	})
	mux.HandleFunc("/intermediate-page", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/guides/core-web-vitals", http.StatusFound)
	})
	mux.HandleFunc("/assets/blocking.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		_, _ = w.Write([]byte("console.log('demo');"))
	})

	srv = httptest.NewServer(mux)
	return srv
}

func fillerParagraph(words int) string {
	base := "structured performance crawlability accessibility indexing metadata semantic clarity caching latency architecture testing verification reliability engineering "
	out := ""
	for count := 0; count < words; count += 14 {
		out += base
	}
	return out
}

package analyzer

import (
	"fmt"
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

func checkPagePerf(p *model.PageResult, budgets model.Budgets) []model.Issue {
	var issues []model.Issue
	if p.Error != "" || p.StatusCode != 200 {
		return issues
	}

	add := func(id string, sev model.Severity, title, desc, rec, evidence string, impact int) {
		issues = append(issues, model.Issue{
			ID:             id,
			Category:       model.CategoryPerf,
			Severity:       sev,
			Title:          title,
			Description:    desc,
			Recommendation: rec,
			URL:            p.URL,
			Evidence:       evidence,
			Impact:         impact,
		})
	}

	maxTTFB := budgets.MaxTTFBMs
	if maxTTFB <= 0 {
		maxTTFB = 800
	}
	if p.TTFBMs > maxTTFB*2 {
		add("perf-ttfb-critical", model.SeverityCritical, "Very slow TTFB", fmt.Sprintf("Time to first byte was %d ms (budget: %d ms).", p.TTFBMs, maxTTFB), "Add edge/page caching, optimize database queries, and enable HTTP/2+ keep-alive.", fmt.Sprintf("%d ms", p.TTFBMs), 14)
	} else if p.TTFBMs > maxTTFB {
		add("perf-ttfb-slow", model.SeverityWarning, "TTFB exceeds budget", fmt.Sprintf("Time to first byte was %d ms (budget: %d ms).", p.TTFBMs, maxTTFB), "Optimize server response latency or cache static HTML at a CDN edge.", fmt.Sprintf("%d ms", p.TTFBMs), 7)
	}

	if !strings.Contains(strings.ToLower(p.ContentType), "html") {
		return issues
	}

	maxHTML := budgets.MaxHTMLBytes
	if maxHTML <= 0 {
		maxHTML = 256 * 1024
	}
	if p.HTMLBytes > maxHTML {
		add("perf-html-budget", model.SeverityWarning, "HTML payload exceeds budget", fmt.Sprintf("Document size is %.1f KB (budget: %.1f KB).", float64(p.HTMLBytes)/1024, float64(maxHTML)/1024), "Reduce inline JSON blobs, dead markup, and oversized inline CSS.", fmt.Sprintf("%d bytes", p.HTMLBytes), 6)
	}

	maxBlocking := budgets.MaxBlockingScripts
	if maxBlocking <= 0 {
		maxBlocking = 2
	}
	if p.BlockingScripts > maxBlocking {
		add("perf-render-blocking-js", model.SeverityWarning, "Render-blocking scripts in <head>", fmt.Sprintf("Found %d blocking script(s) in <head> (budget: %d).", p.BlockingScripts, maxBlocking), "Add defer or async attributes, or move non-critical scripts out of <head>.", fmt.Sprintf("blocking=%d", p.BlockingScripts), 8)
	}
	if p.BlockingStyles > 4 {
		add("perf-many-stylesheets", model.SeverityWarning, "Many external stylesheets", fmt.Sprintf("Found %d stylesheet links impacting first paint.", p.BlockingStyles), "Bundle critical CSS, inline minimal above-the-fold styles, and defer non-critical CSS.", fmt.Sprintf("stylesheets=%d", p.BlockingStyles), 5)
	}

	maxDOM := budgets.MaxDOMNodes
	if maxDOM <= 0 {
		maxDOM = 1500
	}
	if p.DOMNodes > maxDOM {
		add("perf-dom-size", model.SeverityWarning, "Excessive DOM node count", fmt.Sprintf("Detected %d DOM nodes (budget: %d).", p.DOMNodes, maxDOM), "Simplify nested containers and virtualize large lists to improve INP and style recalc.", fmt.Sprintf("nodes=%d", p.DOMNodes), 6)
	}

	if p.InlineStyleBytes > 24*1024 {
		add("perf-large-inline-css", model.SeverityInfo, "Large inline <style> blocks", fmt.Sprintf("Inline CSS totals %.1f KB.", float64(p.InlineStyleBytes)/1024), "Keep inline critical CSS compact (<14 KB) and cache the rest externally.", fmt.Sprintf("%d bytes", p.InlineStyleBytes), 2)
	}

	// CLS risk: images missing explicit width/height dimensions
	missingDims := 0
	for _, img := range p.Images {
		if strings.TrimSpace(img.Width) == "" || strings.TrimSpace(img.Height) == "" {
			missingDims++
		}
	}
	if missingDims > 0 {
		add("perf-img-dimensions", model.SeverityWarning, "Images missing width/height (CLS risk)", fmt.Sprintf("%d image(s) lack explicit width and height attributes.", missingDims), "Always include width and height (or CSS aspect-ratio) to prevent layout shifts.", fmt.Sprintf("missing=%d", missingDims), 6)
	}

	// Compression & caching headers
	if p.HTMLBytes > 2048 && p.Headers.ContentEncoding == "" {
		add("perf-no-compression", model.SeverityInfo, "Compression header not advertised", "Response did not indicate gzip/br/zstd encoding when requested.", "Enable Brotli or gzip compression on your web server or CDN.", "", 3)
	}
	if p.Headers.CacheControl == "" {
		add("perf-no-cache-control", model.SeverityInfo, "Missing Cache-Control header", "No Cache-Control header was returned on the HTML document.", "Define explicit Cache-Control directives (e.g., public, s-maxage or max-age).", "", 2)
	}

	return issues
}

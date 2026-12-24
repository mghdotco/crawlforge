package analyzer

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

func checkPageSEO(p *model.PageResult, budgets model.Budgets) []model.Issue {
	var issues []model.Issue
	add := func(id string, sev model.Severity, title, desc, rec, evidence string, impact int) {
		issues = append(issues, model.Issue{
			ID:             id,
			Category:       model.CategorySEO,
			Severity:       sev,
			Title:          title,
			Description:    desc,
			Recommendation: rec,
			URL:            p.URL,
			Evidence:       evidence,
			Impact:         impact,
		})
	}

	if p.Error != "" {
		add("seo-fetch-error", model.SeverityCritical, "Page failed to fetch", p.Error, "Verify origin availability, TLS certificate, and DNS resolution.", p.Error, 15)
		return issues
	}

	if p.RedirectLoop {
		add("seo-redirect-loop", model.SeverityCritical, "Redirect loop detected", "The URL redirected in a cycle and could not resolve.", "Fix server rewrite rules so URLs terminate in a single 200 OK response.", fmt.Sprintf("%d hops", len(p.RedirectChain)), 18)
		return issues
	}

	if p.StatusCode >= 400 {
		sev := model.SeverityCritical
		impact := 14
		if p.StatusCode >= 500 {
			impact = 18
		}
		add("seo-http-error", sev, fmt.Sprintf("HTTP %d error page", p.StatusCode), fmt.Sprintf("Crawled URL returned HTTP status %d.", p.StatusCode), "Fix broken internal links or restore/redirect the removed URL with 301.", fmt.Sprintf("status=%d", p.StatusCode), impact)
		return issues
	}

	if len(p.RedirectChain) >= 2 {
		add("seo-redirect-chain", model.SeverityWarning, "Multi-hop redirect chain", fmt.Sprintf("URL passed through %d redirects before reaching the final page.", len(p.RedirectChain)), "Update internal links and server rules to point directly to the final destination URL.", fmt.Sprintf("%d hops -> %s", len(p.RedirectChain), p.FinalURL), 5)
	}

	if !strings.Contains(strings.ToLower(p.ContentType), "html") {
		return issues
	}

	// Title checks
	if p.Title == "" {
		add("seo-missing-title", model.SeverityCritical, "Missing <title> tag", "Page lacks an HTML title element.", "Add a unique, descriptive 30-60 character <title> reflecting primary search intent.", "", 12)
	} else if len([]rune(p.Title)) < 20 {
		add("seo-short-title", model.SeverityWarning, "Title tag is very short", fmt.Sprintf("Title is only %d characters.", len([]rune(p.Title))), "Expand the title to 30-60 characters with clear topic keywords and brand.", p.Title, 4)
	} else if len([]rune(p.Title)) > 65 {
		add("seo-long-title", model.SeverityWarning, "Title tag may truncate in SERPs", fmt.Sprintf("Title is %d characters (>65).", len([]rune(p.Title))), "Trim the title to roughly 50-60 characters to avoid search snippet truncation.", p.Title, 3)
	}

	// Meta description
	if p.MetaDescription == "" {
		add("seo-missing-description", model.SeverityWarning, "Missing meta description", "No <meta name=\"description\"> tag was found.", "Write a compelling 120-160 character meta description summarizing the page value.", "", 5)
	} else if len([]rune(p.MetaDescription)) < 60 {
		add("seo-short-description", model.SeverityInfo, "Meta description is short", fmt.Sprintf("Meta description is %d characters.", len([]rune(p.MetaDescription))), "Aim for 120-160 characters for stronger search click-through rates.", p.MetaDescription, 2)
	} else if len([]rune(p.MetaDescription)) > 170 {
		add("seo-long-description", model.SeverityInfo, "Meta description exceeds 170 chars", fmt.Sprintf("Meta description is %d characters.", len([]rune(p.MetaDescription))), "Keep descriptions concise (<=160 chars) so key points aren't clipped.", p.MetaDescription, 1)
	}

	// H1 & heading hierarchy
	if p.H1Count == 0 {
		add("seo-missing-h1", model.SeverityCritical, "Missing H1 heading", "No <h1> element was found on the page.", "Add exactly one descriptive <h1> aligned with the main topic of the page.", "", 8)
	} else if p.H1Count > 1 {
		add("seo-multiple-h1", model.SeverityWarning, "Multiple H1 headings", fmt.Sprintf("Found %d <h1> elements on the page.", p.H1Count), "Use a single primary <h1> and demote secondary section headers to <h2>/<h3>.", fmt.Sprintf("count=%d", p.H1Count), 3)
	}

	prevLevel := 0
	for _, h := range p.Headings {
		if prevLevel > 0 && h.Level > prevLevel+1 {
			add("seo-heading-skip", model.SeverityInfo, "Skipped heading level", fmt.Sprintf("Heading jumped from H%d directly to H%d.", prevLevel, h.Level), "Maintain sequential heading levels (H1 -> H2 -> H3) for accessibility and structure.", h.Text, 1)
			break
		}
		prevLevel = h.Level
	}

	// Canonical
	if p.Canonical == "" {
		add("seo-missing-canonical", model.SeverityWarning, "Missing canonical link tag", "Page does not declare <link rel=\"canonical\">.", "Add a self-referencing canonical URL to consolidate duplicate/query-string variants.", "", 4)
	} else if cu, err := url.Parse(p.Canonical); err != nil || !cu.IsAbs() {
		add("seo-invalid-canonical", model.SeverityWarning, "Canonical URL is not absolute", "Canonical tag should use a full absolute http(s) URL.", "Update rel=\"canonical\" to an absolute HTTPS URL.", p.Canonical, 4)
	}

	// Indexability signals
	if strings.Contains(p.MetaRobots, "noindex") || strings.Contains(strings.ToLower(p.Headers.XRobotsTag), "noindex") {
		add("seo-noindex", model.SeverityInfo, "Page marked noindex", "Meta robots or X-Robots-Tag prevents search indexing.", "Confirm this page is intentionally excluded from search results.", p.MetaRobots+p.Headers.XRobotsTag, 0)
	}

	// Mobile / Language / Charset
	if p.Viewport == "" {
		add("seo-missing-viewport", model.SeverityCritical, "Missing mobile viewport meta tag", "No <meta name=\"viewport\"> was detected.", "Add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">.", "", 8)
	}
	if p.Lang == "" {
		add("seo-missing-lang", model.SeverityWarning, "Missing html lang attribute", "The <html> tag does not declare a language.", "Set lang=\"en\" (or the appropriate BCP-47 code) on the <html> element.", "", 3)
	}
	if p.Charset == "" {
		add("seo-missing-charset", model.SeverityInfo, "Missing charset declaration", "No <meta charset=\"utf-8\"> found in HTML.", "Declare <meta charset=\"utf-8\"> near the top of <head>.", "", 1)
	}

	// Social preview metadata
	if !p.HasOpenGraph {
		add("seo-missing-og", model.SeverityInfo, "Missing Open Graph metadata", "No og:* meta tags found.", "Add og:title, og:description, og:url, and og:image for clean social and AI link previews.", "", 2)
	}
	if !p.HasTwitterCard {
		add("seo-missing-twitter-card", model.SeverityInfo, "Missing Twitter card tag", "No twitter:card meta tag found.", "Add <meta name=\"twitter:card\" content=\"summary_large_image\">.", "", 1)
	}

	// Images missing alt text
	missingAlt := 0
	for _, img := range p.Images {
		if !img.HasAlt {
			missingAlt++
		}
	}
	if missingAlt > 0 {
		add("seo-images-missing-alt", model.SeverityWarning, "Images missing alt attribute", fmt.Sprintf("%d image(s) lack an alt attribute.", missingAlt), "Provide descriptive alt text for informative images and empty alt=\"\" for decorative images.", fmt.Sprintf("missing=%d", missingAlt), 4)
	}

	// Content depth & crawl depth
	minWords := budgets.MinWordCount
	if minWords <= 0 {
		minWords = 200
	}
	if p.WordCount < minWords {
		add("seo-thin-content", model.SeverityWarning, "Thin page content", fmt.Sprintf("Detected only %d words (budget minimum: %d).", p.WordCount, minWords), "Enrich the page with useful, original content addressing user intent.", fmt.Sprintf("words=%d", p.WordCount), 4)
	}
	if budgets.MaxClickDepth > 0 && p.Depth > budgets.MaxClickDepth {
		add("seo-deep-click-depth", model.SeverityWarning, "Deep click depth", fmt.Sprintf("Page is %d clicks from the homepage (budget: %d).", p.Depth, budgets.MaxClickDepth), "Link important pages closer to the homepage or hub navigation.", fmt.Sprintf("depth=%d", p.Depth), 3)
	}

	return issues
}

func checkSiteSEO(pages []*model.PageResult, sm model.SitemapReport, robotsRep model.RobotsReport) []model.Issue {
	var issues []model.Issue
	if !robotsRep.Found {
		issues = append(issues, model.Issue{
			ID:             "seo-missing-robots",
			Category:       model.CategorySEO,
			Severity:       model.SeverityWarning,
			Title:          "robots.txt not found",
			Description:    "No /robots.txt file returned HTTP 200.",
			Recommendation: "Publish a clean /robots.txt declaring crawl rules and referencing your XML sitemap.",
			URL:            robotsRep.URL,
			Impact:         4,
		})
	}
	if sm.TotalURLs == 0 {
		issues = append(issues, model.Issue{
			ID:             "seo-missing-sitemap",
			Category:       model.CategorySEO,
			Severity:       model.SeverityWarning,
			Title:          "XML sitemap not found or empty",
			Description:    "No valid XML sitemap URLs were discovered via robots.txt or /sitemap.xml.",
			Recommendation: "Generate an XML sitemap listing canonical indexable URLs and declare it in robots.txt.",
			Impact:         5,
		})
	}

	// Duplicate titles & descriptions across 200 HTML pages
	titleOwners := map[string][]string{}
	descOwners := map[string][]string{}
	for _, p := range pages {
		if p.StatusCode != 200 || !strings.Contains(strings.ToLower(p.ContentType), "html") {
			continue
		}
		if p.Title != "" {
			k := strings.ToLower(strings.TrimSpace(p.Title))
			titleOwners[k] = append(titleOwners[k], p.URL)
		}
		if p.MetaDescription != "" {
			k := strings.ToLower(strings.TrimSpace(p.MetaDescription))
			descOwners[k] = append(descOwners[k], p.URL)
		}
		if p.Depth > 0 && p.InLinks == 0 {
			issues = append(issues, model.Issue{
				ID:             "seo-orphan-page",
				Category:       model.CategorySEO,
				Severity:       model.SeverityWarning,
				Title:          "Orphan page (no internal in-links)",
				Description:    "Page was discovered via sitemap or redirect without any internal link pointing to it.",
				Recommendation: "Add contextual internal links from related hubs or navigation.",
				URL:            p.URL,
				Impact:         5,
			})
		}
	}

	for title, urls := range titleOwners {
		if len(urls) > 1 {
			issues = append(issues, model.Issue{
				ID:             "seo-duplicate-title",
				Category:       model.CategorySEO,
				Severity:       model.SeverityWarning,
				Title:          "Duplicate <title> across pages",
				Description:    fmt.Sprintf("%d pages share the same title tag.", len(urls)),
				Recommendation: "Give every indexable page a distinct title matching its unique intent.",
				URL:            urls[0],
				Evidence:       fmt.Sprintf("%q (%d pages)", title, len(urls)),
				Impact:         5,
			})
		}
	}
	for _, urls := range descOwners {
		if len(urls) > 1 {
			issues = append(issues, model.Issue{
				ID:             "seo-duplicate-description",
				Category:       model.CategorySEO,
				Severity:       model.SeverityInfo,
				Title:          "Duplicate meta description across pages",
				Description:    fmt.Sprintf("%d pages share an identical meta description.", len(urls)),
				Recommendation: "Customize descriptions per page to improve relevance and CTR.",
				URL:            urls[0],
				Evidence:       fmt.Sprintf("%d pages", len(urls)),
				Impact:         2,
			})
		}
	}
	return issues
}

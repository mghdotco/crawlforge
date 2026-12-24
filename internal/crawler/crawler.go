package crawler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/mghdotco/crawlforge/internal/analyzer"
	"github.com/mghdotco/crawlforge/internal/htmlparse"
	"github.com/mghdotco/crawlforge/internal/llmstxt"
	"github.com/mghdotco/crawlforge/internal/model"
	"github.com/mghdotco/crawlforge/internal/netguard"
	"github.com/mghdotco/crawlforge/internal/robots"
	"github.com/mghdotco/crawlforge/internal/scorer"
	"github.com/mghdotco/crawlforge/internal/sitemap"
)

const ToolVersion = "1.0.0"

type queueItem struct {
	url   string
	depth int
}

// Engine executes bounded concurrent site audits.
type Engine struct {
	Version string
}

// New returns a new CrawlForge audit engine.
func New() *Engine {
	return &Engine{Version: ToolVersion}
}

// Audit crawls target site according to cfg and returns a complete SiteReport.
func (e *Engine) Audit(ctx context.Context, cfg model.AuditConfig) (*model.SiteReport, error) {
	if cfg.Timeout <= 0 {
		if cfg.TimeoutSeconds > 0 {
			cfg.Timeout = time.Duration(cfg.TimeoutSeconds) * time.Second
		} else {
			cfg.Timeout = 12 * time.Second
		}
	}
	if cfg.MaxPages <= 0 {
		cfg.MaxPages = 50
	}
	if cfg.MaxDepth < 0 {
		cfg.MaxDepth = 0
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 6
	}
	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = 5 * 1024 * 1024
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = "CrawlForge/1.0 (+https://mghdotco.ir)"
	}

	startParsed, err := netguard.ValidateURL(cfg.StartURL, cfg.AllowPrivateIPs)
	if err != nil {
		return nil, err
	}
	startURL := normalizeURL(startParsed)
	origin := startParsed.Scheme + "://" + startParsed.Host
	baseHost := strings.ToLower(startParsed.Hostname())

	startedAt := time.Now().UTC()
	report := &model.SiteReport{
		ID:        newID(),
		Tool:      "CrawlForge",
		Version:   e.Version,
		TargetURL: startURL,
		StartedAt: startedAt,
		Config:    cfg,
	}

	client := newHTTPClient(cfg)

	// 1. Fetch & parse robots.txt
	robotsURL := origin + "/robots.txt"
	robotsRep, parsedRobots := fetchRobots(ctx, client, robotsURL, cfg)
	report.Robots = robotsRep

	// 2. Discover & parse XML sitemaps
	smRep := fetchSitemaps(ctx, client, origin, robotsRep.Sitemaps, baseHost, cfg)
	report.Sitemap = smRep

	// 3. Discover & validate /llms.txt and /llms-full.txt
	report.Llms = fetchLlms(ctx, client, origin, cfg)

	// 4. Concurrent BFS crawl bounded by MaxPages, MaxDepth, host scope, and politeness limiter
	inScope := func(u *url.URL) bool {
		h := strings.ToLower(u.Hostname())
		if h == baseHost {
			return true
		}
		if cfg.IncludeSubdomains && strings.HasSuffix(h, "."+baseHost) {
			return true
		}
		return false
	}

	var (
		mu       sync.Mutex
		visited  = map[string]bool{}
		queue    = []queueItem{{url: startURL, depth: 0}}
		results  = map[string]*model.PageResult{}
		inLinks  = map[string]int{}
		edges    = 0
		inSiteSM = map[string]bool{}
	)
	visited[startURL] = true

	for _, smURL := range smRep.URLs {
		if parsed, err := netguard.ValidateURL(smURL, cfg.AllowPrivateIPs); err == nil && inScope(parsed) {
			norm := normalizeURL(parsed)
			inSiteSM[norm] = true
			if !visited[norm] && len(visited) < cfg.MaxPages {
				visited[norm] = true
				queue = append(queue, queueItem{url: norm, depth: 1})
			}
		}
	}

	var limiter <-chan time.Time
	var ticker *time.Ticker
	if cfg.RateLimitPerHost > 0 {
		interval := time.Second / time.Duration(cfg.RateLimitPerHost)
		if interval < time.Millisecond {
			interval = time.Millisecond
		}
		ticker = time.NewTicker(interval)
		defer ticker.Stop()
		limiter = ticker.C
	}

	var wg sync.WaitGroup
	inFlight := 0
	cond := sync.NewCond(&mu)

	worker := func() {
		defer wg.Done()
		for {
			mu.Lock()
			for len(queue) == 0 && inFlight > 0 {
				if ctx.Err() != nil {
					mu.Unlock()
					return
				}
				cond.Wait()
			}
			if len(queue) == 0 {
				mu.Unlock()
				return
			}
			item := queue[0]
			queue = queue[1:]
			inFlight++
			mu.Unlock()

			if limiter != nil {
				select {
				case <-limiter:
				case <-ctx.Done():
					mu.Lock()
					inFlight--
					cond.Broadcast()
					mu.Unlock()
					return
				}
			}

			page := crawlOne(ctx, client, item.url, item.depth, cfg, parsedRobots)

			mu.Lock()
			results[item.url] = page
			if page.FinalURL != "" && page.FinalURL != item.url {
				results[page.FinalURL] = page
			}
			// Record internal edges and enqueue new URLs
			seenFromPage := map[string]bool{}
			for _, link := range page.Links {
				if !link.Internal {
					page.OutExternalLinks++
					continue
				}
				lu, err := url.Parse(link.Href)
				if err != nil || !inScope(lu) {
					page.OutExternalLinks++
					continue
				}
				norm := normalizeURL(lu)
				page.OutInternalLinks++
				if !seenFromPage[norm] {
					seenFromPage[norm] = true
					inLinks[norm]++
					edges++
				}
				if item.depth+1 <= cfg.MaxDepth && !visited[norm] && len(visited) < cfg.MaxPages {
					visited[norm] = true
					queue = append(queue, queueItem{url: norm, depth: item.depth + 1})
				}
			}
			inFlight--
			cond.Broadcast()
			mu.Unlock()
		}
	}

	workers := cfg.Concurrency
	if workers > cfg.MaxPages {
		workers = cfg.MaxPages
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker()
	}
	wg.Wait()

	// Deduplicate PageResults preserving start URL first
	seenRes := map[*model.PageResult]bool{}
	var pages []*model.PageResult
	addPage := func(p *model.PageResult) {
		if p != nil && !seenRes[p] {
			seenRes[p] = true
			pages = append(pages, p)
		}
	}
	addPage(results[startURL])
	for _, p := range results {
		addPage(p)
	}

	// Populate link-graph fields & sitemap orphan stats
	var graph model.GraphMetrics
	graph.TotalPages = len(pages)
	graph.InternalEdges = edges
	var totalTTFB int64
	var ttfbCount int
	var totalWords int
	var htmlCount int
	crawledSet := map[string]bool{}

	for _, p := range pages {
		crawledSet[p.URL] = true
		if p.FinalURL != "" {
			crawledSet[p.FinalURL] = true
		}
		p.InLinks = inLinks[p.URL]
		if p.InLinks == 0 && p.FinalURL != "" {
			p.InLinks = inLinks[p.FinalURL]
		}
		p.InSitemap = inSiteSM[p.URL] || inSiteSM[p.FinalURL]
		if p.StatusCode >= 400 || p.Error != "" {
			graph.BrokenLinks++
		}
		if len(p.RedirectChain) >= 2 {
			graph.RedirectChains++
		}
		if p.RedirectLoop {
			graph.RedirectLoops++
		}
		if p.Depth > graph.MaxDepthSeen {
			graph.MaxDepthSeen = p.Depth
		}
		if p.Depth > 0 && p.InLinks == 0 {
			graph.OrphanPages = append(graph.OrphanPages, p.URL)
		}
		if p.TTFBMs > 0 {
			totalTTFB += p.TTFBMs
			ttfbCount++
		}
		if p.StatusCode == 200 && strings.Contains(strings.ToLower(p.ContentType), "html") {
			totalWords += p.WordCount
			htmlCount++
		}
	}
	if ttfbCount > 0 {
		graph.AverageTTFBMs = float64(totalTTFB) / float64(ttfbCount)
	}
	if htmlCount > 0 {
		graph.AverageWords = float64(totalWords) / float64(htmlCount)
	}
	for smURL := range inSiteSM {
		if !crawledSet[smURL] {
			report.Sitemap.OrphanInSite = append(report.Sitemap.OrphanInSite, smURL)
		}
	}
	report.Graph = graph

	// 5. Run analyzers and scoring
	siteIssues, allIssues := analyzer.RunAll(pages, cfg, report.Robots, report.Sitemap, report.Llms)
	report.SiteIssues = siteIssues
	report.AllIssues = allIssues
	report.Scores = scorer.ComputeScores(allIssues, len(pages))
	report.Remediation = scorer.BuildRemediation(allIssues)

	report.Pages = make([]model.PageResult, 0, len(pages))
	for _, p := range pages {
		report.Pages = append(report.Pages, *p)
	}
	if len(visited) >= cfg.MaxPages {
		report.TruncatedNote = fmt.Sprintf("Crawl reached maxPages limit (%d).", cfg.MaxPages)
	}

	report.CompletedAt = time.Now().UTC()
	report.DurationMs = report.CompletedAt.Sub(startedAt).Milliseconds()
	return report, nil
}

func newHTTPClient(cfg model.AuditConfig) *http.Client {
	transport := &http.Transport{
		DialContext:           netguard.NewDialContext(cfg.Timeout, cfg.AllowPrivateIPs),
		MaxIdleConns:          50,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   cfg.Timeout,
		ResponseHeaderTimeout: cfg.Timeout,
	}
	return &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			// Handle redirects manually so we capture every hop and detect loops.
			return http.ErrUseLastResponse
		},
	}
}

func crawlOne(ctx context.Context, client *http.Client, targetURL string, depth int, cfg model.AuditConfig, parsedRobots *robots.Rules) *model.PageResult {
	page := &model.PageResult{
		URL:      targetURL,
		FinalURL: targetURL,
		Depth:    depth,
	}

	current := targetURL
	seenHops := map[string]bool{current: true}
	const maxRedirects = 10
	startTime := time.Now()

	for hop := 0; hop <= maxRedirects; hop++ {
		parsed, err := netguard.ValidateURL(current, cfg.AllowPrivateIPs)
		if err != nil {
			page.Error = err.Error()
			return page
		}

		if cfg.RespectRobots && parsedRobots != nil {
			if allowed, reason := parsedRobots.Allowed(cfg.UserAgent, parsed.Path); !allowed {
				page.Error = "Blocked by robots.txt (" + reason + ")"
				return page
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, current, nil)
		if err != nil {
			page.Error = err.Error()
			return page
		}
		req.Header.Set("User-Agent", cfg.UserAgent)
		req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

		hopStart := time.Now()
		resp, err := client.Do(req)
		if err != nil {
			page.Error = err.Error()
			return page
		}
		ttfb := time.Since(hopStart).Milliseconds()

		// Handle redirect hops manually
		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			loc := resp.Header.Get("Location")
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			_ = resp.Body.Close()
			if loc == "" {
				page.StatusCode = resp.StatusCode
				page.FinalURL = current
				page.TTFBMs = ttfb
				page.TotalMs = time.Since(startTime).Milliseconds()
				return page
			}
			nextURL, err := parsed.Parse(loc)
			if err != nil {
				page.Error = "Invalid redirect Location: " + err.Error()
				return page
			}
			nextNorm := normalizeURL(nextURL)
			page.RedirectChain = append(page.RedirectChain, model.RedirectHop{
				URL:        current,
				StatusCode: resp.StatusCode,
			})
			if seenHops[nextNorm] {
				page.RedirectLoop = true
				page.StatusCode = resp.StatusCode
				page.FinalURL = nextNorm
				return page
			}
			if hop == maxRedirects {
				page.RedirectLoop = true
				page.Error = "Exceeded maximum redirect hops (10)"
				return page
			}
			seenHops[nextNorm] = true
			current = nextNorm
			continue
		}

		body, readErr := io.ReadAll(io.LimitReader(resp.Body, cfg.MaxBodyBytes))
		_ = resp.Body.Close()
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			page.Error = readErr.Error()
			return page
		}

		page.FinalURL = current
		page.StatusCode = resp.StatusCode
		page.ContentType = resp.Header.Get("Content-Type")
		page.TTFBMs = ttfb
		page.TotalMs = time.Since(startTime).Milliseconds()
		page.HTMLBytes = int64(len(body))
		page.Headers = model.SecurityHeaders{
			HSTS:              resp.Header.Get("Strict-Transport-Security"),
			CSP:               resp.Header.Get("Content-Security-Policy"),
			XContentTypeOpts:  resp.Header.Get("X-Content-Type-Options"),
			XFrameOptions:     resp.Header.Get("X-Frame-Options"),
			ReferrerPolicy:    resp.Header.Get("Referrer-Policy"),
			PermissionsPolicy: resp.Header.Get("Permissions-Policy"),
			CacheControl:      resp.Header.Get("Cache-Control"),
			ContentEncoding:   resp.Header.Get("Content-Encoding"),
			XRobotsTag:        resp.Header.Get("X-Robots-Tag"),
		}

		if strings.Contains(strings.ToLower(page.ContentType), "html") {
			finalParsed, _ := url.Parse(current)
			dom := htmlparse.Parse(string(body), finalParsed)
			page.Title = dom.Title
			page.MetaDescription = dom.MetaDescription
			page.MetaRobots = dom.MetaRobots
			page.Canonical = dom.Canonical
			page.Lang = dom.Lang
			page.Viewport = dom.Viewport
			page.Charset = dom.Charset
			page.HasOpenGraph = dom.HasOpenGraph
			page.HasTwitterCard = dom.HasTwitterCard
			page.OpenGraphFields = dom.OpenGraphFields
			page.Hreflangs = dom.Hreflangs
			page.Headings = dom.Headings
			page.H1Count = dom.H1Count
			page.WordCount = dom.WordCount
			page.DOMNodes = dom.DOMNodes
			page.HasMain = dom.HasMain
			page.HasNav = dom.HasNav
			page.HasHeader = dom.HasHeader
			page.HasFooter = dom.HasFooter
			page.HasArticle = dom.HasArticle
			page.HasTimeTag = dom.HasTimeTag
			page.HasAuthorMeta = dom.HasAuthorMeta
			page.HasPublishedMeta = dom.HasPublishedMeta
			page.HasModifiedMeta = dom.HasModifiedMeta
			page.QuestionHeadings = dom.QuestionHeadings
			page.ListCount = dom.ListCount
			page.TableCount = dom.TableCount
			page.BlockingScripts = dom.BlockingScripts
			page.BlockingStyles = dom.BlockingStyles
			page.FontPreloads = dom.FontPreloads
			page.ImagePreloads = dom.ImagePreloads
			page.InlineStyleBytes = dom.InlineStyleBytes
			page.MixedContentCount = dom.MixedContentCount
			page.UnsafeBlankTargets = dom.UnsafeBlankTargets
			page.Images = dom.Images
			page.Scripts = dom.Scripts
			page.Links = dom.Links
			page.Schemas = dom.Schemas
		}
		return page
	}

	return page
}

func fetchSimple(ctx context.Context, client *http.Client, targetURL string, cfg model.AuditConfig) ([]byte, int, error) {
	if _, err := netguard.ValidateURL(targetURL, cfg.AllowPrivateIPs); err != nil {
		return nil, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", cfg.UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	return body, resp.StatusCode, err
}

func fetchRobots(ctx context.Context, client *http.Client, robotsURL string, cfg model.AuditConfig) (model.RobotsReport, *robots.Rules) {
	rep := model.RobotsReport{URL: robotsURL}
	body, status, err := fetchSimple(ctx, client, robotsURL, cfg)
	rep.StatusCode = status
	if err != nil {
		rep.Error = err.Error()
		rep.AIBots = (&robots.Rules{}).CheckAIBots()
		return rep, nil
	}
	if status != http.StatusOK {
		rep.AIBots = (&robots.Rules{}).CheckAIBots()
		return rep, nil
	}
	rep.Found = true
	rules := robots.Parse(string(body))
	rep.Sitemaps = rules.Sitemaps
	rep.AIBots = rules.CheckAIBots()
	return rep, rules
}

func fetchSitemaps(ctx context.Context, client *http.Client, origin string, candidates []string, baseHost string, cfg model.AuditConfig) model.SitemapReport {
	var rep model.SitemapReport
	queue := append([]string(nil), candidates...)
	if len(queue) == 0 {
		queue = append(queue, origin+"/sitemap.xml")
	}
	seenSM := map[string]bool{}
	seenURL := map[string]bool{}

	for len(queue) > 0 && len(seenSM) < 10 {
		smURL := queue[0]
		queue = queue[1:]
		if seenSM[smURL] {
			continue
		}
		seenSM[smURL] = true
		u, err := netguard.ValidateURL(smURL, cfg.AllowPrivateIPs)
		if err != nil {
			continue
		}
		if !cfg.IncludeSubdomains && !strings.EqualFold(u.Hostname(), baseHost) {
			continue
		}
		body, status, err := fetchSimple(ctx, client, smURL, cfg)
		if err != nil || status != http.StatusOK {
			continue
		}
		parsed, err := sitemap.Parse(body)
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", smURL, err))
			continue
		}
		rep.Sources = append(rep.Sources, smURL)
		for _, child := range parsed.ChildSitemaps {
			if !seenSM[child] {
				queue = append(queue, child)
			}
		}
		for _, pageURL := range parsed.PageURLs {
			if !seenURL[pageURL] {
				seenURL[pageURL] = true
				rep.URLs = append(rep.URLs, pageURL)
			}
		}
	}
	rep.TotalURLs = len(rep.URLs)
	return rep
}

func fetchLlms(ctx context.Context, client *http.Client, origin string, cfg model.AuditConfig) model.LlmsReport {
	llmsURL := origin + "/llms.txt"
	body, status, err := fetchSimple(ctx, client, llmsURL, cfg)
	if err != nil || status != http.StatusOK {
		return model.LlmsReport{URL: llmsURL, Found: false}
	}
	rep := llmstxt.Validate(llmsURL, string(body))

	fullURL := origin + "/llms-full.txt"
	_, fullStatus, fullErr := fetchSimple(ctx, client, fullURL, cfg)
	if fullErr == nil && fullStatus == http.StatusOK {
		rep.FullFound = true
		rep.FullURL = fullURL
	}
	return rep
}

func normalizeURL(u *url.URL) string {
	copyU := *u
	copyU.Scheme = strings.ToLower(copyU.Scheme)
	copyU.Host = strings.ToLower(copyU.Host)
	copyU.Fragment = ""
	if copyU.Path == "" {
		copyU.Path = "/"
	}
	return copyU.String()
}

func newID() string {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	return "cf-" + hex.EncodeToString(buf)
}

package model

import "time"

// Severity ranks audit findings by urgency.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityWarning  Severity = "warning"
	SeverityInfo     Severity = "info"
)

// Category groups audit checks into scoring pillars.
type Category string

const (
	CategorySEO      Category = "seo"
	CategoryGEO      Category = "geo"
	CategoryPerf     Category = "performance"
	CategorySecurity Category = "security"
)

// AuditConfig defines crawl bounds, performance budgets, and safety policies.
type AuditConfig struct {
	StartURL          string        `json:"startUrl"`
	MaxPages          int           `json:"maxPages"`
	MaxDepth          int           `json:"maxDepth"`
	Concurrency       int           `json:"concurrency"`
	RateLimitPerHost  int           `json:"rateLimitPerHost"` // requests per second (0 = unlimited)
	Timeout           time.Duration `json:"-"`
	TimeoutSeconds    int           `json:"timeoutSeconds"`
	MaxBodyBytes      int64         `json:"maxBodyBytes"`
	RespectRobots     bool          `json:"respectRobots"`
	AllowPrivateIPs   bool          `json:"allowPrivateIps"`
	IncludeSubdomains bool          `json:"includeSubdomains"`
	UserAgent         string        `json:"userAgent"`
	Budgets           Budgets       `json:"budgets"`
}

// Budgets specifies static performance and content thresholds.
type Budgets struct {
	MaxTTFBMs          int64 `json:"maxTtfbMs"`
	MaxHTMLBytes       int64 `json:"maxHtmlBytes"`
	MaxBlockingScripts int   `json:"maxBlockingScripts"`
	MaxDOMNodes        int   `json:"maxDomNodes"`
	MinWordCount       int   `json:"minWordCount"`
	MaxClickDepth      int   `json:"maxClickDepth"`
}

// DefaultConfig returns sensible, production-safe defaults.
func DefaultConfig(startURL string) AuditConfig {
	return AuditConfig{
		StartURL:         startURL,
		MaxPages:         50,
		MaxDepth:         4,
		Concurrency:      6,
		RateLimitPerHost: 10,
		Timeout:          12 * time.Second,
		TimeoutSeconds:   12,
		MaxBodyBytes:     5 * 1024 * 1024, // 5 MB
		RespectRobots:    true,
		AllowPrivateIPs:  false,
		UserAgent:        "CrawlForge/1.0 (+https://mghdotco.ir)",
		Budgets: Budgets{
			MaxTTFBMs:          800,
			MaxHTMLBytes:       256 * 1024,
			MaxBlockingScripts: 2,
			MaxDOMNodes:        1500,
			MinWordCount:       200,
			MaxClickDepth:      3,
		},
	}
}

// Issue represents a single actionable finding.
type Issue struct {
	ID             string   `json:"id"`
	Category       Category `json:"category"`
	Severity       Severity `json:"severity"`
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Recommendation string   `json:"recommendation"`
	URL            string   `json:"url"`
	Evidence       string   `json:"evidence,omitempty"`
	Impact         int      `json:"impact"` // deduction weight reference
}

// RedirectHop records one hop in a redirect chain.
type RedirectHop struct {
	URL        string `json:"url"`
	StatusCode int    `json:"statusCode"`
}

// HreflangEntry records an alternate language link.
type HreflangEntry struct {
	Lang string `json:"lang"`
	Href string `json:"href"`
}

// ImageInfo captures key image attributes relevant to SEO and CLS.
type ImageInfo struct {
	Src      string `json:"src"`
	Alt      string `json:"alt"`
	HasAlt   bool   `json:"hasAlt"`
	Width    string `json:"width,omitempty"`
	Height   string `json:"height,omitempty"`
	Loading  string `json:"loading,omitempty"`
	FetchPri string `json:"fetchPriority,omitempty"`
}

// ScriptInfo captures script loading metadata.
type ScriptInfo struct {
	Src    string `json:"src,omitempty"`
	Async  bool   `json:"async"`
	Defer  bool   `json:"defer"`
	Type   string `json:"type,omitempty"`
	InHead bool   `json:"inHead"`
}

// LinkInfo captures internal and external anchor references.
type LinkInfo struct {
	Href     string `json:"href"`
	Text     string `json:"text"`
	Rel      string `json:"rel,omitempty"`
	Target   string `json:"target,omitempty"`
	Internal bool   `json:"internal"`
}

// SchemaEntity captures parsed JSON-LD structured data summary.
type SchemaEntity struct {
	Types      []string `json:"types"`
	HasContext bool     `json:"hasContext"`
	ValidJSON  bool     `json:"validJson"`
	RawBytes   int      `json:"rawBytes"`
	Error      string   `json:"error,omitempty"`
}

// Heading records a heading element and its level.
type Heading struct {
	Level int    `json:"level"`
	Text  string `json:"text"`
}

// SecurityHeaders captures key HTTP security and caching headers.
type SecurityHeaders struct {
	HSTS              string `json:"hsts,omitempty"`
	CSP               string `json:"csp,omitempty"`
	XContentTypeOpts  string `json:"xContentTypeOptions,omitempty"`
	XFrameOptions     string `json:"xFrameOptions,omitempty"`
	ReferrerPolicy    string `json:"referrerPolicy,omitempty"`
	PermissionsPolicy string `json:"permissionsPolicy,omitempty"`
	CacheControl      string `json:"cacheControl,omitempty"`
	ContentEncoding   string `json:"contentEncoding,omitempty"`
	XRobotsTag        string `json:"xRobotsTag,omitempty"`
}

// PageResult holds raw crawl metrics and parsed DOM metadata for one URL.
type PageResult struct {
	URL                string          `json:"url"`
	FinalURL           string          `json:"finalUrl"`
	StatusCode         int             `json:"statusCode"`
	ContentType        string          `json:"contentType"`
	Error              string          `json:"error,omitempty"`
	Depth              int             `json:"depth"`
	TTFBMs             int64           `json:"ttfbMs"`
	TotalMs            int64           `json:"totalMs"`
	HTMLBytes          int64           `json:"htmlBytes"`
	RedirectChain      []RedirectHop   `json:"redirectChain,omitempty"`
	RedirectLoop       bool            `json:"redirectLoop,omitempty"`
	Headers            SecurityHeaders `json:"headers"`
	Title              string          `json:"title"`
	MetaDescription    string          `json:"metaDescription"`
	MetaRobots         string          `json:"metaRobots"`
	Canonical          string          `json:"canonical"`
	Lang               string          `json:"lang"`
	Viewport           string          `json:"viewport"`
	Charset            string          `json:"charset"`
	HasOpenGraph       bool            `json:"hasOpenGraph"`
	HasTwitterCard     bool            `json:"hasTwitterCard"`
	OpenGraphFields    []string        `json:"openGraphFields,omitempty"`
	Hreflangs          []HreflangEntry `json:"hreflangs,omitempty"`
	Headings           []Heading       `json:"headings,omitempty"`
	H1Count            int             `json:"h1Count"`
	WordCount          int             `json:"wordCount"`
	DOMNodes           int             `json:"domNodes"`
	HasMain            bool            `json:"hasMain"`
	HasNav             bool            `json:"hasNav"`
	HasHeader          bool            `json:"hasHeader"`
	HasFooter          bool            `json:"hasFooter"`
	HasArticle         bool            `json:"hasArticle"`
	HasTimeTag         bool            `json:"hasTimeTag"`
	HasAuthorMeta      bool            `json:"hasAuthorMeta"`
	HasPublishedMeta   bool            `json:"hasPublishedMeta"`
	HasModifiedMeta    bool            `json:"hasModifiedMeta"`
	QuestionHeadings   int             `json:"questionHeadings"`
	ListCount          int             `json:"listCount"`
	TableCount         int             `json:"tableCount"`
	BlockingScripts    int             `json:"blockingScripts"`
	BlockingStyles     int             `json:"blockingStyles"`
	FontPreloads       int             `json:"fontPreloads"`
	ImagePreloads      int             `json:"imagePreloads"`
	InlineStyleBytes   int             `json:"inlineStyleBytes"`
	MixedContentCount  int             `json:"mixedContentCount"`
	UnsafeBlankTargets int             `json:"unsafeBlankTargets"`
	Images             []ImageInfo     `json:"images,omitempty"`
	Scripts            []ScriptInfo    `json:"scripts,omitempty"`
	Links              []LinkInfo      `json:"links,omitempty"`
	Schemas            []SchemaEntity  `json:"schemas,omitempty"`
	InLinks            int             `json:"inLinks"`
	OutInternalLinks   int             `json:"outInternalLinks"`
	OutExternalLinks   int             `json:"outExternalLinks"`
	InSitemap          bool            `json:"inSitemap"`
	Issues             []Issue         `json:"issues,omitempty"`
}

// AIBotStatus reports how robots.txt treats a major AI crawler.
type AIBotStatus struct {
	Bot     string `json:"bot"`
	Allowed bool   `json:"allowed"`
	Rule    string `json:"rule"`
}

// RobotsReport summarizes robots.txt findings.
type RobotsReport struct {
	URL        string        `json:"url"`
	Found      bool          `json:"found"`
	StatusCode int           `json:"statusCode"`
	Sitemaps   []string      `json:"sitemaps,omitempty"`
	AIBots     []AIBotStatus `json:"aiBots,omitempty"`
	Error      string        `json:"error,omitempty"`
}

// SitemapReport summarizes discovered XML sitemap inventory.
type SitemapReport struct {
	Sources      []string `json:"sources,omitempty"`
	TotalURLs    int      `json:"totalUrls"`
	URLs         []string `json:"urls,omitempty"`
	OrphanInSite []string `json:"orphanInSitemap,omitempty"`
	Errors       []string `json:"errors,omitempty"`
}

// LlmsReport summarizes /llms.txt and /llms-full.txt discovery and validation.
type LlmsReport struct {
	URL             string   `json:"url"`
	Found           bool     `json:"found"`
	FullFound       bool     `json:"fullFound"`
	FullURL         string   `json:"fullUrl,omitempty"`
	HasH1           bool     `json:"hasH1"`
	HasSummary      bool     `json:"hasSummary"`
	SectionCount    int      `json:"sectionCount"`
	LinkCount       int      `json:"linkCount"`
	ByteSize        int      `json:"byteSize"`
	ValidationNotes []string `json:"validationNotes,omitempty"`
}

// GraphMetrics summarizes link-graph health across the crawled site.
type GraphMetrics struct {
	TotalPages     int      `json:"totalPages"`
	InternalEdges  int      `json:"internalEdges"`
	BrokenLinks    int      `json:"brokenLinks"`
	RedirectChains int      `json:"redirectChains"`
	RedirectLoops  int      `json:"redirectLoops"`
	OrphanPages    []string `json:"orphanPages,omitempty"`
	MaxDepthSeen   int      `json:"maxDepthSeen"`
	AverageTTFBMs  float64  `json:"averageTtfbMs"`
	AverageWords   float64  `json:"averageWords"`
}

// CategoryScore represents the 0-100 score for a single pillar.
type CategoryScore struct {
	Category Category `json:"category"`
	Score    int      `json:"score"`
	Grade    string   `json:"grade"`
	Critical int      `json:"critical"`
	Warnings int      `json:"warnings"`
	Info     int      `json:"info"`
}

// SiteScores aggregates pillar scores into an overall score and grade.
type SiteScores struct {
	Overall    int           `json:"overall"`
	Grade      string        `json:"grade"`
	SEO        CategoryScore `json:"seo"`
	GEO        CategoryScore `json:"geo"`
	Perf       CategoryScore `json:"performance"`
	Security   CategoryScore `json:"security"`
	TotalIssue int           `json:"totalIssues"`
}

// RemediationItem highlights the highest-leverage improvements to tackle first.
type RemediationItem struct {
	RuleID         string   `json:"ruleId"`
	Category       Category `json:"category"`
	Severity       Severity `json:"severity"`
	Title          string   `json:"title"`
	AffectedPages  int      `json:"affectedPages"`
	Recommendation string   `json:"recommendation"`
	PriorityScore  int      `json:"priorityScore"`
}

// SiteReport is the complete, serializable output of an audit run.
type SiteReport struct {
	ID            string            `json:"id"`
	Tool          string            `json:"tool"`
	Version       string            `json:"version"`
	TargetURL     string            `json:"targetUrl"`
	StartedAt     time.Time         `json:"startedAt"`
	CompletedAt   time.Time         `json:"completedAt"`
	DurationMs    int64             `json:"durationMs"`
	Config        AuditConfig       `json:"config"`
	Scores        SiteScores        `json:"scores"`
	Graph         GraphMetrics      `json:"graph"`
	Robots        RobotsReport      `json:"robots"`
	Sitemap       SitemapReport     `json:"sitemap"`
	Llms          LlmsReport        `json:"llms"`
	Remediation   []RemediationItem `json:"remediation,omitempty"`
	SiteIssues    []Issue           `json:"siteIssues,omitempty"`
	AllIssues     []Issue           `json:"allIssues,omitempty"`
	Pages         []PageResult      `json:"pages,omitempty"`
	TruncatedNote string            `json:"truncatedNote,omitempty"`
}

// DiffReport compares two audit reports for CI regression detection.
type DiffReport struct {
	BaselineID     string  `json:"baselineId"`
	CurrentID      string  `json:"currentId"`
	TargetURL      string  `json:"targetUrl"`
	OverallDelta   int     `json:"overallDelta"`
	SEODelta       int     `json:"seoDelta"`
	GEODelta       int     `json:"geoDelta"`
	PerfDelta      int     `json:"perfDelta"`
	SecurityDelta  int     `json:"securityDelta"`
	NewIssues      []Issue `json:"newIssues,omitempty"`
	ResolvedIssues []Issue `json:"resolvedIssues,omitempty"`
	Regressed      bool    `json:"regressed"`
	Summary        string  `json:"summary"`
}

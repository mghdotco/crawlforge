package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mghdotco/crawlforge/internal/crawler"
	"github.com/mghdotco/crawlforge/internal/demo"
	"github.com/mghdotco/crawlforge/internal/diff"
	"github.com/mghdotco/crawlforge/internal/model"
	"github.com/mghdotco/crawlforge/internal/report"
	"github.com/mghdotco/crawlforge/internal/server"
	"github.com/mghdotco/crawlforge/internal/store"
)

func TestFullCrawlDemoSiteAndExports(t *testing.T) {
	srv := demo.NewDemoServer()
	defer srv.Close()

	cfg := model.DefaultConfig(srv.URL)
	cfg.AllowPrivateIPs = true
	cfg.RateLimitPerHost = 0
	cfg.MaxPages = 20

	engine := crawler.New()
	rep, err := engine.Audit(context.Background(), cfg)
	if err != nil {
		t.Fatalf("audit failed: %v", err)
	}

	if rep.Graph.TotalPages < 4 {
		t.Fatalf("expected at least 4 crawled pages, got %d", rep.Graph.TotalPages)
	}
	if !rep.Robots.Found || !rep.Llms.Found || rep.Sitemap.TotalURLs != 4 {
		t.Fatalf("discovery failed: robots=%v llms=%v sitemap=%d", rep.Robots.Found, rep.Llms.Found, rep.Sitemap.TotalURLs)
	}
	if rep.Graph.BrokenLinks < 1 || rep.Graph.RedirectChains < 1 || len(rep.Graph.OrphanPages) < 1 {
		t.Fatalf("expected graph anomalies detected: %+v", rep.Graph)
	}

	hasRule := func(id string) bool {
		for _, iss := range rep.AllIssues {
			if iss.ID == id {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"seo-http-error", "seo-redirect-chain", "seo-duplicate-title", "seo-orphan-page", "geo-invalid-jsonld", "sec-unsafe-target-blank", "perf-img-dimensions"} {
		if !hasRule(want) {
			t.Errorf("expected rule %q to trigger on demo site", want)
		}
	}

	// Verify all report output formats render cleanly
	for _, fmtName := range []string{"text", "json", "markdown", "html", "sarif"} {
		data, ct, err := report.Render(rep, fmtName)
		if err != nil {
			t.Fatalf("format %s failed: %v", fmtName, err)
		}
		if len(data) < 50 || ct == "" {
			t.Fatalf("format %s returned unexpected empty payload", fmtName)
		}
		if fmtName == "sarif" {
			var parsed map[string]any
			if err := json.Unmarshal(data, &parsed); err != nil || parsed["version"] != "2.1.0" {
				t.Fatalf("invalid SARIF output: %v", err)
			}
		}
	}
}

func TestRedirectLoopDetection(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/b", http.StatusFound)
	})
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/a", http.StatusFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	cfg := model.DefaultConfig(srv.URL + "/a")
	cfg.AllowPrivateIPs = true
	cfg.RateLimitPerHost = 0
	cfg.RespectRobots = false

	rep, err := crawler.New().Audit(context.Background(), cfg)
	if err != nil {
		t.Fatalf("audit failed: %v", err)
	}
	if rep.Graph.RedirectLoops != 1 {
		t.Fatalf("expected 1 redirect loop, got %d", rep.Graph.RedirectLoops)
	}
}

func TestDiffRegressionDetection(t *testing.T) {
	base := &model.SiteReport{
		ID:     "base",
		Scores: model.SiteScores{Overall: 90, SEO: model.CategoryScore{Score: 90}},
		AllIssues: []model.Issue{
			{ID: "old-issue", URL: "https://example.com/"},
		},
	}
	cur := &model.SiteReport{
		ID:     "cur",
		Scores: model.SiteScores{Overall: 78, SEO: model.CategoryScore{Score: 70}},
		AllIssues: []model.Issue{
			{ID: "new-issue", URL: "https://example.com/"},
		},
	}

	d := diff.Compare(base, cur, 5)
	if !d.Regressed || d.OverallDelta != -12 || len(d.NewIssues) != 1 || len(d.ResolvedIssues) != 1 {
		t.Fatalf("unexpected diff result: %+v", d)
	}
}

func TestAPIServerStoreAndSSRFProtection(t *testing.T) {
	tmp := t.TempDir()
	st, err := store.New(tmp)
	if err != nil {
		t.Fatalf("store init failed: %v", err)
	}

	// Default server blocks private IPs
	safeSrv := httptest.NewServer(server.New(server.Options{AllowPrivateIPs: false, Store: st}))
	defer safeSrv.Close()

	resp, err := http.Post(safeSrv.URL+"/api/audits", "application/json", bytes.NewBufferString(`{"url":"http://127.0.0.1:8080/"}`))
	if err != nil {
		t.Fatalf("POST failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 SSRF block, got %d", resp.StatusCode)
	}

	// Health endpoint & embedded UI
	uiResp, err := http.Get(safeSrv.URL + "/")
	if err != nil {
		t.Fatalf("GET / failed: %v", err)
	}
	_ = uiResp.Body.Close()
	if uiResp.StatusCode != http.StatusOK || !strings.Contains(uiResp.Header.Get("Content-Type"), "html") {
		t.Fatalf("expected embedded dashboard HTML, got status=%d ct=%s", uiResp.StatusCode, uiResp.Header.Get("Content-Type"))
	}

	// Server configured with allowPrivate=true can audit demo site and persist report
	demoSrv := demo.NewDemoServer()
	defer demoSrv.Close()
	localSrv := httptest.NewServer(server.New(server.Options{AllowPrivateIPs: true, Store: st}))
	defer localSrv.Close()

	body := `{"url":"` + demoSrv.URL + `","maxPages":10}`
	createResp, err := http.Post(localSrv.URL+"/api/audits", "application/json", bytes.NewBufferString(body))
	if err != nil {
		t.Fatalf("create audit failed: %v", err)
	}
	defer createResp.Body.Close()
	if createResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", createResp.StatusCode)
	}
	var created model.SiteReport
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil || created.ID == "" {
		t.Fatalf("failed to decode created report: %v", err)
	}

	// Reload store from disk to verify persistence
	reloaded, err := store.New(tmp)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if _, ok := reloaded.Get(created.ID); !ok {
		t.Fatalf("expected report %s persisted to disk", created.ID)
	}
}

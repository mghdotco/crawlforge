package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mghdotco/crawlforge/internal/crawler"
	"github.com/mghdotco/crawlforge/internal/demo"
	"github.com/mghdotco/crawlforge/internal/diff"
	"github.com/mghdotco/crawlforge/internal/model"
	"github.com/mghdotco/crawlforge/internal/report"
	"github.com/mghdotco/crawlforge/internal/server"
	"github.com/mghdotco/crawlforge/internal/store"
)

var version = crawler.ToolVersion

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "audit":
		os.Exit(cmdAudit(os.Args[2:]))
	case "diff":
		os.Exit(cmdDiff(os.Args[2:]))
	case "serve":
		os.Exit(cmdServe(os.Args[2:]))
	case "demo":
		os.Exit(cmdDemo(os.Args[2:]))
	case "version", "-v", "--version":
		fmt.Printf("crawlforge v%s\n", version)
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command %q\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Printf(`CrawlForge v%s — Technical SEO, Core Web Vitals Budget & AI-Search (GEO/AEO) Audit Engine

Usage:
  crawlforge <command> [options]

Commands:
  audit     Crawl a target site and emit text, json, markdown, html, or sarif report
  diff      Compare two JSON audit reports for CI regression gating
  serve     Start the REST API and embedded web dashboard server
  demo      Run an instant offline audit against the built-in multi-page demo site
  version   Print version information

Examples:
  crawlforge audit --url https://example.com --max-pages 30 --format html --out report.html
  crawlforge audit --url https://example.com --format sarif --out results.sarif --fail-below 80
  crawlforge diff --baseline base.json --current head.json --max-drop 5
  crawlforge serve --addr 127.0.0.1:8080 --data ./crawlforge-data
  crawlforge demo --format text

Built by MGH.CO — https://mghdotco.ir
`, version)
}

func cmdAudit(args []string) int {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	targetURL := fs.String("url", "", "Target http(s) URL to audit (required)")
	maxPages := fs.Int("max-pages", 50, "Maximum pages to crawl")
	maxDepth := fs.Int("max-depth", 4, "Maximum BFS click depth")
	concurrency := fs.Int("concurrency", 6, "Concurrent worker count")
	rateLimit := fs.Int("rate-limit", 10, "Max requests per second (0 = unlimited)")
	timeoutSec := fs.Int("timeout", 12, "Per-request timeout in seconds")
	respectRobots := fs.Bool("respect-robots", true, "Respect robots.txt directives")
	allowPrivate := fs.Bool("allow-private", false, "Allow private/loopback IP targets (for local staging)")
	includeSubs := fs.Bool("include-subdomains", false, "Include subdomains in crawl scope")
	format := fs.String("format", "text", "Output format: text, json, markdown, html, sarif")
	outPath := fs.String("out", "", "Write output report to file path instead of stdout")
	failBelow := fs.Int("fail-below", -1, "Exit with code 1 if overall score is below threshold")
	configPath := fs.String("config", "", "Optional JSON configuration file path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var cfg model.AuditConfig
	if *configPath != "" {
		raw, err := os.ReadFile(*configPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading config: %v\n", err)
			return 2
		}
		cfg = model.DefaultConfig(*targetURL)
		if err := json.Unmarshal(raw, &cfg); err != nil {
			fmt.Fprintf(os.Stderr, "Error parsing config JSON: %v\n", err)
			return 2
		}
	} else {
		cfg = model.DefaultConfig(*targetURL)
	}

	if *targetURL != "" {
		cfg.StartURL = *targetURL
	}
	if cfg.StartURL == "" {
		fmt.Fprintln(os.Stderr, "Error: --url is required")
		return 2
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "max-pages":
			cfg.MaxPages = *maxPages
		case "max-depth":
			cfg.MaxDepth = *maxDepth
		case "concurrency":
			cfg.Concurrency = *concurrency
		case "rate-limit":
			cfg.RateLimitPerHost = *rateLimit
		case "timeout":
			cfg.TimeoutSeconds = *timeoutSec
		case "respect-robots":
			cfg.RespectRobots = *respectRobots
		case "allow-private":
			cfg.AllowPrivateIPs = *allowPrivate
		case "include-subdomains":
			cfg.IncludeSubdomains = *includeSubs
		}
	})
	if cfg.TimeoutSeconds <= 0 {
		cfg.TimeoutSeconds = 12
	}
	cfg.Timeout = time.Duration(cfg.TimeoutSeconds) * time.Second

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	engine := crawler.New()
	engine.Version = version
	rep, err := engine.Audit(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Audit failed: %v\n", err)
		return 2
	}

	data, _, err := report.Render(rep, *format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Render failed: %v\n", err)
		return 2
	}

	if *outPath != "" {
		if err := report.WriteFile(*outPath, data); err != nil {
			fmt.Fprintf(os.Stderr, "Write failed: %v\n", err)
			return 2
		}
		fmt.Fprintf(os.Stderr, "Wrote %s report to %s (Overall: %d/100 %s)\n", *format, *outPath, rep.Scores.Overall, rep.Scores.Grade)
	} else {
		fmt.Println(string(data))
	}

	if *failBelow >= 0 && rep.Scores.Overall < *failBelow {
		fmt.Fprintf(os.Stderr, "CI Gate failed: score %d is below threshold %d\n", rep.Scores.Overall, *failBelow)
		return 1
	}
	return 0
}

func cmdDiff(args []string) int {
	fs := flag.NewFlagSet("diff", flag.ContinueOnError)
	basePath := fs.String("baseline", "", "Baseline JSON report path")
	curPath := fs.String("current", "", "Current JSON report path")
	maxDrop := fs.Int("max-drop", 5, "Maximum allowed overall score drop before failing")
	asJSON := fs.Bool("json", false, "Output diff as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *basePath == "" || *curPath == "" {
		fmt.Fprintln(os.Stderr, "Error: both --baseline and --current are required")
		return 2
	}

	base, err := loadReport(*basePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading baseline: %v\n", err)
		return 2
	}
	cur, err := loadReport(*curPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading current: %v\n", err)
		return 2
	}

	d := diff.Compare(base, cur, *maxDrop)
	if *asJSON {
		b, _ := json.MarshalIndent(d, "", "  ")
		fmt.Println(string(b))
	} else {
		fmt.Println(d.Summary)
		if d.Regressed {
			fmt.Fprintf(os.Stderr, "REGRESSION: overall score dropped more than %d points\n", *maxDrop)
		}
	}
	if d.Regressed {
		return 1
	}
	return 0
}

func cmdServe(args []string) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "Listen address")
	dataDir := fs.String("data", "./crawlforge-data", "Directory for persisted audit JSON history")
	allowPrivate := fs.Bool("allow-private", false, "Allow private/loopback targets in API audits (unsafe on shared networks)")
	seedDemo := fs.Bool("seed-demo", false, "Preload a live offline demo audit into the dashboard on startup")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	st, err := store.New(*dataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize store: %v\n", err)
		return 2
	}

	engine := crawler.New()
	engine.Version = version

	if *seedDemo && len(st.List()) == 0 {
		srv := demo.NewDemoServer()
		cfg := model.DefaultConfig(srv.URL)
		cfg.AllowPrivateIPs = true
		cfg.RateLimitPerHost = 0
		if rep, err := engine.Audit(context.Background(), cfg); err == nil {
			_ = st.Save(rep)
		}
		srv.Close()
	}

	handler := server.New(server.Options{
		AllowPrivateIPs: *allowPrivate,
		Engine:          engine,
		Store:           st,
	})

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
	}()

	fmt.Printf("CrawlForge v%s listening on http://%s (allowPrivate=%v)\n", version, *addr, *allowPrivate)
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		return 2
	}
	return 0
}

func cmdDemo(args []string) int {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	format := fs.String("format", "text", "Output format: text, json, markdown, html, sarif")
	outPath := fs.String("out", "", "Optional output file path")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	demoSrv := demo.NewDemoServer()
	defer demoSrv.Close()

	cfg := model.DefaultConfig(demoSrv.URL)
	cfg.AllowPrivateIPs = true
	cfg.RateLimitPerHost = 0
	cfg.MaxPages = 20

	engine := crawler.New()
	engine.Version = version
	rep, err := engine.Audit(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Demo audit failed: %v\n", err)
		return 2
	}
	data, _, err := report.Render(rep, *format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Render failed: %v\n", err)
		return 2
	}
	if *outPath != "" {
		if err := report.WriteFile(*outPath, data); err != nil {
			fmt.Fprintf(os.Stderr, "Write failed: %v\n", err)
			return 2
		}
		fmt.Fprintf(os.Stderr, "Wrote demo %s report to %s\n", *format, *outPath)
		return 0
	}
	fmt.Println(string(data))
	return 0
}

func loadReport(path string) (*model.SiteReport, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rep model.SiteReport
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil, err
	}
	return &rep, nil
}

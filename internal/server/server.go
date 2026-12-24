package server

import (
	"context"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/mghdotco/crawlforge/internal/crawler"
	"github.com/mghdotco/crawlforge/internal/diff"
	"github.com/mghdotco/crawlforge/internal/model"
	"github.com/mghdotco/crawlforge/internal/report"
	"github.com/mghdotco/crawlforge/internal/store"
)

//go:embed static/index.html
var staticFiles embed.FS

// Options configures the HTTP REST API and embedded web dashboard.
type Options struct {
	AllowPrivateIPs bool
	Engine          *crawler.Engine
	Store           *store.Store
}

// Server serves the CrawlForge REST API and embedded single-page dashboard.
type Server struct {
	opts Options
	mux  *http.ServeMux
}

// New creates a new HTTP server handler.
func New(opts Options) *Server {
	if opts.Engine == nil {
		opts.Engine = crawler.New()
	}
	s := &Server{
		opts: opts,
		mux:  http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	w.Header().Set("X-Frame-Options", "DENY")
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/audits", s.handleListAudits)
	s.mux.HandleFunc("POST /api/audits", s.handleCreateAudit)
	s.mux.HandleFunc("GET /api/audits/{id}", s.handleGetAudit)
	s.mux.HandleFunc("GET /api/audits/{id}/report/{format}", s.handleExportAudit)
	s.mux.HandleFunc("POST /api/diff", s.handleDiff)

	sub, _ := fs.Sub(staticFiles, "static")
	fileSrv := http.FileServer(http.FS(sub))
	s.mux.Handle("GET /", fileSrv)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":          "ok",
		"service":         "crawlforge",
		"version":         s.opts.Engine.Version,
		"allowPrivateIps": s.opts.AllowPrivateIPs,
	})
}

func (s *Server) handleListAudits(w http.ResponseWriter, _ *http.Request) {
	reports := s.opts.Store.List()
	type summary struct {
		ID         string           `json:"id"`
		TargetURL  string           `json:"targetUrl"`
		StartedAt  time.Time        `json:"startedAt"`
		DurationMs int64            `json:"durationMs"`
		Pages      int              `json:"pages"`
		Scores     model.SiteScores `json:"scores"`
	}
	items := make([]summary, 0, len(reports))
	for _, r := range reports {
		items = append(items, summary{
			ID:         r.ID,
			TargetURL:  r.TargetURL,
			StartedAt:  r.StartedAt,
			DurationMs: r.DurationMs,
			Pages:      r.Graph.TotalPages,
			Scores:     r.Scores,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"audits": items})
}

type createAuditReq struct {
	URL           string `json:"url"`
	MaxPages      int    `json:"maxPages"`
	MaxDepth      int    `json:"maxDepth"`
	Concurrency   int    `json:"concurrency"`
	RespectRobots *bool  `json:"respectRobots"`
}

func (s *Server) handleCreateAudit(w http.ResponseWriter, r *http.Request) {
	var req createAuditReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload: " + err.Error()})
		return
	}
	target := strings.TrimSpace(req.URL)
	if target == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url is required"})
		return
	}

	cfg := model.DefaultConfig(target)
	cfg.AllowPrivateIPs = s.opts.AllowPrivateIPs
	if req.MaxPages > 0 {
		if req.MaxPages > 100 {
			req.MaxPages = 100
		}
		cfg.MaxPages = req.MaxPages
	}
	if req.MaxDepth > 0 {
		if req.MaxDepth > 6 {
			req.MaxDepth = 6
		}
		cfg.MaxDepth = req.MaxDepth
	}
	if req.Concurrency > 0 {
		if req.Concurrency > 10 {
			req.Concurrency = 10
		}
		cfg.Concurrency = req.Concurrency
	}
	if req.RespectRobots != nil {
		cfg.RespectRobots = *req.RespectRobots
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	rep, err := s.opts.Engine.Audit(ctx, cfg)
	if err != nil {
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "SSRF") || strings.Contains(err.Error(), "only http") || strings.Contains(err.Error(), "invalid URL") {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if err := s.opts.Store.Save(rep); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, rep)
}

func (s *Server) handleGetAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rep, ok := s.opts.Store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "audit report not found"})
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleExportAudit(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	format := r.PathValue("format")
	rep, ok := s.opts.Store.Get(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "audit report not found"})
		return
	}
	data, contentType, err := report.Render(rep, format)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

type diffReq struct {
	BaselineID string `json:"baselineId"`
	CurrentID  string `json:"currentId"`
	MaxDrop    int    `json:"maxDrop"`
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	var req diffReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON payload"})
		return
	}
	base, ok := s.opts.Store.Get(req.BaselineID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "baseline report not found"})
		return
	}
	cur, ok := s.opts.Store.Get(req.CurrentID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "current report not found"})
		return
	}
	writeJSON(w, http.StatusOK, diff.Compare(base, cur, req.MaxDrop))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

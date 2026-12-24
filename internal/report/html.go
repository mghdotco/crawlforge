package report

import (
	"bytes"
	"html/template"
	"math"

	"github.com/mghdotco/crawlforge/internal/model"
)

const htmlReportTpl = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>CrawlForge Audit — {{.TargetURL}}</title>
<style>
  :root { --bg:#0b1120; --card:#111827; --border:#1f2937; --text:#e5e7eb; --muted:#94a3b8; --good:#22c55e; --warn:#f59e0b; --bad:#ef4444; --accent:#38bdf8; }
  * { box-sizing: border-box; }
  body { margin:0; font-family: system-ui, -apple-system, Segoe UI, Roboto, sans-serif; background: var(--bg); color: var(--text); line-height: 1.5; }
  .wrap { max-width: 1180px; margin: 0 auto; padding: 32px 20px 64px; }
  header { display:flex; flex-wrap:wrap; justify-content:space-between; align-items:flex-end; gap:16px; border-bottom:1px solid var(--border); padding-bottom:20px; margin-bottom:28px; }
  h1 { margin:0; font-size: 26px; letter-spacing:-0.02em; }
  .sub { color: var(--muted); font-size: 14px; margin-top:4px; word-break:break-all; }
  .grid { display:grid; grid-template-columns: repeat(auto-fit, minmax(190px, 1fr)); gap:16px; margin-bottom:28px; }
  .card { background: var(--card); border:1px solid var(--border); border-radius:14px; padding:18px; }
  .gauge { display:flex; align-items:center; gap:14px; }
  .score-num { font-size:28px; font-weight:700; line-height:1; }
  .label { font-size:12px; text-transform:uppercase; letter-spacing:.08em; color:var(--muted); }
  .meta-row { display:grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap:12px; margin-bottom:28px; }
  .stat { font-size:20px; font-weight:600; margin-top:4px; }
  h2 { font-size:18px; margin: 28px 0 12px; }
  table { width:100%; border-collapse:collapse; background:var(--card); border:1px solid var(--border); border-radius:12px; overflow:hidden; font-size:13px; }
  th, td { text-align:left; padding:11px 12px; border-bottom:1px solid var(--border); vertical-align:top; }
  th { color:var(--muted); font-weight:600; background:#0f172a; }
  tr:last-child td { border-bottom:none; }
  .badge { display:inline-block; padding:2px 8px; border-radius:999px; font-size:11px; font-weight:600; text-transform:uppercase; }
  .sev-critical { background: rgba(239,68,68,.18); color:#fca5a5; }
  .sev-warning { background: rgba(245,158,11,.18); color:#fcd34d; }
  .sev-info { background: rgba(56,189,248,.18); color:#7dd3fc; }
  .ok { color:var(--good); font-weight:600; }
  .miss { color:var(--warn); font-weight:600; }
  .url { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; font-size:12px; color:#cbd5e1; word-break:break-all; }
  footer { margin-top:40px; padding-top:16px; border-top:1px solid var(--border); color:var(--muted); font-size:13px; }
  footer a { color:var(--accent); text-decoration:none; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>CrawlForge Audit Report</h1>
      <div class="sub">{{.TargetURL}} &middot; ID {{.ID}} &middot; {{.DurationMs}} ms</div>
    </div>
    <div class="sub">v{{.Version}} &middot; {{.CompletedAt.Format "2006-01-02 15:04 UTC"}}</div>
  </header>

  <div class="grid">
    {{template "gaugeCard" (gauge "Overall" .Scores.Overall .Scores.Grade)}}
    {{template "gaugeCard" (gauge "SEO" .Scores.SEO.Score .Scores.SEO.Grade)}}
    {{template "gaugeCard" (gauge "GEO / AEO" .Scores.GEO.Score .Scores.GEO.Grade)}}
    {{template "gaugeCard" (gauge "Performance" .Scores.Perf.Score .Scores.Perf.Grade)}}
    {{template "gaugeCard" (gauge "Security" .Scores.Security.Score .Scores.Security.Grade)}}
  </div>

  <div class="meta-row">
    <div class="card"><div class="label">Pages Crawled</div><div class="stat">{{.Graph.TotalPages}}</div></div>
    <div class="card"><div class="label">Internal Edges</div><div class="stat">{{.Graph.InternalEdges}}</div></div>
    <div class="card"><div class="label">Avg TTFB</div><div class="stat">{{printf "%.0f" .Graph.AverageTTFBMs}} ms</div></div>
    <div class="card"><div class="label">Total Issues</div><div class="stat">{{.Scores.TotalIssue}}</div></div>
    <div class="card"><div class="label">robots.txt</div><div class="stat">{{if .Robots.Found}}<span class="ok">Found</span>{{else}}<span class="miss">Missing</span>{{end}}</div></div>
    <div class="card"><div class="label">/llms.txt</div><div class="stat">{{if .Llms.Found}}<span class="ok">Found</span>{{else}}<span class="miss">Missing</span>{{end}}</div></div>
  </div>

  {{if .Remediation}}
  <h2>Top Remediation Priorities</h2>
  <table>
    <thead><tr><th>#</th><th>Severity</th><th>Pillar</th><th>Issue</th><th>Pages</th><th>Recommendation</th></tr></thead>
    <tbody>
      {{range $i, $r := .Remediation}}
      <tr>
        <td>{{inc $i}}</td>
        <td><span class="badge sev-{{$r.Severity}}">{{$r.Severity}}</span></td>
        <td>{{$r.Category}}</td>
        <td><strong>{{$r.Title}}</strong></td>
        <td>{{$r.AffectedPages}}</td>
        <td>{{$r.Recommendation}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>
  {{end}}

  {{if .Pages}}
  <h2>Crawled Pages ({{len .Pages}})</h2>
  <table>
    <thead><tr><th>Status</th><th>URL</th><th>Title</th><th>Words</th><th>TTFB</th><th>Issues</th></tr></thead>
    <tbody>
      {{range .Pages}}
      <tr>
        <td>{{.StatusCode}}</td>
        <td class="url">{{.URL}}</td>
        <td>{{.Title}}</td>
        <td>{{.WordCount}}</td>
        <td>{{.TTFBMs}} ms</td>
        <td>{{len .Issues}}</td>
      </tr>
      {{end}}
    </tbody>
  </table>
  {{end}}

  <footer>Generated by CrawlForge — built by <a href="https://mghdotco.ir">MGH.CO</a> (Technical SEO, Core Web Vitals &amp; AI-search / GEO engineering).</footer>
</div>
</body>
</html>
{{define "gaugeCard"}}
<div class="card gauge">
  <svg width="64" height="64" viewBox="0 0 64 64" aria-hidden="true">
    <circle cx="32" cy="32" r="26" fill="none" stroke="#1f2937" stroke-width="6"></circle>
    <circle cx="32" cy="32" r="26" fill="none" stroke="{{.Color}}" stroke-width="6"
      stroke-dasharray="{{printf "%.1f" .Circumference}}" stroke-dashoffset="{{printf "%.1f" .Offset}}"
      stroke-linecap="round" transform="rotate(-90 32 32)"></circle>
    <text x="32" y="37" text-anchor="middle" fill="#f8fafc" font-size="14" font-weight="700">{{.Grade}}</text>
  </svg>
  <div>
    <div class="label">{{.Label}}</div>
    <div class="score-num">{{.Score}}</div>
  </div>
</div>
{{end}}`

type gaugeData struct {
	Label         string
	Score         int
	Grade         string
	Color         string
	Circumference float64
	Offset        float64
}

func makeGauge(label string, score int, grade string) gaugeData {
	const r = 26.0
	circ := 2 * math.Pi * r
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	color := "#22c55e"
	if score < 60 {
		color = "#ef4444"
	} else if score < 85 {
		color = "#f59e0b"
	}
	return gaugeData{
		Label:         label,
		Score:         score,
		Grade:         grade,
		Color:         color,
		Circumference: circ,
		Offset:        circ * (1.0 - float64(score)/100.0),
	}
}

// RenderHTML builds a standalone, self-contained HTML report with SVG score gauges.
func RenderHTML(rep *model.SiteReport) ([]byte, error) {
	tpl, err := template.New("report").Funcs(template.FuncMap{
		"gauge": makeGauge,
		"inc":   func(i int) int { return i + 1 },
	}).Parse(htmlReportTpl)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, rep); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

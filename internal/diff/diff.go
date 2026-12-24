package diff

import (
	"fmt"

	"github.com/mghdotco/crawlforge/internal/model"
)

// Compare calculates score deltas, newly introduced issues, and resolved issues between two SiteReports.
// If maxDrop >= 0 and the overall score decreased by more than maxDrop, Regressed is set to true.
func Compare(baseline, current *model.SiteReport, maxDrop int) model.DiffReport {
	res := model.DiffReport{
		BaselineID:    baseline.ID,
		CurrentID:     current.ID,
		TargetURL:     current.TargetURL,
		OverallDelta:  current.Scores.Overall - baseline.Scores.Overall,
		SEODelta:      current.Scores.SEO.Score - baseline.Scores.SEO.Score,
		GEODelta:      current.Scores.GEO.Score - baseline.Scores.GEO.Score,
		PerfDelta:     current.Scores.Perf.Score - baseline.Scores.Perf.Score,
		SecurityDelta: current.Scores.Security.Score - baseline.Scores.Security.Score,
	}

	issueKey := func(i model.Issue) string {
		return i.ID + "|" + i.URL
	}

	baseSet := map[string]model.Issue{}
	for _, iss := range baseline.AllIssues {
		baseSet[issueKey(iss)] = iss
	}
	curSet := map[string]model.Issue{}
	for _, iss := range current.AllIssues {
		curSet[issueKey(iss)] = iss
	}

	for k, iss := range curSet {
		if _, ok := baseSet[k]; !ok {
			res.NewIssues = append(res.NewIssues, iss)
		}
	}
	for k, iss := range baseSet {
		if _, ok := curSet[k]; !ok {
			res.ResolvedIssues = append(res.ResolvedIssues, iss)
		}
	}

	if maxDrop >= 0 && (-res.OverallDelta) > maxDrop {
		res.Regressed = true
	}

	res.Summary = fmt.Sprintf(
		"Overall %+d (%d -> %d) | SEO %+d | GEO %+d | Perf %+d | Security %+d | +%d new, -%d resolved",
		res.OverallDelta,
		baseline.Scores.Overall,
		current.Scores.Overall,
		res.SEODelta,
		res.GEODelta,
		res.PerfDelta,
		res.SecurityDelta,
		len(res.NewIssues),
		len(res.ResolvedIssues),
	)
	return res
}

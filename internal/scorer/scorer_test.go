package scorer

import (
	"testing"

	"github.com/mghdotco/crawlforge/internal/model"
)

func TestComputeScoresAndRemediation(t *testing.T) {
	clean := ComputeScores(nil, 5)
	if clean.Overall != 100 || clean.Grade != "A+" {
		t.Fatalf("expected 100 A+, got %d %s", clean.Overall, clean.Grade)
	}

	issues := []model.Issue{
		{ID: "seo-missing-title", Category: model.CategorySEO, Severity: model.SeverityCritical, Title: "Missing title", URL: "https://a/1", Impact: 12},
		{ID: "seo-missing-title", Category: model.CategorySEO, Severity: model.SeverityCritical, Title: "Missing title", URL: "https://a/2", Impact: 12},
		{ID: "sec-not-https", Category: model.CategorySecurity, Severity: model.SeverityCritical, Title: "HTTP", URL: "https://a/1", Impact: 20},
	}
	scores := ComputeScores(issues, 4)
	if scores.SEO.Score >= 100 || scores.Security.Score >= 100 {
		t.Fatalf("expected deductions applied: %+v", scores)
	}
	if scores.TotalIssue != 3 {
		t.Fatalf("expected 3 issues, got %d", scores.TotalIssue)
	}

	rem := BuildRemediation(issues)
	if len(rem) != 2 {
		t.Fatalf("expected 2 grouped rules, got %d", len(rem))
	}
	if rem[0].RuleID != "seo-missing-title" || rem[0].AffectedPages != 2 {
		t.Fatalf("unexpected top remediation: %+v", rem[0])
	}
}

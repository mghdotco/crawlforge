package scorer

import (
	"math"
	"sort"

	"github.com/mghdotco/crawlforge/internal/model"
)

// ComputeScores computes 0-100 pillar scores and a weighted overall grade.
// Weights: SEO 35%, Performance Budget 25%, GEO/AEO 25%, Security 15%.
func ComputeScores(issues []model.Issue, pageCount int) model.SiteScores {
	if pageCount < 1 {
		pageCount = 1
	}

	buckets := map[model.Category]*model.CategoryScore{
		model.CategorySEO:      {Category: model.CategorySEO, Score: 100},
		model.CategoryGEO:      {Category: model.CategoryGEO, Score: 100},
		model.CategoryPerf:     {Category: model.CategoryPerf, Score: 100},
		model.CategorySecurity: {Category: model.CategorySecurity, Score: 100},
	}

	// Deduplicate rule penalties using diminishing returns across large sites so
	// a single site-wide header issue doesn't unfairly crush a 50-page site to 0.
	ruleCounts := map[string]int{}
	penalties := map[model.Category]float64{}

	for _, iss := range issues {
		b := buckets[iss.Category]
		if b == nil {
			continue
		}
		switch iss.Severity {
		case model.SeverityCritical:
			b.Critical++
		case model.SeverityWarning:
			b.Warnings++
		default:
			b.Info++
		}

		key := string(iss.Category) + ":" + iss.ID
		seen := ruleCounts[key]
		ruleCounts[key] = seen + 1

		base := float64(iss.Impact)
		if base <= 0 {
			switch iss.Severity {
			case model.SeverityCritical:
				base = 10
			case model.SeverityWarning:
				base = 4
			default:
				base = 1
			}
		}
		// Full penalty on first occurrence, gentler dampened increments thereafter
		// normalized slightly by site size.
		var factor float64
		if seen == 0 {
			factor = 1.0
		} else {
			factor = 0.25 / (math.Sqrt(float64(pageCount)) * float64(seen))
		}
		penalties[iss.Category] += base * factor
	}

	for cat, b := range buckets {
		raw := 100.0 - penalties[cat]
		if raw < 0 {
			raw = 0
		}
		if raw > 100 {
			raw = 100
		}
		b.Score = int(math.Round(raw))
		b.Grade = LetterGrade(b.Score)
	}

	overall := int(math.Round(
		float64(buckets[model.CategorySEO].Score)*0.35 +
			float64(buckets[model.CategoryPerf].Score)*0.25 +
			float64(buckets[model.CategoryGEO].Score)*0.25 +
			float64(buckets[model.CategorySecurity].Score)*0.15,
	))

	return model.SiteScores{
		Overall:    overall,
		Grade:      LetterGrade(overall),
		SEO:        *buckets[model.CategorySEO],
		GEO:        *buckets[model.CategoryGEO],
		Perf:       *buckets[model.CategoryPerf],
		Security:   *buckets[model.CategorySecurity],
		TotalIssue: len(issues),
	}
}

// BuildRemediation aggregates repeated rules into a prioritized action plan.
func BuildRemediation(issues []model.Issue) []model.RemediationItem {
	type agg struct {
		item  model.RemediationItem
		pages map[string]bool
	}
	byRule := map[string]*agg{}

	for _, iss := range issues {
		if iss.Severity == model.SeverityInfo && iss.Impact == 0 {
			continue
		}
		entry, ok := byRule[iss.ID]
		if !ok {
			entry = &agg{
				item: model.RemediationItem{
					RuleID:         iss.ID,
					Category:       iss.Category,
					Severity:       iss.Severity,
					Title:          iss.Title,
					Recommendation: iss.Recommendation,
				},
				pages: map[string]bool{},
			}
			byRule[iss.ID] = entry
		}
		if iss.URL != "" {
			entry.pages[iss.URL] = true
		} else {
			entry.pages["<site>"] = true
		}
		weight := iss.Impact
		if weight < 1 {
			weight = 1
		}
		entry.item.PriorityScore += weight
	}

	items := make([]model.RemediationItem, 0, len(byRule))
	for _, entry := range byRule {
		entry.item.AffectedPages = len(entry.pages)
		if entry.item.Severity == model.SeverityCritical {
			entry.item.PriorityScore += 20
		} else if entry.item.Severity == model.SeverityWarning {
			entry.item.PriorityScore += 8
		}
		items = append(items, entry.item)
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].PriorityScore != items[j].PriorityScore {
			return items[i].PriorityScore > items[j].PriorityScore
		}
		return items[i].RuleID < items[j].RuleID
	})

	if len(items) > 12 {
		items = items[:12]
	}
	return items
}

// LetterGrade converts a 0-100 score to a concise letter grade.
func LetterGrade(score int) string {
	switch {
	case score >= 95:
		return "A+"
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}

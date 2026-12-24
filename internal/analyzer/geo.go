package analyzer

import (
	"fmt"
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

func checkPageGEO(p *model.PageResult) []model.Issue {
	var issues []model.Issue
	if p.Error != "" || p.StatusCode != 200 || !strings.Contains(strings.ToLower(p.ContentType), "html") {
		return issues
	}

	add := func(id string, sev model.Severity, title, desc, rec, evidence string, impact int) {
		issues = append(issues, model.Issue{
			ID:             id,
			Category:       model.CategoryGEO,
			Severity:       sev,
			Title:          title,
			Description:    desc,
			Recommendation: rec,
			URL:            p.URL,
			Evidence:       evidence,
			Impact:         impact,
		})
	}

	// Structured Data (Schema.org JSON-LD)
	if len(p.Schemas) == 0 {
		add("geo-missing-schema", model.SeverityWarning, "No Schema.org JSON-LD detected", "Page lacks machine-readable structured data for search and AI answer engines.", "Add valid JSON-LD (e.g., Organization, Article, Product, FAQPage, or BreadcrumbList).", "", 8)
	} else {
		for _, sc := range p.Schemas {
			if !sc.ValidJSON {
				add("geo-invalid-jsonld", model.SeverityCritical, "Invalid JSON-LD syntax", "A <script type=\"application/ld+json\"> block failed JSON parsing.", "Fix malformed JSON syntax so rich results and AI parsers can read entities.", sc.Error, 12)
			} else if !sc.HasContext {
				add("geo-schema-missing-context", model.SeverityWarning, "JSON-LD missing @context", "Structured data block lacks \"@context\": \"https://schema.org\".", "Add @context to comply with Schema.org specifications.", strings.Join(sc.Types, ", "), 4)
			}
		}
	}

	// Semantic HTML5 landmarks improve chunking and RAG extraction
	if !p.HasMain {
		add("geo-missing-main", model.SeverityWarning, "Missing <main> landmark", "No semantic <main> container was detected.", "Wrap primary page content in <main> so AI extractors distinguish core answers from boilerplate.", "", 4)
	}
	if !p.HasHeader || !p.HasFooter {
		add("geo-missing-landmarks", model.SeverityInfo, "Incomplete semantic HTML5 landmarks", "Missing <header> or <footer> landmark elements.", "Use semantic <header>, <nav>, <main>, <article>, and <footer> elements consistently.", "", 2)
	}

	// E-E-A-T freshness & authorship signals
	if !p.HasAuthorMeta && !p.HasPublishedMeta && !p.HasModifiedMeta && !p.HasTimeTag {
		add("geo-missing-eeat-signals", model.SeverityInfo, "No authorship or freshness signals", "No author meta, article timestamps, or <time> tags were detected.", "Expose author identity and published/updated dates in visible HTML and JSON-LD.", "", 3)
	}

	// Answer-engine readability (AEO): structured lists, tables, question headings
	if p.WordCount >= 300 && p.ListCount == 0 && p.TableCount == 0 && p.QuestionHeadings == 0 {
		add("geo-low-extractability", model.SeverityInfo, "Low answer-engine extractability", "Long-form page lacks bullet lists, tables, or question-oriented subheadings.", "Structure key takeaways using clear Q&A headings, summary lists, and comparison tables.", fmt.Sprintf("words=%d", p.WordCount), 3)
	}

	return issues
}

func checkSiteGEO(robotsRep model.RobotsReport, llmsRep model.LlmsReport) []model.Issue {
	var issues []model.Issue

	// /llms.txt presence and validation
	if !llmsRep.Found {
		issues = append(issues, model.Issue{
			ID:             "geo-missing-llms-txt",
			Category:       model.CategoryGEO,
			Severity:       model.SeverityWarning,
			Title:          "/llms.txt not found",
			Description:    "Site does not publish an /llms.txt discovery file aligned with llmstxt.org.",
			Recommendation: "Create /llms.txt with an H1 title, concise summary blockquote, and curated H2 link sections.",
			URL:            llmsRep.URL,
			Impact:         8,
		})
	} else if len(llmsRep.ValidationNotes) > 0 {
		issues = append(issues, model.Issue{
			ID:             "geo-llms-txt-issues",
			Category:       model.CategoryGEO,
			Severity:       model.SeverityWarning,
			Title:          "llms.txt structural issues",
			Description:    strings.Join(llmsRep.ValidationNotes, " "),
			Recommendation: "Validate your file against llmstxt.org (single H1, summary blockquote, H2 link sections).",
			URL:            llmsRep.URL,
			Evidence:       fmt.Sprintf("%d notes", len(llmsRep.ValidationNotes)),
			Impact:         5,
		})
	}

	// AI crawler access audit
	var blocked []string
	for _, bot := range robotsRep.AIBots {
		if !bot.Allowed {
			blocked = append(blocked, bot.Bot)
		}
	}
	if len(blocked) > 0 {
		issues = append(issues, model.Issue{
			ID:             "geo-ai-bots-blocked",
			Category:       model.CategoryGEO,
			Severity:       model.SeverityWarning,
			Title:          "AI search crawlers blocked in robots.txt",
			Description:    fmt.Sprintf("robots.txt blocks: %s.", strings.Join(blocked, ", ")),
			Recommendation: "If you want visibility in AI answers, consider allowing search-retrieval crawlers such as OAI-SearchBot, PerplexityBot, and ClaudeBot.",
			URL:            robotsRep.URL,
			Evidence:       strings.Join(blocked, ", "),
			Impact:         7,
		})
	}

	return issues
}

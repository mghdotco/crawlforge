package analyzer

import "github.com/mghdotco/crawlforge/internal/model"

// RunAll executes page-level and site-wide analyzers across SEO, GEO/AEO, Performance, and Security.
func RunAll(pages []*model.PageResult, cfg model.AuditConfig, robotsRep model.RobotsReport, sm model.SitemapReport, llmsRep model.LlmsReport) ([]model.Issue, []model.Issue) {
	var allIssues []model.Issue

	for _, p := range pages {
		var pageIssues []model.Issue
		pageIssues = append(pageIssues, checkPageSEO(p, cfg.Budgets)...)
		pageIssues = append(pageIssues, checkPageGEO(p)...)
		pageIssues = append(pageIssues, checkPagePerf(p, cfg.Budgets)...)
		pageIssues = append(pageIssues, checkPageSecurity(p)...)
		p.Issues = pageIssues
		allIssues = append(allIssues, pageIssues...)
	}

	var siteIssues []model.Issue
	siteIssues = append(siteIssues, checkSiteSEO(pages, sm, robotsRep)...)
	siteIssues = append(siteIssues, checkSiteGEO(robotsRep, llmsRep)...)

	allIssues = append(allIssues, siteIssues...)
	return siteIssues, allIssues
}

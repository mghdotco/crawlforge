# Scoring Methodology

Every CrawlForge audit computes four independent pillar scores (`0–100`) and a weighted overall score.

## Pillar Weights

- **Technical SEO:** `35%`
- **Performance Budget:** `25%`
- **GEO / AEO (AI-Search):** `25%`
- **Security & Trust:** `15%`

## Diminishing-Return Penalties

If a site has 50 pages and every page omits a single response header (such as `Referrer-Policy`), naively multiplying the penalty by 50 would force the score to `0` and obscure more severe issues.

CrawlForge applies:

- **100% of `issue.Impact`** on the first occurrence of a rule ID within a pillar.
- **Dampened incremental penalty** on subsequent occurrences: `impact * 0.25 / (sqrt(pageCount) * occurrenceIndex)`.

This keeps repeated issues visible in `AffectedPages` and `PriorityScore` inside the remediation roadmap while keeping pillar scores interpretable across both 5-page sites and 500-page sites.

## Grade Scale

| Score | Grade |
| :---: | :---: |
| 95–100 | `A+` |
| 90–94 | `A` |
| 80–89 | `B` |
| 70–79 | `C` |
| 60–69 | `D` |
| 0–59 | `F` |

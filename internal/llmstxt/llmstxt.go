package llmstxt

import (
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

// Validate inspects an llms.txt document for compliance with the llmstxt.org standard.
func Validate(url, content string) model.LlmsReport {
	report := model.LlmsReport{
		URL:      url,
		Found:    true,
		ByteSize: len(content),
	}
	normalized := strings.ReplaceAll(strings.TrimPrefix(content, "\uFEFF"), "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	inFence := false
	seenH1 := false
	seenH2 := false
	h1Count := 0

	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence || trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			h1Count++
			if !seenH1 {
				seenH1 = true
				report.HasH1 = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "> ") || trimmed == ">" {
			if seenH1 && !seenH2 && len(strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))) > 0 {
				report.HasSummary = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			seenH2 = true
			report.SectionCount++
			continue
		}
		if strings.HasPrefix(trimmed, "- [") && strings.Contains(trimmed, "](") {
			report.LinkCount++
		}
	}

	if !report.HasH1 {
		report.ValidationNotes = append(report.ValidationNotes, "Missing required H1 title (`# Site Name`).")
	}
	if h1Count > 1 {
		report.ValidationNotes = append(report.ValidationNotes, "Contains multiple H1 headings; llms.txt should have a single H1.")
	}
	if !report.HasSummary {
		report.ValidationNotes = append(report.ValidationNotes, "Missing recommended summary blockquote (`> Description`) after H1.")
	}
	if report.SectionCount == 0 {
		report.ValidationNotes = append(report.ValidationNotes, "No H2 sections found; group curated links under `## Section` headings.")
	}
	if report.LinkCount == 0 {
		report.ValidationNotes = append(report.ValidationNotes, "No Markdown bullet links found (`- [Title](URL): Summary`).")
	}
	if report.ByteSize > 100*1024 {
		report.ValidationNotes = append(report.ValidationNotes, "llms.txt exceeds 100 KB; consider moving long-form content into /llms-full.txt.")
	}
	return report
}

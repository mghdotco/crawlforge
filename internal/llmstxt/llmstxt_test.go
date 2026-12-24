package llmstxt

import "testing"

func TestValidateLlmsTxt(t *testing.T) {
	good := "# Site\n\n> Concise summary for AI engines.\n\n## Docs\n\n- [API](https://example.com/api): Reference\n"
	rep := Validate("https://example.com/llms.txt", good)
	if !rep.Found || !rep.HasH1 || !rep.HasSummary || rep.SectionCount != 1 || rep.LinkCount != 1 || len(rep.ValidationNotes) != 0 {
		t.Fatalf("unexpected validation for valid llms.txt: %+v", rep)
	}

	bad := "Just plain text without headings."
	repBad := Validate("https://example.com/llms.txt", bad)
	if len(repBad.ValidationNotes) < 3 {
		t.Fatalf("expected multiple validation notes, got %+v", repBad.ValidationNotes)
	}
}

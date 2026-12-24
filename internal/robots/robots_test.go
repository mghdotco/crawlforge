package robots

import "testing"

func TestParseAndAIBotPolicies(t *testing.T) {
	raw := `
User-agent: *
Disallow: /admin/
Allow: /admin/public/

User-agent: GPTBot
Disallow: /

Sitemap: https://example.com/sitemap.xml
`
	rules := Parse(raw)
	if len(rules.Sitemaps) != 1 {
		t.Fatalf("expected 1 sitemap, got %d", len(rules.Sitemaps))
	}
	if allowed, _ := rules.Allowed("CrawlForge/1.0", "/admin/secret"); allowed {
		t.Fatal("/admin/secret should be disallowed")
	}
	if allowed, _ := rules.Allowed("CrawlForge/1.0", "/admin/public/info"); !allowed {
		t.Fatal("longest Allow rule should win for /admin/public/info")
	}
	if allowed, _ := rules.Allowed("GPTBot", "/"); allowed {
		t.Fatal("GPTBot should be disallowed")
	}
	if allowed, _ := rules.Allowed("ClaudeBot", "/"); !allowed {
		t.Fatal("ClaudeBot should be allowed on /")
	}

	bots := rules.CheckAIBots()
	if len(bots) != len(MajorAIBots) {
		t.Fatalf("expected %d bot statuses, got %d", len(MajorAIBots), len(bots))
	}
}

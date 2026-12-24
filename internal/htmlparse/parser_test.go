package htmlparse

import (
	"net/url"
	"testing"
)

func TestParseExtractsFullMetadata(t *testing.T) {
	base, _ := url.Parse("https://example.com/blog/post")
	raw := `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Speed &amp; GEO Guide</title>
  <meta name="description" content="Complete guide to Core Web Vitals and AI search.">
  <meta name="author" content="MGH.CO">
  <meta property="og:title" content="Speed & GEO Guide">
  <meta name="twitter:card" content="summary_large_image">
  <link rel="canonical" href="https://example.com/blog/post">
  <link rel="alternate" hreflang="fa" href="https://example.com/fa/post">
  <link rel="stylesheet" href="http://insecure.example/style.css">
  <script src="/blocking.js"></script>
  <script src="/deferred.js" defer></script>
  <script type="application/ld+json">{"@context":"https://schema.org","@graph":[{"@type":"Article"},{"@type":"FAQPage"}]}</script>
</head>
<body>
  <header><nav><a href="/home">Home</a></nav></header>
  <main>
    <article>
      <h1>Main Title</h1>
      <h2>What is GEO?</h2>
      <p>Generative Engine Optimization helps AI assistants cite accurate technical sources.</p>
      <ul><li>Structured data</li><li>llms.txt</li></ul>
      <img src="/hero.jpg" alt="Hero image" width="800" height="450">
      <a href="https://mghdotco.ir" target="_blank">External Link</a>
    </article>
  </main>
  <footer><time datetime="2026-12-24">2026</time></footer>
</body>
</html>`

	p := Parse(raw, base)
	if p.Title != "Speed & GEO Guide" {
		t.Fatalf("unexpected title: %q", p.Title)
	}
	if p.Lang != "en" || p.Charset != "utf-8" {
		t.Fatalf("lang/charset mismatch: %q %q", p.Lang, p.Charset)
	}
	if p.H1Count != 1 || p.QuestionHeadings != 1 {
		t.Fatalf("expected 1 H1 and 1 question heading, got %d and %d", p.H1Count, p.QuestionHeadings)
	}
	if p.BlockingScripts != 1 {
		t.Fatalf("expected 1 blocking script, got %d", p.BlockingScripts)
	}
	if p.MixedContentCount != 1 {
		t.Fatalf("expected 1 mixed content stylesheet, got %d", p.MixedContentCount)
	}
	if p.UnsafeBlankTargets != 1 {
		t.Fatalf("expected 1 unsafe target=_blank link, got %d", p.UnsafeBlankTargets)
	}
	if len(p.Schemas) != 1 || !p.Schemas[0].ValidJSON || !p.Schemas[0].HasContext || len(p.Schemas[0].Types) != 2 {
		t.Fatalf("unexpected schemas: %+v", p.Schemas)
	}
	if !p.HasMain || !p.HasHeader || !p.HasFooter || !p.HasArticle || !p.HasTimeTag || !p.HasAuthorMeta {
		t.Fatal("expected semantic and E-E-A-T landmarks to be detected")
	}
	if len(p.Hreflangs) != 1 || p.Hreflangs[0].Lang != "fa" {
		t.Fatalf("unexpected hreflangs: %+v", p.Hreflangs)
	}
	if p.WordCount < 15 {
		t.Fatalf("expected realistic word count, got %d", p.WordCount)
	}
}

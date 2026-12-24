package sitemap

import "testing"

func TestParseURLSetAndIndex(t *testing.T) {
	setXML := []byte(`<?xml version="1.0"?><urlset><url><loc>https://example.com/</loc></url><url><loc>https://example.com/docs</loc></url></urlset>`)
	res, err := Parse(setXML)
	if err != nil || len(res.PageURLs) != 2 {
		t.Fatalf("expected 2 URLs, got %+v err=%v", res, err)
	}

	idxXML := []byte(`<?xml version="1.0"?><sitemapindex><sitemap><loc>https://example.com/sm-1.xml</loc></sitemap></sitemapindex>`)
	res2, err := Parse(idxXML)
	if err != nil || len(res2.ChildSitemaps) != 1 {
		t.Fatalf("expected 1 child sitemap, got %+v err=%v", res2, err)
	}
}

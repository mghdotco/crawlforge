package sitemap

import (
	"encoding/xml"
	"strings"
)

type urlSetXML struct {
	XMLName xml.Name   `xml:"urlset"`
	URLs    []urlEntry `xml:"url"`
}

type urlEntry struct {
	Loc string `xml:"loc"`
}

type sitemapIndexXML struct {
	XMLName  xml.Name       `xml:"sitemapindex"`
	Sitemaps []sitemapEntry `xml:"sitemap"`
}

type sitemapEntry struct {
	Loc string `xml:"loc"`
}

// ParseResult contains either discovered page URLs or child sitemap URLs.
type ParseResult struct {
	PageURLs      []string
	ChildSitemaps []string
}

// Parse decodes either a <urlset> or a <sitemapindex> XML document.
func Parse(data []byte) (ParseResult, error) {
	var res ParseResult
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return res, nil
	}

	var idx sitemapIndexXML
	if err := xml.Unmarshal([]byte(trimmed), &idx); err == nil && strings.EqualFold(idx.XMLName.Local, "sitemapindex") {
		for _, sm := range idx.Sitemaps {
			if loc := strings.TrimSpace(sm.Loc); loc != "" {
				res.ChildSitemaps = append(res.ChildSitemaps, loc)
			}
		}
		return res, nil
	}

	var set urlSetXML
	if err := xml.Unmarshal([]byte(trimmed), &set); err != nil {
		return res, err
	}
	for _, entry := range set.URLs {
		if loc := strings.TrimSpace(entry.Loc); loc != "" {
			res.PageURLs = append(res.PageURLs, loc)
		}
	}
	return res, nil
}

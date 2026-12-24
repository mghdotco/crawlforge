package htmlparse

import (
	"encoding/json"
	"html"
	"net/url"
	"strings"
	"unicode"

	"github.com/mghdotco/crawlforge/internal/model"
)

// ParsedPage holds structured signals extracted from raw HTML bytes.
type ParsedPage struct {
	Title              string
	MetaDescription    string
	MetaRobots         string
	Canonical          string
	Lang               string
	Viewport           string
	Charset            string
	HasOpenGraph       bool
	HasTwitterCard     bool
	OpenGraphFields    []string
	Hreflangs          []model.HreflangEntry
	Headings           []model.Heading
	H1Count            int
	WordCount          int
	DOMNodes           int
	HasMain            bool
	HasNav             bool
	HasHeader          bool
	HasFooter          bool
	HasArticle         bool
	HasTimeTag         bool
	HasAuthorMeta      bool
	HasPublishedMeta   bool
	HasModifiedMeta    bool
	QuestionHeadings   int
	ListCount          int
	TableCount         int
	BlockingScripts    int
	BlockingStyles     int
	FontPreloads       int
	ImagePreloads      int
	InlineStyleBytes   int
	MixedContentCount  int
	UnsafeBlankTargets int
	Images             []model.ImageInfo
	Scripts            []model.ScriptInfo
	Links              []model.LinkInfo
	Schemas            []model.SchemaEntity
}

var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

var rawTextElements = map[string]bool{
	"script": true, "style": true, "textarea": true, "title": true,
}

// Parse extracts SEO, GEO/AEO, performance-budget, and security signals from HTML using zero external dependencies.
func Parse(rawHTML string, pageURL *url.URL) ParsedPage {
	var out ParsedPage
	ogSet := map[string]bool{}
	isHTTPS := pageURL != nil && strings.EqualFold(pageURL.Scheme, "https")

	inHead := false
	inTitle := false
	inScript := false
	inStyle := false
	inNoIndexText := false
	currentScriptType := ""
	currentHeadingLevel := 0
	var currentHeadingBuf strings.Builder
	var titleBuf strings.Builder
	var textBuf strings.Builder
	var scriptBuf strings.Builder
	var styleBuf strings.Builder

	type openLink struct {
		href   string
		rel    string
		target string
		text   strings.Builder
	}
	var activeLink *openLink

	n := len(rawHTML)
	i := 0
	for i < n {
		if rawHTML[i] == '<' {
			// HTML comment
			if strings.HasPrefix(rawHTML[i:], "<!--") {
				end := strings.Index(rawHTML[i+4:], "-->")
				if end == -1 {
					break
				}
				i += 4 + end + 3
				continue
			}
			// Doctype / declaration / PI
			if i+1 < n && (rawHTML[i+1] == '!' || rawHTML[i+1] == '?') {
				end := strings.IndexByte(rawHTML[i+1:], '>')
				if end == -1 {
					break
				}
				i += 1 + end + 1
				continue
			}
			// Find tag end respecting quotes
			tagEnd := findTagEnd(rawHTML, i+1)
			if tagEnd == -1 {
				break
			}
			inside := strings.TrimSpace(rawHTML[i+1 : tagEnd])
			i = tagEnd + 1
			if inside == "" {
				continue
			}

			isClosing := strings.HasPrefix(inside, "/")
			if isClosing {
				tagName := extractTagName(strings.TrimSpace(inside[1:]))
				switch tagName {
				case "head":
					inHead = false
				case "title":
					if inTitle && out.Title == "" {
						out.Title = cleanWhitespace(html.UnescapeString(titleBuf.String()))
					}
					inTitle = false
					titleBuf.Reset()
				case "script":
					if inScript && strings.EqualFold(currentScriptType, "application/ld+json") {
						out.Schemas = append(out.Schemas, parseJSONLD(scriptBuf.String()))
					}
					inScript = false
					currentScriptType = ""
					scriptBuf.Reset()
					inNoIndexText = false
				case "style":
					if inStyle {
						out.InlineStyleBytes += styleBuf.Len()
					}
					inStyle = false
					styleBuf.Reset()
					inNoIndexText = false
				case "noscript", "svg", "template":
					inNoIndexText = false
				case "h1", "h2", "h3", "h4", "h5", "h6":
					if currentHeadingLevel > 0 {
						txt := cleanWhitespace(html.UnescapeString(currentHeadingBuf.String()))
						out.Headings = append(out.Headings, model.Heading{Level: currentHeadingLevel, Text: txt})
						if currentHeadingLevel == 1 {
							out.H1Count++
						}
						if isQuestionHeading(txt) {
							out.QuestionHeadings++
						}
						currentHeadingLevel = 0
						currentHeadingBuf.Reset()
					}
				case "a":
					if activeLink != nil {
						link := buildLink(activeLink.href, activeLink.text.String(), activeLink.rel, activeLink.target, pageURL)
						if link.Href != "" {
							out.Links = append(out.Links, link)
							if strings.EqualFold(activeLink.target, "_blank") && !link.Internal && !hasSafeRel(activeLink.rel) {
								out.UnsafeBlankTargets++
							}
						}
						activeLink = nil
					}
				}
				continue
			}

			// Ignore tags while inside script/style raw text
			if inScript || inStyle {
				continue
			}

			selfClosing := strings.HasSuffix(inside, "/")
			if selfClosing {
				inside = strings.TrimSpace(inside[:len(inside)-1])
			}
			tagName, attrs := parseStartTag(inside)
			if tagName == "" {
				continue
			}
			out.DOMNodes++

			switch tagName {
			case "html":
				if v := attrs["lang"]; v != "" && out.Lang == "" {
					out.Lang = strings.TrimSpace(v)
				}
			case "head":
				inHead = true
			case "body":
				inHead = false
			case "title":
				if !selfClosing {
					inTitle = true
					titleBuf.Reset()
				}
			case "meta":
				processMeta(attrs, &out, ogSet)
			case "link":
				processLink(attrs, &out, pageURL, isHTTPS)
			case "main":
				out.HasMain = true
			case "nav":
				out.HasNav = true
			case "header":
				out.HasHeader = true
			case "footer":
				out.HasFooter = true
			case "article":
				out.HasArticle = true
			case "time":
				out.HasTimeTag = true
			case "ul", "ol":
				out.ListCount++
			case "table":
				out.TableCount++
			case "h1", "h2", "h3", "h4", "h5", "h6":
				currentHeadingLevel = int(tagName[1] - '0')
				currentHeadingBuf.Reset()
			case "img":
				src := resolveMaybe(attrs["src"], pageURL)
				alt, hasAlt := attrs["alt"]
				img := model.ImageInfo{
					Src:      src,
					Alt:      cleanWhitespace(html.UnescapeString(alt)),
					HasAlt:   hasAlt,
					Width:    attrs["width"],
					Height:   attrs["height"],
					Loading:  strings.ToLower(attrs["loading"]),
					FetchPri: strings.ToLower(attrs["fetchpriority"]),
				}
				out.Images = append(out.Images, img)
				if isHTTPS && isHTTPURL(src) {
					out.MixedContentCount++
				}
			case "script":
				sType := strings.ToLower(strings.TrimSpace(attrs["type"]))
				_, isAsync := attrs["async"]
				_, isDefer := attrs["defer"]
				rawSrc := strings.TrimSpace(attrs["src"])
				resolvedSrc := resolveMaybe(rawSrc, pageURL)
				info := model.ScriptInfo{
					Src:    resolvedSrc,
					Async:  isAsync,
					Defer:  isDefer,
					Type:   sType,
					InHead: inHead,
				}
				out.Scripts = append(out.Scripts, info)
				if isHTTPS && rawSrc != "" && isHTTPURL(resolvedSrc) {
					out.MixedContentCount++
				}
				if inHead && rawSrc != "" && !isAsync && !isDefer && sType != "module" && sType != "application/ld+json" {
					out.BlockingScripts++
				}
				if !selfClosing {
					inScript = true
					currentScriptType = sType
					scriptBuf.Reset()
					inNoIndexText = true
				}
			case "style":
				if !selfClosing {
					inStyle = true
					styleBuf.Reset()
					inNoIndexText = true
				}
			case "noscript", "svg", "template":
				if !selfClosing {
					inNoIndexText = true
				}
			case "iframe":
				if isHTTPS && isHTTPURL(resolveMaybe(attrs["src"], pageURL)) {
					out.MixedContentCount++
				}
			case "a":
				if !selfClosing {
					activeLink = &openLink{
						href:   attrs["href"],
						rel:    attrs["rel"],
						target: attrs["target"],
					}
				}
			}

			_ = voidElements[tagName]
			continue
		}

		// Text content up to next '<'
		next := strings.IndexByte(rawHTML[i:], '<')
		var chunk string
		if next == -1 {
			chunk = rawHTML[i:]
			i = n
		} else {
			chunk = rawHTML[i : i+next]
			i += next
		}

		// Special case: inside script/style, only exit on matching closing tag
		if inScript {
			scriptBuf.WriteString(chunk)
			if i < n && !strings.HasPrefix(strings.ToLower(rawHTML[i:]), "</script") {
				scriptBuf.WriteByte('<')
				i++
			}
			continue
		}
		if inStyle {
			styleBuf.WriteString(chunk)
			if i < n && !strings.HasPrefix(strings.ToLower(rawHTML[i:]), "</style") {
				styleBuf.WriteByte('<')
				i++
			}
			continue
		}

		if inTitle {
			titleBuf.WriteString(chunk)
		}
		if currentHeadingLevel > 0 {
			currentHeadingBuf.WriteString(chunk)
		}
		if activeLink != nil {
			activeLink.text.WriteString(chunk)
		}
		if !inHead && !inNoIndexText {
			textBuf.WriteString(chunk)
			textBuf.WriteByte(' ')
		}
	}

	// Capture any unclosed heading/raw element safely
	if out.Title == "" && titleBuf.Len() > 0 {
		out.Title = cleanWhitespace(html.UnescapeString(titleBuf.String()))
	}

	if len(ogSet) > 0 {
		for k := range ogSet {
			out.OpenGraphFields = append(out.OpenGraphFields, k)
		}
		sortStrings(out.OpenGraphFields)
	}

	plain := cleanWhitespace(html.UnescapeString(textBuf.String()))
	if plain != "" {
		out.WordCount = countWords(plain)
	}

	_ = rawTextElements
	return out
}

func processMeta(attrs map[string]string, out *ParsedPage, ogSet map[string]bool) {
	if cs := attrs["charset"]; cs != "" && out.Charset == "" {
		out.Charset = strings.TrimSpace(cs)
	}
	if strings.EqualFold(attrs["http-equiv"], "content-type") && strings.Contains(strings.ToLower(attrs["content"]), "charset=") && out.Charset == "" {
		out.Charset = attrs["content"]
	}
	name := strings.ToLower(strings.TrimSpace(attrs["name"]))
	prop := strings.ToLower(strings.TrimSpace(attrs["property"]))
	content := strings.TrimSpace(html.UnescapeString(attrs["content"]))

	switch name {
	case "description":
		if out.MetaDescription == "" {
			out.MetaDescription = content
		}
	case "robots", "googlebot":
		if name == "robots" && out.MetaRobots == "" {
			out.MetaRobots = strings.ToLower(content)
		}
	case "viewport":
		out.Viewport = content
	case "author":
		if content != "" {
			out.HasAuthorMeta = true
		}
	case "twitter:card":
		if content != "" {
			out.HasTwitterCard = true
		}
	}

	if strings.HasPrefix(prop, "og:") && content != "" {
		out.HasOpenGraph = true
		ogSet[prop] = true
	}
	if prop == "article:published_time" && content != "" {
		out.HasPublishedMeta = true
	}
	if (prop == "article:modified_time" || prop == "og:updated_time") && content != "" {
		out.HasModifiedMeta = true
	}
	if prop == "article:author" && content != "" {
		out.HasAuthorMeta = true
	}
}

func processLink(attrs map[string]string, out *ParsedPage, pageURL *url.URL, isHTTPS bool) {
	relTokens := strings.Fields(strings.ToLower(attrs["rel"]))
	href := strings.TrimSpace(attrs["href"])
	asAttr := strings.ToLower(strings.TrimSpace(attrs["as"]))
	resolved := resolveMaybe(href, pageURL)

	hasRel := func(target string) bool {
		for _, tok := range relTokens {
			if tok == target {
				return true
			}
		}
		return false
	}

	if hasRel("canonical") && href != "" && out.Canonical == "" {
		out.Canonical = resolved
	}
	if hasRel("alternate") && attrs["hreflang"] != "" && href != "" {
		out.Hreflangs = append(out.Hreflangs, model.HreflangEntry{
			Lang: strings.ToLower(strings.TrimSpace(attrs["hreflang"])),
			Href: resolved,
		})
	}
	if hasRel("stylesheet") {
		out.BlockingStyles++
		if isHTTPS && isHTTPURL(resolved) {
			out.MixedContentCount++
		}
	}
	if hasRel("preload") {
		if asAttr == "font" {
			out.FontPreloads++
		} else if asAttr == "image" {
			out.ImagePreloads++
		}
	}
}

func parseJSONLD(raw string) model.SchemaEntity {
	trimmed := strings.TrimSpace(raw)
	entity := model.SchemaEntity{RawBytes: len(trimmed)}
	var payload any
	if err := json.Unmarshal([]byte(trimmed), &payload); err != nil {
		entity.Error = err.Error()
		return entity
	}
	entity.ValidJSON = true
	typeSet := map[string]bool{}
	collectJSONLDTypes(payload, &entity.HasContext, typeSet)
	for t := range typeSet {
		entity.Types = append(entity.Types, t)
	}
	sortStrings(entity.Types)
	return entity
}

func collectJSONLDTypes(node any, hasContext *bool, types map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		if _, ok := v["@context"]; ok {
			*hasContext = true
		}
		if t, ok := v["@type"]; ok {
			switch tv := t.(type) {
			case string:
				if tv != "" {
					types[tv] = true
				}
			case []any:
				for _, item := range tv {
					if s, ok := item.(string); ok && s != "" {
						types[s] = true
					}
				}
			}
		}
		if graph, ok := v["@graph"]; ok {
			collectJSONLDTypes(graph, hasContext, types)
		}
	case []any:
		for _, item := range v {
			collectJSONLDTypes(item, hasContext, types)
		}
	}
}

func buildLink(rawHref, text, rel, target string, base *url.URL) model.LinkInfo {
	href := strings.TrimSpace(html.UnescapeString(rawHref))
	if href == "" || strings.HasPrefix(href, "#") {
		return model.LinkInfo{}
	}
	lower := strings.ToLower(href)
	if strings.HasPrefix(lower, "mailto:") || strings.HasPrefix(lower, "tel:") || strings.HasPrefix(lower, "javascript:") || strings.HasPrefix(lower, "data:") {
		return model.LinkInfo{}
	}
	resolved := resolveMaybe(href, base)
	internal := false
	if base != nil {
		if ru, err := url.Parse(resolved); err == nil {
			internal = strings.EqualFold(ru.Hostname(), base.Hostname())
		}
	}
	return model.LinkInfo{
		Href:     resolved,
		Text:     cleanWhitespace(html.UnescapeString(text)),
		Rel:      strings.ToLower(strings.TrimSpace(rel)),
		Target:   strings.TrimSpace(target),
		Internal: internal,
	}
}

func resolveMaybe(raw string, base *url.URL) string {
	trimmed := strings.TrimSpace(html.UnescapeString(raw))
	if trimmed == "" || base == nil {
		return trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return trimmed
	}
	resolved := base.ResolveReference(parsed)
	resolved.Fragment = ""
	return resolved.String()
}

func isHTTPURL(s string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(s)), "http://")
}

func hasSafeRel(rel string) bool {
	tokens := strings.Fields(strings.ToLower(rel))
	for _, t := range tokens {
		if t == "noopener" || t == "noreferrer" {
			return true
		}
	}
	return false
}

func isQuestionHeading(text string) bool {
	t := strings.TrimSpace(strings.ToLower(text))
	if t == "" {
		return false
	}
	if strings.HasSuffix(t, "?") {
		return true
	}
	for _, prefix := range []string{"what ", "why ", "how ", "when ", "where ", "who ", "which ", "can ", "does ", "is "} {
		if strings.HasPrefix(t, prefix) {
			return true
		}
	}
	return false
}

func findTagEnd(s string, start int) int {
	var quote byte
	for i := start; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '>' {
			return i
		}
	}
	return -1
}

func extractTagName(s string) string {
	end := 0
	for end < len(s) && !unicode.IsSpace(rune(s[end])) && s[end] != '/' {
		end++
	}
	return strings.ToLower(s[:end])
}

func parseStartTag(inside string) (string, map[string]string) {
	attrs := make(map[string]string)
	n := len(inside)
	i := 0
	for i < n && unicode.IsSpace(rune(inside[i])) {
		i++
	}
	start := i
	for i < n && !unicode.IsSpace(rune(inside[i])) && inside[i] != '/' {
		i++
	}
	tagName := strings.ToLower(inside[start:i])
	if tagName == "" {
		return "", attrs
	}
	for i < n {
		for i < n && unicode.IsSpace(rune(inside[i])) {
			i++
		}
		if i >= n {
			break
		}
		kStart := i
		for i < n && inside[i] != '=' && !unicode.IsSpace(rune(inside[i])) {
			i++
		}
		key := strings.ToLower(inside[kStart:i])
		for i < n && unicode.IsSpace(rune(inside[i])) {
			i++
		}
		if i < n && inside[i] == '=' {
			i++
			for i < n && unicode.IsSpace(rune(inside[i])) {
				i++
			}
			var val string
			if i < n && (inside[i] == '"' || inside[i] == '\'') {
				q := inside[i]
				i++
				vStart := i
				for i < n && inside[i] != q {
					i++
				}
				val = inside[vStart:i]
				if i < n {
					i++
				}
			} else {
				vStart := i
				for i < n && !unicode.IsSpace(rune(inside[i])) {
					i++
				}
				val = inside[vStart:i]
			}
			if key != "" {
				attrs[key] = val
			}
		} else if key != "" {
			attrs[key] = ""
		}
	}
	return tagName, attrs
}

func cleanWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func countWords(s string) int {
	count := 0
	for _, token := range strings.Fields(s) {
		for _, r := range token {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				count++
				break
			}
		}
	}
	return count
}

func sortStrings(items []string) {
	// Insertion sort keeps zero extra imports for tiny slices.
	for i := 1; i < len(items); i++ {
		cur := items[i]
		j := i - 1
		for j >= 0 && items[j] > cur {
			items[j+1] = items[j]
			j--
		}
		items[j+1] = cur
	}
}

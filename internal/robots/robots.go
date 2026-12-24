package robots

import (
	"path"
	"strings"

	"github.com/mghdotco/crawlforge/internal/model"
)

// MajorAIBots lists major AI search, assistant, and corpus crawlers audited for GEO/AEO visibility.
var MajorAIBots = []string{
	"GPTBot",
	"OAI-SearchBot",
	"ClaudeBot",
	"PerplexityBot",
	"Google-Extended",
	"Applebot-Extended",
	"CCBot",
}

type rule struct {
	allow   bool
	pattern string
}

type group struct {
	agents []string
	rules  []rule
}

// Rules holds parsed robots.txt directives.
type Rules struct {
	groups   []group
	Sitemaps []string
}

// Parse parses an RFC 9309-style robots.txt file.
func Parse(raw string) *Rules {
	res := &Rules{}
	var current *group
	lastWasUA := false

	for _, rawLine := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		if idx := strings.IndexByte(rawLine, '#'); idx != -1 {
			rawLine = rawLine[:idx]
		}
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		colon := strings.IndexByte(line, ':')
		if colon == -1 {
			continue
		}
		field := strings.ToLower(strings.TrimSpace(line[:colon]))
		value := strings.TrimSpace(line[colon+1:])

		switch field {
		case "user-agent":
			if value == "" {
				continue
			}
			if current == nil || !lastWasUA {
				res.groups = append(res.groups, group{})
				current = &res.groups[len(res.groups)-1]
			}
			current.agents = append(current.agents, strings.ToLower(value))
			lastWasUA = true
		case "allow":
			lastWasUA = false
			if current != nil && value != "" {
				current.rules = append(current.rules, rule{allow: true, pattern: value})
			}
		case "disallow":
			lastWasUA = false
			if current != nil && value != "" {
				current.rules = append(current.rules, rule{allow: false, pattern: value})
			}
		case "sitemap":
			lastWasUA = false
			if value != "" {
				res.Sitemaps = append(res.Sitemaps, value)
			}
		default:
			lastWasUA = false
		}
	}
	return res
}

// Allowed evaluates whether userAgent is allowed to crawl targetPath.
// Returns (allowed, matchedRuleDescription).
func (r *Rules) Allowed(userAgent, targetPath string) (bool, string) {
	if r == nil || len(r.groups) == 0 {
		return true, "no restrictions"
	}
	if targetPath == "" {
		targetPath = "/"
	}
	ua := strings.ToLower(userAgent)

	// RFC 9309: pick most specific matching user-agent group(s)
	bestLen := -1
	var matchedRules []rule
	for _, g := range r.groups {
		for _, agent := range g.agents {
			if agent == "*" {
				if bestLen < 0 {
					bestLen = 0
					matchedRules = g.rules
				} else if bestLen == 0 {
					matchedRules = append(matchedRules, g.rules...)
				}
				continue
			}
			if strings.Contains(ua, agent) {
				if len(agent) > bestLen {
					bestLen = len(agent)
					matchedRules = append([]rule(nil), g.rules...)
				} else if len(agent) == bestLen {
					matchedRules = append(matchedRules, g.rules...)
				}
			}
		}
	}
	if len(matchedRules) == 0 {
		return true, "allowed by default"
	}

	bestMatchLen := -1
	bestAllow := true
	bestPattern := ""

	for _, rl := range matchedRules {
		if matchPattern(rl.pattern, targetPath) {
			patLen := len(rl.pattern)
			// Longest match wins; Allow wins ties.
			if patLen > bestMatchLen || (patLen == bestMatchLen && rl.allow) {
				bestMatchLen = patLen
				bestAllow = rl.allow
				bestPattern = rl.pattern
			}
		}
	}

	if bestMatchLen == -1 {
		return true, "allowed by default"
	}
	if bestAllow {
		return true, "Allow: " + bestPattern
	}
	return false, "Disallow: " + bestPattern
}

// CheckAIBots checks root path access for all tracked AI crawlers.
func (r *Rules) CheckAIBots() []model.AIBotStatus {
	statuses := make([]model.AIBotStatus, 0, len(MajorAIBots))
	for _, bot := range MajorAIBots {
		allowed, matched := r.Allowed(bot, "/")
		statuses = append(statuses, model.AIBotStatus{
			Bot:     bot,
			Allowed: allowed,
			Rule:    matched,
		})
	}
	return statuses
}

func matchPattern(pattern, target string) bool {
	anchored := strings.HasSuffix(pattern, "$")
	if anchored {
		pattern = pattern[:len(pattern)-1]
	}
	if !strings.Contains(pattern, "*") {
		if anchored {
			return target == pattern
		}
		return strings.HasPrefix(target, pattern)
	}
	if anchored {
		ok, err := path.Match(pattern, target)
		return err == nil && ok
	}
	// Wildcard prefix match
	parts := strings.Split(pattern, "*")
	if !strings.HasPrefix(target, parts[0]) {
		return false
	}
	pos := len(parts[0])
	for _, part := range parts[1:] {
		if part == "" {
			continue
		}
		idx := strings.Index(target[pos:], part)
		if idx == -1 {
			return false
		}
		pos += idx + len(part)
	}
	return true
}

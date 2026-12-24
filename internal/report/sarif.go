package report

import (
	"encoding/json"

	"github.com/mghdotco/crawlforge/internal/model"
)

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules"`
}

type sarifRule struct {
	ID               string           `json:"id"`
	ShortDescription sarifMessage     `json:"shortDescription"`
	FullDescription  sarifMessage     `json:"fullDescription"`
	Help             sarifMessage     `json:"help"`
	DefaultConfig    sarifRuleCfg     `json:"defaultConfiguration"`
	Properties       sarifRuleMetrics `json:"properties"`
}

type sarifRuleCfg struct {
	Level string `json:"level"`
}

type sarifRuleMetrics struct {
	Tags []string `json:"tags"`
}

type sarifResult struct {
	RuleID    string          `json:"ruleId"`
	Level     string          `json:"level"`
	Message   sarifMessage    `json:"message"`
	Locations []sarifLocation `json:"locations,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysical `json:"physicalLocation"`
}

type sarifPhysical struct {
	ArtifactLocation sarifArtifact `json:"artifactLocation"`
}

type sarifArtifact struct {
	URI string `json:"uri"`
}

// RenderSARIF exports audit findings in SARIF v2.1.0 format for GitHub Code Scanning.
func RenderSARIF(rep *model.SiteReport) ([]byte, error) {
	seenRules := map[string]bool{}
	rules := make([]sarifRule, 0)
	results := make([]sarifResult, 0, len(rep.AllIssues))

	for _, iss := range rep.AllIssues {
		level := sarifLevel(iss.Severity)
		if !seenRules[iss.ID] {
			seenRules[iss.ID] = true
			rules = append(rules, sarifRule{
				ID:               iss.ID,
				ShortDescription: sarifMessage{Text: iss.Title},
				FullDescription:  sarifMessage{Text: iss.Description},
				Help:             sarifMessage{Text: iss.Recommendation},
				DefaultConfig:    sarifRuleCfg{Level: level},
				Properties:       sarifRuleMetrics{Tags: []string{"crawlforge", string(iss.Category)}},
			})
		}

		res := sarifResult{
			RuleID:  iss.ID,
			Level:   level,
			Message: sarifMessage{Text: iss.Title + " — " + iss.Description + " Fix: " + iss.Recommendation},
		}
		if iss.URL != "" {
			res.Locations = []sarifLocation{
				{
					PhysicalLocation: sarifPhysical{
						ArtifactLocation: sarifArtifact{URI: iss.URL},
					},
				},
			}
		}
		results = append(results, res)
	}

	log := sarifLog{
		Schema:  "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json",
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           "CrawlForge",
						Version:        rep.Version,
						InformationURI: "https://mghdotco.ir",
						Rules:          rules,
					},
				},
				Results: results,
			},
		},
	}
	return json.MarshalIndent(log, "", "  ")
}

func sarifLevel(sev model.Severity) string {
	switch sev {
	case model.SeverityCritical:
		return "error"
	case model.SeverityWarning:
		return "warning"
	default:
		return "note"
	}
}

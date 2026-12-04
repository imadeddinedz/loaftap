package report

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/imadeddinedz/loaftap/internal/types"
)

const sarifSchemaURL = "https://raw.githubusercontent.com/oasis-tcs/sarif-schema/master/schemata/sarif-schema-2.1.0.json"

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
	Name           string                    `json:"name"`
	InformationURI string                    `json:"informationUri"`
	Version        string                    `json:"version"`
	Rules          []sarifReportingDescriptor `json:"rules"`
}

type sarifReportingDescriptor struct {
	ID               string                  `json:"id"`
	Name             string                  `json:"name,omitempty"`
	ShortDescription sarifMessage            `json:"shortDescription"`
	DefaultConfig    *sarifReportingConfig   `json:"defaultConfiguration,omitempty"`
	Properties       map[string]any          `json:"properties,omitempty"`
}

type sarifReportingConfig struct {
	Level string `json:"level"`
}

type sarifResult struct {
	RuleID     string          `json:"ruleId"`
	Level      string          `json:"level"`
	Message    sarifMessage    `json:"message"`
	Locations  []sarifLocation `json:"locations,omitempty"`
	Properties map[string]any  `json:"properties,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           *sarifRegion          `json:"region,omitempty"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine   int `json:"startLine,omitempty"`
	StartColumn int `json:"startColumn,omitempty"`
}

// RenderSARIF serializes findings from an AuditTrace and/or DiffReport into valid SARIF 2.1.0 JSON.
func RenderSARIF(trace *types.AuditTrace, diff *types.DiffReport) ([]byte, error) {
	version := "0.1.0"
	defaultURI := "about:blank"
	if trace != nil {
		if trace.Version != "" {
			version = trace.Version
		}
		if trace.TargetURL != "" {
			defaultURI = trace.TargetURL
		}
	} else if diff != nil && diff.PRURL != "" {
		defaultURI = diff.PRURL
	}

	rules := make([]sarifReportingDescriptor, 0)
	ruleSeen := make(map[string]bool)
	results := make([]sarifResult, 0)

	addRule := func(id, title, level string, tags []string) {
		if id == "" || ruleSeen[id] {
			return
		}
		ruleSeen[id] = true
		if title == "" {
			title = id
		}
		rules = append(rules, sarifReportingDescriptor{
			ID:               id,
			Name:             id,
			ShortDescription: sarifMessage{Text: title},
			DefaultConfig:    &sarifReportingConfig{Level: level},
			Properties: map[string]any{
				"tags": tags,
			},
		})
	}

	if trace != nil {
		for _, f := range sortedFindings(trace.Findings) {
			level := sarifLevel(f.Severity)
			ruleID := f.RuleID
			if ruleID == "" {
				ruleID = "loaftap/finding"
			}
			addRule(ruleID, f.Title, level, []string{"performance", "loaftap", strings.ToLower(f.Severity)})

			uri := f.SourceFile
			if uri == "" {
				uri = f.Origin
			}
			if uri == "" {
				uri = defaultURI
			}
			phys := sarifPhysicalLocation{
				ArtifactLocation: sarifArtifactLocation{URI: uri},
			}
			if f.Line > 0 {
				reg := &sarifRegion{StartLine: f.Line}
				if f.Column > 0 {
					reg.StartColumn = f.Column
				}
				phys.Region = reg
			}

			msgText := f.Title
			if f.Detail != "" {
				msgText = fmt.Sprintf("%s: %s", f.Title, f.Detail)
			}

			props := map[string]any{
				"severity": f.Severity,
			}
			if f.Origin != "" {
				props["origin"] = f.Origin
			}
			if f.ImpactMs > 0 {
				props["impactMs"] = f.ImpactMs
			}
			if f.ImpactBytes > 0 {
				props["impactBytes"] = f.ImpactBytes
			}

			results = append(results, sarifResult{
				RuleID:     ruleID,
				Level:      level,
				Message:    sarifMessage{Text: msgText},
				Locations:  []sarifLocation{{PhysicalLocation: phys}},
				Properties: props,
			})
		}
	}

	if diff != nil {
		targetURI := defaultURI
		if diff.PRURL != "" {
			targetURI = diff.PRURL
		}
		for _, c := range diff.Comparisons {
			if !c.Regressed {
				continue
			}
			ruleID := "loaftap/diff-regression"
			addRule(ruleID, "Performance metric regression detected", "error", []string{"performance", "regression", "loaftap"})
			results = append(results, sarifResult{
				RuleID: ruleID,
				Level:  "error",
				Message: sarifMessage{
					Text: fmt.Sprintf("%s regressed from %s to %s (%s, p=%.4f, Cliff's d=%.2f %s)",
						c.Name,
						formatMetricVal(c.BaseMedian, c.Unit),
						formatMetricVal(c.PRMedian, c.Unit),
						formatSignedMetricVal(c.Delta, c.Unit),
						c.PValue,
						c.CliffsDelta,
						c.Magnitude,
					),
				},
				Locations: []sarifLocation{{
					PhysicalLocation: sarifPhysicalLocation{
						ArtifactLocation: sarifArtifactLocation{URI: targetURI},
					},
				}},
				Properties: map[string]any{
					"metric":      c.Name,
					"pValue":      c.PValue,
					"cliffsDelta": c.CliffsDelta,
					"magnitude":   c.Magnitude,
				},
			})
		}

		for _, host := range diff.UnauthorizedHosts {
			ruleID := "loaftap/3p-drift"
			addRule(ruleID, "Unauthorized third-party host introduced", "error", []string{"security", "third-party", "loaftap"})
			results = append(results, sarifResult{
				RuleID: ruleID,
				Level:  "error",
				Message: sarifMessage{
					Text: fmt.Sprintf("Unauthorized third-party host observed in PR capture: %s", host),
				},
				Locations: []sarifLocation{{
					PhysicalLocation: sarifPhysicalLocation{
						ArtifactLocation: sarifArtifactLocation{URI: host},
					},
				}},
				Properties: map[string]any{
					"unauthorizedHost": host,
				},
			})
		}

		if !diff.Passed && len(diff.FailureReasons) > 0 && len(diff.UnauthorizedHosts) == 0 {
			hasRegression := false
			for _, c := range diff.Comparisons {
				if c.Regressed {
					hasRegression = true
					break
				}
			}
			if !hasRegression {
				ruleID := "loaftap/diff-gate"
				addRule(ruleID, "CI performance gate failed", "error", []string{"performance", "loaftap"})
				results = append(results, sarifResult{
					RuleID:  ruleID,
					Level:   "error",
					Message: sarifMessage{Text: strings.Join(diff.FailureReasons, "; ")},
					Locations: []sarifLocation{{
						PhysicalLocation: sarifPhysicalLocation{
							ArtifactLocation: sarifArtifactLocation{URI: targetURI},
						},
					}},
				})
			}
		}
	}

	doc := sarifLog{
		Schema:  sarifSchemaURL,
		Version: "2.1.0",
		Runs: []sarifRun{
			{
				Tool: sarifTool{
					Driver: sarifDriver{
						Name:           "loaftap",
						InformationURI: "https://github.com/imadeddinedz/loaftap",
						Version:        version,
						Rules:          rules,
					},
				},
				Results: results,
			},
		},
	}

	return json.MarshalIndent(doc, "", "  ")
}

func sarifLevel(sev string) string {
	switch strings.ToLower(strings.TrimSpace(sev)) {
	case "critical", "high":
		return "error"
	case "medium":
		return "warning"
	default:
		return "note"
	}
}

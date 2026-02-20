package discussion

import (
	"bytes"
	"fmt"
	"magi/pkg/core"
	"strings"
	"text/template"
)

// ContextData holds all data for rendering per-agent discussion context
type ContextData struct {
	Topic                string
	HasHistory           bool
	PreviousRound        int
	PreviousConclusion   string
	PreviousConfidence   float64
	PreviousReasoning    []string
	PreviousConcerns     []string
	PreviousAlternatives []string
	IsOutlier            bool
	ConsensusStatus      string
	AgreementRatio       float64
	MajorityPosition     string
	AgreementPoints      []string
	DivergentPoints      []string
	MinorityPositions    []MinorityPositionData
	SuggestedFocus       []string
}

// MinorityPositionData for template rendering
type MinorityPositionData struct {
	Position   string
	AgentNames string // comma-separated
	Concerns   []string
}

// EnrichedContextBuilder builds personalized discussion context per agent
type EnrichedContextBuilder struct {
	tmpl *template.Template
}

// NewEnrichedContextBuilder creates a new builder with the discussion template
func NewEnrichedContextBuilder() *EnrichedContextBuilder {
	funcMap := template.FuncMap{
		"safeIndex": func(slice []string, i int) string {
			if i < len(slice) {
				return slice[i]
			}
			return "Consider the key disagreements carefully"
		},
	}

	tmpl := template.Must(template.New("discussion").Funcs(funcMap).Parse(enrichedContextTemplate))
	return &EnrichedContextBuilder{tmpl: tmpl}
}

// BuildEnrichedContext builds personalized context for a specific agent
func (b *EnrichedContextBuilder) BuildEnrichedContext(
	agentName string,
	topic string,
	timeline *core.ObservationTimeline,
	consensus *core.ConsensusResult,
) string {
	data := b.buildContextData(agentName, topic, timeline, consensus)

	var buf bytes.Buffer
	if err := b.tmpl.Execute(&buf, data); err != nil {
		// Fallback to simple context on template error
		return fmt.Sprintf("Original topic: %s\n\nProvide your analysis and conclusion.\n", topic)
	}

	return buf.String()
}

// buildContextData constructs the template data for a specific agent
func (b *EnrichedContextBuilder) buildContextData(
	agentName string,
	topic string,
	timeline *core.ObservationTimeline,
	consensus *core.ConsensusResult,
) ContextData {
	data := ContextData{
		Topic: topic,
	}

	// Find this agent's most recent observation
	if timeline != nil {
		var latestObs *core.AgentObservation
		for i := len(timeline.Observations) - 1; i >= 0; i-- {
			obs := &timeline.Observations[i]
			if obs.AgentName == agentName {
				latestObs = obs
				break
			}
		}

		if latestObs != nil {
			// Agent has history from a previous round
			data.HasHistory = true
			data.PreviousRound = latestObs.Round
			data.PreviousConclusion = latestObs.Conclusion
			data.PreviousConfidence = latestObs.Confidence * 100 // convert to percentage
			data.PreviousReasoning = latestObs.Reasoning
			data.PreviousConcerns = latestObs.Concerns
			data.PreviousAlternatives = latestObs.Alternatives
		}
	}

	// Fill consensus data
	if consensus != nil {
		data.ConsensusStatus = string(consensus.Status)
		data.MajorityPosition = consensus.MajorityPosition
		data.AgreementPoints = consensus.AgreementPoints
		data.DivergentPoints = consensus.DivergentPoints
		data.AgreementRatio = consensus.Confidence * 100 // display as percentage

		// Check if this agent is an outlier
		for _, outlier := range consensus.OutlierAgents {
			if outlier == agentName {
				data.IsOutlier = true
				break
			}
		}

		// Fill minority positions from DivergenceAnalysis
		if consensus.DivergenceAnalysis != nil {
			data.AgreementRatio = consensus.DivergenceAnalysis.AgreementRatio * 100
			data.SuggestedFocus = consensus.DivergenceAnalysis.SuggestedFocus

			for _, mp := range consensus.DivergenceAnalysis.MinorityPositions {
				data.MinorityPositions = append(data.MinorityPositions, MinorityPositionData{
					Position:   mp.Position,
					AgentNames: strings.Join(mp.AgentNames, ", "),
					Concerns:   mp.Concerns,
				})
			}
		}
	}

	// Ensure SuggestedFocus has at least 3 entries for template safety
	for len(data.SuggestedFocus) < 3 {
		data.SuggestedFocus = append(data.SuggestedFocus, "Consider the key disagreements carefully")
	}

	return data
}

// enrichedContextTemplate is the Go text/template for per-agent discussion context
const enrichedContextTemplate = `# Evaluation Topic
{{ .Topic }}

---

## Your Previous Analysis
{{ if .HasHistory }}
**Round {{ .PreviousRound }}**: You concluded "{{ .PreviousConclusion }}" (confidence: {{ printf "%.0f" .PreviousConfidence }}%)

Your reasoning:
{{ range .PreviousReasoning }}- {{ . }}
{{ end }}
{{ if .PreviousConcerns }}
Your concerns:
{{ range .PreviousConcerns }}- {{ . }}
{{ end }}{{ end }}
{{ if .PreviousAlternatives }}
Alternatives you considered:
{{ range .PreviousAlternatives }}- {{ . }}
{{ end }}{{ end }}
{{ else }}
This is your first analysis of this topic.
{{ end }}
---

## Other Agents' Perspectives
{{ if .IsOutlier }}
**Note**: Your previous conclusion differed from the majority position.
{{ end }}
**Current Consensus Status**: {{ .ConsensusStatus }} ({{ printf "%.0f" .AgreementRatio }}% agreement)

**Majority Position**: {{ .MajorityPosition }}
{{ if .AgreementPoints }}
**Agreement Points** (mentioned by most agents):
{{ range .AgreementPoints }}- {{ . }}
{{ end }}{{ end }}
{{ if .DivergentPoints }}
**Divergent Points** (areas of disagreement):
{{ range .DivergentPoints }}- {{ . }}
{{ end }}{{ end }}
{{ if .MinorityPositions }}
**Minority Positions**:
{{ range .MinorityPositions }}- **Position**: {{ .Position }}
  - **Agents**: {{ .AgentNames }}{{ if .Concerns }}
  - **Concerns**: {{ range .Concerns }}{{ . }}; {{ end }}{{ end }}
{{ end }}{{ end }}
---

## Guidance
{{ if eq .ConsensusStatus "partial_consensus" }}
You are close to consensus. Consider:
1. Are your concerns addressed by the majority reasoning?
2. Is your alternative position materially different or just phrased differently?
3. What additional evidence would change your position?
{{ else if eq .ConsensusStatus "divergent" }}
There is significant disagreement. Focus on:
1. {{ safeIndex .SuggestedFocus 0 }}
2. {{ safeIndex .SuggestedFocus 1 }}
3. {{ safeIndex .SuggestedFocus 2 }}

Be specific about what assumptions or evidence would need to change your view.
{{ else }}
Provide your updated analysis considering the perspectives above.
{{ end }}`

package output

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"magi/pkg/core"
)

// TestExampleOutputDemo demonstrates the improved output formatting
// Run with: go test -v -run TestExampleOutputDemo
func TestExampleOutputDemo(t *testing.T) {
	// Create a sample evaluation result
	result := &core.EvaluationResult{
		ID:    "eval-001",
		Topic: "Should we migrate to microservices architecture?",
		AgentResponses: []core.AgentResponse{
			{
				AgentName:     "Architect-GPT4",
				Provider:      "openai",
				Model:         "gpt-4",
				ResponseText:  strings.Repeat("Detailed analysis of microservices benefits and drawbacks. ", 20),
				ExecutionTime: 3 * time.Second,
				TokensUsed:    450,
				StructuredData: &core.AgentStructuredResponse{
					Conclusion: "Migrate incrementally with service boundaries",
					Confidence: 0.85,
					Reasoning: []string{
						"Team has experience with distributed systems",
						"Current monolith is becoming difficult to maintain",
						"Clear service boundaries already identified",
					},
					Concerns: []string{
						"Operational complexity increases",
						"Need to invest in observability tools",
					},
				},
			},
			{
				AgentName:     "DevOps-Claude",
				Provider:      "anthropic",
				Model:         "claude-3-opus",
				ResponseText:  strings.Repeat("Operations perspective on microservices adoption. ", 15),
				ExecutionTime: 2 * time.Second,
				TokensUsed:    380,
				StructuredData: &core.AgentStructuredResponse{
					Conclusion: "Adopt with strong DevOps foundation",
					Confidence: 0.78,
					Reasoning: []string{
						"Infrastructure automation is mature",
						"Team understands container orchestration",
					},
					Concerns: []string{
						"Monitoring complexity",
						"Debugging distributed issues",
					},
				},
			},
		},
		ConsensusResult: &core.ConsensusResult{
			Status:           core.ConsensusReached,
			Confidence:       0.82,
			MajorityPosition: "Adopt microservices with incremental migration strategy",
			AgreementPoints: []string{
				"Start with clear service boundaries",
				"Invest in DevOps tooling upfront",
				"Migrate incrementally, not big bang",
			},
			DivergentPoints: []string{
				"Timeline for full migration",
			},
			Reasoning: "Both agents agree on incremental adoption with strong operational foundation. The main difference is in timeline expectations.",
		},
		DiscussionRounds: 1,
		TotalTime:        5 * time.Second,
		Status:           core.StatusConsensus,
	}

	fmt.Println("")
	fmt.Println("==============================================")
	fmt.Println("DEMO 1: DEFAULT MODE (without --detail)")
	fmt.Println("==============================================")
	fmt.Println("")

	formatter1 := NewTextFormatter(false, false)
	output1, _ := formatter1.Format(result)
	fmt.Println(output1)

	fmt.Println("")
	fmt.Println("")
	fmt.Println("==============================================")
	fmt.Println("DEMO 2: DETAIL MODE (with --detail)")
	fmt.Println("==============================================")
	fmt.Println("")

	formatter2 := NewTextFormatter(false, true)
	output2, _ := formatter2.Format(result)
	fmt.Println(output2)
}
